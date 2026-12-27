package dshweb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type rpcRequestEnvelope struct {
	Type    string            `json:"type"`
	RPCID   string            `json:"rpcId"`
	Method  string            `json:"method"`
	Payload rpcPayloadWrapper `json:"payload"`
}

type rpcPayloadWrapper struct {
	Args any `json:"args"`
}

type rpcResponseEnvelope struct {
	Type   string `json:"type"`
	RPCID  string `json:"rpcId"`
	Result struct {
		OK    bool            `json:"ok"`
		Value json.RawMessage `json:"value"`
		Error *RPCError       `json:"error"`
	} `json:"result"`
}

type Client struct {
	baseURL     string
	hostHeader  string
	launchToken string
	httpClient  *http.Client
	rpcSeq      atomic.Int64

	authMu        sync.Mutex
	cookieHeader  string
	cookieVersion int

	lifeCtx    context.Context
	lifeCancel context.CancelFunc

	muxMu          sync.Mutex
	wsConn         *websocket.Conn
	writeMu        sync.Mutex
	streams        map[string]*muxStream
	streamSeq      atomic.Int64
	eventsStreamID string
	eventsClientID string
	eventsReadyCh  chan struct{}
	reconnecting   bool
	closed         bool

	pendingMu sync.Mutex
	pending   map[string]PendingInteraction

	followMu sync.Mutex
	follows  map[string]*sessionFollowState
}

func NewClient(baseURL string, launchToken string) (*Client, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("invalid dsh web base URL")
	}
	normalized := parsed.Scheme + "://" + parsed.Host
	transport := &http.Transport{
		Proxy:                 nil,
		MaxIdleConns:          16,
		IdleConnTimeout:       60 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}
	httpClient := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	lifeCtx, lifeCancel := context.WithCancel(context.Background())
	return &Client{
		baseURL:       normalized,
		hostHeader:    parsed.Host,
		launchToken:   launchToken,
		httpClient:    httpClient,
		lifeCtx:       lifeCtx,
		lifeCancel:    lifeCancel,
		streams:       map[string]*muxStream{},
		eventsReadyCh: make(chan struct{}),
		pending:       map[string]PendingInteraction{},
		follows:       map[string]*sessionFollowState{},
	}, nil
}

func (client *Client) BaseURL() string {
	return client.baseURL
}

func (client *Client) Close() error {
	client.muxMu.Lock()
	if client.closed {
		client.muxMu.Unlock()
		return nil
	}
	client.closed = true
	conn := client.wsConn
	client.wsConn = nil
	client.resetEventsReadyLocked()
	streams := client.streams
	client.streams = map[string]*muxStream{}
	client.muxMu.Unlock()

	client.clearPendingApprovals(false)
	client.lifeCancel()
	if conn != nil {
		_ = conn.Close()
	}
	for _, stream := range streams {
		stream.closeWithError(errors.New("dsh web client closed"))
	}
	if transport, ok := client.httpClient.Transport.(*http.Transport); ok && transport != nil {
		transport.CloseIdleConnections()
	}
	return nil
}

func (client *Client) Authenticate(ctx context.Context) error {
	client.authMu.Lock()
	defer client.authMu.Unlock()
	if err := client.exchangeRootTokenLocked(ctx); err == nil {
		return nil
	}
	if err := client.exchangeConnectTokenLocked(ctx); err == nil {
		return nil
	}
	return errors.New("dsh web authentication exchange failed")
}

func (client *Client) reauthenticateForV2(ctx context.Context) error {
	client.authMu.Lock()
	defer client.authMu.Unlock()
	if err := client.exchangeConnectTokenLocked(ctx); err != nil {
		return errors.New("dsh web v2 re-authentication failed")
	}
	return nil
}

func (client *Client) currentCookie(ctx context.Context) (string, int, error) {
	client.authMu.Lock()
	cookie := client.cookieHeader
	version := client.cookieVersion
	client.authMu.Unlock()
	if cookie != "" {
		return cookie, version, nil
	}
	if err := client.Authenticate(ctx); err != nil {
		return "", 0, err
	}
	client.authMu.Lock()
	cookie = client.cookieHeader
	version = client.cookieVersion
	client.authMu.Unlock()
	return cookie, version, nil
}

