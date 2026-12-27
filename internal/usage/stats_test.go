package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/sessions"
)

func TestComputeLocalStatsDisjoint14DayWindow(tester *testing.T) {
	homeDir := tester.TempDir()
	now := time.Date(2026, 6, 20, 15, 30, 0, 0, time.UTC)
	todayMs := time.Date(2026, 6, 20, 10, 0, 0, 0, time.UTC).UnixMilli()
	twoDaysAgoMs := time.Date(2026, 6, 18, 9, 0, 0, 0, time.UTC).UnixMilli()
	oldDayMs := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC).UnixMilli()

	writeSession := func(sessionID string, lines []string) {
		dir := filepath.Join(homeDir, "sessions", "proj", sessionID)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			tester.Fatalf("mkdir %s: %v", dir, err)
		}
		content := ""
		for _, line := range lines {
			content += line + "\n"
		}
		if err := os.WriteFile(filepath.Join(dir, "session.v4.jsonl"), []byte(content), 0o600); err != nil {
			tester.Fatalf("write session %s: %v", sessionID, err)
		}
	}

	writeSession("sess-recent", []string{
		fmt.Sprintf(`{"type":"session","version":4,"id":"sess-recent","createdAt":%d,"isSeeded":false,"delegationDepth":0}`, twoDaysAgoMs),
		fmt.Sprintf(`{"type":"assistant/message","seq":1,"time":%d,"data":{"turn":1,"step":1,"message":{"id":"a1","role":"assistant","source":{"kind":"model","provider":"deepseek-official","model":"deepseek-v4-flash"},"content":[{"type":"text","text":"hi"}]},"usage":{"inputTokens":100,"outputTokens":50,"cacheReadTokens":500,"cacheWriteTokens":25,"reasoningTokens":40}}}`, twoDaysAgoMs),
		fmt.Sprintf(`{"type":"assistant/message","seq":2,"time":%d,"data":{"turn":2,"step":1,"message":{"id":"a2","role":"assistant","source":{"kind":"model","provider":"deepseek-official","model":"deepseek-v4-flash"},"content":[{"type":"text","text":"ok"}]},"usage":{"inputTokens":200,"outputTokens":100,"cacheReadTokens":1000,"reasoningTokens":60}}}`, todayMs),
	})

	writeSession("sess-old", []string{
		fmt.Sprintf(`{"type":"session","version":4,"id":"sess-old","createdAt":%d,"isSeeded":false,"delegationDepth":0}`, oldDayMs),
		fmt.Sprintf(`{"type":"assistant/message","seq":1,"time":%d,"data":{"turn":1,"step":1,"message":{"id":"a3","role":"assistant","source":{"kind":"model","provider":"deepseek-official","model":"deepseek-v4-flash"},"content":[{"type":"text","text":"old"}]},"usage":{"inputTokens":999,"outputTokens":999}}}`, oldDayMs),
	})

	store := sessions.NewStore()
	stats := ComputeLocalStats(store, homeDir, now)
	if len(stats.Daily) != 14 {
		tester.Fatalf("expected 14 daily buckets, got %d", len(stats.Daily))
	}
	if stats.Daily[0].Date != "2026-06-07" || stats.Daily[13].Date != "2026-06-20" {
		tester.Fatalf("unexpected window bounds: %s .. %s", stats.Daily[0].Date, stats.Daily[13].Date)
	}
	if stats.TotalThreads != 2 || stats.ActiveThreads != 1 {
		tester.Fatalf("expected totalThreads=2 activeThreads=1, got %d / %d", stats.TotalThreads, stats.ActiveThreads)
	}
	expectedDay1 := int64(100 + 50 + 500 + 25)
	expectedDay2 := int64(200 + 100 + 1000)
	expectedTotal := expectedDay1 + expectedDay2
	if stats.TotalTokens != expectedTotal {
		tester.Fatalf("expected disjoint totalTokens=%d (not double-counting reasoningTokens), got %d", expectedTotal, stats.TotalTokens)
	}
	if stats.InputTokens != 300 || stats.OutputTokens != 150 || stats.CacheReadTokens != 1500 || stats.CacheWriteTokens != 25 || stats.ReasoningTokens != 100 {
		tester.Fatalf("unexpected disjoint breakdown: %+v", stats)
	}
	if stats.PeakDayTokens != expectedDay2 {
		tester.Fatalf("expected peakDayTokens=%d, got %d", expectedDay2, stats.PeakDayTokens)
	}
}
