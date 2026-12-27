package service

type RuntimeStatusDTO struct {
	Available    bool   `json:"available"`
	Version      string `json:"version,omitempty"`
	WebSupported bool   `json:"webSupported"`
	Error        string `json:"error,omitempty"`
}

type HomeSummaryDTO struct {
	HomeID                 string `json:"homeId"`
	Label                  string `json:"label"`
	Kind                   string `json:"kind"`
	Distro                 string `json:"distro,omitempty"`
	AuthMode               string `json:"authMode"`
	AccountGrantConfigured bool   `json:"accountGrantConfigured"`
	APIKeyConfigured       bool   `json:"apiKeyConfigured"`
	HasDeepSeekAPIKeyEnv   bool   `json:"hasDeepSeekApiKeyEnv"`
	CordisPatchPresent     bool   `json:"cordisPatchPresent"`
}

type OverviewDTO struct {
	Runtime       RuntimeStatusDTO `json:"runtime"`
	DefaultHomeID string           `json:"defaultHomeId"`
	Homes         []HomeSummaryDTO `json:"homes"`
}

type AccountProfileDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Contact   string `json:"contact"`
	AvatarURL string `json:"avatarUrl,omitempty"`
}

type WalletBalanceDTO struct {
	Currency string `json:"currency"`
	Balance  string `json:"balance"`
}

type AccountLinksDTO struct {
	UsageURL string `json:"usageUrl,omitempty"`
	TopUpURL string `json:"topUpUrl,omitempty"`
}

type DailyUsagePointDTO struct {
	Date             string `json:"date"`
	Tokens           int64  `json:"tokens"`
	InputTokens      int64  `json:"inputTokens"`
	OutputTokens     int64  `json:"outputTokens"`
	CacheReadTokens  int64  `json:"cacheReadTokens"`
	CacheWriteTokens int64  `json:"cacheWriteTokens"`
	ReasoningTokens  int64  `json:"reasoningTokens"`
}

type LocalUsageStatsDTO struct {
	TotalThreads     int                  `json:"totalThreads"`
	ActiveThreads    int                  `json:"activeThreads"`
	TotalTokens      int64                `json:"totalTokens"`
	InputTokens      int64                `json:"inputTokens"`
	OutputTokens     int64                `json:"outputTokens"`
	CacheReadTokens  int64                `json:"cacheReadTokens"`
	CacheWriteTokens int64                `json:"cacheWriteTokens"`
	ReasoningTokens  int64                `json:"reasoningTokens"`
	PeakDayTokens    int64                `json:"peakDayTokens"`
	Daily            []DailyUsagePointDTO `json:"daily"`
}

