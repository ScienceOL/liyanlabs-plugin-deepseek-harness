package service

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestBoundThreadReadDTOPreservesProseOverVerboseTraces(tester *testing.T) {
	prose := "完整的中文总结：" + strings.Repeat("修复历史记录截断并支持 Markdown 排版。", 160)
	hugeOutput := strings.Repeat("verbose command output line 0123456789\n", 900)

	turns := make([]ThreadTurnDTO, 0, 25)
	for i := 0; i < 25; i++ {
		turns = append(turns, ThreadTurnDTO{
			ID:         fmt.Sprintf("turn-%d", i+1),
			Index:      i,
			TurnNumber: i + 1,
			Status:     "completed",
			Items: []ThreadItemDTO{
				{ID: fmt.Sprintf("u-%d", i), Type: "user_message", Text: fmt.Sprintf("Prompt %d", i)},
				{ID: fmt.Sprintf("t-%d", i), Type: "tool_call", CallID: fmt.Sprintf("c-%d", i), ToolName: "shell_exec", Arguments: `{"cmd":"go test ./..."}`, Output: hugeOutput, Status: "completed"},
				{ID: fmt.Sprintf("a-%d", i), Type: "agent_message", Text: prose},
			},
		})
	}

	dto := ThreadReadDTO{
		HomeID:     "default",
		Thread:     ThreadSummaryDTO{ID: "sess-heavy", Title: "Heavy"},
		Turns:      turns,
		TotalTurns: 25,
		HasMore:    false,
	}

	bounded := boundThreadReadDTO(dto)
	if encodedSize(bounded) > maxPayloadBytes {
		tester.Fatalf("bounded payload %d exceeds limit %d", encodedSize(bounded), maxPayloadBytes)
	}
	if !bounded.HasMore {
		tester.Fatalf("expected HasMore=true after dropping oldest turns")
	}
	if len(bounded.Turns) == 0 {
		tester.Fatalf("expected at least 1 newest turn preserved")
	}
	newest := bounded.Turns[len(bounded.Turns)-1]
	if newest.Index != 24 {
		tester.Fatalf("expected newest turn index 24, got %d", newest.Index)
	}
	gotProse := newest.Items[len(newest.Items)-1].Text
	if gotProse != prose {
		tester.Fatalf("expected newest assistant prose untouched (len=%d), got len=%d", len(prose), len(gotProse))
	}
	if !utf8.ValidString(gotProse) {
		tester.Fatalf("invalid UTF-8 in bounded prose")
	}
}

func TestBoundThreadReadDTOSingleGiantTurnDoesNotFabricateHasMore(tester *testing.T) {
	items := make([]ThreadItemDTO, 0, 120)
	items = append(items, ThreadItemDTO{ID: "u-0", Type: "user_message", Text: "Run massive scan"})
	for i := 0; i < 118; i++ {
		items = append(items, ThreadItemDTO{
			ID:        fmt.Sprintf("t-%d", i),
			Type:      "tool_call",
			CallID:    fmt.Sprintf("c-%d", i),
			ToolName:  "shell_exec",
			Arguments: `{"cmd":"scan"}`,
			Output:    strings.Repeat("trace output line\n", 400),
			Status:    "completed",
		})
	}
	finalAnswer := "Final summary preserved intact."
	items = append(items, ThreadItemDTO{ID: "a-0", Type: "agent_message", Text: finalAnswer})

	bounded := boundThreadReadDTO(ThreadReadDTO{
		HomeID:     "default",
		Thread:     ThreadSummaryDTO{ID: "sess-1", Title: "Giant single turn"},
		Turns:      []ThreadTurnDTO{{ID: "turn-1", Index: 0, TurnNumber: 1, Status: "completed", Items: items}},
		TotalTurns: 1,
		HasMore:    false,
	})
	if encodedSize(bounded) > maxPayloadBytes {
		tester.Fatalf("bounded single turn payload %d exceeds limit %d", encodedSize(bounded), maxPayloadBytes)
	}
	if bounded.HasMore {
		tester.Fatalf("intra-turn trace trimming must not fabricate HasMore=true when there are no earlier turns")
	}
	lastItem := bounded.Turns[0].Items[len(bounded.Turns[0].Items)-1]
	if lastItem.Text != finalAnswer {
		tester.Fatalf("expected final answer preserved, got %q", lastItem.Text)
	}
}