func (client *Client) exchangeRootTokenLocked(ctx context.Context) error {
	targetURL := client.baseURL + "/?token=" + url.QueryEscape(client.launchToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return errors.New("build auth request failed")
	}
	req.Host = client.hostHeader
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return errors.New("auth request failed")
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusSeeOther && resp.StatusCode != http.StatusFound {
		return fmt.Errorf("unexpected auth status %d", resp.StatusCode)
	}
	cookieHeader, version, ok := extractAuthCookie(resp.Header.Values("Set-Cookie"))
	if !ok {
		return errors.New("auth cookie missing")
	}
	client.cookieHeader = cookieHeader
	client.cookieVersion = version
	return nil
}

func (client *Client) exchangeConnectTokenLocked(ctx context.Context) error {
	targetURL := client.baseURL + "/connect?token=" + url.QueryEscape(client.launchToken) + "&interactions=answer"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return errors.New("build connect auth request failed")
	}
	req.Host = client.hostHeader
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return errors.New("connect auth request failed")
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusSeeOther {
		return fmt.Errorf("unexpected connect auth status %d", resp.StatusCode)
	}
	cookieHeader, _, ok := extractAuthCookie(resp.Header.Values("Set-Cookie"))
	if !ok {
		return errors.New("connect auth cookie missing")
	}
	client.cookieHeader = cookieHeader
	client.cookieVersion = 2
	return nil
}

func extractAuthCookie(setCookieHeaders []string) (string, int, bool) {
	for _, rawHeader := range setCookieHeaders {
		firstPart := strings.TrimSpace(strings.Split(rawHeader, ";")[0])
		eqIdx := strings.IndexByte(firstPart, '=')
		if eqIdx <= 0 {
			continue
		}
		name := strings.TrimSpace(firstPart[:eqIdx])
		val := strings.TrimSpace(firstPart[eqIdx+1:])
		if !strings.HasPrefix(name, "dsh-auth-") || val == "" {
			continue
		}
		version := 1
		if strings.HasPrefix(val, "v2.") {
			version = 2
		}
		return name + "=" + val, version, true
	}
	return "", 0, false
}

func (client *Client) Call(ctx context.Context, method string, args any, out any) error {
	if args == nil {
		args = map[string]any{}
	}
	cookie, _, err := client.currentCookie(ctx)
	if err != nil {
		return err
	}
	statusCode, rpcErr := client.callOnce(ctx, method, args, cookie, out)
	if statusCode == http.StatusUnauthorized {
		if authErr := client.Authenticate(ctx); authErr != nil {
			return authErr
		}
		cookie, _, err = client.currentCookie(ctx)
		if err != nil {
			return err
		}
		_, rpcErr = client.callOnce(ctx, method, args, cookie, out)
	}
	return rpcErr
}

func (client *Client) callOnce(ctx context.Context, method string, args any, cookie string, out any) (int, error) {
	rpcID := fmt.Sprintf("rpc-%d", client.rpcSeq.Add(1))
	payloadBytes, err := json.Marshal(rpcRequestEnvelope{
		Type:    "client-request",
		RPCID:   rpcID,
		Method:  method,
		Payload: rpcPayloadWrapper{Args: args},
	})
	if err != nil {
		return 0, fmt.Errorf("encode rpc %s: %w", method, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+"/api/"+method, bytes.NewReader(payloadBytes))
	if err != nil {
		return 0, fmt.Errorf("build rpc %s: %w", method, err)
	}
	req.Host = client.hostHeader
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", cookie)

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("dsh web rpc %s failed", method)
	}
	defer resp.Body.Close()

	bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if readErr != nil {
		return resp.StatusCode, fmt.Errorf("read dsh web rpc %s response failed", method)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return resp.StatusCode, errors.New("dsh web unauthorized")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var envelope rpcResponseEnvelope
		if json.Unmarshal(bodyBytes, &envelope) == nil && envelope.Result.Error != nil {
			return resp.StatusCode, envelope.Result.Error
		}
		return resp.StatusCode, fmt.Errorf("dsh web rpc %s returned HTTP %d", method, resp.StatusCode)
	}

	var envelope rpcResponseEnvelope
	if err := json.Unmarshal(bodyBytes, &envelope); err != nil {
		return resp.StatusCode, fmt.Errorf("decode dsh web rpc %s envelope failed", method)
	}
	if !envelope.Result.OK {
		if envelope.Result.Error != nil {
			return resp.StatusCode, envelope.Result.Error
		}
		return resp.StatusCode, &RPCError{Code: "rpc/failed", Message: "rpc call returned not ok"}
	}
	if out != nil {
		trimmed := bytes.TrimSpace(envelope.Result.Value)
		if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
			if err := json.Unmarshal(trimmed, out); err != nil {
				return resp.StatusCode, fmt.Errorf("decode dsh web rpc %s value failed", method)
			}
		}
	}
	return resp.StatusCode, nil
}