type AuthLoginStateDTO struct {
	LoginID      string `json:"loginId"`
	HomeID       string `json:"homeId"`
	State        string `json:"state"`
	Phase        string `json:"phase,omitempty"`
	AuthorizeURL string `json:"authorizeUrl,omitempty"`
	ExpiresAt    int64  `json:"expiresAt,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
	Error        string `json:"error,omitempty"`
}

type AccountStatusDTO struct {
	HomeID               string             `json:"homeId"`
	AuthMode             string             `json:"authMode"`
	AccountStatus        string             `json:"accountStatus"`
	ProfileStatus        string             `json:"profileStatus"`
	Profile              *AccountProfileDTO `json:"profile,omitempty"`
	BalanceStatus        string             `json:"balanceStatus"`
	Wallets              []WalletBalanceDTO `json:"wallets,omitempty"`
	BonusWallets         []WalletBalanceDTO `json:"bonusWallets,omitempty"`
	Links                *AccountLinksDTO   `json:"links,omitempty"`
	APIKeyConfigured     bool               `json:"apiKeyConfigured"`
	HasDeepSeekAPIKeyEnv bool               `json:"hasDeepSeekApiKeyEnv"`
	CordisPatchPresent   bool               `json:"cordisPatchPresent"`
	Attempt              *AuthLoginStateDTO `json:"attempt,omitempty"`
	LocalStats           LocalUsageStatsDTO `json:"localStats"`
	FetchedAt            int64              `json:"fetchedAt"`
	Warnings             []string           `json:"warnings,omitempty"`
}

type WorkspaceSummaryDTO struct {
	ID    string `json:"id"`
	Path  string `json:"path"`
	Title string `json:"title,omitempty"`
}

type ThreadSummaryDTO struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Preview         string `json:"preview"`
	Cwd             string `json:"cwd"`
	WorkspaceID     string `json:"workspaceId,omitempty"`
	Provider        string `json:"provider,omitempty"`
	Model           string `json:"model,omitempty"`
	ReasoningEffort string `json:"reasoningEffort,omitempty"`
	CreatedAt       int64  `json:"createdAt"`
	UpdatedAt       int64  `json:"updatedAt"`
	Archived        bool   `json:"archived"`
	Pinned          bool   `json:"pinned"`
	TokensUsed      int64  `json:"tokensUsed"`
	Status          string `json:"status"`
	WriterHeld      bool   `json:"writerHeld"`
	Origin          string `json:"origin,omitempty"`
	ParentSessionID string `json:"parentSessionId,omitempty"`
}

type ThreadsListDTO struct {
	HomeID     string                `json:"homeId"`
	Threads    []ThreadSummaryDTO    `json:"threads"`
	NextCursor string                `json:"nextCursor,omitempty"`
	Workspaces []WorkspaceSummaryDTO `json:"workspaces"`
	Total      int                   `json:"total,omitempty"`
}

type TokenUsageDTO struct {
	InputTokens      int64 `json:"inputTokens"`
	OutputTokens     int64 `json:"outputTokens"`
	CacheReadTokens  int64 `json:"cacheReadTokens"`
	CacheWriteTokens int64 `json:"cacheWriteTokens"`
	ReasoningTokens  int64 `json:"reasoningTokens"`
	TotalTokens      int64 `json:"totalTokens"`
}

type ThreadItemDTO struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Text      string `json:"text,omitempty"`
	Summary   string `json:"summary,omitempty"`
	CallID    string `json:"callId,omitempty"`
	ToolName  string `json:"toolName,omitempty"`
	Arguments string `json:"arguments,omitempty"`
	Output    string `json:"output,omitempty"`
	IsError   bool   `json:"isError,omitempty"`
	Status    string `json:"status,omitempty"`
}

type ThreadTurnDTO struct {
	ID          string          `json:"id"`
	Index       int             `json:"index"`
	TurnNumber  int             `json:"turnNumber"`
	Status      string          `json:"status"`
	Provider    string          `json:"provider,omitempty"`
	Model       string          `json:"model,omitempty"`
	StartedAt   int64           `json:"startedAt,omitempty"`
	CompletedAt int64           `json:"completedAt,omitempty"`
	Items       []ThreadItemDTO `json:"items"`
	Usage       *TokenUsageDTO  `json:"usage,omitempty"`
}

type ActiveTurnDTO struct {
	TurnID    string `json:"turnId"`
	State     string `json:"state"`
	Cursor    int64  `json:"cursor"`
	StartedAt int64  `json:"startedAt,omitempty"`
}

type QuestionOptionDTO struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type UserQuestionDTO struct {
	ID           string              `json:"id"`
	Header       string              `json:"header,omitempty"`
	Question     string              `json:"question"`
	Detail       string              `json:"detail,omitempty"`
	MultiSelect  bool                `json:"multiSelect,omitempty"`
	Options      []QuestionOptionDTO `json:"options,omitempty"`
	IntentKind   string              `json:"intentKind,omitempty"`
	ApproveLabel string              `json:"approveLabel,omitempty"`
	RejectLabel  string              `json:"rejectLabel,omitempty"`
}

type PendingApprovalDTO struct {
	ApprovalID string            `json:"approvalId"`
	ThreadID   string            `json:"threadId"`
	TurnID     string            `json:"turnId,omitempty"`
	Kind       string            `json:"kind"`
	Title      string            `json:"title"`
	Summary    string            `json:"summary"`
	ToolName   string            `json:"toolName,omitempty"`
	CallID     string            `json:"callId,omitempty"`
	Reason     string            `json:"reason,omitempty"`
	Questions  []UserQuestionDTO `json:"questions,omitempty"`
	CreatedAt  int64             `json:"createdAt"`
}

type ThreadReadDTO struct {
	HomeID           string               `json:"homeId"`
	Thread           ThreadSummaryDTO     `json:"thread"`
	Turns            []ThreadTurnDTO      `json:"turns"`
	TotalTurns       int                  `json:"totalTurns"`
	HasMore          bool                 `json:"hasMore"`
	ActiveTurn       *ActiveTurnDTO       `json:"activeTurn,omitempty"`
	PendingApprovals []PendingApprovalDTO `json:"pendingApprovals"`
	PermissionPreset string               `json:"permissionPreset,omitempty"`
	WriterHeld       bool                 `json:"writerHeld"`
}

type PollEventDTO struct {
	Cursor    int64               `json:"cursor"`
	Type      string              `json:"type"`
	ItemID    string              `json:"itemId,omitempty"`
	TurnID    string              `json:"turnId,omitempty"`
	Text      string              `json:"text,omitempty"`
	Item      *ThreadItemDTO      `json:"item,omitempty"`
	Usage     *TokenUsageDTO      `json:"usage,omitempty"`
	Approval  *PendingApprovalDTO `json:"approval,omitempty"`
	Error     string              `json:"error,omitempty"`
	Timestamp int64               `json:"timestamp,omitempty"`
}

type TurnPollDTO struct {
	HomeID           string               `json:"homeId"`
	ThreadID         string               `json:"threadId"`
	TurnID           string               `json:"turnId,omitempty"`
	State            string               `json:"state"`
	Cursor           int64                `json:"cursor"`
	Events           []PollEventDTO       `json:"events"`
	PendingApprovals []PendingApprovalDTO `json:"pendingApprovals"`
	WriterHeld       bool                 `json:"writerHeld"`
	Truncated        bool                 `json:"truncated,omitempty"`
}

type ModelDescriptorDTO struct {
	ID            string   `json:"id"`
	Provider      string   `json:"provider"`
	ProviderName  string   `json:"providerName"`
	DisplayName   string   `json:"displayName"`
	Description   string   `json:"description,omitempty"`
	Efforts       []string `json:"efforts"`
	DefaultEffort string   `json:"defaultEffort,omitempty"`
}

type PermissionPresetDTO struct {
	Value       string `json:"value"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type ModelsListDTO struct {
	HomeID                  string                `json:"homeId"`
	DefaultProvider         string                `json:"defaultProvider,omitempty"`
	DefaultModel            string                `json:"defaultModel,omitempty"`
	DefaultEffort           string                `json:"defaultEffort,omitempty"`
	Models                  []ModelDescriptorDTO  `json:"models"`
	DefaultPermissionPreset string                `json:"defaultPermissionPreset,omitempty"`
	PermissionPresets       []PermissionPresetDTO `json:"permissionPresets"`
}

type TaskStatusDTO struct {
	HomeID                string `json:"homeId"`
	ThreadID              string `json:"threadId"`
	TurnID                string `json:"turnId,omitempty"`
	State                 string `json:"state"`
	Answer                string `json:"answer,omitempty"`
	PendingApprovalsCount int    `json:"pendingApprovalsCount"`
	TokensUsed            int64  `json:"tokensUsed"`
	WriterHeld            bool   `json:"writerHeld"`
	Error                 string `json:"error,omitempty"`
}

type TurnStartResultDTO struct {
	HomeID     string `json:"homeId"`
	ThreadID   string `json:"threadId"`
	TurnID     string `json:"turnId"`
	State      string `json:"state"`
	Cursor     int64  `json:"cursor"`
	WriterHeld bool   `json:"writerHeld,omitempty"`
}

type TurnSteerResultDTO struct {
	HomeID   string `json:"homeId"`
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId"`
	Accepted bool   `json:"accepted"`
}

type TurnCancelResultDTO struct {
	HomeID    string `json:"homeId"`
	ThreadID  string `json:"threadId"`
	TurnID    string `json:"turnId,omitempty"`
	Cancelled bool   `json:"cancelled"`
}

type ApprovalRespondResultDTO struct {
	HomeID     string `json:"homeId"`
	ThreadID   string `json:"threadId"`
	ApprovalID string `json:"approvalId"`
	Decision   string `json:"decision"`
	Resolved   bool   `json:"resolved"`
}

type ThreadManageResultDTO struct {
	HomeID      string `json:"homeId"`
	ThreadID    string `json:"threadId"`
	Action      string `json:"action"`
	NewThreadID string `json:"newThreadId,omitempty"`
	Title       string `json:"title,omitempty"`
	Archived    *bool  `json:"archived,omitempty"`
	Pinned      *bool  `json:"pinned,omitempty"`
}

type AuthLoginCancelResultDTO struct {
	HomeID    string `json:"homeId"`
	LoginID   string `json:"loginId"`
	Cancelled bool   `json:"cancelled"`
}

type AccountStatusInput struct {
	HomeID  string `json:"homeId,omitempty"`
	Refresh bool   `json:"refresh,omitempty"`
}

type ThreadsListInput struct {
	HomeID   string `json:"homeId,omitempty"`
	Cursor   string `json:"cursor,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Cwd      string `json:"cwd,omitempty"`
	Archived bool   `json:"archived,omitempty"`
	Search   string `json:"search,omitempty"`
}

type ThreadReadInput struct {
	HomeID     string `json:"homeId,omitempty"`
	ThreadID   string `json:"threadId"`
	TurnOffset int    `json:"turnOffset,omitempty"`
	Limit      int    `json:"limit,omitempty"`
}

type TurnPollInput struct {
	HomeID      string `json:"homeId,omitempty"`
	ThreadID    string `json:"threadId"`
	AfterCursor int64  `json:"afterCursor,omitempty"`
}

type ModelsListInput struct {
	HomeID string `json:"homeId,omitempty"`
}

type AuthLoginStatusInput struct {
	HomeID  string `json:"homeId,omitempty"`
	LoginID string `json:"loginId,omitempty"`
}

type TaskStatusInput struct {
	HomeID   string `json:"homeId,omitempty"`
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId,omitempty"`
}

type ThreadStartInput struct {
	HomeID           string `json:"homeId,omitempty"`
	Cwd              string `json:"cwd,omitempty"`
	WorkspaceID      string `json:"workspaceId,omitempty"`
	Prompt           string `json:"prompt"`
	Provider         string `json:"provider,omitempty"`
	Model            string `json:"model,omitempty"`
	Effort           string `json:"effort,omitempty"`
	PermissionPreset string `json:"permissionPreset,omitempty"`
}

type TurnSendInput struct {
	HomeID           string `json:"homeId,omitempty"`
	ThreadID         string `json:"threadId"`
	Prompt           string `json:"prompt"`
	Provider         string `json:"provider,omitempty"`
	Model            string `json:"model,omitempty"`
	Effort           string `json:"effort,omitempty"`
	PermissionPreset string `json:"permissionPreset,omitempty"`
}

type TurnSteerInput struct {
	HomeID   string `json:"homeId,omitempty"`
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId,omitempty"`
	Prompt   string `json:"prompt"`
}

type TurnCancelInput struct {
	HomeID   string `json:"homeId,omitempty"`
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId,omitempty"`
}

type QuestionAnswerInput struct {
	ID       string   `json:"id"`
	Selected []string `json:"selected,omitempty"`
	Custom   string   `json:"custom,omitempty"`
}

type ApprovalRespondInput struct {
	HomeID     string                `json:"homeId,omitempty"`
	ThreadID   string                `json:"threadId"`
	ApprovalID string                `json:"approvalId"`
	Decision   string                `json:"decision"`
	Answers    []QuestionAnswerInput `json:"answers,omitempty"`
}

type ThreadManageInput struct {
	HomeID   string `json:"homeId,omitempty"`
	ThreadID string `json:"threadId"`
	Action   string `json:"action"`
	Title    string `json:"title,omitempty"`
}

type AuthLoginStartInput struct {
	HomeID string `json:"homeId,omitempty"`
}

type AuthLoginCancelInput struct {
	HomeID  string `json:"homeId,omitempty"`
	LoginID string `json:"loginId"`
}
