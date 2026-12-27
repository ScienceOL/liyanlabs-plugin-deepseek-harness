package sessions

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

func compressZstdFrame(tester *testing.T, payload []byte) []byte {
	tester.Helper()
	var buffer bytes.Buffer
	encoder, err := zstd.NewWriter(&buffer)
	if err != nil {
		tester.Fatalf("new zstd writer: %v", err)
	}
	if _, err := encoder.Write(payload); err != nil {
		tester.Fatalf("write zstd frame: %v", err)
	}
	if err := encoder.Close(); err != nil {
		tester.Fatalf("close zstd writer: %v", err)
	}
	return buffer.Bytes()
}

func TestParseMultiFrameZstdAndTornTrailingFrame(tester *testing.T) {
	homeDir := tester.TempDir()
	sessionDir := filepath.Join(homeDir, "sessions", "proj-a", "sess-zstd-1")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		tester.Fatalf("mkdir session dir: %v", err)
	}

	frameOne := strings.Join([]string{
		`{"type":"session","version":4,"id":"sess-zstd-1","createdAt":1780000000000,"cwd":"/work/demo","isSeeded":false,"delegationDepth":0}`,
		`{"type":"permission/preset","seq":1,"time":1780000001000,"data":{"preset":"workspace-write"}}`,
		`{"type":"turn/start","seq":2,"time":1780000002000,"data":{"turn":1}}`,
		`{"type":"user/message","seq":3,"time":1780000003000,"surfaceOp":"append","data":{"id":"msg-u1","role":"user","source":{"kind":"user"},"content":[{"type":"text","text":"Check repo status"}]}}`,
		`{"type":"user/message","seq":4,"time":1780000003100,"surfaceOp":"append","data":{"id":"msg-ctx","role":"user","source":{"kind":"runtime-context"},"content":[{"type":"text","text":"<system-reminder>internal</system-reminder>"}]}}`,
	}, "\n") + "\n"

	frameTwo := strings.Join([]string{
		`{"type":"assistant/message","seq":5,"time":1780000005000,"surfaceOp":"append","data":{"turn":1,"step":1,"message":{"id":"msg-a1","role":"assistant","source":{"kind":"model","provider":"deepseek-official","model":"deepseek-v4-flash"},"content":[{"type":"reasoning","text":"Running git status first."},{"type":"tool-call","id":"call-1","name":"bash","arguments":"{\"command\":\"git status\"}"}]},"usage":{"inputTokens":120,"outputTokens":80,"cacheReadTokens":1000,"cacheWriteTokens":50,"reasoningTokens":30}}}`,
		`{"type":"tool/call","seq":6,"time":1780000005100,"data":{"turn":1,"step":1,"callId":"call-1","name":"bash","arguments":"{\"command\":\"git status\"}"}}`,
		`{"type":"tool/result","seq":7,"time":1780000006000,"sourceEventSeqs":[5,[6,6]],"surfaceOp":"append","data":{"turn":1,"step":1,"message":{"id":"msg-t1","role":"tool","toolCallId":"call-1","content":[{"type":"text","text":"clean tree"}],"isError":false}}}`,
		`{"type":"assistant/message","seq":8,"time":1780000007000,"surfaceOp":"append","data":{"turn":1,"step":2,"message":{"id":"msg-a2","role":"assistant","source":{"kind":"model","provider":"deepseek-official","model":"deepseek-v4-flash"},"content":[{"type":"text","text":"Working tree is clean."}]},"usage":{"inputTokens":50,"outputTokens":20,"cacheReadTokens":1100,"reasoningTokens":5}}}`,
		`{"type":"session/title","seq":9,"time":1780000007100,"data":{"title":"Check git status","source":{"kind":"fallback"}}}`,
		`{"type":"turn/end","seq":10,"time":1780000008000,"data":{"turn":1,"reason":{"kind":"completed"}}}`,
	}, "\n") + "\n"

	var combined bytes.Buffer
	combined.Write(compressZstdFrame(tester, []byte(frameOne)))
	combined.Write(compressZstdFrame(tester, []byte(frameTwo)))
	combined.Write([]byte{0x28, 0xb5, 0x2f, 0xfd, 0x00, 0x01, 0xff})

	logPath := filepath.Join(sessionDir, "session.v4.jsonl.zstd")
	if err := os.WriteFile(logPath, combined.Bytes(), 0o600); err != nil {
		tester.Fatalf("write zstd session: %v", err)
	}

	store := NewStore()
	detail, err := store.ReadSession(homeDir, "sess-zstd-1", 0, 50)
	if err != nil {
		tester.Fatalf("read session failed: %v", err)
	}
	if detail.Summary.Title != "Check git status" {
		tester.Fatalf("expected title 'Check git status', got %q", detail.Summary.Title)
	}
	if detail.Summary.PermissionPreset != "workspace-write" {
		tester.Fatalf("expected permissionPreset workspace-write, got %q", detail.Summary.PermissionPreset)
	}
	if detail.Summary.Provider != "deepseek-official" || detail.Summary.Model != "deepseek-v4-flash" {
		tester.Fatalf("unexpected provider/model: %s/%s", detail.Summary.Provider, detail.Summary.Model)
	}
	expectedTokens := int64((120 + 80 + 1000 + 50) + (50 + 20 + 1100))
	if detail.Summary.TokensUsed != expectedTokens {
		tester.Fatalf("expected disjoint total tokens %d, got %d", expectedTokens, detail.Summary.TokensUsed)
	}
	if len(detail.Turns) != 1 {
		tester.Fatalf("expected 1 turn, got %d", len(detail.Turns))
	}
	turn := detail.Turns[0]
	if turn.Usage == nil || turn.Usage.InputTokens != 170 || turn.Usage.OutputTokens != 100 || turn.Usage.CacheReadTokens != 2100 || turn.Usage.CacheWriteTokens != 50 || turn.Usage.ReasoningTokens != 35 || turn.Usage.TotalTokens != expectedTokens {
		tester.Fatalf("unexpected disjoint turn usage: %+v", turn.Usage)
	}

	toolCalls := 0
	userMsgs := 0
	for _, item := range turn.Items {
		if item.Type == "tool_call" {
			toolCalls++
			if item.CallID != "call-1" || item.ToolName != "bash" || item.Output != "clean tree" || item.Status != "completed" {
				tester.Fatalf("unexpected paired tool call item: %+v", item)
			}
		}
		if item.Type == "user_message" {
			userMsgs++
			if strings.Contains(item.Text, "system-reminder") {
				tester.Fatalf("internal runtime-context user message must not leak into visible items")
			}
		}
	}
	if toolCalls != 1 {
		tester.Fatalf("expected exactly 1 deduplicated tool_call item, got %d", toolCalls)
	}
	if userMsgs != 1 {
		tester.Fatalf("expected exactly 1 visible user_message item, got %d", userMsgs)
	}
}

