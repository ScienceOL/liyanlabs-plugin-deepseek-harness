package dshweb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

const followRingCapacity = 512

type attemptBlockMeta struct {
	blockType string
	itemID    string
	callID    string
	toolName  string
	started   bool
}

type followInitialWaiter struct {
	done chan struct{}
	err  error
}

type sessionFollowState struct {
	mu               sync.Mutex
	sessionID        string
	streamID         string
	active           bool
	opening          bool
	openSeq          uint64
	closedSeq        uint64
	state            string
	turnID           string
	writerHeld       bool
	permissionPreset string
	lastAnswer       string
	lastError        string
	tokensUsed       int64
	startedAt        int64
	cursor           int64
	ring             []FollowEvent
	initialWaiter    *followInitialWaiter
	initialSettled   bool
	attemptID        string
	attemptBlocks    map[int]*attemptBlockMeta
}

func newSessionFollowState(sessionID string) *sessionFollowState {
	return &sessionFollowState{
		sessionID:     sessionID,
		state:         "idle",
		ring:          make([]FollowEvent, 0, 32),
		attemptBlocks: map[int]*attemptBlockMeta{},
	}
}

func (state *sessionFollowState) appendEventLocked(event FollowEvent) FollowEvent {
	state.cursor++
	event.Cursor = state.cursor
	if event.Timestamp == 0 {
		event.Timestamp = time.Now().UnixMilli()
	}
	if len(state.ring) >= followRingCapacity {
		copy(state.ring, state.ring[1:])
		state.ring[len(state.ring)-1] = event
	} else {
		state.ring = append(state.ring, event)
	}
	return event
}

func (state *sessionFollowState) settleInitialLocked(err error) {
	if state.initialWaiter == nil || state.initialSettled {
		return
	}
	state.initialSettled = true
	state.opening = false
	state.initialWaiter.err = err
	close(state.initialWaiter.done)
}

func (state *sessionFollowState) beginOpenLocked() (uint64, string, *followInitialWaiter) {
	state.openSeq++
	prevStreamID := state.streamID
	state.streamID = ""
	state.active = false
	state.opening = true
	waiter := &followInitialWaiter{done: make(chan struct{})}
	state.initialWaiter = waiter
	state.initialSettled = false
	return state.openSeq, prevStreamID, waiter
}

func (client *Client) getOrCreateFollow(sessionID string) *sessionFollowState {
	client.followMu.Lock()
	defer client.followMu.Unlock()
	existing, exists := client.follows[sessionID]
	if exists {
		return existing
	}
	created := newSessionFollowState(sessionID)
	client.follows[sessionID] = created
	return created
}

func (client *Client) EnsureSessionFollow(ctx context.Context, sessionID string) error {
	if err := client.ConnectMux(ctx); err != nil {
		return err
	}
	follow := client.getOrCreateFollow(sessionID)
	follow.mu.Lock()
	if follow.active && !follow.writerHeld && follow.initialSettled {
		follow.mu.Unlock()
		return nil
	}
	if follow.opening {
		waiter := follow.initialWaiter
		follow.mu.Unlock()
		return waitForFollowInitial(ctx, follow, waiter)
	}
	mySeq, prevStreamID, waiter := follow.beginOpenLocked()
	follow.mu.Unlock()

	if err := client.openSessionFollowStream(follow, mySeq, prevStreamID); err != nil {
		return err
	}
	return waitForFollowInitial(ctx, follow, waiter)
}

func waitForFollowInitial(ctx context.Context, follow *sessionFollowState, waiter *followInitialWaiter) error {
	if waiter == nil {
		return nil
	}
	waitCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	select {
	case <-waiter.done:
		return waiter.err
	case <-waitCtx.Done():
		if ctx.Err() != nil {
			return ctx.Err()
		}
		follow.mu.Lock()
		if follow.initialWaiter == waiter && follow.active {
			follow.settleInitialLocked(nil)
		}
		follow.mu.Unlock()
		return nil
	}
}

