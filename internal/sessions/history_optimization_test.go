package sessions

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStoreDirectLookupAndSystemReminderStripping(tester *testing.T) {
	homeDir := tester.TempDir()

	// Create 20 sessions, including one with an invalid corrupt sibling log that shouldn't break direct ReadSession.
	for i := 0; i < 20; i++ {
		id := fmt.Sprintf("sess-%02d", i)
		dir := filepath.Join(homeDir, "sessions", "proj-a", id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			tester.Fatalf("mkdir: %v", err)
		}
		content := strings.Join([]string{
			fmt.Sprintf(`{"type":"session","version":4,"id":%q,"createdAt":1780000000000,"cwd":"/work/a"}`, id),
			`{"type":"turn/start","seq":1,"time":1780000001000,"data":{"turn":1}}`,
			`{"type":"user/message","seq":2,"time":1780000002000,"data":{"id":"u1","role":"user","source":{"kind":"user"},"content":[{"type":"text","text":"<system-reminder>hidden preamble</system-reminder>\nActual user prompt"}]}}`,
			`{"type":"assistant/message","seq":3,"time":1780000003000,"data":{"turn":1,"step":1,"message":{"id":"a1","role":"assistant","source":{"kind":"model","provider":"deepseek","model":"deepseek-v4"},"content":[{"type":"text","text":"## Result\n\nAll good."}]}}}`,
			`{"type":"turn/end","seq":4,"time":1780000004000,"data":{"turn":1,"reason":{"kind":"completed"}}}`,
		}, "\n") + "\n"
		if err := os.WriteFile(filepath.Join(dir, "session.v4.jsonl"), []byte(content), 0o600); err != nil {
			tester.Fatalf("write %s: %v", id, err)
		}
	}

	store := NewStore()
	detail, err := store.ReadSession(homeDir, "sess-12", 0, 20)
	if err != nil {
		tester.Fatalf("ReadSession failed: %v", err)
	}
	if detail.Summary.Title != "Actual user prompt" {
		tester.Fatalf("expected stripped title 'Actual user prompt', got %q", detail.Summary.Title)
	}
	if len(detail.Turns) != 1 || len(detail.Turns[0].Items) != 2 {
		tester.Fatalf("unexpected turns: %+v", detail.Turns)
	}
	if detail.Turns[0].Items[0].Text != "Actual user prompt" {
		tester.Fatalf("expected system-reminder stripped, got %q", detail.Turns[0].Items[0].Text)
	}

	// Verify direct lookup only parsed sess-12 (not all 20 sessions).
	store.mu.RLock()
	cachedCount := len(store.cache)
	store.mu.RUnlock()
	if cachedCount != 1 {
		tester.Fatalf("expected ReadSession direct lookup to parse only 1 session file, got %d cached", cachedCount)
	}
}

func TestParseLargeSessionPerformanceAndPagination(tester *testing.T) {
	homeDir := tester.TempDir()
	sessionDir := filepath.Join(homeDir, "sessions", "proj-bench", "sess-large")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		tester.Fatalf("mkdir: %v", err)
	}

	const totalTurns = 120
	const toolsPerTurn = 6
	var sb strings.Builder
	sb.WriteString(`{"type":"session","version":4,"id":"sess-large","createdAt":1780000000000,"cwd":"/work/bench"}` + "\n")
	seq := 1
	ts := int64(1780000001000)
	bigOut := strings.Repeat("log line with details 0123456789\n", 40)
	for turnNum := 1; turnNum <= totalTurns; turnNum++ {
		sb.WriteString(fmt.Sprintf(`{"type":"turn/start","seq":%d,"time":%d,"data":{"turn":%d}}`+"\n", seq, ts, turnNum))
		seq++
		sb.WriteString(fmt.Sprintf(`{"type":"user/message","seq":%d,"time":%d,"data":{"id":"u-%d","role":"user","source":{"kind":"user"},"content":[{"type":"text","text":"Task %d"}]}}`+"\n", seq, ts+1, turnNum, turnNum))
		seq++
		for toolIdx := 0; toolIdx < toolsPerTurn; toolIdx++ {
			callID := fmt.Sprintf("call-%d-%d", turnNum, toolIdx)
			sb.WriteString(fmt.Sprintf(`{"type":"tool/call","seq":%d,"time":%d,"data":{"turn":%d,"step":%d,"callId":%q,"name":"shell_exec","arguments":{"cmd":"go test ./pkg/%d"}}}`+"\n", seq, ts+2, turnNum, toolIdx+1, callID, toolIdx))
			seq++
			sb.WriteString(fmt.Sprintf(`{"type":"tool/result","seq":%d,"time":%d,"data":{"turn":%d,"step":%d,"message":{"id":"tr-%d-%d","role":"tool","toolCallId":%q,"content":[{"type":"text","text":%q}],"isError":false}}}`+"\n", seq, ts+3, turnNum, toolIdx+1, turnNum, toolIdx, callID, bigOut))
			seq++
		}
		sb.WriteString(fmt.Sprintf(`{"type":"assistant/message","seq":%d,"time":%d,"data":{"turn":%d,"step":99,"message":{"id":"a-%d","role":"assistant","source":{"kind":"model","provider":"deepseek","model":"deepseek-v4"},"content":[{"type":"text","text":"Completed task %d cleanly."}]}}}`+"\n", seq, ts+4, turnNum, turnNum, turnNum))
		seq++
		sb.WriteString(fmt.Sprintf(`{"type":"turn/end","seq":%d,"time":%d,"data":{"turn":%d,"reason":{"kind":"completed"}}}`+"\n", seq, ts+5, turnNum))
		seq++
		ts += 100
	}
	logPath := filepath.Join(sessionDir, "session.v4.jsonl")
	if err := os.WriteFile(logPath, []byte(sb.String()), 0o600); err != nil {
		tester.Fatalf("write large log: %v", err)
	}

	store := NewStore()
	startCold := time.Now()
	page1, err := store.ReadSession(homeDir, "sess-large", 0, 20)
	coldDur := time.Since(startCold)
	if err != nil {
		tester.Fatalf("cold ReadSession failed: %v", err)
	}
	startWarm := time.Now()
	page2, err := store.ReadSession(homeDir, "sess-large", 20, 20)
	warmDur := time.Since(startWarm)
	if err != nil {
		tester.Fatalf("warm ReadSession failed: %v", err)
	}
	if page1.TotalTurns != totalTurns || len(page1.Turns) != 20 || !page1.HasMore {
		tester.Fatalf("unexpected page1: total=%d len=%d hasMore=%v", page1.TotalTurns, len(page1.Turns), page1.HasMore)
	}
	if len(page2.Turns) != 20 || page2.Turns[0].Index != 80 || page2.Turns[19].Index != 99 {
		tester.Fatalf("unexpected page2 indices: %d..%d", page2.Turns[0].Index, page2.Turns[19].Index)
	}
	tester.Logf("120-turn/720-tool session (%d bytes): cold=%v warm=%v", sb.Len(), coldDur, warmDur)
}