func TestWorkspaceNullGlobalPinnedArchivedAndSubagentFilter(tester *testing.T) {
	homeDir := tester.TempDir()
	if err := os.MkdirAll(filepath.Join(homeDir, "storages"), 0o755); err != nil {
		tester.Fatalf("mkdir storages: %v", err)
	}

	nullGlobalJSON := `{"unit":"workspace","global":null,"tables":{"workspaces":{"ws-1":{"path":"/repo/one","title":"One","sessionIds":["sess-1"],"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-02T00:00:00Z"}}}}`
	if err := os.WriteFile(filepath.Join(homeDir, "storages", "workspace.json"), []byte(nullGlobalJSON), 0o600); err != nil {
		tester.Fatalf("write null global workspace.json: %v", err)
	}
	nullIdx := ReadWorkspaceIndex(homeDir)
	if len(nullIdx.Workspaces) != 1 || nullIdx.SessionWorkspace["sess-1"] != "ws-1" {
		tester.Fatalf("expected workspace.json with global:null to parse cleanly, got %+v", nullIdx)
	}

	fullWorkspaceJSON := `{
		"unit":"workspace",
		"global":{
			"initialized":true,
			"workspaceIds":["ws-1"],
			"archivedSessionIds":["sess-archived"],
			"pinnedSessionIds":["sess-pinned"]
		},
		"tables":{
			"workspaces":{
				"ws-1":{
					"path":"/repo/one",
					"title":"Repo One",
					"sessionIds":["sess-pinned","sess-normal","sess-archived"],
					"createdAt":"2026-01-01T00:00:00Z",
					"updatedAt":"2026-01-02T00:00:00Z"
				}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(homeDir, "storages", "workspace.json"), []byte(fullWorkspaceJSON), 0o600); err != nil {
		tester.Fatalf("write full workspace.json: %v", err)
	}

	writeLog := func(sessionID string, createdAt int64, extra string) {
		dir := filepath.Join(homeDir, "sessions", "p1", sessionID)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			tester.Fatalf("mkdir %s: %v", dir, err)
		}
		content := `{"type":"session","version":4,"id":"` + sessionID + `","createdAt":` + extra + `}` + "\n"
		if err := os.WriteFile(filepath.Join(dir, "session.v4.jsonl"), []byte(content), 0o600); err != nil {
			tester.Fatalf("write session %s: %v", sessionID, err)
		}
	}
	writeLog("sess-pinned", 1780000001000, `1780000001000,"cwd":"/repo/one","isSeeded":false,"delegationDepth":0`)
	writeLog("sess-normal", 1780000005000, `1780000005000,"cwd":"/repo/one","isSeeded":false,"delegationDepth":0`)
	writeLog("sess-archived", 1780000009000, `1780000009000,"cwd":"/repo/one","isSeeded":false,"delegationDepth":0`)
	writeLog("sess-subagent", 1780000010000, `1780000010000,"cwd":"/repo/one","isSeeded":false,"delegationDepth":1,"origin":"subagent","parentSession":"sess-normal"`)

	store := NewStore()
	activeRes, err := store.ListSessions(homeDir, ListFilter{Archived: false})
	if err != nil {
		tester.Fatalf("list active sessions: %v", err)
	}
	if len(activeRes.Sessions) != 2 {
		tester.Fatalf("expected 2 non-archived non-subagent sessions, got %d: %+v", len(activeRes.Sessions), activeRes.Sessions)
	}
	if activeRes.Sessions[0].ID != "sess-pinned" || !activeRes.Sessions[0].Pinned {
		tester.Fatalf("expected pinned session first despite older timestamp, got %+v", activeRes.Sessions[0])
	}
	if activeRes.Sessions[1].ID != "sess-normal" {
		tester.Fatalf("expected sess-normal second, got %+v", activeRes.Sessions[1])
	}

	archivedRes, err := store.ListSessions(homeDir, ListFilter{Archived: true})
	if err != nil {
		tester.Fatalf("list archived sessions: %v", err)
	}
	if len(archivedRes.Sessions) != 1 || archivedRes.Sessions[0].ID != "sess-archived" || !archivedRes.Sessions[0].Archived {
		tester.Fatalf("expected 1 archived session, got %+v", archivedRes.Sessions)
	}
}

func TestReadSessionTailFirstPaginationReachesAllTurns(tester *testing.T) {
	homeDir := tester.TempDir()
	sessionDir := filepath.Join(homeDir, "sessions", "proj-page", "sess-many-turns")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		tester.Fatalf("mkdir session dir: %v", err)
	}

	const totalTurns = 35
	lines := []string{
		`{"type":"session","version":4,"id":"sess-many-turns","createdAt":1780000000000,"cwd":"/work/page","isSeeded":false,"delegationDepth":0}`,
	}
	seq := 1
	baseTime := int64(1780000001000)
	for turnNum := 1; turnNum <= totalTurns; turnNum++ {
		lines = append(lines,
			fmt.Sprintf(`{"type":"turn/start","seq":%d,"time":%d,"data":{"turn":%d}}`, seq, baseTime, turnNum),
			fmt.Sprintf(`{"type":"user/message","seq":%d,"time":%d,"data":{"id":"u-%d","role":"user","source":{"kind":"user"},"content":[{"type":"text","text":"Prompt %d"}]}}`, seq+1, baseTime+10, turnNum, turnNum),
			fmt.Sprintf(`{"type":"assistant/message","seq":%d,"time":%d,"data":{"turn":%d,"step":1,"message":{"id":"a-%d","role":"assistant","source":{"kind":"model","provider":"deepseek","model":"deepseek-v4"},"content":[{"type":"text","text":"Answer %d"}]}}}`, seq+2, baseTime+20, turnNum, turnNum, turnNum),
			fmt.Sprintf(`{"type":"turn/end","seq":%d,"time":%d,"data":{"turn":%d,"reason":{"kind":"completed"}}}`, seq+3, baseTime+30, turnNum),
		)
		seq += 4
		baseTime += 100
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "session.v4.jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		tester.Fatalf("write session log: %v", err)
	}

	store := NewStore()
	latestPage, err := store.ReadSession(homeDir, "sess-many-turns", 0, 20)
	if err != nil {
		tester.Fatalf("read latest page: %v", err)
	}
	if latestPage.TotalTurns != totalTurns || !latestPage.HasMore || len(latestPage.Turns) != 20 {
		tester.Fatalf("unexpected latest page metadata: total=%d hasMore=%v len=%d", latestPage.TotalTurns, latestPage.HasMore, len(latestPage.Turns))
	}
	if latestPage.Turns[0].Index != 15 || latestPage.Turns[19].Index != 34 {
		tester.Fatalf("expected newest 20 turns (15..34), got %d..%d", latestPage.Turns[0].Index, latestPage.Turns[19].Index)
	}

	earlierPage, err := store.ReadSession(homeDir, "sess-many-turns", 20, 20)
	if err != nil {
		tester.Fatalf("read earlier page: %v", err)
	}
	if earlierPage.TotalTurns != totalTurns || earlierPage.HasMore || len(earlierPage.Turns) != 15 {
		tester.Fatalf("unexpected earlier page metadata: total=%d hasMore=%v len=%d", earlierPage.TotalTurns, earlierPage.HasMore, len(earlierPage.Turns))
	}
	if earlierPage.Turns[0].Index != 0 || earlierPage.Turns[14].Index != 14 {
		tester.Fatalf("expected oldest 15 turns (0..14), got %d..%d", earlierPage.Turns[0].Index, earlierPage.Turns[14].Index)
	}

	pastEnd, err := store.ReadSession(homeDir, "sess-many-turns", 35, 20)
	if err != nil {
		tester.Fatalf("read past end: %v", err)
	}
	if len(pastEnd.Turns) != 0 || pastEnd.HasMore || pastEnd.TotalTurns != totalTurns {
		tester.Fatalf("expected empty page past start, got len=%d hasMore=%v total=%d", len(pastEnd.Turns), pastEnd.HasMore, pastEnd.TotalTurns)
	}
}
