package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/service"
)

func TestDecodeBootstrapValidatesConnectionlessPayload(tester *testing.T) {
	localDataDir := tester.TempDir()
	validPayload := map[string]any{
		"protocol": "plugin-provider-bootstrap/2",
		"provider": "deepseek-harness",
		"binding": map[string]any{
			"owner":          "owner-1",
			"deviceId":       "device-1",
			"generation":     2,
			"installationId": "inst-1",
			"capabilityKey":  "deepseek-harness",
			"releaseDigest":  strings.Repeat("a", 64),
		},
		"configurationSchemaDigest": "",
		"configurationVersion":      0,
		"configuration":             map[string]string{},
		"localDataDirectory":        localDataDir,
		"deploymentChannel":         "stable",
	}
	raw, _ := json.Marshal(validPayload)
	cfg, err := DecodeBootstrap(raw)
	if err != nil {
		tester.Fatalf("expected valid connectionless bootstrap, got err: %v", err)
	}
	if cfg.DeploymentChannel != "stable" || cfg.LocalDataDirectory != filepath.Clean(localDataDir) {
		tester.Fatalf("unexpected decoded bootstrap: %+v", cfg)
	}

	delete(validPayload, "deploymentChannel")
	rawWithoutChannel, _ := json.Marshal(validPayload)
	if _, err := DecodeBootstrap(rawWithoutChannel); err != nil {
		tester.Fatalf("expected omitted deploymentChannel to be valid, got err: %v", err)
	}

	badCases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{
			name:   "wrong provider",
			mutate: func(doc map[string]any) { doc["provider"] = "codex" },
		},
		{
			name:   "non-empty configuration",
			mutate: func(doc map[string]any) { doc["configuration"] = map[string]string{"dsh_home": "~/.dsh"} },
		},
		{
			name:   "non-zero configurationVersion",
			mutate: func(doc map[string]any) { doc["configurationVersion"] = 1 },
		},
		{
			name:   "non-empty configurationSchemaDigest",
			mutate: func(doc map[string]any) { doc["configurationSchemaDigest"] = strings.Repeat("b", 64) },
		},
		{
			name:   "invalid deploymentChannel",
			mutate: func(doc map[string]any) { doc["deploymentChannel"] = "staging" },
		},
		{
			name:   "relative localDataDirectory",
			mutate: func(doc map[string]any) { doc["localDataDirectory"] = "relative/path" },
		},
	}
	for _, testCase := range badCases {
		cloned := map[string]any{}
		for key, val := range validPayload {
			cloned[key] = val
		}
		testCase.mutate(cloned)
		badRaw, _ := json.Marshal(cloned)
		if _, err := DecodeBootstrap(badRaw); err == nil {
			tester.Fatalf("expected rejection for case %q", testCase.name)
		}
	}
}

