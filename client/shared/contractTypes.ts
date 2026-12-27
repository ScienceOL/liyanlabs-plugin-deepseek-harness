export const capabilityKey = "deepseek-harness";

export type HomeKind = "default" | "profile" | "wsl";
export type AuthMode = "account" | "api_key" | "none";
export type AccountCredentialStatus = "signed-out" | "credential-stored" | "unavailable";
export type FetchStatus = "ready" | "failed" | "unavailable";
export type ThreadStatus = "idle" | "running" | "external_active" | "error";
export type TurnState = "idle" | "running" | "completed" | "failed" | "interrupted" | "external_active";
export type ApprovalKind = "approval" | "user_questions";
export type ApprovalDecision = "allowed-once" | "rejected" | "cancelled" | "submit";
export type ThreadManageAction = "rename" | "fork" | "archive" | "unarchive" | "pin" | "unpin";
export type AuthLoginState = "pending" | "completed" | "failed" | "cancelled";

export interface RuntimeStatusDTO {
  available: boolean;
  version?: string;
  webSupported: boolean;
  error?: string;
}

export interface HomeSummaryDTO {
  homeId: string;
  label: string;
  kind: HomeKind;
  distro?: string;
  authMode: AuthMode;
  accountGrantConfigured: boolean;
  apiKeyConfigured: boolean;
  hasDeepSeekApiKeyEnv: boolean;
  cordisPatchPresent: boolean;
}

export interface OverviewDTO {
  runtime: RuntimeStatusDTO;
  defaultHomeId: string;
  homes: HomeSummaryDTO[];
}

export interface AccountProfileDTO {
  id: string;
  name: string;
  contact: string;
  avatarUrl?: string;
}

export interface WalletBalanceDTO {
  currency: string;
  balance: string;
}

export interface AccountLinksDTO {
  usageUrl?: string;
  topUpUrl?: string;
}

export interface DailyUsagePointDTO {
  date: string;
  tokens: number;
  inputTokens: number;
  outputTokens: number;
  cacheReadTokens: number;
  cacheWriteTokens: number;
  reasoningTokens: number;
}

export interface LocalUsageStatsDTO {
  totalThreads: number;
  activeThreads: number;
  totalTokens: number;
  inputTokens: number;
  outputTokens: number;
  cacheReadTokens: number;
  cacheWriteTokens: number;
  reasoningTokens: number;
  peakDayTokens: number;
  daily: DailyUsagePointDTO[];
}

export interface AuthLoginStateDTO {
  loginId: string;
  homeId: string;
  state: AuthLoginState;
  phase?: string;
  authorizeUrl?: string;
  expiresAt?: number;
  errorCode?: string;
  error?: string;
}

export interface AccountStatusDTO {
  homeId: string;
  authMode: AuthMode;
  accountStatus: AccountCredentialStatus;
  profileStatus: FetchStatus;
  profile?: AccountProfileDTO;
  balanceStatus: FetchStatus;
  wallets?: WalletBalanceDTO[];
  bonusWallets?: WalletBalanceDTO[];
  links?: AccountLinksDTO;
  apiKeyConfigured: boolean;
  hasDeepSeekApiKeyEnv: boolean;
  cordisPatchPresent: boolean;
  attempt?: AuthLoginStateDTO;
  localStats: LocalUsageStatsDTO;
  fetchedAt: number;
  warnings?: string[];
}

export interface WorkspaceSummaryDTO {
  id: string;
  path: string;
  title?: string;
}

export interface ThreadSummaryDTO {
  id: string;
  title: string;
  preview: string;
  cwd: string;
  workspaceId?: string;
  provider?: string;
  model?: string;
  reasoningEffort?: string;
  createdAt: number;
  updatedAt: number;
  archived: boolean;
  pinned: boolean;
  tokensUsed: number;
  status: ThreadStatus;
  writerHeld: boolean;
  origin?: string;
  parentSessionId?: string;
}

export interface ThreadsListDTO {
  homeId: string;
  threads: ThreadSummaryDTO[];
  nextCursor?: string;
  workspaces: WorkspaceSummaryDTO[];
  total?: number;
}

export interface TokenUsageDTO {
  inputTokens: number;
  outputTokens: number;
  cacheReadTokens: number;
  cacheWriteTokens: number;
  reasoningTokens: number;
  totalTokens: number;
}

export type ThreadItemType =
  | "user_message"
  | "agent_message"
  | "reasoning"
  | "tool_call"
  | "error";

export interface ThreadItemDTO {
  id: string;
  type: ThreadItemType;
  text?: string;
  summary?: string;
  callId?: string;
  toolName?: string;
  arguments?: string;
  output?: string;
  isError?: boolean;
  status?: string;
}

