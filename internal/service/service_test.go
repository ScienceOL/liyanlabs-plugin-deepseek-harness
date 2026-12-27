package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/dshweb"
)

func writeOfflineTestSession(tester *testing.T, homeDir string, sessionID string, cwd string, nowMs int64) {
	tester.Helper()
	sessionDir := filepath.Join(homeDir, "sessions", "proj-1", sessionID)
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		tester.Fatalf("mkdir session dir: %v", err)
	}
	lines := []string{
		fmt.Sprintf(`{"type":"session","version":4,"id":%q,"createdAt":%d,"cwd":%q,"isSeeded":false,"delegationDepth":0}`, sessionID, nowMs-5000, cwd),
		fmt.Sprintf(`{"type":"permission/preset","seq":1,"time":%d,"data":{"preset":"workspace-write"}}`, nowMs-4500),
		fmt.Sprintf(`{"type":"turn/start","seq":2,"time":%d,"data":{"turn":1}}`, nowMs-4000),
		fmt.Sprintf(`{"type":"user/message","seq":3,"time":%d,"data":{"id":"u1","role":"user","source":{"kind":"user"},"content":[{"type":"text","text":"Summarize repository"}]}}`, nowMs-3500),
		fmt.Sprintf(`{"type":"assistant/message","seq":4,"time":%d,"data":{"turn":1,"step":1,"message":{"id":"a1","role":"assistant","source":{"kind":"model","provider":"deepseek-official","model":"deepseek-v4-flash"},"content":[{"type":"text","text":"Repository looks healthy."}]},"usage":{"inputTokens":100,"outputTokens":40,"cacheReadTokens":500,"reasoningTokens":15}}}`, nowMs-2000),
		fmt.Sprintf(`{"type":"session/title","seq":5,"time":%d,"data":{"title":"Repo summary","source":{"kind":"fallback"}}}`, nowMs-1500),
		fmt.Sprintf(`{"type":"turn/end","seq":6,"time":%d,"data":{"turn":1,"reason":{"kind":"completed"}}}`, nowMs-1000),
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(sessionDir, "session.v4.jsonl"), []byte(content), 0o600); err != nil {
		tester.Fatalf("write offline session: %v", err)
	}
}