func (client *Client) SessionList(ctx context.Context) (SessionListResponse, error) {
	var out SessionListResponse
	err := client.Call(ctx, "session/list", map[string]any{"_request": map[string]any{}}, &out)
	return out, err
}

func (client *Client) SessionCreate(ctx context.Context, cwd string, workspaceID string) (SessionCreateResponse, error) {
	reqBody := map[string]any{}
	if strings.TrimSpace(workspaceID) != "" {
		reqBody["workspaceId"] = strings.TrimSpace(workspaceID)
	} else if strings.TrimSpace(cwd) != "" {
		reqBody["cwd"] = strings.TrimSpace(cwd)
	}
	var out SessionCreateResponse
	err := client.Call(ctx, "session/create", map[string]any{"request": reqBody}, &out)
	return out, err
}

func (client *Client) SessionPrompt(ctx context.Context, sessionID string, mode string, prompt string) (SessionPromptResponse, error) {
	reqBody := map[string]any{
		"requestId": uuid.NewString(),
		"sessionId": sessionID,
		"mode":      mode,
		"content": []map[string]any{
			{"type": "text", "text": prompt},
		},
	}
	var out SessionPromptResponse
	err := client.Call(ctx, "session/prompt", map[string]any{"request": reqBody}, &out)
	return out, err
}

func (client *Client) SessionCancel(ctx context.Context, sessionID string) (SessionCancelResponse, error) {
	var out SessionCancelResponse
	err := client.Call(ctx, "session/cancel", map[string]any{"request": map[string]any{"sessionId": sessionID}}, &out)
	return out, err
}

func (client *Client) SessionRename(ctx context.Context, sessionID string, title string) (SessionRenameResponse, error) {
	var out SessionRenameResponse
	err := client.Call(ctx, "session/rename", map[string]any{"request": map[string]any{"sessionId": sessionID, "title": title}}, &out)
	return out, err
}

func (client *Client) SessionFork(ctx context.Context, sessionID string) (SessionForkResponse, error) {
	var out SessionForkResponse
	err := client.Call(ctx, "session/fork", map[string]any{"request": map[string]any{"sessionId": sessionID}}, &out)
	return out, err
}

func (client *Client) SessionSelectModel(ctx context.Context, sessionID string, provider string, model string, reasoningEffort string) (SessionSelectModelResponse, error) {
	reqBody := map[string]any{
		"sessionId": sessionID,
		"provider":  provider,
		"model":     model,
	}
	if strings.TrimSpace(reasoningEffort) != "" {
		reqBody["reasoningEffort"] = strings.TrimSpace(reasoningEffort)
	}
	var out SessionSelectModelResponse
	err := client.Call(ctx, "session/selectModel", map[string]any{"request": reqBody}, &out)
	return out, err
}

func (client *Client) SessionModelCatalog(ctx context.Context) (ModelCatalogResponse, error) {
	var out ModelCatalogResponse
	err := client.Call(ctx, "session/modelCatalog", map[string]any{}, &out)
	return out, err
}

func (client *Client) SessionState(ctx context.Context, sessionID string) (SessionStateResponse, error) {
	var out SessionStateResponse
	err := client.Call(ctx, "session/state", map[string]any{"request": map[string]any{"sessionId": sessionID}}, &out)
	return out, err
}

