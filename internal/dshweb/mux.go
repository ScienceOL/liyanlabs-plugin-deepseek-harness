package dshweb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type muxClientFrame struct {
	Type     string `json:"type"`
	StreamID string `json:"streamId"`
	Endpoint string `json:"endpoint,omitempty"`
	Payload  any    `json:"payload,omitempty"`
}

type muxServerFrame struct {
	Type     string          `json:"type"`
	StreamID string          `json:"streamId"`
	Value    json.RawMessage `json:"value,omitempty"`
	Error    *RPCError       `json:"error,omitempty"`
}

type muxStream struct {
	streamID string
	onItem   func(raw json.RawMessage)
	onEnd    func()
	onError  func(err error)
	mu       sync.Mutex
	closed   bool
}

func (stream *muxStream) deliverItem(raw json.RawMessage) {
	stream.mu.Lock()
	isClosed := stream.closed
	handler := stream.onItem
	stream.mu.Unlock()
	if !isClosed && handler != nil {
		handler(raw)
	}
}

func (stream *muxStream) closeNormal() {
	stream.mu.Lock()
	if stream.closed {
		stream.mu.Unlock()
		return
	}
	stream.closed = true
	handler := stream.onEnd
	stream.mu.Unlock()
	if handler != nil {
		handler()
	}
}

func (stream *muxStream) closeWithError(err error) {
	stream.mu.Lock()
	if stream.closed {
		stream.mu.Unlock()
		return
	}
	stream.closed = true
	handler := stream.onError
	stream.mu.Unlock()
	if handler != nil {
		handler(err)
	}
}

func (client *Client) ConnectMux(ctx context.Context) error {
	client.muxMu.Lock()
	if client.closed {
		client.muxMu.Unlock()
		return errors.New("dsh web client closed")
	}
	if client.wsConn != nil {
		client.muxMu.Unlock()
		return nil
	}
	client.muxMu.Unlock()

	cookie, _, err := client.currentCookie(ctx)
	if err != nil {
		return err
	}
	return client.dialAndAttachMux(ctx, cookie)
}

func (client *Client) dialAndAttachMux(ctx context.Context, cookie string) error {
	wsURL := strings.Replace(client.baseURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "https://", "wss://", 1)
	wsURL = wsURL + "/api/remote.mux"

	dialer := websocket.Dialer{
		Proxy:            nil,
		HandshakeTimeout: 10 * time.Second,
	}
	headers := http.Header{}
	headers.Set("Cookie", cookie)
	headers.Set("Host", client.hostHeader)

	conn, resp, err := dialer.DialContext(ctx, wsURL, headers)
	statusCode := 0
	if resp != nil {
		statusCode = resp.StatusCode
		drainAndCloseResponseBody(resp)
	}
	if err != nil {
		if statusCode == http.StatusUnauthorized {
			if authErr := client.Authenticate(ctx); authErr == nil {
				nextCookie, _, cookieErr := client.currentCookie(ctx)
				if cookieErr == nil {
					headers.Set("Cookie", nextCookie)
					var retryResp *http.Response
					conn, retryResp, err = dialer.DialContext(ctx, wsURL, headers)
					drainAndCloseResponseBody(retryResp)
				}
			}
		}
		if err != nil {
			return errors.New("dsh web remote.mux websocket dial failed")
		}
	}
	conn.SetReadLimit(16 << 20)
	return client.attachMuxConn(conn)
}

