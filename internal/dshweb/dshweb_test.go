package dshweb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/discovery"
)

func TestParseLaunchBanner(tester *testing.T) {
	baseURL, token, ok := ParseLaunchBanner("  dsh web: http://127.0.0.1:41234/?token=secret-launch-token  \n")
	if !ok || baseURL != "http://127.0.0.1:41234" || token != "secret-launch-token" {
		tester.Fatalf("unexpected parse result: ok=%v baseURL=%q token=%q", ok, baseURL, token)
	}

	if _, _, badOK := ParseLaunchBanner("dsh web: http://127.0.0.1:41234/"); badOK {
		tester.Fatalf("expected missing token to fail")
	}
	if _, _, noiseOK := ParseLaunchBanner("starting server..."); noiseOK {
		tester.Fatalf("expected unrelated line to fail")
	}
}

type mockDshServer struct {
	tester          *testing.T
	httpServer      *httptest.Server
	useV2Only       bool
	launchToken     string
	expectedCookie  string
	upgrader        websocket.Upgrader
	mu              sync.Mutex
	originViolated  bool
	connectAuthHits int
	rpcCalls        map[string]json.RawMessage
	eventsResults   []map[string]any
	wsCancelStreams []string
	wsConns         []*websocket.Conn
	wsWriteMu       sync.Mutex
	eventsStreamID  string
	eventsClientSeq int
	eventsReadyGate chan struct{}
	followStreams   map[string]string
	followOpenCount map[string]int
	followSnapGate  chan struct{}
	writerHeldID    string
	eventsReadyCh   chan struct{}
	followOpenedCh  chan string
	cancelSeenCh    chan string
}

func newMockDshServer(tester *testing.T, useV2Only bool) *mockDshServer {
	tester.Helper()
	cookie := "dsh-auth-local=v1.mock-cookie"
	if useV2Only {
		cookie = "dsh-auth-local=v2.mock-cookie"
	}
	mock := &mockDshServer{
		tester:         tester,
		useV2Only:      useV2Only,
		launchToken:    "tok-test-123",
		expectedCookie: cookie,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(req *http.Request) bool {
				return req.Header.Get("Origin") == ""
			},
		},
		rpcCalls:        map[string]json.RawMessage{},
		followStreams:   map[string]string{},
		followOpenCount: map[string]int{},
		eventsReadyCh:   make(chan struct{}, 4),
		followOpenedCh:  make(chan string, 8),
		cancelSeenCh:    make(chan string, 8),
	}
	mock.httpServer = httptest.NewServer(http.HandlerFunc(mock.handleHTTP))
	return mock
}

func (mock *mockDshServer) close() {
	mock.mu.Lock()
	conns := append([]*websocket.Conn(nil), mock.wsConns...)
	mock.mu.Unlock()
	for _, conn := range conns {
		_ = conn.Close()
	}
	mock.httpServer.Close()
}

func (mock *mockDshServer) handleHTTP(writer http.ResponseWriter, req *http.Request) {
	if req.Header.Get("Origin") != "" {
		mock.mu.Lock()
		mock.originViolated = true
		mock.mu.Unlock()
		http.Error(writer, "unexpected Origin header", http.StatusForbidden)
		return
	}
	switch req.URL.Path {
	case "/":
		if mock.useV2Only {
			http.Error(writer, "use /connect", http.StatusNotFound)
			return
		}
		if req.URL.Query().Get("token") != mock.launchToken {
			http.Error(writer, "invalid token", http.StatusUnauthorized)
			return
		}
		writer.Header().Add("Set-Cookie", mock.expectedCookie+"; Path=/; HttpOnly")
		writer.Header().Set("Location", "/")
		writer.WriteHeader(http.StatusSeeOther)
		return
	case "/connect":
		if req.URL.Query().Get("token") != mock.launchToken || req.URL.Query().Get("interactions") != "answer" {
			http.Error(writer, "invalid connect query", http.StatusUnauthorized)
			return
		}
		mock.mu.Lock()
		mock.connectAuthHits++
		mock.mu.Unlock()
		writer.Header().Add("Set-Cookie", mock.expectedCookie+"; Path=/; HttpOnly")
		writer.Header().Set("Location", "/")
		writer.WriteHeader(http.StatusFound)
		return
	case "/api/remote.mux":
		if req.Header.Get("Cookie") != mock.expectedCookie {
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
			return
		}
		mock.handleMuxWS(writer, req)
		return
	default:
		if strings.HasPrefix(req.URL.Path, "/api/") {
			if req.Header.Get("Cookie") != mock.expectedCookie {
				http.Error(writer, "unauthorized", http.StatusUnauthorized)
				return
			}
			mock.handleRPC(writer, req)
			return
		}
		http.NotFound(writer, req)
	}
}

