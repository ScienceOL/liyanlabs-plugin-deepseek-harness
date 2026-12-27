package dshweb

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type RPCError struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Details json.RawMessage `json:"details,omitempty"`
}

func (rpcErr *RPCError) Error() string {
	if rpcErr == nil {
		return ""
	}
	code := strings.TrimSpace(rpcErr.Code)
	msg := strings.TrimSpace(rpcErr.Message)
	if code != "" && msg != "" {
		return fmt.Sprintf("%s: %s", code, msg)
	}
	if msg != "" {
		return msg
	}
	if code != "" {
		return code
	}
	return "dsh web rpc error"
}

func IsWriterHeld(err error) bool {
	var rpcErr *RPCError
	return errors.As(err, &rpcErr) && rpcErr.Code == "session/writer-held"
}

type AccountClientMetadata struct {
	Version               string `json:"version"`
	Locale                string `json:"locale"`
	TimezoneOffsetSeconds int    `json:"timezoneOffsetSeconds"`
}

func DefaultClientMetadata() AccountClientMetadata {
	_, offset := time.Now().Zone()
	return AccountClientMetadata{
		Version:               "1.0.1",
		Locale:                "en",
		TimezoneOffsetSeconds: offset,
	}
}

type SessionSummaryWire struct {
	AgentAvailable  bool   `json:"agentAvailable"`
	FormatStatus    string `json:"formatStatus,omitempty"`
	SessionID       string `json:"sessionId"`
	UpdatedAt       int64  `json:"updatedAt"`
	Running         bool   `json:"running"`
	Blank           bool   `json:"blank"`
	ParentSessionID string `json:"parentSessionId,omitempty"`
	Origin          string `json:"origin,omitempty"`
	Cwd             string `json:"cwd,omitempty"`
}

type SessionListResponse struct {
	Items []SessionSummaryWire `json:"items"`
}

type SessionCreateResponse struct {
	SessionID   string `json:"sessionId"`
	AgentPreset string `json:"agentPreset,omitempty"`
}

type SessionPromptResponse struct {
	Accepted bool `json:"accepted"`
}

type SessionCancelResponse struct {
	Accepted bool `json:"accepted"`
}

type SessionRenameResponse struct {
	Title string `json:"title"`
	Seq   int64  `json:"seq"`
}

type SessionForkResponse struct {
	SessionID string `json:"sessionId"`
}

type ModelSelectionWire struct {
	Provider        string `json:"provider"`
	Model           string `json:"model"`
	ReasoningEffort string `json:"reasoningEffort,omitempty"`
}

type SessionSelectModelResponse struct {
	Selected ModelSelectionWire `json:"selected"`
}

type ModelReasoningEffortWire struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type ModelReasoningWire struct {
	Efforts       []ModelReasoningEffortWire `json:"efforts"`
	DefaultEffort string                     `json:"defaultEffort,omitempty"`
}

type ModelCatalogModelWire struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	Reasoning   *ModelReasoningWire `json:"reasoning,omitempty"`
}

type ModelProviderGroupWire struct {
	ID     string                  `json:"id"`
	Name   string                  `json:"name"`
	Models []ModelCatalogModelWire `json:"models"`
}

type ModelCatalogResponse struct {
	Default           ModelSelectionWire       `json:"default"`
	RoutableProviders []string                 `json:"routableProviders"`
	Groups            []ModelProviderGroupWire `json:"groups"`
}

type SessionStateResponse struct {
	Cursor       int64    `json:"cursor"`
	Active       bool     `json:"active"`
	Running      bool     `json:"running"`
	PendingInput []string `json:"pendingInput"`
}

type SessionEventsResponse struct {
	Cursor  int64             `json:"cursor"`
	HasMore bool              `json:"hasMore"`
	Records []json.RawMessage `json:"records"`
}

type PermissionPresetOptionWire struct {
	Value       string `json:"value"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type PermissionPresetsCatalogResponse struct {
	Options       []PermissionPresetOptionWire `json:"options"`
	DefaultPreset string                       `json:"defaultPreset"`
}

type WorkspaceViewWire struct {
	WorkspaceID string   `json:"workspaceId"`
	Path        string   `json:"path"`
	Title       string   `json:"title"`
	SessionIDs  []string `json:"sessionIds"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
}

type WorkspaceBaselineWire struct {
	Items              []WorkspaceViewWire `json:"items"`
	ArchivedSessionIDs []string            `json:"archivedSessionIds"`
	PinnedSessionIDs   []string            `json:"pinnedSessionIds"`
}

type AccountLinksWire struct {
	UsageURL string `json:"usageUrl"`
	TopUpURL string `json:"topUpUrl"`
}

type SignInAttemptWire struct {
	ID           string `json:"id"`
	Phase        string `json:"phase"`
	AuthorizeURL string `json:"authorizeUrl,omitempty"`
	ExpiresAt    int64  `json:"expiresAt,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
}

type AccountStateResponse struct {
	Status  string             `json:"status"`
	Links   *AccountLinksWire  `json:"links,omitempty"`
	Attempt *SignInAttemptWire `json:"attempt,omitempty"`
}

type AccountProfileValueWire struct {
	ID        *string `json:"id"`
	Name      *string `json:"name"`
	Contact   *string `json:"contact"`
	AvatarURL *string `json:"avatarUrl"`
}

type AccountProfileResponse struct {
	Status string                   `json:"status"`
	Value  *AccountProfileValueWire `json:"value,omitempty"`
}

type AccountWalletWire struct {
	Currency string `json:"currency"`
	Balance  string `json:"balance"`
}

type AccountBalanceResponse struct {
	Status       string              `json:"status"`
	Value        []AccountWalletWire `json:"value,omitempty"`
	BonusWallets []AccountWalletWire `json:"bonusWallets,omitempty"`
}

type QuestionOption struct {
	Label       string
	Description string
}

type UserQuestion struct {
	ID           string
	Header       string
	Question     string
	Detail       string
	MultiSelect  bool
	Options      []QuestionOption
	IntentKind   string
	ApproveLabel string
	RejectLabel  string
}

type PendingInteraction struct {
	ApprovalID string
	ThreadID   string
	TurnID     string
	Kind       string
	Title      string
	Summary    string
	ToolName   string
	CallID     string
	Reason     string
	Questions  []UserQuestion
	CreatedAt  int64
}

type QuestionAnswer struct {
	ID       string
	Selected []string
	Custom   string
}

type TokenUsage struct {
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	ReasoningTokens  int64
	TotalTokens      int64
}

type FollowItem struct {
	ID        string
	Type      string
	Text      string
	Summary   string
	CallID    string
	ToolName  string
	Arguments string
	Output    string
	IsError   bool
	Status    string
}

type FollowEvent struct {
	Cursor    int64
	Type      string
	ItemID    string
	TurnID    string
	Text      string
	Item      *FollowItem
	Usage     *TokenUsage
	Approval  *PendingInteraction
	Error     string
	Timestamp int64
}

type FollowSnapshot struct {
	ThreadID         string
	TurnID           string
	State            string
	Cursor           int64
	Events           []FollowEvent
	PendingApprovals []PendingInteraction
	WriterHeld       bool
	Truncated        bool
	PermissionPreset string
	LastAnswer       string
	LastError        string
	TokensUsed       int64
	StartedAt        int64
}