func (client *Client) openSessionFollowStream(follow *sessionFollowState, mySeq uint64, prevStreamID string) error {
	if prevStreamID != "" {
		client.cancelStream(prevStreamID)
	}
	args := map[string]any{
		"request": map[string]any{
			"address": map[string]any{
				"kind":      "session",
				"sessionId": follow.sessionID,
			},
			"activate":        true,
			"assistantStream": true,
		},
	}
	streamID, err := client.openStream(
		"session/follow",
		args,
		func(raw json.RawMessage) {
			client.handleSessionFollowItem(follow, mySeq, raw)
		},
		func() {
			follow.mu.Lock()
			if follow.openSeq != mySeq {
				follow.mu.Unlock()
				return
			}
			follow.active = false
			follow.opening = false
			follow.streamID = ""
			follow.closedSeq = mySeq
			follow.settleInitialLocked(nil)
			follow.mu.Unlock()
		},
		func(streamErr error) {
			follow.mu.Lock()
			if follow.openSeq != mySeq {
				follow.mu.Unlock()
				return
			}
			follow.active = false
			follow.opening = false
			follow.streamID = ""
			follow.closedSeq = mySeq
			if IsWriterHeld(streamErr) {
				follow.writerHeld = true
				follow.state = "external_active"
				follow.appendEventLocked(FollowEvent{
					Type:  "writer.held",
					Error: streamErr.Error(),
				})
			} else if streamErr != nil {
				follow.lastError = streamErr.Error()
			}
			follow.settleInitialLocked(streamErr)
			follow.mu.Unlock()
		},
	)
	if err != nil {
		follow.mu.Lock()
		if follow.openSeq == mySeq {
			follow.active = false
			follow.opening = false
			follow.streamID = ""
			follow.closedSeq = mySeq
			follow.settleInitialLocked(err)
		}
		follow.mu.Unlock()
		return err
	}
	follow.mu.Lock()
	if follow.openSeq != mySeq {
		follow.mu.Unlock()
		client.cancelStream(streamID)
		return nil
	}
	if follow.closedSeq == mySeq {
		follow.mu.Unlock()
		return nil
	}
	follow.streamID = streamID
	follow.active = true
	follow.mu.Unlock()
	return nil
}

func (client *Client) reopenActiveFollowStreams() {
	client.followMu.Lock()
	list := make([]*sessionFollowState, 0, len(client.follows))
	for _, follow := range client.follows {
		list = append(list, follow)
	}
	client.followMu.Unlock()

	for _, follow := range list {
		follow.mu.Lock()
		if follow.writerHeld || follow.active || follow.opening {
			follow.mu.Unlock()
			continue
		}
		mySeq, prevStreamID, _ := follow.beginOpenLocked()
		follow.mu.Unlock()
		_ = client.openSessionFollowStream(follow, mySeq, prevStreamID)
	}
}