func TestServiceOfflineOnlyFallbackAndStrictArgs(tester *testing.T) {
	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".dsh")
	if err := os.MkdirAll(filepath.Join(homeDir, "storages"), 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	credsYAML := "version: 1\nrecords:\n  deepseek-api:\n    kind: api-key\nrefs:\n  deepseek-api: sk-never-leak\n"
	if err := os.WriteFile(filepath.Join(homeDir, ".credentials.yaml"), []byte(credsYAML), 0o600); err != nil {
		tester.Fatalf("write creds: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeDir, "cordis.patch.yml"), []byte("plugins: []\n"), 0o600); err != nil {
		tester.Fatalf("write cordis patch: %v", err)
	}
	wsDoc := `{"unit":"workspace","global":{"initialized":true,"workspaceIds":["ws-1"],"archivedSessionIds":[],"pinnedSessionIds":["sess-off-1"]},"tables":{"workspaces":{"ws-1":{"path":"/work/repo","title":"Repo","sessionIds":["sess-off-1"]}}}}`
	if err := os.WriteFile(filepath.Join(homeDir, "storages", "workspace.json"), []byte(wsDoc), 0o600); err != nil {
		tester.Fatalf("write workspace.json: %v", err)
	}
	writeOfflineTestSession(tester, homeDir, "sess-off-1", "/work/repo", time.Now().UnixMilli())

	falseFlag := false
	env := discovery.EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           homeDir,
		DshBinEnv:            filepath.Join(fakeUser, "does-not-exist-dsh"),
		Path:                 "",
		HasDeepSeekAPIKeyEnv: &falseFlag,
	}
	svc := New(Options{Env: &env, IncludeWSL: false})
	defer svc.Close()
	ctx := context.Background()

	overviewRaw, err := svc.Dispatch(ctx, "deepseek_harness.overview", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("overview failed: %v", err)
	}
	overview := overviewRaw.(OverviewDTO)
	if overview.Runtime.Available {
		tester.Fatalf("expected runtime unavailable without dsh binary")
	}
	if overview.DefaultHomeID != "default" || len(overview.Homes) != 1 || overview.Homes[0].AuthMode != "api_key" || !overview.Homes[0].CordisPatchPresent {
		tester.Fatalf("unexpected overview: %+v", overview)
	}

	if _, badErr := svc.Dispatch(ctx, "deepseek_harness.overview", json.RawMessage(`{"unexpected":true}`), CallContext{}); badErr == nil {
		tester.Fatalf("expected unknown field rejection on overview")
	}

	accountRaw, err := svc.Dispatch(ctx, "deepseek_harness.account.status", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("account.status failed: %v", err)
	}
	account := accountRaw.(AccountStatusDTO)
	if account.AuthMode != "api_key" || account.AccountStatus != "signed-out" {
		tester.Fatalf("unexpected offline account status: %+v", account)
	}
	if account.BalanceStatus != "unavailable" || len(account.Wallets) != 0 || len(account.BonusWallets) != 0 {
		tester.Fatalf("must not fabricate balances offline, got %+v", account)
	}
	if account.LocalStats.TotalThreads != 1 || account.LocalStats.TotalTokens != 640 || len(account.LocalStats.Daily) != 14 {
		tester.Fatalf("unexpected 14-day local stats: %+v", account.LocalStats)
	}
	serialized, _ := json.Marshal(account)
	if strings.Contains(string(serialized), "sk-never-leak") {
		tester.Fatalf("secret leaked into account DTO")
	}

	listRaw, err := svc.Dispatch(ctx, "deepseek_harness.threads.list", json.RawMessage(`{"limit":10}`), CallContext{})
	if err != nil {
		tester.Fatalf("threads.list failed: %v", err)
	}
	listDTO := listRaw.(ThreadsListDTO)
	if len(listDTO.Threads) != 1 || listDTO.Threads[0].ID != "sess-off-1" || !listDTO.Threads[0].Pinned || len(listDTO.Workspaces) != 1 {
		tester.Fatalf("unexpected offline threads list: %+v", listDTO)
	}

	readRaw, err := svc.Dispatch(ctx, "deepseek_harness.thread.read", json.RawMessage(`{"threadId":"sess-off-1"}`), CallContext{})
	if err != nil {
		tester.Fatalf("thread.read failed: %v", err)
	}
	readDTO := readRaw.(ThreadReadDTO)
	if readDTO.Thread.Title != "Repo summary" || readDTO.PermissionPreset != "workspace-write" || len(readDTO.Turns) != 1 {
		tester.Fatalf("unexpected offline thread.read: %+v", readDTO)
	}

	taskRaw, err := svc.Dispatch(ctx, "deepseek_harness.task.status", json.RawMessage(`{"threadId":"sess-off-1"}`), CallContext{})
	if err != nil {
		tester.Fatalf("task.status failed: %v", err)
	}
	taskDTO := taskRaw.(TaskStatusDTO)
	if taskDTO.State != "completed" || taskDTO.Answer != "Repository looks healthy." || taskDTO.TokensUsed != 640 {
		tester.Fatalf("unexpected offline task.status: %+v", taskDTO)
	}
}

type serviceMockBridge struct {
	server        *httptest.Server
	upgrader      websocket.Upgrader
	mu            sync.Mutex
	callSequence  []string
	accountState  string
	balanceStatus string
	attemptPhase  string
	authorizeURL  string
	usageURL      string
	topUpURL      string
	avatarURL     string
	writerHeldID  string
	eventsSID     string
	wsConn        *websocket.Conn
	wsWriteMu     sync.Mutex
	eventsResults []map[string]any
}

func newServiceMockBridge() *serviceMockBridge {
	bridge := &serviceMockBridge{
		upgrader:      websocket.Upgrader{CheckOrigin: func(req *http.Request) bool { return req.Header.Get("Origin") == "" }},
		accountState:  "credential-stored",
		balanceStatus: "ready",
		attemptPhase:  "waiting-browser",
		authorizeURL:  "https://auth.deepseek.example/authorize?state=1",
		usageURL:      "https://platform.deepseek.com/usage",
		topUpURL:      "https://platform.deepseek.com/topup",
		avatarURL:     "https://cdn.deepseek.example/avatar.png",
	}
	bridge.server = httptest.NewServer(http.HandlerFunc(bridge.handleHTTP))
	return bridge
}

