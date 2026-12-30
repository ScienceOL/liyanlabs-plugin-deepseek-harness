package service

import (
	"encoding/json"
	"unicode/utf8"
)

const maxPayloadBytes = 220 << 10

func boundThreadReadDTO(dto ThreadReadDTO) ThreadReadDTO {
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	// Step 1: Compact verbose non-prose trace payloads first while keeping user/assistant prose intact.
	compactTraceDetails(&dto, 4096, 2048, 1024)
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	compactTraceDetails(&dto, 1024, 512, 0)
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	// Step 2: Drop oldest turns in O(N) while preserving newest turns intact and marking HasMore.
	dropOldestTurnsToFit(&dto, maxPayloadBytes)
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	// Step 3: Compact pending approval summaries and trim trace items inside the single remaining turn.
	for idx := range dto.PendingApprovals {
		dto.PendingApprovals[idx].Summary = shrinkText(dto.PendingApprovals[idx].Summary, 512)
	}
	if encodedSize(dto) <= maxPayloadBytes || len(dto.Turns) == 0 {
		return dto
	}
	trimSingleTurnTraces(&dto, maxPayloadBytes)
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	// Step 4: Last resort — only shrink user/assistant prose if a single turn still exceeds budget.
	shrinkMessageText(&dto, 4096)
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	compactTraceDetails(&dto, 256, 128, 0)
	shrinkMessageText(&dto, 1024)
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	shrinkMessageText(&dto, 256)
	return dto
}

func isProseItemType(itemType string) bool {
	return itemType == "user_message" || itemType == "agent_message"
}

func compactTraceDetails(dto *ThreadReadDTO, textLimit int, detailLimit int, argsLimit int) {
	for turnIdx := range dto.Turns {
		for itemIdx := range dto.Turns[turnIdx].Items {
			item := &dto.Turns[turnIdx].Items[itemIdx]
			if isProseItemType(item.Type) {
				continue
			}
			item.Text = shrinkText(item.Text, textLimit)
			item.Summary = shrinkText(item.Summary, detailLimit)
			item.Output = shrinkText(item.Output, detailLimit)
			if argsLimit <= 0 {
				item.Arguments = ""
			} else {
				item.Arguments = shrinkText(item.Arguments, argsLimit)
			}
		}
	}
}

func shrinkMessageText(dto *ThreadReadDTO, textLimit int) {
	for turnIdx := range dto.Turns {
		for itemIdx := range dto.Turns[turnIdx].Items {
			item := &dto.Turns[turnIdx].Items[itemIdx]
			if !isProseItemType(item.Type) {
				continue
			}
			item.Text = shrinkText(item.Text, textLimit)
		}
	}
}

func dropOldestTurnsToFit(dto *ThreadReadDTO, budget int) {
	if len(dto.Turns) <= 1 {
		return
	}
	shell := *dto
	shell.Turns = nil
	shell.HasMore = true
	baseSize := encodedSize(shell) + 16
	sizes := make([]int, len(dto.Turns))
	total := baseSize
	for i := range dto.Turns {
		sizes[i] = encodedSize(dto.Turns[i]) + 1
		total += sizes[i]
	}
	drop := 0
	for drop < len(dto.Turns)-1 && total > budget {
		total -= sizes[drop]
		drop++
	}
	if drop > 0 {
		dto.Turns = dto.Turns[drop:]
		dto.HasMore = true
	}
	for len(dto.Turns) > 1 && encodedSize(*dto) > budget {
		dto.Turns = dto.Turns[1:]
		dto.HasMore = true
	}
}

func trimSingleTurnTraces(dto *ThreadReadDTO, budget int) {
	if len(dto.Turns) == 0 {
		return
	}
	items := dto.Turns[0].Items
	if len(items) <= 2 {
		return
	}
	traceIndices := make([]int, 0, len(items))
	for i, item := range items {
		if !isProseItemType(item.Type) {
			traceIndices = append(traceIndices, i)
		}
	}
	if len(traceIndices) > 0 {
		dropSet := make(map[int]bool, len(traceIndices))
		for len(traceIndices) > 0 && encodedSize(*dto) > budget {
			removeCount := maxInt(1, len(traceIndices)/3)
			for _, idx := range traceIndices[:removeCount] {
				dropSet[idx] = true
			}
			traceIndices = traceIndices[removeCount:]
			filtered := make([]ThreadItemDTO, 0, len(items)-len(dropSet))
			for i, item := range items {
				if !dropSet[i] {
					filtered = append(filtered, item)
				}
			}
			dto.Turns[0].Items = filtered
		}
	}
	for len(dto.Turns[0].Items) > 2 && encodedSize(*dto) > budget {
		cur := dto.Turns[0].Items
		dropCount := maxInt(1, len(cur)/4)
		if len(cur)-dropCount < 2 {
			dropCount = len(cur) - 2
		}
		trimmed := make([]ThreadItemDTO, 0, len(cur)-dropCount)
		trimmed = append(trimmed, cur[0])
		trimmed = append(trimmed, cur[1+dropCount:]...)
		dto.Turns[0].Items = trimmed
	}
}

func boundTurnPollDTO(dto TurnPollDTO) TurnPollDTO {
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	for len(dto.Events) > 1 && encodedSize(dto) > maxPayloadBytes {
		dto.Events = dto.Events[:len(dto.Events)-1]
		dto.Truncated = true
	}
	if len(dto.Events) > 0 && dto.Truncated {
		dto.Cursor = dto.Events[len(dto.Events)-1].Cursor
	}
	if encodedSize(dto) > maxPayloadBytes && len(dto.Events) == 1 {
		dto.Events[0].Text = shrinkText(dto.Events[0].Text, 4096)
		if dto.Events[0].Item != nil {
			dto.Events[0].Item.Text = shrinkText(dto.Events[0].Item.Text, 2048)
			dto.Events[0].Item.Output = shrinkText(dto.Events[0].Item.Output, 2048)
			dto.Events[0].Item.Arguments = shrinkText(dto.Events[0].Item.Arguments, 512)
		}
		dto.Truncated = true
	}
	if encodedSize(dto) > maxPayloadBytes {
		for idx := range dto.PendingApprovals {
			dto.PendingApprovals[idx].Summary = shrinkText(dto.PendingApprovals[idx].Summary, 512)
		}
	}
	return dto
}

func encodedSize(value any) int {
	raw, err := json.Marshal(value)
	if err != nil {
		return 0
	}
	return len(raw)
}

func shrinkText(text string, limit int) string {
	if limit <= 0 || len(text) <= limit {
		return text
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n...[truncated]"
}