func (client *Client) handleSessionFollowItem(follow *sessionFollowState, mySeq uint64, raw json.RawMessage) {
	var frame struct {
		Type            string            `json:"type"`
		Event           json.RawMessage   `json:"event"`
		Frame           json.RawMessage   `json:"frame"`
		Projections     json.RawMessage   `json:"projections"`
		Records         []json.RawMessage `json:"records"`
		AssistantStream *struct {
			ActiveAttempt *struct {
				AttemptID string `json:"attemptId"`
				Turn      int    `json:"turn"`
				Step      int    `json:"step"`
			} `json:"activeAttempt"`
		} `json:"assistantStream"`
	}
	if err := json.Unmarshal(raw, &frame); err != nil {
		return
	}

	switch frame.Type {
	case "snapshot":
		follow.mu.Lock()
		if follow.openSeq != mySeq {
			follow.mu.Unlock()
			return
		}
		follow.active = true
		follow.writerHeld = false
		follow.lastError = ""
		if len(frame.Projections) > 0 {
			var proj struct {
				Values struct {
					Permissions *struct {
						CurrentValue string `json:"currentValue"`
					} `json:"permissions"`
				} `json:"values"`
			}
			if json.Unmarshal(frame.Projections, &proj) == nil && proj.Values.Permissions != nil && proj.Values.Permissions.CurrentValue != "" {
				follow.permissionPreset = proj.Values.Permissions.CurrentValue
			}
		}
		if frame.AssistantStream != nil && frame.AssistantStream.ActiveAttempt != nil {
			follow.state = "running"
			if frame.AssistantStream.ActiveAttempt.Turn > 0 {
				follow.turnID = fmt.Sprintf("turn-%d", frame.AssistantStream.ActiveAttempt.Turn)
			}
		}
		follow.settleInitialLocked(nil)
		follow.mu.Unlock()
	case "event":
		client.applyDurableFollowEvent(follow, mySeq, frame.Event)
	case "assistant-stream":
		client.applyAssistantStreamFrame(follow, mySeq, frame.Frame)
	}
}