func (bridge *serviceMockBridge) close() {
	bridge.mu.Lock()
	conn := bridge.wsConn
	bridge.mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
	bridge.server.Close()
}

func (bridge *serviceMockBridge) recordCall(entry string) {
	bridge.mu.Lock()
	bridge.callSequence = append(bridge.callSequence, entry)
	bridge.mu.Unlock()
}

func (bridge *serviceMockBridge) handleHTTP(writer http.ResponseWriter, req *http.Request) {
	switch req.URL.Path {
	case "/":
		writer.Header().Add("Set-Cookie", "dsh-auth-svc=v1.svc-cookie; Path=/; HttpOnly")
		writer.Header().Set("Location", "/")
		writer.WriteHeader(http.StatusSeeOther)
		return
	case "/api/remote.mux":
		conn, err := bridge.upgrader.Upgrade(writer, req, nil)
		if err != nil {
			return
		}
		bridge.mu.Lock()
		bridge.wsConn = conn
		bridge.mu.Unlock()
		defer conn.Close()
		for {
			msgType, rawBytes, readErr := conn.ReadMessage()
			if readErr != nil {
				return
			}
			if msgType != websocket.TextMessage {
				continue
			}
			var frame struct {
				Type     string `json:"type"`
				StreamID string `json:"streamId"`
				Endpoint string `json:"endpoint"`
				Payload  struct {
					Args json.RawMessage `json:"args"`
				} `json:"payload"`
			}
			if json.Unmarshal(rawBytes, &frame) != nil || frame.Type != "open" {
				continue
			}
			switch frame.Endpoint {
			case "$events":
				bridge.mu.Lock()
				bridge.eventsSID = frame.StreamID
				bridge.mu.Unlock()
				bridge.sendWS(conn, map[string]any{
					"type":     "item",
					"streamId": frame.StreamID,
					"value":    map[string]any{"kind": "ready", "clientId": "svc-cli-1"},
				})
			case "session/follow":
				var args struct {
					Request struct {
						Address struct {
							SessionID string `json:"sessionId"`
						} `json:"address"`
					} `json:"request"`
				}
				_ = json.Unmarshal(frame.Payload.Args, &args)
				bridge.recordCall("session/follow:" + args.Request.Address.SessionID)
				bridge.mu.Lock()
				held := bridge.writerHeldID
				bridge.mu.Unlock()
				if held != "" && args.Request.Address.SessionID == held {
					bridge.sendWS(conn, map[string]any{
						"type":     "error",
						"streamId": frame.StreamID,
						"error":    map[string]any{"code": "session/writer-held", "message": "writer locked"},
					})
					continue
				}
				bridge.sendWS(conn, map[string]any{
					"type":     "item",
					"streamId": frame.StreamID,
					"value":    map[string]any{"type": "snapshot"},
				})
			}
		}
	default:
		if strings.HasPrefix(req.URL.Path, "/api/") {
			bridge.handleRPC(writer, req)
			return
		}
		http.NotFound(writer, req)
	}
}

func (bridge *serviceMockBridge) sendWS(conn *websocket.Conn, frame map[string]any) {
	encoded, _ := json.Marshal(frame)
	bridge.wsWriteMu.Lock()
	defer bridge.wsWriteMu.Unlock()
	_ = conn.WriteMessage(websocket.TextMessage, encoded)
}