func (client *Client) attachMuxConn(conn *websocket.Conn) error {
	client.muxMu.Lock()
	if client.closed {
		client.muxMu.Unlock()
		_ = conn.Close()
		return errors.New("dsh web client closed")
	}
	if client.wsConn != nil {
		client.muxMu.Unlock()
		_ = conn.Close()
		return nil
	}
	client.wsConn = conn
	client.resetEventsReadyLocked()
	client.muxMu.Unlock()

	eventsStreamID, openErr := client.openStream("$events", map[string]any{}, client.handleEventsItem, nil, nil)
	if openErr != nil {
		var activeStreams map[string]*muxStream
		client.muxMu.Lock()
		if client.wsConn == conn {
			client.wsConn = nil
			client.resetEventsReadyLocked()
			activeStreams = client.streams
			client.streams = map[string]*muxStream{}
		}
		client.muxMu.Unlock()
		_ = conn.Close()
		for _, stream := range activeStreams {
			stream.closeWithError(openErr)
		}
		return openErr
	}

	client.muxMu.Lock()
	if client.closed || client.wsConn != conn {
		client.muxMu.Unlock()
		_ = conn.Close()
		return errors.New("dsh web client closed")
	}
	client.eventsStreamID = eventsStreamID
	client.muxMu.Unlock()

	go client.readMuxLoop(conn)
	return nil
}

func drainAndCloseResponseBody(resp *http.Response) {
	if resp == nil || resp.Body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
}

func (client *Client) resetEventsReadyLocked() {
	client.eventsStreamID = ""
	client.eventsClientID = ""
	if client.eventsReadyCh == nil {
		client.eventsReadyCh = make(chan struct{})
		return
	}
	select {
	case <-client.eventsReadyCh:
		client.eventsReadyCh = make(chan struct{})
	default:
	}
}

func (client *Client) clearPendingApprovals() []PendingInteraction {
	client.pendingMu.Lock()
	defer client.pendingMu.Unlock()
	if len(client.pending) == 0 {
		return nil
	}
	cleared := make([]PendingInteraction, 0, len(client.pending))
	for _, item := range client.pending {
		cleared = append(cleared, item)
	}
	client.pending = map[string]PendingInteraction{}
	return cleared
}

func (client *Client) readMuxLoop(conn *websocket.Conn) {
	for {
		msgType, rawBytes, err := conn.ReadMessage()
		if err != nil {
			client.handleMuxDisconnect(conn, err)
			return
		}
		if msgType != websocket.TextMessage {
			continue
		}
		var frame muxServerFrame
		if unmarshalErr := json.Unmarshal(rawBytes, &frame); unmarshalErr != nil {
			continue
		}
		client.muxMu.Lock()
		stream := client.streams[frame.StreamID]
		if frame.Type == "end" || frame.Type == "error" {
			delete(client.streams, frame.StreamID)
		}
		client.muxMu.Unlock()
		if stream == nil {
			continue
		}
		switch frame.Type {
		case "item":
			stream.deliverItem(frame.Value)
		case "end":
			stream.closeNormal()
		case "error":
			if frame.Error != nil {
				stream.closeWithError(frame.Error)
			} else {
				stream.closeWithError(&RPCError{Code: "stream/error", Message: "mux stream failed"})
			}
		}
	}
}

func (client *Client) handleMuxDisconnect(disconnected *websocket.Conn, cause error) {
	client.muxMu.Lock()
	if client.wsConn != disconnected {
		client.muxMu.Unlock()
		return
	}
	client.wsConn = nil
	client.resetEventsReadyLocked()
	activeStreams := client.streams
	client.streams = map[string]*muxStream{}
	shouldReconnect := !client.closed && !client.reconnecting
	if shouldReconnect {
		client.reconnecting = true
	}
	client.muxMu.Unlock()

	stalePending := client.clearPendingApprovals()
	_ = disconnected.Close()
	for _, item := range stalePending {
		client.recordApprovalResolved(item.ThreadID, item.ApprovalID)
	}
	for _, stream := range activeStreams {
		stream.closeWithError(cause)
	}
	if shouldReconnect {
		go client.reconnectMuxLoop()
	}
}