func (client *Client) applyDurableFollowEvent(follow *sessionFollowState, mySeq uint64, rawEvent json.RawMessage) {
	var envelope struct {
		Type string          `json:"type"`
		Time int64           `json:"time"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rawEvent, &envelope); err != nil {
		return
	}

	follow.mu.Lock()
	defer follow.mu.Unlock()
	if follow.openSeq != mySeq {
		return
	}
	follow.writerHeld = false

	switch envelope.Type {
	case "permission/preset":
		var payload struct {
			Preset string `json:"preset"`
		}
		if json.Unmarshal(envelope.Data, &payload) == nil && payload.Preset != "" {
			follow.permissionPreset = payload.Preset
		}
	case "turn/start":
		var payload struct {
			Turn int `json:"turn"`
		}
		_ = json.Unmarshal(envelope.Data, &payload)
		turnID := fmt.Sprintf("turn-%d", payload.Turn)
		if payload.Turn <= 0 {
			turnID = "turn-active"
		}
		follow.turnID = turnID
		follow.state = "running"
		follow.lastError = ""
		if envelope.Time > 0 {
			follow.startedAt = envelope.Time
		} else {
			follow.startedAt = time.Now().UnixMilli()
		}
		follow.appendEventLocked(FollowEvent{
			Type:      "turn.started",
			TurnID:    turnID,
			Timestamp: envelope.Time,
		})
	case "turn/end":
		var payload struct {
			Turn   int `json:"turn"`
			Reason struct {
				Kind  string `json:"kind"`
				Error *struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			} `json:"reason"`
		}
		_ = json.Unmarshal(envelope.Data, &payload)
		turnID := follow.turnID
		if payload.Turn > 0 {
			turnID = fmt.Sprintf("turn-%d", payload.Turn)
		}
		if payload.Reason.Kind == "error" || payload.Reason.Error != nil {
			errText := "turn failed"
			if payload.Reason.Error != nil {
				if payload.Reason.Error.Message != "" {
					errText = payload.Reason.Error.Message
				} else if payload.Reason.Error.Code != "" {
					errText = payload.Reason.Error.Code
				}
			}
			follow.state = "failed"
			follow.lastError = errText
			follow.appendEventLocked(FollowEvent{
				Type:      "turn.error",
				TurnID:    turnID,
				Error:     errText,
				Timestamp: envelope.Time,
			})
		} else {
			if payload.Reason.Kind == "interrupted" || payload.Reason.Kind == "aborted" {
				follow.state = "interrupted"
			} else {
				follow.state = "completed"
			}
			follow.appendEventLocked(FollowEvent{
				Type:      "turn.completed",
				TurnID:    turnID,
				Timestamp: envelope.Time,
			})
		}
	case "assistant/message":
		var payload struct {
			Turn    int `json:"turn"`
			Message struct {
				ID      string `json:"id"`
				Content []struct {
					Type      string          `json:"type"`
					Text      string          `json:"text"`
					ID        string          `json:"id"`
					Name      string          `json:"name"`
					Arguments json.RawMessage `json:"arguments"`
				} `json:"content"`
			} `json:"message"`
			Usage *struct {
				InputTokens      int64 `json:"inputTokens"`
				OutputTokens     int64 `json:"outputTokens"`
				TotalTokens      int64 `json:"totalTokens"`
				CacheReadTokens  int64 `json:"cacheReadTokens"`
				CacheWriteTokens int64 `json:"cacheWriteTokens"`
				ReasoningTokens  int64 `json:"reasoningTokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(envelope.Data, &payload) != nil {
			return
		}
		turnID := follow.turnID
		if payload.Turn > 0 {
			turnID = fmt.Sprintf("turn-%d", payload.Turn)
		}
		msgID := strings.TrimSpace(payload.Message.ID)
		if msgID == "" {
			msgID = fmt.Sprintf("assistant-%d", follow.cursor+1)
		}
		for blockIdx, block := range payload.Message.Content {
			switch block.Type {
			case "reasoning":
				if block.Text != "" {
					itemID := fmt.Sprintf("%s-reasoning-%d", msgID, blockIdx)
					if meta := follow.attemptBlocks[blockIdx]; meta != nil && meta.itemID != "" && (meta.blockType == "" || meta.blockType == "reasoning") {
						itemID = meta.itemID
					}
					item := &FollowItem{
						ID:      itemID,
						Type:    "reasoning",
						Text:    block.Text,
						Summary: block.Text,
						Status:  "completed",
					}
					follow.appendEventLocked(FollowEvent{
						Type:      "item.completed",
						ItemID:    item.ID,
						TurnID:    turnID,
						Text:      block.Text,
						Item:      item,
						Timestamp: envelope.Time,
					})
				}
			case "text":
				if block.Text != "" {
					follow.lastAnswer = block.Text
					itemID := fmt.Sprintf("%s-text-%d", msgID, blockIdx)
					if meta := follow.attemptBlocks[blockIdx]; meta != nil && meta.itemID != "" && (meta.blockType == "" || meta.blockType == "text") {
						itemID = meta.itemID
					}
					item := &FollowItem{
						ID:     itemID,
						Type:   "agent_message",
						Text:   block.Text,
						Status: "completed",
					}
					follow.appendEventLocked(FollowEvent{
						Type:      "item.completed",
						ItemID:    item.ID,
						TurnID:    turnID,
						Text:      block.Text,
						Item:      item,
						Timestamp: envelope.Time,
					})
				}
			case "tool-call", "tool_call":
				item := &FollowItem{
					ID:        block.ID,
					Type:      "tool_call",
					CallID:    block.ID,
					ToolName:  block.Name,
					Arguments: decodeRawArguments(block.Arguments),
					Status:    "running",
				}
				follow.appendEventLocked(FollowEvent{
					Type:      "tool.started",
					ItemID:    item.ID,
					TurnID:    turnID,
					Item:      item,
					Timestamp: envelope.Time,
				})
			}
		}
		follow.attemptBlocks = map[int]*attemptBlockMeta{}
		if payload.Usage != nil {
			total := payload.Usage.TotalTokens
			if total <= 0 {
				total = payload.Usage.InputTokens + payload.Usage.OutputTokens + payload.Usage.CacheReadTokens + payload.Usage.CacheWriteTokens
			}
			usageObj := &TokenUsage{
				InputTokens:      payload.Usage.InputTokens,
				OutputTokens:     payload.Usage.OutputTokens,
				CacheReadTokens:  payload.Usage.CacheReadTokens,
				CacheWriteTokens: payload.Usage.CacheWriteTokens,
				ReasoningTokens:  payload.Usage.ReasoningTokens,
				TotalTokens:      total,
			}
			follow.tokensUsed += total
			follow.appendEventLocked(FollowEvent{
				Type:      "usage.updated",
				TurnID:    turnID,
				Usage:     usageObj,
				Timestamp: envelope.Time,
			})
		}
	case "tool/call":
		var payload struct {
			Turn      int             `json:"turn"`
			CallID    string          `json:"callId"`
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if json.Unmarshal(envelope.Data, &payload) != nil {
			return
		}
		turnID := follow.turnID
		if payload.Turn > 0 {
			turnID = fmt.Sprintf("turn-%d", payload.Turn)
		}
		item := &FollowItem{
			ID:        payload.CallID,
			Type:      "tool_call",
			CallID:    payload.CallID,
			ToolName:  payload.Name,
			Arguments: decodeRawArguments(payload.Arguments),
			Status:    "running",
		}
		follow.appendEventLocked(FollowEvent{
			Type:      "tool.started",
			ItemID:    item.ID,
			TurnID:    turnID,
			Item:      item,
			Timestamp: envelope.Time,
		})
	case "tool/result":
		var payload struct {
			Turn    int `json:"turn"`
			Message struct {
				ToolCallID string `json:"toolCallId"`
				Content    []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
				IsError bool `json:"isError"`
			} `json:"message"`
			Error *struct {
				Code    string `json:"code"`
				Reason  string `json:"reason"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(envelope.Data, &payload) != nil {
			return
		}
		turnID := follow.turnID
		if payload.Turn > 0 {
			turnID = fmt.Sprintf("turn-%d", payload.Turn)
		}
		parts := make([]string, 0, len(payload.Message.Content))
		for _, block := range payload.Message.Content {
			if block.Text != "" {
				parts = append(parts, block.Text)
			}
		}
		output := strings.Join(parts, "\n")
		isErr := payload.Message.IsError || payload.Error != nil
		status := "completed"
		if isErr {
			status = "error"
		}
		item := &FollowItem{
			ID:      payload.Message.ToolCallID,
			Type:    "tool_call",
			CallID:  payload.Message.ToolCallID,
			Output:  output,
			IsError: isErr,
			Status:  status,
		}
		follow.appendEventLocked(FollowEvent{
			Type:      "tool.completed",
			ItemID:    item.ID,
			TurnID:    turnID,
			Item:      item,
			Timestamp: envelope.Time,
		})
	}
}

func (client *Client) applyAssistantStreamFrame(follow *sessionFollowState, mySeq uint64, rawFrame json.RawMessage) {
	var frame struct {
		Type      string          `json:"type"`
		AttemptID string          `json:"attemptId"`
		Turn      int             `json:"turn"`
		Step      int             `json:"step"`
		Time      int64           `json:"time"`
		Chunk     json.RawMessage `json:"chunk"`
	}
	if err := json.Unmarshal(rawFrame, &frame); err != nil {
		return
	}

	follow.mu.Lock()
	defer follow.mu.Unlock()
	if follow.openSeq != mySeq {
		return
	}

	switch frame.Type {
	case "start":
		follow.state = "running"
		follow.attemptID = frame.AttemptID
		follow.attemptBlocks = map[int]*attemptBlockMeta{}
		if frame.Turn > 0 {
			follow.turnID = fmt.Sprintf("turn-%d", frame.Turn)
		}
	case "chunk":
		var chunk struct {
			Type           string `json:"type"`
			Index          int    `json:"index"`
			BlockType      string `json:"blockType"`
			Text           string `json:"text"`
			Delta          string `json:"delta"`
			ID             string `json:"id"`
			Name           string `json:"name"`
			ArgumentsDelta string `json:"argumentsDelta"`
			Usage          *struct {
				InputTokens      int64 `json:"inputTokens"`
				OutputTokens     int64 `json:"outputTokens"`
				TotalTokens      int64 `json:"totalTokens"`
				CacheReadTokens  int64 `json:"cacheReadTokens"`
				CacheWriteTokens int64 `json:"cacheWriteTokens"`
				ReasoningTokens  int64 `json:"reasoningTokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(frame.Chunk, &chunk) != nil {
			return
		}
		attemptKey := frame.AttemptID
		if attemptKey == "" {
			attemptKey = follow.attemptID
		}
		if attemptKey == "" {
			attemptKey = "live"
		}
		meta := follow.attemptBlocks[chunk.Index]
		if meta == nil {
			meta = &attemptBlockMeta{
				itemID: fmt.Sprintf("%s-b%d", attemptKey, chunk.Index),
			}
			follow.attemptBlocks[chunk.Index] = meta
		}
		deltaText := chunk.Text
		if deltaText == "" {
			deltaText = chunk.Delta
		}
		switch chunk.Type {
		case "block-start":
			meta.blockType = chunk.BlockType
		case "text-delta":
			meta.blockType = "text"
			if deltaText != "" {
				follow.appendEventLocked(FollowEvent{
					Type:      "item.delta",
					ItemID:    meta.itemID,
					TurnID:    follow.turnID,
					Text:      deltaText,
					Timestamp: frame.Time,
				})
			}
		case "reasoning-delta":
			meta.blockType = "reasoning"
			if deltaText != "" {
				follow.appendEventLocked(FollowEvent{
					Type:      "reasoning.delta",
					ItemID:    meta.itemID,
					TurnID:    follow.turnID,
					Text:      deltaText,
					Timestamp: frame.Time,
				})
			}
		case "tool-call-delta":
			if chunk.ID != "" {
				meta.callID = chunk.ID
				meta.itemID = chunk.ID
			}
			if chunk.Name != "" {
				meta.toolName = chunk.Name
			}
			if !meta.started && (meta.callID != "" || meta.toolName != "") {
				meta.started = true
				item := &FollowItem{
					ID:        meta.itemID,
					Type:      "tool_call",
					CallID:    meta.callID,
					ToolName:  meta.toolName,
					Arguments: chunk.ArgumentsDelta,
					Status:    "running",
				}
				follow.appendEventLocked(FollowEvent{
					Type:      "tool.started",
					ItemID:    item.ID,
					TurnID:    follow.turnID,
					Item:      item,
					Timestamp: frame.Time,
				})
			}
		case "usage":
			if chunk.Usage != nil {
				total := chunk.Usage.TotalTokens
				if total <= 0 {
					total = chunk.Usage.InputTokens + chunk.Usage.OutputTokens + chunk.Usage.CacheReadTokens + chunk.Usage.CacheWriteTokens
				}
				follow.appendEventLocked(FollowEvent{
					Type:   "usage.updated",
					TurnID: follow.turnID,
					Usage: &TokenUsage{
						InputTokens:      chunk.Usage.InputTokens,
						OutputTokens:     chunk.Usage.OutputTokens,
						CacheReadTokens:  chunk.Usage.CacheReadTokens,
						CacheWriteTokens: chunk.Usage.CacheWriteTokens,
						ReasoningTokens:  chunk.Usage.ReasoningTokens,
						TotalTokens:      total,
					},
					Timestamp: frame.Time,
				})
			}
		}
	case "end":
		follow.attemptID = ""
		follow.attemptBlocks = map[int]*attemptBlockMeta{}
	}
}

func (client *Client) recordApprovalRequested(interaction PendingInteraction) {
	if interaction.ThreadID == "" {
		return
	}
	follow := client.getOrCreateFollow(interaction.ThreadID)
	copied := interaction
	follow.mu.Lock()
	follow.appendEventLocked(FollowEvent{
		Type:      "approval.requested",
		TurnID:    follow.turnID,
		Approval:  &copied,
		Timestamp: interaction.CreatedAt,
	})
	follow.mu.Unlock()
}

func (client *Client) recordApprovalResolved(sessionID string, approvalID string) {
	if sessionID == "" {
		return
	}
	follow := client.getOrCreateFollow(sessionID)
	follow.mu.Lock()
	follow.appendEventLocked(FollowEvent{
		Type:   "approval.resolved",
		ItemID: approvalID,
		TurnID: follow.turnID,
	})
	follow.mu.Unlock()
}

func (client *Client) MarkTurnStarted(sessionID string, turnID string) {
	follow := client.getOrCreateFollow(sessionID)
	follow.mu.Lock()
	follow.state = "running"
	follow.writerHeld = false
	follow.lastError = ""
	if turnID != "" {
		follow.turnID = turnID
	}
	if follow.startedAt == 0 {
		follow.startedAt = time.Now().UnixMilli()
	}
	follow.mu.Unlock()
}

func (client *Client) MarkWriterHeld(sessionID string, reason string) {
	follow := client.getOrCreateFollow(sessionID)
	follow.mu.Lock()
	follow.writerHeld = true
	follow.state = "external_active"
	follow.appendEventLocked(FollowEvent{
		Type:  "writer.held",
		Error: reason,
	})
	follow.mu.Unlock()
}

func (client *Client) MarkPermissionPreset(sessionID string, preset string) {
	if strings.TrimSpace(preset) == "" {
		return
	}
	follow := client.getOrCreateFollow(sessionID)
	follow.mu.Lock()
	follow.permissionPreset = strings.TrimSpace(preset)
	follow.mu.Unlock()
}

func (client *Client) CurrentCursor(sessionID string) int64 {
	client.followMu.Lock()
	follow := client.follows[sessionID]
	client.followMu.Unlock()
	if follow == nil {
		return 0
	}
	follow.mu.Lock()
	cursor := follow.cursor
	follow.mu.Unlock()
	return cursor
}

func (client *Client) Poll(sessionID string, afterCursor int64) FollowSnapshot {
	approvals := client.PendingApprovalsForSession(sessionID)

	client.followMu.Lock()
	follow := client.follows[sessionID]
	client.followMu.Unlock()

	if follow == nil {
		return FollowSnapshot{
			ThreadID:         sessionID,
			State:            "idle",
			Cursor:           afterCursor,
			Events:           []FollowEvent{},
			PendingApprovals: approvals,
		}
	}

	follow.mu.Lock()
	defer follow.mu.Unlock()
	events := make([]FollowEvent, 0, len(follow.ring))
	truncated := false
	if afterCursor > 0 && len(follow.ring) > 0 && follow.ring[0].Cursor > afterCursor+1 {
		truncated = true
	}
	for _, entry := range follow.ring {
		if entry.Cursor > afterCursor {
			events = append(events, entry)
		}
	}
	return FollowSnapshot{
		ThreadID:         sessionID,
		TurnID:           follow.turnID,
		State:            follow.state,
		Cursor:           follow.cursor,
		Events:           events,
		PendingApprovals: approvals,
		WriterHeld:       follow.writerHeld,
		Truncated:        truncated,
		PermissionPreset: follow.permissionPreset,
		LastAnswer:       follow.lastAnswer,
		LastError:        follow.lastError,
		TokensUsed:       follow.tokensUsed,
		StartedAt:        follow.startedAt,
	}
}

func (client *Client) HasActiveWork() bool {
	client.pendingMu.Lock()
	pendingCount := len(client.pending)
	client.pendingMu.Unlock()
	if pendingCount > 0 {
		return true
	}

	client.followMu.Lock()
	list := make([]*sessionFollowState, 0, len(client.follows))
	for _, follow := range client.follows {
		list = append(list, follow)
	}
	client.followMu.Unlock()

	for _, follow := range list {
		follow.mu.Lock()
		running := follow.state == "running"
		follow.mu.Unlock()
		if running {
			return true
		}
	}
	return false
}

func decodeRawArguments(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	if trimmed[0] == '"' {
		var text string
		if json.Unmarshal(trimmed, &text) == nil {
			return text
		}
	}
	return string(trimmed)
}