func (bridge *serviceMockBridge) handleRPC(writer http.ResponseWriter, req *http.Request) {
	var envelope struct {
		RPCID   string `json:"rpcId"`
		Method  string `json:"method"`
		Payload struct {
			Args json.RawMessage `json:"args"`
		} `json:"payload"`
	}
	_ = json.NewDecoder(req.Body).Decode(&envelope)
	method := strings.TrimPrefix(req.URL.Path, "/api/")
	bridge.recordCall(method)

	writeOK := func(value any) {
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"type":   "server-response",
			"rpcId":  envelope.RPCID,
			"result": map[string]any{"ok": true, "value": value},
		})
	}
	writeErr := func(code string, message string) {
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"type":  "server-response",
			"rpcId": envelope.RPCID,
			"result": map[string]any{
				"ok":    false,
				"error": map[string]any{"code": code, "message": message},
			},
		})
	}

	bridge.mu.Lock()
	accountState := bridge.accountState
	balanceStatus := bridge.balanceStatus
	attemptPhase := bridge.attemptPhase
	authorizeURL := bridge.authorizeURL
	usageURL := bridge.usageURL
	topUpURL := bridge.topUpURL
	avatarURL := bridge.avatarURL
	writerHeldID := bridge.writerHeldID
	bridge.mu.Unlock()

	switch method {
	case "account/getState":
		resp := map[string]any{
			"status": accountState,
			"links":  map[string]any{"usageUrl": usageURL, "topUpUrl": topUpURL},
		}
		if attemptPhase != "" && accountState == "signed-out" {
			resp["attempt"] = map[string]any{
				"id":           "att-login-1",
				"phase":        attemptPhase,
				"authorizeUrl": authorizeURL,
				"expiresAt":    time.Now().Add(5 * time.Minute).UnixMilli(),
			}
		}
		writeOK(resp)
	case "account/getProfile":
		writeOK(map[string]any{
			"status": "ready",
			"value":  map[string]any{"id": "usr-1", "name": "Alice", "contact": "alice@example.com", "avatarUrl": avatarURL},
		})
	case "account/getBalance":
		if balanceStatus == "failed" {
			writeOK(map[string]any{"status": "failed"})
			return
		}
		writeOK(map[string]any{
			"status":       "ready",
			"value":        []map[string]any{{"currency": "CNY", "balance": "42.50"}},
			"bonusWallets": []map[string]any{{"currency": "CNY", "balance": "10.00"}},
		})
	case "account/startSignIn":
		writeOK(map[string]any{
			"status": "signed-out",
			"attempt": map[string]any{
				"id":           "att-login-1",
				"phase":        "waiting-browser",
				"authorizeUrl": authorizeURL,
				"expiresAt":    time.Now().Add(5 * time.Minute).UnixMilli(),
			},
		})
	case "account/cancelSignIn":
		writeOK(map[string]any{"status": "signed-out"})
	case "session/modelCatalog":
		writeOK(map[string]any{
			"default": map[string]any{"provider": "deepseek-official", "model": "deepseek-v4", "reasoningEffort": "high"},
			"groups": []map[string]any{
				{
					"id":   "deepseek-official",
					"name": "DeepSeek",
					"models": []map[string]any{
						{
							"id":   "deepseek-v4",
							"name": "DeepSeek V4",
							"reasoning": map[string]any{
								"defaultEffort": "high",
								"efforts":       []map[string]any{{"id": "low", "name": "Low"}, {"id": "high", "name": "High"}},
							},
						},
					},
				},
			},
		})
	case "permissionPresets/catalog":
		writeOK(map[string]any{
			"defaultPreset": "workspace-write",
			"options": []map[string]any{
				{"value": "read-only", "name": "Read Only"},
				{"value": "workspace-write", "name": "Workspace Write"},
			},
		})
	case "session/create":
		writeOK(map[string]any{"sessionId": "sess-live-1"})
	case "session/selectModel":
		writeOK(map[string]any{"selected": map[string]any{"provider": "deepseek-official", "model": "deepseek-v4"}})
	case "permissionPresets/set":
		writeOK(map[string]any{"ok": true})
	case "session/prompt":
		var args struct {
			Request struct {
				SessionID string `json:"sessionId"`
			} `json:"request"`
		}
		_ = json.Unmarshal(envelope.Payload.Args, &args)
		if writerHeldID != "" && args.Request.SessionID == writerHeldID {
			writeErr("session/writer-held", "Writer held")
			return
		}
		writeOK(map[string]any{"accepted": true})
	case "session/cancel":
		writeOK(map[string]any{"accepted": true})
	case "session/rename":
		writeOK(map[string]any{"title": "Renamed Session", "seq": 10})
	case "session/fork":
		writeOK(map[string]any{"sessionId": "sess-fork-2"})
	case "session/list":
		writeOK(map[string]any{"items": []map[string]any{}})
	case "$events/result":
		var args map[string]any
		_ = json.Unmarshal(envelope.Payload.Args, &args)
		bridge.mu.Lock()
		bridge.eventsResults = append(bridge.eventsResults, args)
		bridge.mu.Unlock()
		writeOK(map[string]any{"ok": true})
	default:
		writeOK(map[string]any{"ok": true})
	}
}