func TestServerMCPProtocolToolsListAndDispatch(tester *testing.T) {
	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".dsh")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	falseFlag := false
	env := discovery.EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           homeDir,
		DshBinEnv:            filepath.Join(fakeUser, "missing-dsh"),
		HasDeepSeekAPIKeyEnv: &falseFlag,
	}
	svc := service.New(service.Options{Env: &env, IncludeWSL: false})
	defer svc.Close()
	srv := NewServer(svc)

	futureExpires := time.Now().Add(5 * time.Minute).Unix()
	overviewWithRunnerMeta := fmt.Sprintf(
		`{"jsonrpc":"2.0","id":"req-overview","method":"tools/call","params":{"name":"deepseek_harness.overview","arguments":{},"_meta":{"liyanlabs":{"actor":{"user_id":"14076","team_id":"team-1","share_id":"share-1","role":"operator","is_owner":true},"expiresAt":%d,"launchAuthorization":{"origin":"https://liyanlabs.com","token":"tok","idempotencyKey":"11111111-1111-4111-8111-111111111111"},"futureField":"ok"},"extraHostMeta":{"v":1}}}}`,
		futureExpires,
	)
	requests := []string{
		`{"jsonrpc":"2.0","id":"liyanlabs.initialize","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"liyanlabs-runner","version":"1.0.0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`,
		`{"jsonrpc":"2.0","id":"req-list","method":"tools/list","params":{}}`,
		overviewWithRunnerMeta,
		`{"jsonrpc":"2.0","id":"req-bad-args","method":"tools/call","params":{"name":"deepseek_harness.overview","arguments":{"unknownField":123}}}`,
		`{"jsonrpc":"2.0","id":"req-missing","method":"tools/call","params":{"name":"deepseek_harness.thread.read","arguments":{"threadId":"does-not-exist"}}}`,
	}
	input := bytes.NewBufferString(strings.Join(requests, "\n") + "\n")
	var output bytes.Buffer

	if err := srv.Serve(context.Background(), input, &output); err != nil {
		tester.Fatalf("serve failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 5 {
		tester.Fatalf("expected 5 JSON-RPC responses, got %d: %s", len(lines), output.String())
	}

	responsesByID := map[string]string{}
	for _, line := range lines {
		var envelope struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(line), &envelope); err != nil || envelope.ID == "" {
			tester.Fatalf("invalid response envelope: %s", line)
		}
		responsesByID[envelope.ID] = line
	}

	var initResp struct {
		Result struct {
			ServerInfo struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(responsesByID["liyanlabs.initialize"]), &initResp); err != nil || initResp.Result.ServerInfo.Name != "liyanlabs-deepseek-harness" || initResp.Result.ServerInfo.Version != "1.0.3" {
		tester.Fatalf("unexpected initialize response: %s", responsesByID["liyanlabs.initialize"])
	}

	var listResp struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(responsesByID["req-list"]), &listResp); err != nil || len(listResp.Result.Tools) != 16 {
		tester.Fatalf("expected 16 tools in tools/list, got %d err=%v", len(listResp.Result.Tools), err)
	}

	var overviewResp struct {
		Result struct {
			Content           []any          `json:"content"`
			StructuredContent map[string]any `json:"structuredContent"`
			IsError           bool           `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(responsesByID["req-overview"]), &overviewResp); err != nil || overviewResp.Result.IsError || len(overviewResp.Result.Content) != 0 || overviewResp.Result.StructuredContent == nil {
		tester.Fatalf("unexpected overview response: %s", responsesByID["req-overview"])
	}

	for _, errID := range []string{"req-bad-args", "req-missing"} {
		var errResp struct {
			Result struct {
				Content []map[string]string `json:"content"`
				IsError bool                `json:"isError"`
			} `json:"result"`
		}
		if err := json.Unmarshal([]byte(responsesByID[errID]), &errResp); err != nil || !errResp.Result.IsError || len(errResp.Result.Content) != 1 || errResp.Result.Content[0]["type"] != "text" {
			tester.Fatalf("unexpected error response for %s: %s", errID, responsesByID[errID])
		}
	}
}

func TestServerHandlesCancelNotificationsAndStaysAlive(tester *testing.T) {
	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".dsh")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	falseFlag := false
	env := discovery.EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           homeDir,
		DshBinEnv:            filepath.Join(fakeUser, "missing-dsh"),
		HasDeepSeekAPIKeyEnv: &falseFlag,
	}
	svc := service.New(service.Options{Env: &env, IncludeWSL: false})
	defer svc.Close()
	srv := NewServer(svc)

	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()
	serveErrCh := make(chan error, 1)
	go func() {
		serveErrCh <- srv.Serve(context.Background(), inReader, outWriter)
		_ = outWriter.Close()
	}()

	scanner := bufio.NewScanner(outReader)
	writeLine := func(line string) {
		tester.Helper()
		if _, err := io.WriteString(inWriter, line+"\n"); err != nil {
			tester.Fatalf("write line failed: %v", err)
		}
	}
	readLine := func() string {
		tester.Helper()
		if !scanner.Scan() {
			tester.Fatalf("expected response line, err=%v", scanner.Err())
		}
		return scanner.Text()
	}

	writeLine(`{"jsonrpc":"2.0","id":"liyanlabs.initialize","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"liyanlabs-runner","version":"1.0.0"}}}`)
	_ = readLine()
	writeLine(`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`)

	writeLine(`{"jsonrpc":"2.0","method":"notifications/liyanlabs/cancel","params":{"requestId":"550e8400-e29b-41d4-a716-446655440000"}}`)
	writeLine(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"550e8400-e29b-41d4-a716-446655440001","reason":"client_timeout"}}`)

	writeLine(`{"jsonrpc":"2.0","id":"req-after-1","method":"tools/call","params":{"name":"deepseek_harness.overview","arguments":{}}}`)
	writeLine(`{"jsonrpc":"2.0","id":"req-after-2","method":"tools/call","params":{"name":"deepseek_harness.threads.list","arguments":{}}}`)

	seen := map[string]bool{}
	for range 2 {
		line := readLine()
		var resp struct {
			ID     string `json:"id"`
			Result struct {
				IsError bool `json:"isError"`
			} `json:"result"`
		}
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			tester.Fatalf("invalid json response: %v (%s)", err, line)
		}
		if resp.Result.IsError {
			tester.Fatalf("expected non-error response for %s: %s", resp.ID, line)
		}
		seen[resp.ID] = true
	}
	if !seen["req-after-1"] || !seen["req-after-2"] {
		tester.Fatalf("expected both concurrent responses after cancel notifications, got %+v", seen)
	}

	_ = inWriter.Close()
	if err := <-serveErrCh; err != nil {
		tester.Fatalf("expected clean server shutdown on EOF, got err: %v", err)
	}
}

func makeSizedPingFrame(tester *testing.T, id string, targetPayloadBytes int) string {
	tester.Helper()
	prefix := fmt.Sprintf(`{"jsonrpc":"2.0","id":%q,"method":"ping","params":{`, id)
	suffix := `}}`
	padLen := targetPayloadBytes - len(prefix) - len(suffix)
	if padLen < 0 {
		tester.Fatalf("targetPayloadBytes %d too small", targetPayloadBytes)
	}
	return prefix + strings.Repeat(" ", padLen) + suffix
}

func TestServerInboundFrameCapExactOneMiB(tester *testing.T) {
	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".dsh")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	falseFlag := false
	env := discovery.EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           homeDir,
		DshBinEnv:            filepath.Join(fakeUser, "missing-dsh"),
		HasDeepSeekAPIKeyEnv: &falseFlag,
	}
	svc := service.New(service.Options{Env: &env, IncludeWSL: false})
	defer svc.Close()
	srv := NewServer(svc)

	initLine := `{"jsonrpc":"2.0","id":"init","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"liyanlabs-runner","version":"1.0.0"}}}`
	readyLine := `{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`
	exactLF := makeSizedPingFrame(tester, "exact-lf", maxFrameBytes)
	exactCRLF := makeSizedPingFrame(tester, "exact-crlf", maxFrameBytes)
	if len(exactLF) != maxFrameBytes || len(exactCRLF) != maxFrameBytes {
		tester.Fatalf("expected exact %d byte payloads", maxFrameBytes)
	}

	var okInput bytes.Buffer
	okInput.WriteString(initLine + "\n")
	okInput.WriteString(readyLine + "\n")
	okInput.WriteString(exactLF + "\n")
	okInput.WriteString(exactCRLF + "\r\n")
	var okOutput bytes.Buffer
	if err := srv.Serve(context.Background(), &okInput, &okOutput); err != nil {
		tester.Fatalf("expected exact 1 MiB frames with LF and CRLF to succeed, got err: %v", err)
	}
	outLines := strings.Split(strings.TrimSpace(okOutput.String()), "\n")
	if len(outLines) != 3 {
		tester.Fatalf("expected 3 responses (init + 2 pings), got %d", len(outLines))
	}

	oversized := makeSizedPingFrame(tester, "too-big", maxFrameBytes+1)
	if len(oversized) != maxFrameBytes+1 {
		tester.Fatalf("expected %d byte oversized payload", maxFrameBytes+1)
	}
	var failInput bytes.Buffer
	failInput.WriteString(initLine + "\n")
	failInput.WriteString(readyLine + "\n")
	failInput.WriteString(oversized + "\n")
	var failOutput bytes.Buffer
	if err := srv.Serve(context.Background(), &failInput, &failOutput); err != ErrUnavailable {
		tester.Fatalf("expected 1 MiB + 1 frame to fail with ErrUnavailable, got %v", err)
	}
}