export interface ThreadTurnDTO {
  id: string;
  index: number;
  turnNumber: number;
  status: string;
  provider?: string;
  model?: string;
  startedAt?: number;
  completedAt?: number;
  items: ThreadItemDTO[];
  usage?: TokenUsageDTO;
}

export interface ActiveTurnDTO {
  turnId: string;
  state: string;
  cursor: number;
  startedAt?: number;
}

export interface QuestionOptionDTO {
  label: string;
  description?: string;
}

export interface UserQuestionDTO {
  id: string;
  header?: string;
  question: string;
  detail?: string;
  multiSelect?: boolean;
  options?: QuestionOptionDTO[];
  intentKind?: "plan-review" | "approval";
  approveLabel?: string;
  rejectLabel?: string;
}

export interface PendingApprovalDTO {
  approvalId: string;
  threadId: string;
  turnId?: string;
  kind: ApprovalKind;
  title: string;
  summary: string;
  toolName?: string;
  callId?: string;
  reason?: string;
  questions?: UserQuestionDTO[];
  createdAt: number;
}

export interface ThreadReadDTO {
  homeId: string;
  thread: ThreadSummaryDTO;
  turns: ThreadTurnDTO[];
  totalTurns: number;
  hasMore: boolean;
  activeTurn?: ActiveTurnDTO;
  pendingApprovals: PendingApprovalDTO[];
  permissionPreset?: string;
  writerHeld: boolean;
}

export interface PollEventDTO {
  cursor: number;
  type: string;
  itemId?: string;
  turnId?: string;
  text?: string;
  item?: ThreadItemDTO;
  usage?: TokenUsageDTO;
  approval?: PendingApprovalDTO;
  error?: string;
  timestamp?: number;
}

export interface TurnPollDTO {
  homeId: string;
  threadId: string;
  turnId?: string;
  state: string;
  cursor: number;
  events: PollEventDTO[];
  pendingApprovals: PendingApprovalDTO[];
  writerHeld: boolean;
  truncated?: boolean;
}

export interface ModelDescriptorDTO {
  id: string;
  provider: string;
  providerName: string;
  displayName: string;
  description?: string;
  efforts: string[];
  defaultEffort?: string;
}

export interface PermissionPresetDTO {
  value: string;
  name: string;
  description?: string;
}

export interface ModelsListDTO {
  homeId: string;
  defaultProvider?: string;
  defaultModel?: string;
  defaultEffort?: string;
  models: ModelDescriptorDTO[];
  defaultPermissionPreset?: string;
  permissionPresets: PermissionPresetDTO[];
}

export interface TaskStatusDTO {
  homeId: string;
  threadId: string;
  turnId?: string;
  state: string;
  answer?: string;
  pendingApprovalsCount: number;
  tokensUsed: number;
  writerHeld: boolean;
  error?: string;
}

export interface TurnStartResultDTO {
  homeId: string;
  threadId: string;
  turnId: string;
  state: string;
  cursor: number;
  writerHeld?: boolean;
}

export interface TurnSteerResultDTO {
  homeId: string;
  threadId: string;
  turnId: string;
  accepted: boolean;
}

export interface TurnCancelResultDTO {
  homeId: string;
  threadId: string;
  turnId?: string;
  cancelled: boolean;
}

export interface ApprovalRespondResultDTO {
  homeId: string;
  threadId: string;
  approvalId: string;
  decision: ApprovalDecision;
  resolved: boolean;
}

export interface ThreadManageResultDTO {
  homeId: string;
  threadId: string;
  action: ThreadManageAction;
  newThreadId?: string;
  title?: string;
  archived?: boolean;
  pinned?: boolean;
}

export interface AuthLoginCancelResultDTO {
  homeId: string;
  loginId: string;
  cancelled: boolean;
}

export interface QuestionAnswerInput {
  id: string;
  selected?: string[];
  custom?: string;
}

export interface ApprovalRespondInput {
  homeId?: string;
  threadId: string;
  approvalId: string;
  decision: ApprovalDecision;
  answers?: QuestionAnswerInput[];
}

export interface ToolCallResult {
  content?: Array<{ type: string; text?: string }>;
  structuredContent?: unknown;
  isError?: boolean;
}

export interface ToolInvoker {
  call(toolName: string, args: Record<string, unknown>): Promise<ToolCallResult>;
  callAction(toolName: string, args: Record<string, unknown>): Promise<ToolCallResult>;
}

export interface OverviewSnapshot {
  overview: OverviewDTO;
  receivedAt: number;
}

export interface AccountSnapshot {
  account: AccountStatusDTO;
  receivedAt: number;
}