func (mock *mockDshServer) handleRPC(writer http.ResponseWriter, req *http.Request) {
	var envelope struct {
		Type    string `json:"type"`
		RPCID   string `json:"rpcId"`
		Method  string `json:"method"`
		Payload struct {
			Args json.RawMessage `json:"args"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(req.Body).Decode(&envelope); err != nil {
		http.Error(writer, "bad rpc json", http.StatusBadRequest)
		return
	}
	method := strings.TrimPrefix(req.URL.Path, "/api/")
	mock.mu.Lock()
	mock.rpcCalls[method] = append(json.RawMessage(nil), envelope.Payload.Args...)
	writerHeldID := mock.writerHeldID
	mock.mu.Unlock()

	writeOK := func(value any) {
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"type":  "server-response",
			"rpcId": envelope.RPCID,
			"result": map[string]any{
				"ok":    true,
				"value": value,
			},
		})
	}
	writeErr := func(code string, message string) {
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"type":  "server-response",
			"rpcId": envelope.RPCID,
			"result": map[string]any{
				"ok": false,
				"error": map[string]any{
					"code":    code,
					"message": message,
				},
			},
		})
	}

	switch method {
	case "session/list":
		var args map[string]any
		_ = json.Unmarshal(envelope.Payload.Args, &args)
		if _, hasUnderscoreReq := args["_request"]; !hasUnderscoreReq {
			writeErr("rpc/bad-args", "session/list requires _request")
			return
		}
		writeOK(map[string]any{
			"items": []map[string]any{
				{"sessionId": "sess-1", "running": true, "updatedAt": 1780000000000, "cwd": "/repo/app"},
			},
		})
	case "session/prompt":
		var args struct {
			Request struct {
				SessionID string `json:"sessionId"`
			} `json:"request"`
		}
		_ = json.Unmarshal(envelope.Payload.Args, &args)
		if writerHeldID != "" && args.Request.SessionID == writerHeldID {
			writeErr("session/writer-held", "Another client holds the session writer lock")
			return
		}
		writeOK(map[string]any{"accepted": true})
	case "$events/result":
		var args map[string]any
		_ = json.Unmarshal(envelope.Payload.Args, &args)
		mock.mu.Lock()
		mock.eventsResults = append(mock.eventsResults, args)
		mock.mu.Unlock()
		writeOK(map[string]any{"ok": true})
	default:
		writeOK(map[string]any{})
	}
}

func (mock *mockDshServer) sendWSFrame(conn *websocket.Conn, frame map[string]any) {
	encoded, err := json.Marshal(frame)
	if err != nil {
		return
	}
	mock.wsWriteMu.Lock()
	defer mock.wsWriteMu.Unlock()
	_ = conn.WriteMessage(websocket.TextMessage, encoded)
}

func (mock *mockDshServer) handleMuxWS(writer http.ResponseWriter, req *http.Request) {
	conn, err := mock.upgrader.Upgrade(writer, req, nil)
	if err != nil {
		return
	}
	mock.mu.Lock()
	mock.wsConns = append(mock.wsConns, conn)
	mock.mu.Unlock()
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
		if json.Unmarshal(rawBytes, &frame) != nil {
			continue
		}
		switch frame.Type {
		case "open":
			switch frame.Endpoint {
			case "$events":
				mock.mu.Lock()
				mock.eventsStreamID = frame.StreamID
				mock.eventsClientSeq++
				clientID := fmt.Sprintf("cli-mux-%d", mock.eventsClientSeq)
				gate := mock.eventsReadyGate
				mock.mu.Unlock()
				if gate != nil {
					<-gate
				}
				mock.sendWSFrame(conn, map[string]any{
					"type":     "item",
					"streamId": frame.StreamID,
					"value": map[string]any{
						"kind":     "ready",
						"clientId": clientID,
					},
				})
				select {
				case mock.eventsReadyCh <- struct{}{}:
				default:
				}
			case "workspace/follow":
				mock.sendWSFrame(conn, map[string]any{
					"type":     "item",
					"streamId": frame.StreamID,
					"value": map[string]any{
						"type": "baseline",
						"value": map[string]any{
							"items": []map[string]any{
								{"workspaceId": "ws-1", "path": "/repo/app", "title": "App", "sessionIds": []string{"sess-1"}},
							},
							"archivedSessionIds": []string{},
							"pinnedSessionIds":   []string{"sess-1"},
						},
					},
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
				sessionID := args.Request.Address.SessionID
				mock.mu.Lock()
				writerHeldID := mock.writerHeldID
				mock.followStreams[sessionID] = frame.StreamID
				mock.followOpenCount[sessionID]++
				snapGate := mock.followSnapGate
				mock.mu.Unlock()

				if writerHeldID != "" && sessionID == writerHeldID {
					mock.sendWSFrame(conn, map[string]any{
						"type":     "error",
						"streamId": frame.StreamID,
						"error": map[string]any{
							"code":    "session/writer-held",
							"message": "Another session writer is active",
						},
					})
					continue
				}
				select {
				case mock.followOpenedCh <- sessionID:
				default:
				}
				if snapGate != nil {
					<-snapGate
				}
				mock.sendWSFrame(conn, map[string]any{
					"type":     "item",
					"streamId": frame.StreamID,
					"value": map[string]any{
						"type": "snapshot",
						"projections": map[string]any{
							"values": map[string]any{
								"permissions": map[string]any{
									"currentValue": "workspace-write",
								},
							},
						},
					},
				})
			}
		case "cancel":
			mock.mu.Lock()
			mock.wsCancelStreams = append(mock.wsCancelStreams, frame.StreamID)
			mock.mu.Unlock()
			select {
			case mock.cancelSeenCh <- frame.StreamID:
			default:
			}
		}
	}
}

func (mock *mockDshServer) latestConn() *websocket.Conn {
	mock.mu.Lock()
	defer mock.mu.Unlock()
	if len(mock.wsConns) == 0 {
		return nil
	}
	return mock.wsConns[len(mock.wsConns)-1]
}

func TestClientV1AuthRPCWriterHeldWorkspaceAndFollowEvents(tester *testing.T) {
	mock := newMockDshServer(tester, false)
	defer mock.close()
	mock.mu.Lock()
	mock.writerHeldID = "sess-held"
	mock.mu.Unlock()

	client, err := NewClient(mock.httpServer.URL, mock.launchToken)
	if err != nil {
		tester.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	if err := client.Authenticate(ctx); err != nil {
		tester.Fatalf("authenticate v1 failed: %v", err)
	}

	listResp, err := client.SessionList(ctx)
	if err != nil {
		tester.Fatalf("session/list failed: %v", err)
	}
	if len(listResp.Items) != 1 || listResp.Items[0].SessionID != "sess-1" {
		tester.Fatalf("unexpected session list response: %+v", listResp)
	}

	_, heldErr := client.SessionPrompt(ctx, "sess-held", "queue", "hello")
	if !IsWriterHeld(heldErr) {
		tester.Fatalf("expected IsWriterHeld error, got %v", heldErr)
	}

	baseline, err := client.WorkspaceFollowBaseline(ctx)
	if err != nil {
		tester.Fatalf("workspace/follow baseline failed: %v", err)
	}
	if len(baseline.Items) != 1 || baseline.Items[0].WorkspaceID != "ws-1" || len(baseline.PinnedSessionIDs) != 1 {
		tester.Fatalf("unexpected workspace baseline: %+v", baseline)
	}
	select {
	case <-mock.cancelSeenCh:
	case <-time.After(2 * time.Second):
		tester.Fatalf("expected cancel frame for workspace/follow stream")
	}

	clientID, err := client.WaitEventsReady(ctx)
	if err != nil || clientID != "cli-mux-1" {
		tester.Fatalf("unexpected events clientId: %q err=%v", clientID, err)
	}

	if err := client.EnsureSessionFollow(ctx, "sess-1"); err != nil {
		tester.Fatalf("ensure session follow failed: %v", err)
	}
	select {
	case opened := <-mock.followOpenedCh:
		if opened != "sess-1" {
			tester.Fatalf("expected sess-1 follow, got %q", opened)
		}
	case <-time.After(2 * time.Second):
		tester.Fatalf("timed out waiting for session/follow open")
	}

	followHeldErr := client.EnsureSessionFollow(ctx, "sess-held")
	if !IsWriterHeld(followHeldErr) {
		tester.Fatalf("expected writer-held error from session/follow, got %v", followHeldErr)
	}
	heldSnap := client.Poll("sess-held", 0)
	if !heldSnap.WriterHeld || heldSnap.State != "external_active" {
		tester.Fatalf("expected external_active writerHeld snapshot, got %+v", heldSnap)
	}

	mock.mu.Lock()
	eventsSID := mock.eventsStreamID
	followSID := mock.followStreams["sess-1"]
	mock.mu.Unlock()
	conn := mock.latestConn()

	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": followSID,
		"value": map[string]any{
			"type": "event",
			"event": map[string]any{
				"type": "turn/start",
				"time": 1780000010000,
				"data": map[string]any{"turn": 1},
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": followSID,
		"value": map[string]any{
			"type": "assistant-stream",
			"frame": map[string]any{
				"type":      "start",
				"attemptId": "att-1",
				"turn":      1,
				"step":      1,
				"time":      1780000010500,
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": followSID,
		"value": map[string]any{
			"type": "assistant-stream",
			"frame": map[string]any{
				"type":      "chunk",
				"attemptId": "att-1",
				"time":      1780000011000,
				"chunk": map[string]any{
					"type":  "reasoning-delta",
					"index": 0,
					"text":  "Thinking...",
				},
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": followSID,
		"value": map[string]any{
			"type": "assistant-stream",
			"frame": map[string]any{
				"type":      "chunk",
				"attemptId": "att-1",
				"time":      1780000011100,
				"chunk": map[string]any{
					"type":           "tool-call-delta",
					"index":          1,
					"id":             "call-99",
					"name":           "bash",
					"argumentsDelta": `{"command":"pwd"}`,
				},
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": followSID,
		"value": map[string]any{
			"type": "assistant-stream",
			"frame": map[string]any{
				"type":      "chunk",
				"attemptId": "att-1",
				"time":      1780000011200,
				"chunk": map[string]any{
					"type":  "text-delta",
					"index": 2,
					"text":  "Hello world",
				},
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": eventsSID,
		"value": map[string]any{
			"kind":    "waterfall",
			"eventId": "evt-app-1",
			"name":    "approval/request",
			"agentId": "sess-1",
			"payload": map[string]any{
				"toolName": "bash",
				"callId":   "call-99",
				"reason":   "Run shell command",
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": eventsSID,
		"value": map[string]any{
			"kind":    "waterfall",
			"eventId": "evt-q-1",
			"name":    "user-questions/request",
			"agentId": "sess-1",
			"payload": map[string]any{
				"questions": []map[string]any{
					{
						"id":       "q1",
						"header":   "Select target",
						"question": "Which build?",
						"options":  []map[string]any{{"label": "Debug"}, {"label": "Release"}},
					},
				},
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": followSID,
		"value": map[string]any{
			"type": "event",
			"event": map[string]any{
				"type": "tool/result",
				"time": 1780000012000,
				"data": map[string]any{
					"turn": 1,
					"message": map[string]any{
						"toolCallId": "call-99",
						"content":    []map[string]any{{"type": "text", "text": "/repo/app"}},
						"isError":    false,
					},
				},
			},
		},
	})
	mock.sendWSFrame(conn, map[string]any{
		"type":     "item",
		"streamId": followSID,
		"value": map[string]any{
			"type": "event",
			"event": map[string]any{
				"type": "turn/end",
				"time": 1780000013000,
				"data": map[string]any{
					"turn":   1,
					"reason": map[string]any{"kind": "completed"},
				},
			},
		},
	})

	deadline := time.Now().Add(3 * time.Second)
	var snap FollowSnapshot
	for time.Now().Before(deadline) {
		snap = client.Poll("sess-1", 0)
		if snap.State == "completed" && len(snap.PendingApprovals) == 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if snap.State != "completed" || len(snap.PendingApprovals) != 2 || snap.PermissionPreset != "workspace-write" {
		tester.Fatalf("unexpected follow snapshot: %+v", snap)
	}

	seenTypes := map[string]bool{}
	for _, evt := range snap.Events {
		seenTypes[evt.Type] = true
	}
	for _, required := range []string{"turn.started", "reasoning.delta", "tool.started", "item.delta", "approval.requested", "tool.completed", "turn.completed"} {
		if !seenTypes[required] {
			tester.Fatalf("expected event type %q in follow events, got %+v", required, seenTypes)
		}
	}

	nextSnap := client.Poll("sess-1", snap.Cursor)
	if len(nextSnap.Events) != 0 || nextSnap.Cursor != snap.Cursor {
		tester.Fatalf("expected empty incremental poll after cursor %d, got %+v", snap.Cursor, nextSnap)
	}

	if err := client.RespondApproval(ctx, "sess-1", "evt-app-1", "allowed-once", nil); err != nil {
		tester.Fatalf("respond approval failed: %v", err)
	}
	if err := client.RespondApproval(ctx, "sess-1", "evt-q-1", "submit", []QuestionAnswer{{ID: "q1", Selected: []string{"Release"}}}); err != nil {
		tester.Fatalf("respond user question failed: %v", err)
	}

	mock.mu.Lock()
	resultCount := len(mock.eventsResults)
	originViolated := mock.originViolated
	firstResult := mock.eventsResults[0]
	secondResult := mock.eventsResults[1]
	mock.mu.Unlock()
	if originViolated {
		tester.Fatalf("client sent forbidden Origin header")
	}
	if resultCount != 2 {
		tester.Fatalf("expected 2 $events/result calls, got %d", resultCount)
	}
	if firstResult["eventId"] != "evt-app-1" || secondResult["eventId"] != "evt-q-1" {
		tester.Fatalf("unexpected $events/result payloads: %+v / %+v", firstResult, secondResult)
	}
	if remaining := client.PendingApprovalsForSession("sess-1"); len(remaining) != 0 {
		tester.Fatalf("expected 0 pending approvals after responses, got %+v", remaining)
	}
}

func TestClientV2ConnectAuthFallbackAndReconnectReauth(tester *testing.T) {
	mock := newMockDshServer(tester, true)
	defer mock.close()

	client, err := NewClient(mock.httpServer.URL, mock.launchToken)
	if err != nil {
		tester.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	if err := client.Authenticate(ctx); err != nil {
		tester.Fatalf("v2 fallback authenticate failed: %v", err)
	}
	if err := client.ConnectMux(ctx); err != nil {
		tester.Fatalf("connect mux failed: %v", err)
	}
	firstClientID, err := client.WaitEventsReady(ctx)
	if err != nil || firstClientID == "" {
		tester.Fatalf("wait events ready failed: id=%q err=%v", firstClientID, err)
	}

	mock.mu.Lock()
	prevEventsSeq := mock.eventsClientSeq
	prevEventsSID := mock.eventsStreamID
	mock.mu.Unlock()
	firstConn := mock.latestConn()
	if firstConn == nil {
		tester.Fatalf("expected active websocket connection")
	}
	_ = firstConn.Close()

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		mock.mu.Lock()
		hits := mock.connectAuthHits
		connCount := len(mock.wsConns)
		eventsSeq := mock.eventsClientSeq
		eventsSID := mock.eventsStreamID
		mock.mu.Unlock()
		if hits >= 2 && connCount >= 2 && eventsSeq > prevEventsSeq && eventsSID != "" && eventsSID != prevEventsSID {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}

	mock.mu.Lock()
	hits := mock.connectAuthHits
	connCount := len(mock.wsConns)
	originViolated := mock.originViolated
	eventsSeq := mock.eventsClientSeq
	eventsSID := mock.eventsStreamID
	mock.mu.Unlock()
	if originViolated {
		tester.Fatalf("client sent forbidden Origin header during v2 auth/reconnect")
	}
	if hits < 2 || connCount < 2 || eventsSeq <= prevEventsSeq || eventsSID == "" || eventsSID == prevEventsSID {
		tester.Fatalf("expected v2 re-authentication, reconnect, and fresh $events stream, got connectAuthHits=%d wsConns=%d eventsSeq=%d eventsSID=%q", hits, connCount, eventsSeq, eventsSID)
	}

	nextClientID, err := client.WaitEventsReady(ctx)
	if err != nil || nextClientID == "" || nextClientID == firstClientID {
		tester.Fatalf("expected new $events clientId after reconnect, got prev=%q next=%q err=%v", firstClientID, nextClientID, err)
	}

	mock.sendWSFrame(mock.latestConn(), map[string]any{
		"type":     "item",
		"streamId": eventsSID,
		"value": map[string]any{
			"kind":    "waterfall",
			"eventId": "evt-q-cancel",
			"name":    "user-questions/request",
			"agentId": "sess-2",
			"payload": map[string]any{
				"questions": []map[string]any{
					{"id": "q2", "question": "Proceed?"},
				},
			},
		},
	})

	cancelDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(cancelDeadline) {
		if len(client.PendingApprovalsForSession("sess-2")) == 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := client.RespondApproval(ctx, "sess-2", "evt-q-cancel", "cancelled", nil); err != nil {
		tester.Fatalf("cancel user question failed: %v", err)
	}
	mock.mu.Lock()
	lastResult := mock.eventsResults[len(mock.eventsResults)-1]
	mock.mu.Unlock()
	outcome, _ := lastResult["outcome"].(map[string]any)
	if outcome["kind"] != "rejected" {
		tester.Fatalf("expected rejected outcome on cancelled user-questions, got %+v", outcome)
	}
}

func TestAttachMuxConnCleansUpWhenEventsOpenFailsAndAllowsRedial(tester *testing.T) {
	mock := newMockDshServer(tester, false)
	defer mock.close()

	client, err := NewClient(mock.httpServer.URL, mock.launchToken)
	if err != nil {
		tester.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Authenticate(ctx); err != nil {
		tester.Fatalf("authenticate: %v", err)
	}
	cookie, _, err := client.currentCookie(ctx)
	if err != nil {
		tester.Fatalf("cookie: %v", err)
	}
	wsURL := strings.Replace(mock.httpServer.URL, "http://", "ws://", 1) + "/api/remote.mux"
	headers := http.Header{}
	headers.Set("Cookie", cookie)
	dialer := websocket.Dialer{Proxy: nil, HandshakeTimeout: 5 * time.Second}
	rawConn, resp, dialErr := dialer.DialContext(ctx, wsURL, headers)
	drainAndCloseResponseBody(resp)
	if dialErr != nil {
		tester.Fatalf("dial raw ws: %v", dialErr)
	}
	_ = rawConn.Close()

	if attachErr := client.attachMuxConn(rawConn); attachErr == nil {
		tester.Fatalf("expected attachMuxConn to fail when $events open fails on closed conn")
	}

	client.muxMu.Lock()
	attachedConn := client.wsConn
	eventsSID := client.eventsStreamID
	eventsCID := client.eventsClientID
	client.muxMu.Unlock()
	if attachedConn != nil || eventsSID != "" || eventsCID != "" {
		tester.Fatalf("expected failed attachMuxConn to clear mux state, got conn=%v sid=%q cid=%q", attachedConn, eventsSID, eventsCID)
	}

	if err := client.ConnectMux(ctx); err != nil {
		tester.Fatalf("expected ConnectMux to cleanly redial after failed events open, got %v", err)
	}
	clientID, err := client.WaitEventsReady(ctx)
	if err != nil || clientID == "" {
		tester.Fatalf("expected WaitEventsReady after redial, got id=%q err=%v", clientID, err)
	}
}

func TestMuxDisconnectReplacesEventsReadyChAndPurgesStalePending(tester *testing.T) {
	mock := newMockDshServer(tester, false)
	defer mock.close()

	client, err := NewClient(mock.httpServer.URL, mock.launchToken)
	if err != nil {
		tester.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	if err := client.ConnectMux(ctx); err != nil {
		tester.Fatalf("connect mux: %v", err)
	}
	firstClientID, err := client.WaitEventsReady(ctx)
	if err != nil || firstClientID != "cli-mux-1" {
		tester.Fatalf("unexpected first events clientId=%q err=%v", firstClientID, err)
	}

	mock.mu.Lock()
	eventsSID := mock.eventsStreamID
	mock.mu.Unlock()
	mock.sendWSFrame(mock.latestConn(), map[string]any{
		"type":     "item",
		"streamId": eventsSID,
		"value": map[string]any{
			"kind":    "waterfall",
			"eventId": "evt-stale-disconnect",
			"name":    "approval/request",
			"agentId": "sess-stale",
			"payload": map[string]any{
				"toolName": "bash",
				"callId":   "call-stale",
				"reason":   "Pending before disconnect",
			},
		},
	})

	waitPendingDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(waitPendingDeadline) {
		if len(client.PendingApprovalsForSession("sess-stale")) == 1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !client.HasActiveWork() {
		tester.Fatalf("expected HasActiveWork to be true while pending approval exists")
	}

	readyGate := make(chan struct{})
	mock.mu.Lock()
	mock.eventsReadyGate = readyGate
	mock.mu.Unlock()

	_ = mock.latestConn().Close()

	purgeDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(purgeDeadline) {
		if len(client.PendingApprovalsForSession("sess-stale")) == 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if remaining := client.PendingApprovalsForSession("sess-stale"); len(remaining) != 0 {
		tester.Fatalf("expected stale pending approvals to be purged on disconnect, got %+v", remaining)
	}
	if client.HasActiveWork() {
		tester.Fatalf("expected HasActiveWork to become false after stale pending purge so idle reaper is unblocked")
	}
	snap := client.Poll("sess-stale", 0)
	sawResolved := false
	for _, evt := range snap.Events {
		if evt.Type == "approval.resolved" && evt.ItemID == "evt-stale-disconnect" {
			sawResolved = true
			break
		}
	}
	if !sawResolved {
		tester.Fatalf("expected approval.resolved event for purged approval, got %+v", snap.Events)
	}
	if respErr := client.RespondApproval(ctx, "sess-stale", "evt-stale-disconnect", "allowed-once", nil); respErr == nil {
		tester.Fatalf("expected RespondApproval on purged dead-generation approval to fail")
	}

	waitResultCh := make(chan string, 1)
	waitErrCh := make(chan error, 1)
	go func() {
		id, waitErr := client.WaitEventsReady(ctx)
		if waitErr != nil {
			waitErrCh <- waitErr
			return
		}
		waitResultCh <- id
	}()

	select {
	case earlyID := <-waitResultCh:
		tester.Fatalf("WaitEventsReady returned early before new ready frame: %q", earlyID)
	case earlyErr := <-waitErrCh:
		tester.Fatalf("WaitEventsReady errored early instead of waiting for reconnect ready: %v", earlyErr)
	case <-time.After(250 * time.Millisecond):
	}

	close(readyGate)

	select {
	case nextClientID := <-waitResultCh:
		if nextClientID != "cli-mux-2" {
			tester.Fatalf("expected new generation clientId cli-mux-2, got %q", nextClientID)
		}
	case waitErr := <-waitErrCh:
		tester.Fatalf("WaitEventsReady failed after reconnect: %v", waitErr)
	case <-time.After(4 * time.Second):
		tester.Fatalf("timed out waiting for new events ready clientId")
	}
}

type trackingReadCloser struct {
	reader  *bytes.Reader
	readCnt int
	closed  bool
}

func (tracker *trackingReadCloser) Read(dst []byte) (int, error) {
	count, err := tracker.reader.Read(dst)
	tracker.readCnt += count
	return count, err
}

func (tracker *trackingReadCloser) Close() error {
	tracker.closed = true
	return nil
}

func TestMuxHandshakeDrainsAndClosesHTTPResponseBodies(tester *testing.T) {
	body := &trackingReadCloser{reader: bytes.NewReader([]byte("unauthorized response body"))}
	drainAndCloseResponseBody(&http.Response{Body: body})
	if !body.closed || body.readCnt != len("unauthorized response body") {
		tester.Fatalf("expected response body to be drained and closed, read=%d closed=%v", body.readCnt, body.closed)
	}

	var mu sync.Mutex
	muxAttempts := 0
	authAttempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/":
			mu.Lock()
			authAttempts++
			mu.Unlock()
			writer.Header().Add("Set-Cookie", "dsh-auth-local=v1.cookie-retry; Path=/; HttpOnly")
			writer.Header().Set("Location", "/")
			writer.WriteHeader(http.StatusSeeOther)
		case "/api/remote.mux":
			mu.Lock()
			muxAttempts++
			attempt := muxAttempts
			mu.Unlock()
			if attempt == 1 {
				http.Error(writer, "stale cookie", http.StatusUnauthorized)
				return
			}
			http.Error(writer, "still unavailable", http.StatusServiceUnavailable)
		default:
			http.NotFound(writer, req)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "tok-handshake")
	if err != nil {
		tester.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if dialErr := client.dialAndAttachMux(ctx, "dsh-auth-local=v1.expired"); dialErr == nil {
		tester.Fatalf("expected failed websocket handshake to return error")
	}

	mu.Lock()
	gotMuxAttempts := muxAttempts
	gotAuthAttempts := authAttempts
	mu.Unlock()
	if gotMuxAttempts != 2 || gotAuthAttempts != 1 {
		tester.Fatalf("expected initial 401 + reauth + retry dial, got muxAttempts=%d authAttempts=%d", gotMuxAttempts, gotAuthAttempts)
	}
}

func TestEnsureSessionFollowAndReopenDeduplicateStreams(tester *testing.T) {
	mock := newMockDshServer(tester, false)
	defer mock.close()

	snapGate := make(chan struct{})
	mock.mu.Lock()
	mock.followSnapGate = snapGate
	mock.mu.Unlock()

	client, err := NewClient(mock.httpServer.URL, mock.launchToken)
	if err != nil {
		tester.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if err := client.ConnectMux(ctx); err != nil {
		tester.Fatalf("connect mux: %v", err)
	}

	const callers = 8
	var wg sync.WaitGroup
	errCh := make(chan error, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errCh <- client.EnsureSessionFollow(ctx, "sess-concurrent")
		}()
	}

	select {
	case opened := <-mock.followOpenedCh:
		if opened != "sess-concurrent" {
			tester.Fatalf("unexpected follow opened: %q", opened)
		}
	case <-time.After(2 * time.Second):
		tester.Fatalf("timed out waiting for single follow open")
	}

	time.Sleep(80 * time.Millisecond)
	client.reopenActiveFollowStreams()
	close(snapGate)

	wg.Wait()
	close(errCh)
	for callErr := range errCh {
		if callErr != nil {
			tester.Fatalf("concurrent EnsureSessionFollow returned error: %v", callErr)
		}
	}

	client.reopenActiveFollowStreams()
	time.Sleep(80 * time.Millisecond)

	mock.mu.Lock()
	openCount := mock.followOpenCount["sess-concurrent"]
	firstStreamID := mock.followStreams["sess-concurrent"]
	mock.mu.Unlock()
	if openCount != 1 {
		tester.Fatalf("expected exactly 1 session/follow open across concurrent EnsureSessionFollow + reopenActiveFollowStreams, got %d", openCount)
	}

	client.MarkWriterHeld("sess-concurrent", "external writer")
	if err := client.EnsureSessionFollow(ctx, "sess-concurrent"); err != nil {
		tester.Fatalf("expected retry EnsureSessionFollow after writerHeld to succeed, got %v", err)
	}
	select {
	case cancelledID := <-mock.cancelSeenCh:
		if cancelledID != firstStreamID {
			tester.Fatalf("expected stale follow stream %q to be cancelled before replacement, got %q", firstStreamID, cancelledID)
		}
	case <-time.After(2 * time.Second):
		tester.Fatalf("expected stale follow stream cancel frame on replacement")
	}
}

func buildFakeDshBinary(tester *testing.T, source string) string {
	tester.Helper()
	tmpDir := tester.TempDir()
	srcPath := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(srcPath, []byte(source), 0o600); err != nil {
		tester.Fatalf("write fake dsh source: %v", err)
	}
	binName := "fake-dsh"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(tmpDir, binName)
	cmd := exec.Command("go", "build", "-o", binPath, srcPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		tester.Fatalf("build fake dsh binary failed: %v\n%s", err, string(out))
	}
	return binPath
}

func TestManagerSpawnCapturesFullStderrAndTerminatesCleanlyWithoutPipeRace(tester *testing.T) {
	failBin := buildFakeDshBinary(tester, `package main
import (
	"fmt"
	"os"
)
func main() {
	for idx := 0; idx < 40; idx++ {
		fmt.Fprintf(os.Stderr, "startup-diag-line-%02d\n", idx)
	}
	fmt.Fprintln(os.Stderr, "FATAL_STDERR_TAIL_MARKER")
	os.Exit(2)
}
`)
	failMgr := NewManager(func(ctx context.Context) (string, error) {
		return failBin, nil
	}, discovery.EnvSnapshot{})
	defer failMgr.Close()

	failCtx, failCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer failCancel()
	_, acqErr := failMgr.Acquire(failCtx, tester.TempDir())
	if acqErr == nil {
		tester.Fatalf("expected Acquire to fail when fake dsh exits before banner")
	}
	if !strings.Contains(acqErr.Error(), "FATAL_STDERR_TAIL_MARKER") {
		tester.Fatalf("expected complete stderr tail in startup failure error, got %q", acqErr.Error())
	}

	mock := newMockDshServer(tester, false)
	defer mock.close()
	liveBin := buildFakeDshBinary(tester, fmt.Sprintf(`package main
import (
	"fmt"
	"os"
	"time"
)
func main() {
	fmt.Println("dsh web: %s/?token=%s")
	for idx := 0; idx < 10; idx++ {
		fmt.Fprintf(os.Stdout, "stdout-noise-%%d\n", idx)
		fmt.Fprintf(os.Stderr, "stderr-noise-%%d\n", idx)
		time.Sleep(15 * time.Millisecond)
	}
	time.Sleep(30 * time.Second)
}
`, mock.httpServer.URL, mock.launchToken))

	liveMgr := NewManager(func(ctx context.Context) (string, error) {
		return liveBin, nil
	}, discovery.EnvSnapshot{})

	liveCtx, liveCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer liveCancel()
	client, err := liveMgr.Acquire(liveCtx, tester.TempDir())
	if err != nil {
		tester.Fatalf("expected Acquire to succeed with banner helper, got %v", err)
	}
	if _, err := client.SessionList(liveCtx); err != nil {
		tester.Fatalf("session/list on managed client failed: %v", err)
	}
	if err := liveMgr.Close(); err != nil {
		tester.Fatalf("manager close failed: %v", err)
	}
}