func (client *Client) SessionEvents(ctx context.Context, sessionID string, maxMessages int) (SessionEventsResponse, error) {
	reqBody := map[string]any{
		"address": map[string]any{
			"kind":      "session",
			"sessionId": sessionID,
		},
	}
	if maxMessages > 0 {
		reqBody["maxMessages"] = maxMessages
	}
	var out SessionEventsResponse
	err := client.Call(ctx, "session/events", map[string]any{"request": reqBody}, &out)
	return out, err
}

func (client *Client) PermissionPresetsCatalog(ctx context.Context) (PermissionPresetsCatalogResponse, error) {
	var out PermissionPresetsCatalogResponse
	err := client.Call(ctx, "permissionPresets/catalog", map[string]any{}, &out)
	return out, err
}

func (client *Client) PermissionPresetsSet(ctx context.Context, sessionID string, preset string) error {
	return client.Call(ctx, "permissionPresets/set", map[string]any{
		"request": map[string]any{
			"sessionId": sessionID,
			"preset":    preset,
		},
	}, nil)
}

func (client *Client) WorkspaceArchiveSession(ctx context.Context, sessionID string) error {
	return client.Call(ctx, "workspace/archiveSession", map[string]any{"request": map[string]any{"sessionId": sessionID}}, nil)
}

func (client *Client) WorkspaceUnarchiveSession(ctx context.Context, sessionID string) error {
	return client.Call(ctx, "workspace/unarchiveSession", map[string]any{"request": map[string]any{"sessionId": sessionID}}, nil)
}

func (client *Client) WorkspacePinSession(ctx context.Context, sessionID string) error {
	return client.Call(ctx, "workspace/pinSession", map[string]any{"request": map[string]any{"sessionId": sessionID}}, nil)
}

func (client *Client) WorkspaceUnpinSession(ctx context.Context, sessionID string) error {
	return client.Call(ctx, "workspace/unpinSession", map[string]any{"request": map[string]any{"sessionId": sessionID}}, nil)
}

func (client *Client) AccountGetState(ctx context.Context) (AccountStateResponse, error) {
	var out AccountStateResponse
	err := client.Call(ctx, "account/getState", map[string]any{}, &out)
	return out, err
}

func (client *Client) AccountGetProfile(ctx context.Context) (*AccountProfileResponse, error) {
	var raw json.RawMessage
	err := client.Call(ctx, "account/getProfile", map[string]any{"client": DefaultClientMetadata()}, &raw)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var out AccountProfileResponse
	if unmarshalErr := json.Unmarshal(trimmed, &out); unmarshalErr != nil {
		return nil, unmarshalErr
	}
	return &out, nil
}

func (client *Client) AccountGetBalance(ctx context.Context) (*AccountBalanceResponse, error) {
	var raw json.RawMessage
	err := client.Call(ctx, "account/getBalance", map[string]any{"client": DefaultClientMetadata()}, &raw)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var out AccountBalanceResponse
	if unmarshalErr := json.Unmarshal(trimmed, &out); unmarshalErr != nil {
		return nil, unmarshalErr
	}
	return &out, nil
}

func (client *Client) AccountStartSignIn(ctx context.Context) (AccountStateResponse, error) {
	var out AccountStateResponse
	err := client.Call(ctx, "account/startSignIn", map[string]any{
		"client":         DefaultClientMetadata(),
		"callbackOrigin": client.baseURL,
		"loginSource":    "web",
	}, &out)
	return out, err
}

func (client *Client) AccountCancelSignIn(ctx context.Context, attemptID string) (AccountStateResponse, error) {
	var out AccountStateResponse
	err := client.Call(ctx, "account/cancelSignIn", map[string]any{"attemptId": attemptID}, &out)
	return out, err
}

func (client *Client) EventsResult(ctx context.Context, clientID string, eventID string, outcome any) error {
	return client.Call(ctx, "$events/result", map[string]any{
		"clientId": clientID,
		"eventId":  eventID,
		"outcome":  outcome,
	}, nil)
}