func TestServiceLiveBridgeFlows(tester *testing.T) {
	bridge := newServiceMockBridge()
	defer bridge.close()

	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".dsh")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	falseFlag := false
	env := discovery.EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           homeDir,
		HasDeepSeekAPIKeyEnv: &falseFlag,
	}
	svc := New(Options{Env: &env, IncludeWSL: false})
	defer svc.Close()

	client, err := dshweb.NewClient(bridge.server.URL, "svc-launch-token")
	if err != nil {
		tester.Fatalf("new dshweb client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := client.Authenticate(ctx); err != nil {
		tester.Fatalf("authenticate: %v", err)
	}
	if err := client.ConnectMux(ctx); err != nil {
		tester.Fatalf("connect mux: %v", err)
	}
	svc.InjectWebClientForTesting(homeDir, client)

	accReadyRaw, err := svc.Dispatch(ctx, "deepseek_harness.account.status", json.RawMessage(`{"refresh":true}`), CallContext{})
	if err != nil {
		tester.Fatalf("account.status ready failed: %v", err)
	}
	accReady := accReadyRaw.(AccountStatusDTO)
	if accReady.AccountStatus != "credential-stored" || accReady.ProfileStatus != "ready" || accReady.Profile == nil || accReady.Profile.Name != "Alice" {
		tester.Fatalf("unexpected ready profile: %+v", accReady)
	}
	if accReady.BalanceStatus != "ready" || len(accReady.Wallets) != 1 || accReady.Wallets[0].Balance != "42.50" || len(accReady.BonusWallets) != 1 {
		tester.Fatalf("unexpected ready balances: %+v", accReady)
	}

	bridge.mu.Lock()
	bridge.balanceStatus = "failed"
	bridge.mu.Unlock()
	accFailBalRaw, err := svc.Dispatch(ctx, "deepseek_harness.account.status", json.RawMessage(`{"refresh":true}`), CallContext{})
	if err != nil {
		tester.Fatalf("account.status failed balance call failed: %v", err)
	}
	accFailBal := accFailBalRaw.(AccountStatusDTO)
	if accFailBal.BalanceStatus != "failed" || len(accFailBal.Wallets) != 0 || len(accFailBal.BonusWallets) != 0 {
		tester.Fatalf("failed balance must omit wallets and never report 0.00, got %+v", accFailBal)
	}

	modelsRaw, err := svc.Dispatch(ctx, "deepseek_harness.models.list", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("models.list failed: %v", err)
	}
	modelsDTO := modelsRaw.(ModelsListDTO)
	if modelsDTO.DefaultModel != "deepseek-v4" || len(modelsDTO.Models) != 1 || len(modelsDTO.PermissionPresets) != 2 {
		tester.Fatalf("unexpected models list: %+v", modelsDTO)
	}

	bridge.mu.Lock()
	bridge.callSequence = nil
	bridge.mu.Unlock()

	startRaw, err := svc.Dispatch(ctx, "deepseek_harness.thread.start", json.RawMessage(`{"prompt":"hello","cwd":"/repo/app","provider":"deepseek-official","model":"deepseek-v4","effort":"high","permissionPreset":"read-only"}`), CallContext{})
	if err != nil {
		tester.Fatalf("thread.start failed: %v", err)
	}
	startDTO := startRaw.(TurnStartResultDTO)
	if startDTO.ThreadID != "sess-live-1" || startDTO.State != "running" || startDTO.WriterHeld {
		tester.Fatalf("unexpected thread.start result: %+v", startDTO)
	}

	bridge.mu.Lock()
	seq := append([]string(nil), bridge.callSequence...)
	bridge.mu.Unlock()
	followPos := -1
	presetPos := -1
	promptPos := -1
	for idx, entry := range seq {
		switch entry {
		case "session/follow:sess-live-1":
			followPos = idx
		case "permissionPresets/set":
			presetPos = idx
		case "session/prompt":
			promptPos = idx
		}
	}
	if followPos < 0 || presetPos < 0 || promptPos < 0 || !(followPos < presetPos && presetPos < promptPos) {
		tester.Fatalf("expected session/follow before permissionPresets/set before session/prompt, got %v", seq)
	}

	bridge.mu.Lock()
	bridge.writerHeldID = "sess-held-9"
	bridge.mu.Unlock()
	heldRaw, err := svc.Dispatch(ctx, "deepseek_harness.turn.send", json.RawMessage(`{"threadId":"sess-held-9","prompt":"ping"}`), CallContext{})
	if err != nil {
		tester.Fatalf("writer-held turn.send should return external_active cleanly, got err: %v", err)
	}
	heldDTO := heldRaw.(TurnStartResultDTO)
	if !heldDTO.WriterHeld || heldDTO.State != "external_active" {
		tester.Fatalf("expected external_active writerHeld result, got %+v", heldDTO)
	}

	if _, err := svc.Dispatch(ctx, "deepseek_harness.turn.steer", json.RawMessage(`{"threadId":"sess-live-1","prompt":"focus on tests"}`), CallContext{}); err != nil {
		tester.Fatalf("turn.steer failed: %v", err)
	}
	if _, err := svc.Dispatch(ctx, "deepseek_harness.turn.cancel", json.RawMessage(`{"threadId":"sess-live-1"}`), CallContext{}); err != nil {
		tester.Fatalf("turn.cancel failed: %v", err)
	}

	bridge.mu.Lock()
	eventsSID := bridge.eventsSID
	wsConn := bridge.wsConn
	bridge.mu.Unlock()
	bridge.sendWS(wsConn, map[string]any{
		"type":     "item",
		"streamId": eventsSID,
		"value": map[string]any{
			"kind":    "waterfall",
			"eventId": "evt-svc-app",
			"name":    "approval/request",
			"agentId": "sess-live-1",
			"payload": map[string]any{"toolName": "bash", "callId": "c1", "reason": "Run test"},
		},
	})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollRaw, _ := svc.Dispatch(ctx, "deepseek_harness.turn.poll", json.RawMessage(`{"threadId":"sess-live-1"}`), CallContext{})
		pollDTO := pollRaw.(TurnPollDTO)
		if len(pollDTO.PendingApprovals) == 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	appRespRaw, err := svc.Dispatch(ctx, "deepseek_harness.approval.respond", json.RawMessage(`{"threadId":"sess-live-1","approvalId":"evt-svc-app","decision":"allowed-once"}`), CallContext{})
	if err != nil {
		tester.Fatalf("approval.respond failed: %v", err)
	}
	if !appRespRaw.(ApprovalRespondResultDTO).Resolved {
		tester.Fatalf("expected resolved approval")
	}

	manageRenameRaw, err := svc.Dispatch(ctx, "deepseek_harness.thread.manage", json.RawMessage(`{"threadId":"sess-live-1","action":"rename","title":"New Name"}`), CallContext{})
	if err != nil || manageRenameRaw.(ThreadManageResultDTO).Title != "Renamed Session" {
		tester.Fatalf("rename failed: %+v err=%v", manageRenameRaw, err)
	}
	manageForkRaw, err := svc.Dispatch(ctx, "deepseek_harness.thread.manage", json.RawMessage(`{"threadId":"sess-live-1","action":"fork"}`), CallContext{})
	if err != nil || manageForkRaw.(ThreadManageResultDTO).NewThreadID != "sess-fork-2" {
		tester.Fatalf("fork failed: %+v err=%v", manageForkRaw, err)
	}
	for _, action := range []string{"archive", "unarchive", "pin", "unpin"} {
		if _, manageErr := svc.Dispatch(ctx, "deepseek_harness.thread.manage", json.RawMessage(fmt.Sprintf(`{"threadId":"sess-live-1","action":%q}`, action)), CallContext{}); manageErr != nil {
			tester.Fatalf("manage %s failed: %v", action, manageErr)
		}
	}

	bridge.mu.Lock()
	bridge.accountState = "signed-out"
	bridge.mu.Unlock()
	loginStartRaw, err := svc.Dispatch(ctx, "deepseek_harness.auth.login_start", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("auth.login_start failed: %v", err)
	}
	loginStart := loginStartRaw.(AuthLoginStateDTO)
	if loginStart.State != "pending" || loginStart.AuthorizeURL == "" {
		tester.Fatalf("unexpected login_start: %+v", loginStart)
	}
	loginStatusRaw, err := svc.Dispatch(ctx, "deepseek_harness.auth.login_status", json.RawMessage(fmt.Sprintf(`{"loginId":%q}`, loginStart.LoginID)), CallContext{})
	if err != nil || loginStatusRaw.(AuthLoginStateDTO).State != "pending" {
		tester.Fatalf("unexpected login_status: %+v err=%v", loginStatusRaw, err)
	}
	loginCancelRaw, err := svc.Dispatch(ctx, "deepseek_harness.auth.login_cancel", json.RawMessage(fmt.Sprintf(`{"loginId":%q}`, loginStart.LoginID)), CallContext{})
	if err != nil || !loginCancelRaw.(AuthLoginCancelResultDTO).Cancelled {
		tester.Fatalf("unexpected login_cancel: %+v err=%v", loginCancelRaw, err)
	}
}