func (client *Client) reconnectMuxLoop() {
	defer func() {
		client.muxMu.Lock()
		client.reconnecting = false
		client.muxMu.Unlock()
	}()

	backoff := 150 * time.Millisecond
	for {
		select {
		case <-client.lifeCtx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 2*time.Second {
			backoff *= 2
			if backoff > 2*time.Second {
				backoff = 2 * time.Second
			}
		}

		client.authMu.Lock()
		version := client.cookieVersion
		client.authMu.Unlock()

		attemptCtx, cancel := context.WithTimeout(client.lifeCtx, 8*time.Second)
		if version == 2 {
			_ = client.reauthenticateForV2(attemptCtx)
		}
		cookie, _, cookieErr := client.currentCookie(attemptCtx)
		if cookieErr != nil {
			cancel()
			continue
		}
		dialErr := client.dialAndAttachMux(attemptCtx, cookie)
		cancel()
		if dialErr != nil {
			continue
		}
		client.reopenActiveFollowStreams()
		return
	}
}

func (client *Client) openStream(
	endpoint string,
	args any,
	onItem func(json.RawMessage),
	onEnd func(),
	onError func(error),
) (string, error) {
	streamID := fmt.Sprintf("s-%d", client.streamSeq.Add(1))
	stream := &muxStream{
		streamID: streamID,
		onItem:   onItem,
		onEnd:    onEnd,
		onError:  onError,
	}
	client.muxMu.Lock()
	conn := client.wsConn
	if client.closed || conn == nil {
		client.muxMu.Unlock()
		return "", errors.New("dsh web mux not connected")
	}
	client.streams[streamID] = stream
	client.muxMu.Unlock()

	frame := muxClientFrame{
		Type:     "open",
		StreamID: streamID,
		Endpoint: endpoint,
		Payload:  rpcPayloadWrapper{Args: args},
	}
	if err := client.writeMuxFrame(conn, frame); err != nil {
		client.muxMu.Lock()
		delete(client.streams, streamID)
		client.muxMu.Unlock()
		return "", err
	}
	return streamID, nil
}

func (client *Client) cancelStream(streamID string) {
	if streamID == "" {
		return
	}
	client.muxMu.Lock()
	conn := client.wsConn
	delete(client.streams, streamID)
	client.muxMu.Unlock()
	if conn == nil {
		return
	}
	_ = client.writeMuxFrame(conn, muxClientFrame{
		Type:     "cancel",
		StreamID: streamID,
	})
}

func (client *Client) writeMuxFrame(conn *websocket.Conn, frame muxClientFrame) error {
	encoded, err := json.Marshal(frame)
	if err != nil {
		return err
	}
	client.writeMu.Lock()
	defer client.writeMu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return conn.WriteMessage(websocket.TextMessage, encoded)
}

func (client *Client) WaitEventsReady(ctx context.Context) (string, error) {
	for {
		client.muxMu.Lock()
		closed := client.closed
		clientID := client.eventsClientID
		readyCh := client.eventsReadyCh
		client.muxMu.Unlock()
		if closed {
			return "", errors.New("dsh web client closed")
		}
		if clientID != "" {
			return clientID, nil
		}
		select {
		case <-readyCh:
		case <-ctx.Done():
			return "", ctx.Err()
		case <-client.lifeCtx.Done():
			return "", errors.New("dsh web client closed")
		}
	}
}

func (client *Client) WorkspaceFollowBaseline(ctx context.Context) (WorkspaceBaselineWire, error) {
	if err := client.ConnectMux(ctx); err != nil {
		return WorkspaceBaselineWire{}, err
	}
	resultCh := make(chan WorkspaceBaselineWire, 1)
	errCh := make(chan error, 1)
	var once sync.Once
	var streamID string

	onItem := func(raw json.RawMessage) {
		var envelope struct {
			Type  string                `json:"type"`
			Value WorkspaceBaselineWire `json:"value"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return
		}
		if envelope.Type == "baseline" {
			once.Do(func() {
				resultCh <- envelope.Value
			})
		}
	}
	onEnd := func() {
		once.Do(func() {
			errCh <- errors.New("workspace/follow ended before baseline")
		})
	}
	onError := func(err error) {
		once.Do(func() {
			errCh <- err
		})
	}

	openedID, err := client.openStream("workspace/follow", map[string]any{}, onItem, onEnd, onError)
	if err != nil {
		return WorkspaceBaselineWire{}, err
	}
	streamID = openedID
	defer client.cancelStream(streamID)

	select {
	case baseline := <-resultCh:
		return baseline, nil
	case streamErr := <-errCh:
		return WorkspaceBaselineWire{}, streamErr
	case <-ctx.Done():
		return WorkspaceBaselineWire{}, ctx.Err()
	}
}

type remoteEventDownlinkDoc struct {
	Type     string          `json:"type"`
	Kind     string          `json:"kind"`
	ClientID string          `json:"clientId"`
	EventID  string          `json:"eventId"`
	Event    string          `json:"event"`
	Name     string          `json:"name"`
	AgentID  string          `json:"agentId"`
	Request  json.RawMessage `json:"request"`
	Payload  json.RawMessage `json:"payload"`
}

func (client *Client) handleEventsItem(raw json.RawMessage) {
	var doc remoteEventDownlinkDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return
	}
	frameKind := doc.Type
	if frameKind == "" {
		frameKind = doc.Kind
	}
	switch frameKind {
	case "ready":
		client.muxMu.Lock()
		if doc.ClientID != "" {
			client.eventsClientID = doc.ClientID
			select {
			case <-client.eventsReadyCh:
			default:
				close(client.eventsReadyCh)
			}
		}
		client.muxMu.Unlock()
	case "waterfall":
		eventName := doc.Event
		if eventName == "" {
			eventName = doc.Name
		}
		body := doc.Request
		if len(body) == 0 {
			body = doc.Payload
		}
		interaction, ok := decodeWaterfallInteraction(doc.EventID, doc.AgentID, eventName, body)
		if !ok {
			return
		}
		client.pendingMu.Lock()
		client.pending[interaction.ApprovalID] = interaction
		client.pendingMu.Unlock()
		client.recordApprovalRequested(interaction)
	case "cancel":
		if doc.EventID == "" {
			return
		}
		client.pendingMu.Lock()
		removed, exists := client.pending[doc.EventID]
		if exists {
			delete(client.pending, doc.EventID)
		}
		client.pendingMu.Unlock()
		if exists {
			client.recordApprovalResolved(removed.ThreadID, removed.ApprovalID)
		}
	}
}

func decodeWaterfallInteraction(eventID string, agentID string, eventName string, body json.RawMessage) (PendingInteraction, bool) {
	if strings.TrimSpace(eventID) == "" {
		return PendingInteraction{}, false
	}
	nowMs := time.Now().UnixMilli()
	switch eventName {
	case "approval/request":
		var req struct {
			ToolName      string            `json:"toolName"`
			CallID        string            `json:"callId"`
			Reason        string            `json:"reason"`
			Title         string            `json:"title"`
			Summary       string            `json:"summary"`
			DisplayReason map[string]string `json:"displayReason"`
		}
		_ = json.Unmarshal(body, &req)
		title := strings.TrimSpace(req.Title)
		if title == "" {
			if req.ToolName != "" {
				title = "Approve " + req.ToolName
			} else {
				title = "Approval required"
			}
		}
		reason := strings.TrimSpace(req.Reason)
		if reason == "" && req.DisplayReason != nil {
			reason = strings.TrimSpace(req.DisplayReason["en"])
		}
		summary := strings.TrimSpace(req.Summary)
		if summary == "" {
			summary = reason
		}
		if summary == "" && req.ToolName != "" {
			summary = "Tool " + req.ToolName + " requested approval."
		}
		return PendingInteraction{
			ApprovalID: eventID,
			ThreadID:   agentID,
			Kind:       "approval",
			Title:      title,
			Summary:    summary,
			ToolName:   strings.TrimSpace(req.ToolName),
			CallID:     strings.TrimSpace(req.CallID),
			Reason:     reason,
			CreatedAt:  nowMs,
		}, true
	case "user-questions/request":
		var req struct {
			Questions []struct {
				ID          string `json:"id"`
				Header      string `json:"header"`
				Question    string `json:"question"`
				Detail      string `json:"detail"`
				MultiSelect bool   `json:"multiSelect"`
				Options     []struct {
					Label       string `json:"label"`
					Description string `json:"description"`
				} `json:"options"`
				Intent *struct {
					Kind    string `json:"kind"`
					Approve string `json:"approve"`
					Reject  string `json:"reject"`
				} `json:"intent"`
			} `json:"questions"`
		}
		_ = json.Unmarshal(body, &req)
		questions := make([]UserQuestion, 0, len(req.Questions))
		for _, rawQuestion := range req.Questions {
			opts := make([]QuestionOption, 0, len(rawQuestion.Options))
			for _, opt := range rawQuestion.Options {
				opts = append(opts, QuestionOption{
					Label:       opt.Label,
					Description: opt.Description,
				})
			}
			item := UserQuestion{
				ID:          rawQuestion.ID,
				Header:      rawQuestion.Header,
				Question:    rawQuestion.Question,
				Detail:      rawQuestion.Detail,
				MultiSelect: rawQuestion.MultiSelect,
				Options:     opts,
			}
			if rawQuestion.Intent != nil {
				item.IntentKind = rawQuestion.Intent.Kind
				item.ApproveLabel = rawQuestion.Intent.Approve
				item.RejectLabel = rawQuestion.Intent.Reject
			}
			questions = append(questions, item)
		}
		title := "Input required"
		summary := "DeepSeek Harness requested your response."
		if len(questions) > 0 {
			if strings.TrimSpace(questions[0].Header) != "" {
				title = strings.TrimSpace(questions[0].Header)
			}
			if strings.TrimSpace(questions[0].Question) != "" {
				summary = strings.TrimSpace(questions[0].Question)
			}
		}
		return PendingInteraction{
			ApprovalID: eventID,
			ThreadID:   agentID,
			Kind:       "user_questions",
			Title:      title,
			Summary:    summary,
			Questions:  questions,
			CreatedAt:  nowMs,
		}, true
	default:
		return PendingInteraction{}, false
	}
}

func (client *Client) PendingApprovalsForSession(sessionID string) []PendingInteraction {
	client.pendingMu.Lock()
	defer client.pendingMu.Unlock()
	result := []PendingInteraction{}
	for _, item := range client.pending {
		if sessionID == "" || item.ThreadID == sessionID {
			result = append(result, item)
		}
	}
	return result
}

func (client *Client) RespondApproval(
	ctx context.Context,
	sessionID string,
	approvalID string,
	decision string,
	answers []QuestionAnswer,
) error {
	client.pendingMu.Lock()
	pendingItem, exists := client.pending[approvalID]
	client.pendingMu.Unlock()
	if !exists {
		return errors.New("pending approval not found")
	}
	if sessionID != "" && pendingItem.ThreadID != "" && pendingItem.ThreadID != sessionID {
		return errors.New("pending approval does not match threadId")
	}
	clientID, err := client.WaitEventsReady(ctx)
	if err != nil {
		return err
	}

	var outcome any
	if pendingItem.Kind == "user_questions" {
		if decision == "submit" {
			encodedAnswers := make([]map[string]any, 0, len(answers))
			for _, ans := range answers {
				selected := ans.Selected
				if selected == nil {
					selected = []string{}
				}
				entry := map[string]any{
					"id":       ans.ID,
					"selected": selected,
				}
				if ans.Custom != "" {
					entry["custom"] = ans.Custom
				}
				encodedAnswers = append(encodedAnswers, entry)
			}
			outcome = map[string]any{
				"kind": "result",
				"value": map[string]any{
					"answers": encodedAnswers,
				},
			}
		} else {
			outcome = map[string]any{
				"kind": "rejected",
				"error": map[string]any{
					"name":    "UserQuestionError",
					"message": "cancelled",
					"code":    "ASK_CANCELLED",
				},
			}
		}
	} else {
		switch decision {
		case "allowed-once", "rejected", "cancelled":
			outcome = map[string]any{
				"kind":  "result",
				"value": decision,
			}
		default:
			return fmt.Errorf("invalid approval decision: %s", decision)
		}
	}

	if err := client.EventsResult(ctx, clientID, approvalID, outcome); err != nil {
		return err
	}
	client.pendingMu.Lock()
	delete(client.pending, approvalID)
	client.pendingMu.Unlock()
	client.recordApprovalResolved(pendingItem.ThreadID, approvalID)
	return nil
}