func TestServiceLongSessionPaginationAndTaskStatus(tester *testing.T) {
	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".dsh")
	sessionDir := filepath.Join(homeDir, "sessions", "proj-long", "sess-long-125")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		tester.Fatalf("mkdir session dir: %v", err)
	}

	const totalTurns = 125
	lines := []string{
		`{"type":"session","version":4,"id":"sess-long-125","createdAt":1780000000000,"cwd":"/work/long","isSeeded":false,"delegationDepth":0}`,
	}
	seq := 1
	baseTime := int64(1780000001000)
	for turnNum := 1; turnNum <= totalTurns; turnNum++ {
		lines = append(lines,
			fmt.Sprintf(`{"type":"turn/start","seq":%d,"time":%d,"data":{"turn":%d}}`, seq, baseTime, turnNum),
			fmt.Sprintf(`{"type":"user/message","seq":%d,"time":%d,"data":{"id":"u-%d","role":"user","source":{"kind":"user"},"content":[{"type":"text","text":"User prompt %d"}]}}`, seq+1, baseTime+10, turnNum, turnNum),
			fmt.Sprintf(`{"type":"assistant/message","seq":%d,"time":%d,"data":{"turn":%d,"step":1,"message":{"id":"a-%d","role":"assistant","source":{"kind":"model","provider":"deepseek","model":"deepseek-v4"},"content":[{"type":"text","text":"Answer for turn %d"}]}}}`, seq+2, baseTime+20, turnNum, turnNum, turnNum),
			fmt.Sprintf(`{"type":"turn/end","seq":%d,"time":%d,"data":{"turn":%d,"reason":{"kind":"completed"}}}`, seq+3, baseTime+30, turnNum),
		)
		seq += 4
		baseTime += 100
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "session.v4.jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		tester.Fatalf("write long session: %v", err)
	}

	falseFlag := false
	env := discovery.EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           homeDir,
		HasDeepSeekAPIKeyEnv: &falseFlag,
	}
	svc := New(Options{Env: &env, IncludeWSL: false})
	defer svc.Close()
	ctx := context.Background()

	collected := []ThreadTurnDTO{}
	turnOffset := 0
	for {
		var args json.RawMessage
		if turnOffset == 0 {
			args = json.RawMessage(`{"threadId":"sess-long-125","limit":20}`)
		} else {
			args = json.RawMessage(fmt.Sprintf(`{"threadId":"sess-long-125","turnOffset":%d,"limit":20}`, turnOffset))
		}
		raw, err := svc.Dispatch(ctx, "deepseek_harness.thread.read", args, CallContext{})
		if err != nil {
			tester.Fatalf("thread.read at offset %d failed: %v", turnOffset, err)
		}
		page := raw.(ThreadReadDTO)
		if turnOffset == 0 && (len(page.Turns) != 20 || page.Turns[0].Index != 105 || page.Turns[19].Index != 124 || !page.HasMore) {
			tester.Fatalf("expected initial page to return newest turns 105..124, got len=%d first=%d last=%d hasMore=%v", len(page.Turns), page.Turns[0].Index, page.Turns[len(page.Turns)-1].Index, page.HasMore)
		}
		collected = append(page.Turns, collected...)
		if !page.HasMore {
			break
		}
		turnOffset = page.TotalTurns - collected[0].Index
	}
	if len(collected) != totalTurns {
		tester.Fatalf("expected all %d turns reachable, got %d", totalTurns, len(collected))
	}
	for idx, turn := range collected {
		if turn.Index != idx {
			tester.Fatalf("expected turn at position %d to have index %d, got %d", idx, idx, turn.Index)
		}
	}

	latestTaskRaw, err := svc.Dispatch(ctx, "deepseek_harness.task.status", json.RawMessage(`{"threadId":"sess-long-125"}`), CallContext{})
	if err != nil {
		tester.Fatalf("task.status latest failed: %v", err)
	}
	latestTask := latestTaskRaw.(TaskStatusDTO)
	if latestTask.TurnID != "turn-125" || latestTask.Answer != "Answer for turn 125" {
		tester.Fatalf("expected task.status to inspect true latest turn-125, got %+v", latestTask)
	}

	earlyTaskRaw, err := svc.Dispatch(ctx, "deepseek_harness.task.status", json.RawMessage(`{"threadId":"sess-long-125","turnId":"turn-3"}`), CallContext{})
	if err != nil {
		tester.Fatalf("task.status turn-3 failed: %v", err)
	}
	earlyTask := earlyTaskRaw.(TaskStatusDTO)
	if earlyTask.TurnID != "turn-3" || earlyTask.Answer != "Answer for turn 3" {
		tester.Fatalf("expected task.status with explicit turnId to find turn-3 on >100-turn session, got %+v", earlyTask)
	}
}

func TestServiceRejectsUnsafeExternalURLSchemes(tester *testing.T) {
	bridge := newServiceMockBridge()
	defer bridge.close()

	bridge.mu.Lock()
	bridge.usageURL = "javascript:alert(1)"
	bridge.topUpURL = "data:text/html,<script>alert(1)</script>"
	bridge.avatarURL = "http://insecure.example/avatar.png"
	bridge.authorizeURL = "javascript:alert(2)"
	bridge.mu.Unlock()

	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".dsh")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	falseFlag := false
	env := discovery.EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           homeDir,
		HasDeepSeekAPIKeyEnv: &falseFlag,
	}
	svc := New(Options{Env: &env, IncludeWSL: false})
	defer svc.Close()

	client, err := dshweb.NewClient(bridge.server.URL, "svc-launch-token")
	if err != nil {
		tester.Fatalf("new client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if err := client.Authenticate(ctx); err != nil {
		tester.Fatalf("authenticate: %v", err)
	}
	if err := client.ConnectMux(ctx); err != nil {
		tester.Fatalf("connect mux: %v", err)
	}
	svc.InjectWebClientForTesting(homeDir, client)

	accRaw, err := svc.Dispatch(ctx, "deepseek_harness.account.status", json.RawMessage(`{"refresh":true}`), CallContext{})
	if err != nil {
		tester.Fatalf("account.status failed: %v", err)
	}
	acc := accRaw.(AccountStatusDTO)
	if acc.Links != nil {
		tester.Fatalf("expected unsafe usageUrl/topUpUrl schemes to be stripped, got %+v", acc.Links)
	}
	if acc.Profile == nil || acc.Profile.AvatarURL != "" {
		tester.Fatalf("expected non-https avatarUrl to be stripped, got %+v", acc.Profile)
	}

	bridge.mu.Lock()
	bridge.accountState = "signed-out"
	bridge.mu.Unlock()
	loginRaw, err := svc.Dispatch(ctx, "deepseek_harness.auth.login_start", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("auth.login_start failed: %v", err)
	}
	login := loginRaw.(AuthLoginStateDTO)
	if login.AuthorizeURL != "" {
		tester.Fatalf("expected unsafe authorizeUrl scheme to be stripped, got %q", login.AuthorizeURL)
	}
}
