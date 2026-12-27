import type { ClientModuleToolResult } from "./hostTypes";
import type {
  AccountCredentialStatus,
  AccountLinksDTO,
  AccountProfileDTO,
  AccountStatusDTO,
  ActiveTurnDTO,
  ApprovalDecision,
  ApprovalKind,
  ApprovalRespondResultDTO,
  AuthLoginCancelResultDTO,
  AuthLoginState,
  AuthLoginStateDTO,
  AuthMode,
  DailyUsagePointDTO,
  FetchStatus,
  HomeKind,
  HomeSummaryDTO,
  LocalUsageStatsDTO,
  ModelDescriptorDTO,
  ModelsListDTO,
  OverviewDTO,
  PendingApprovalDTO,
  PermissionPresetDTO,
  PollEventDTO,
  QuestionOptionDTO,
  TaskStatusDTO,
  ThreadItemDTO,
  ThreadItemType,
  ThreadManageAction,
  ThreadManageResultDTO,
  ThreadReadDTO,
  ThreadsListDTO,
  ThreadStatus,
  ThreadSummaryDTO,
  ThreadTurnDTO,
  TokenUsageDTO,
  TurnCancelResultDTO,
  TurnPollDTO,
  TurnStartResultDTO,
  TurnSteerResultDTO,
  UserQuestionDTO,
  WalletBalanceDTO,
  WorkspaceSummaryDTO,
} from "./contractTypes";

export * from "./contractTypes";

type JsonRecord = Record<string, unknown>;

function recordOf(value: unknown, label: string): JsonRecord {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    throw new Error(`Invalid deepseek-harness ${label}`);
  }
  return value as JsonRecord;
}

function stringValue(value: unknown, label: string): string {
  if (typeof value !== "string") {
    throw new Error(`Invalid deepseek-harness ${label}`);
  }
  return value;
}

function optionalString(value: unknown): string | undefined {
  if (typeof value === "string" && value.length > 0) return value;
  if (typeof value === "number" && Number.isFinite(value)) return String(value);
  return undefined;
}

export function sanitizeExternalUrl(value: unknown): string | undefined {
  if (typeof value !== "string") return undefined;
  const trimmed = value.trim();
  if (trimmed.length === 0) return undefined;
  for (let index = 0; index < trimmed.length; index += 1) {
    const code = trimmed.charCodeAt(index);
    if (code < 0x20 || code === 0x7f) return undefined;
  }
  try {
    const parsed = new URL(trimmed);
    if (parsed.protocol !== "https:") return undefined;
    if (!parsed.hostname) return undefined;
    if (parsed.username || parsed.password) return undefined;
    return parsed.toString();
  } catch {
    return undefined;
  }
}

function booleanValue(value: unknown, fallback = false): boolean {
  return typeof value === "boolean" ? value : fallback;
}

function numberValue(value: unknown, fallback = 0): number {
  return typeof value === "number" && Number.isFinite(value) ? value : fallback;
}

function optionalNumber(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value) ? value : undefined;
}

function timestampMillis(value: unknown): number {
  if (typeof value === "number" && Number.isFinite(value)) {
    if (value <= 0) return 0;
    return value > 1e11 ? value : value * 1000;
  }
  if (typeof value === "string" && value.length > 0) {
    const parsed = Date.parse(value);
    return Number.isFinite(parsed) ? parsed : 0;
  }
  return 0;
}

function optionalTimestampMillis(value: unknown): number | undefined {
  const normalized = timestampMillis(value);
  return normalized > 0 ? normalized : undefined;
}

function stringArray(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter((entry): entry is string => typeof entry === "string");
}

function asHomeKind(value: unknown): HomeKind {
  return value === "profile" || value === "wsl" ? value : "default";
}

function asAuthMode(value: unknown): AuthMode {
  return value === "account" || value === "api_key" ? value : "none";
}

function asAccountStatus(value: unknown): AccountCredentialStatus {
  if (value === "signed-out" || value === "credential-stored") return value;
  return "unavailable";
}

function asFetchStatus(value: unknown): FetchStatus {
  if (value === "ready" || value === "failed") return value;
  return "unavailable";
}

function asThreadStatus(value: unknown): ThreadStatus {
  if (
    value === "idle" ||
    value === "running" ||
    value === "external_active" ||
    value === "error"
  ) {
    return value;
  }
  return "idle";
}

function asItemType(value: unknown): ThreadItemType {
  switch (value) {
    case "user_message":
    case "agent_message":
    case "reasoning":
    case "tool_call":
    case "error":
      return value;
    default:
      return "agent_message";
  }
}

function asApprovalKind(value: unknown): ApprovalKind {
  return value === "user_questions" ? "user_questions" : "approval";
}

function asLoginState(value: unknown): AuthLoginState {
  if (
    value === "pending" ||
    value === "completed" ||
    value === "failed" ||
    value === "cancelled"
  ) {
    return value;
  }
  return "failed";
}

function asApprovalDecision(value: unknown): ApprovalDecision {
  if (
    value === "allowed-once" ||
    value === "rejected" ||
    value === "cancelled" ||
    value === "submit"
  ) {
    return value;
  }
  return "cancelled";
}

export function toolValue(result: ClientModuleToolResult): JsonRecord {
  if (result.isError) {
    const textBlock = result.content.find((item) => item.type === "text");
    throw new Error(
      textBlock?.type === "text" && textBlock.text.trim()
        ? textBlock.text
        : "The DeepSeek Harness request failed",
    );
  }
  const jsonBlock = result.content.find((item) => item.type === "json");
  if (jsonBlock?.type === "json") {
    return recordOf(jsonBlock.json, "result");
  }
  const textBlock = result.content.find((item) => item.type === "text");
  if (textBlock?.type === "text") {
    try {
      return recordOf(JSON.parse(textBlock.text), "result");
    } catch {
      throw new Error("The DeepSeek Harness result has no structured content");
    }
  }
  throw new Error("The DeepSeek Harness result has no structured content");
}

function decodeHomeSummary(raw: unknown, index: number): HomeSummaryDTO {
  const row = recordOf(raw, `home ${index}`);
  return {
    homeId: stringValue(row.homeId, `home ${index} homeId`),
    label: stringValue(row.label, `home ${index} label`),
    kind: asHomeKind(row.kind),
    distro: optionalString(row.distro),
    authMode: asAuthMode(row.authMode),
    accountGrantConfigured: booleanValue(row.accountGrantConfigured),
    apiKeyConfigured: booleanValue(row.apiKeyConfigured),
    hasDeepSeekApiKeyEnv: booleanValue(row.hasDeepSeekApiKeyEnv),
    cordisPatchPresent: booleanValue(row.cordisPatchPresent),
  };
}

export function decodeOverview(result: ClientModuleToolResult): OverviewDTO {
  const value = toolValue(result);
  const runtimeRow = recordOf(value.runtime, "runtime");
  const homesRaw = Array.isArray(value.homes) ? value.homes : [];
  return {
    runtime: {
      available: booleanValue(runtimeRow.available),
      version: optionalString(runtimeRow.version),
      webSupported: booleanValue(runtimeRow.webSupported),
      error: optionalString(runtimeRow.error),
    },
    defaultHomeId:
      typeof value.defaultHomeId === "string" ? value.defaultHomeId : "",
    homes: homesRaw.map(decodeHomeSummary),
  };
}

function decodeProfile(raw: unknown): AccountProfileDTO | undefined {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return undefined;
  const row = raw as JsonRecord;
  return {
    id: typeof row.id === "string" ? row.id : "",
    name: typeof row.name === "string" ? row.name : "",
    contact: typeof row.contact === "string" ? row.contact : "",
    avatarUrl: sanitizeExternalUrl(row.avatarUrl),
  };
}

function decodeWallets(raw: unknown): WalletBalanceDTO[] | undefined {
  if (!Array.isArray(raw)) return undefined;
  const items: WalletBalanceDTO[] = [];
  for (const entry of raw) {
    if (!entry || typeof entry !== "object" || Array.isArray(entry)) continue;
    const row = entry as JsonRecord;
    const currency = optionalString(row.currency);
    const balance = optionalString(row.balance);
    if (currency && balance !== undefined) {
      items.push({ currency, balance });
    }
  }
  return items.length > 0 ? items : undefined;
}

function decodeLinks(raw: unknown): AccountLinksDTO | undefined {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return undefined;
  const row = raw as JsonRecord;
  const usageUrl = sanitizeExternalUrl(row.usageUrl);
  const topUpUrl = sanitizeExternalUrl(row.topUpUrl);
  if (!usageUrl && !topUpUrl) return undefined;
  return { usageUrl, topUpUrl };
}

function decodeDailyPoints(raw: unknown): DailyUsagePointDTO[] {
  if (!Array.isArray(raw)) return [];
  return raw
    .filter(
      (entry): entry is JsonRecord =>
        typeof entry === "object" && entry !== null && !Array.isArray(entry),
    )
    .map((entry) => ({
      date: typeof entry.date === "string" ? entry.date : "",
      tokens: numberValue(entry.tokens),
      inputTokens: numberValue(entry.inputTokens),
      outputTokens: numberValue(entry.outputTokens),
      cacheReadTokens: numberValue(entry.cacheReadTokens),
      cacheWriteTokens: numberValue(entry.cacheWriteTokens),
      reasoningTokens: numberValue(entry.reasoningTokens),
    }))
    .filter((entry) => entry.date.length > 0);
}

function decodeLocalStats(raw: unknown): LocalUsageStatsDTO {
  const row =
    raw && typeof raw === "object" && !Array.isArray(raw)
      ? (raw as JsonRecord)
      : {};
  return {
    totalThreads: numberValue(row.totalThreads),
    activeThreads: numberValue(row.activeThreads),
    totalTokens: numberValue(row.totalTokens),
    inputTokens: numberValue(row.inputTokens),
    outputTokens: numberValue(row.outputTokens),
    cacheReadTokens: numberValue(row.cacheReadTokens),
    cacheWriteTokens: numberValue(row.cacheWriteTokens),
    reasoningTokens: numberValue(row.reasoningTokens),
    peakDayTokens: numberValue(row.peakDayTokens),
    daily: decodeDailyPoints(row.daily),
  };
}

function decodeLoginObject(raw: unknown): AuthLoginStateDTO | undefined {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return undefined;
  const row = raw as JsonRecord;
  if (typeof row.loginId !== "string" || !row.loginId) return undefined;
  return {
    loginId: row.loginId,
    homeId: typeof row.homeId === "string" ? row.homeId : "",
    state: asLoginState(row.state),
    phase: optionalString(row.phase),
    authorizeUrl: sanitizeExternalUrl(row.authorizeUrl),
    expiresAt: optionalTimestampMillis(row.expiresAt),
    errorCode: optionalString(row.errorCode),
    error: optionalString(row.error),
  };
}

export function decodeAccountStatus(
  result: ClientModuleToolResult,
): AccountStatusDTO {
  const value = toolValue(result);
  const balanceStatus = asFetchStatus(value.balanceStatus);
  const profileStatus = asFetchStatus(value.profileStatus);
  return {
    homeId: stringValue(value.homeId, "account homeId"),
    authMode: asAuthMode(value.authMode),
    accountStatus: asAccountStatus(value.accountStatus),
    profileStatus,
    profile: profileStatus === "ready" ? decodeProfile(value.profile) : undefined,
    balanceStatus,
    wallets: balanceStatus === "ready" ? decodeWallets(value.wallets) : undefined,
    bonusWallets:
      balanceStatus === "ready" ? decodeWallets(value.bonusWallets) : undefined,
    links: decodeLinks(value.links),
    apiKeyConfigured: booleanValue(value.apiKeyConfigured),
    hasDeepSeekApiKeyEnv: booleanValue(value.hasDeepSeekApiKeyEnv),
    cordisPatchPresent: booleanValue(value.cordisPatchPresent),
    attempt: decodeLoginObject(value.attempt),
    localStats: decodeLocalStats(value.localStats),
    fetchedAt: timestampMillis(value.fetchedAt) || Date.now(),
    warnings: stringArray(value.warnings),
  };
}

function decodeWorkspaceSummary(
  raw: unknown,
  index: number,
): WorkspaceSummaryDTO | null {
  if (typeof raw === "string" && raw.length > 0) {
    return { id: raw, path: raw };
  }
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return null;
  const row = raw as JsonRecord;
  const workspacePath = optionalString(row.path);
  const workspaceId = optionalString(row.id) ?? workspacePath ?? `ws-${index}`;
  if (!workspacePath) return null;
  return {
    id: workspaceId,
    path: workspacePath,
    title: optionalString(row.title),
  };
}

function decodeThreadSummary(raw: unknown, label: string): ThreadSummaryDTO {
  const row = recordOf(raw, label);
  return {
    id: stringValue(row.id, `${label} id`),
    title: typeof row.title === "string" ? row.title : "",
    preview: typeof row.preview === "string" ? row.preview : "",
    cwd: typeof row.cwd === "string" ? row.cwd : "",
    workspaceId: optionalString(row.workspaceId),
    provider: optionalString(row.provider),
    model: optionalString(row.model),
    reasoningEffort: optionalString(row.reasoningEffort),
    createdAt: timestampMillis(row.createdAt),
    updatedAt: timestampMillis(row.updatedAt),
    archived: booleanValue(row.archived),
    pinned: booleanValue(row.pinned),
    tokensUsed: numberValue(row.tokensUsed),
    status: asThreadStatus(row.status),
    writerHeld: booleanValue(row.writerHeld),
    origin: optionalString(row.origin),
    parentSessionId: optionalString(row.parentSessionId),
  };
}

export function decodeThreadsList(
  result: ClientModuleToolResult,
): ThreadsListDTO {
  const value = toolValue(result);
  const threadsRaw = Array.isArray(value.threads) ? value.threads : [];
  const workspacesRaw = Array.isArray(value.workspaces) ? value.workspaces : [];
  const workspaces: WorkspaceSummaryDTO[] = [];
  for (let index = 0; index < workspacesRaw.length; index += 1) {
    const decoded = decodeWorkspaceSummary(workspacesRaw[index], index);
    if (decoded) workspaces.push(decoded);
  }
  return {
    homeId: stringValue(value.homeId, "threads homeId"),
    threads: threadsRaw.map((entry, index) =>
      decodeThreadSummary(entry, `thread ${index}`),
    ),
    nextCursor: optionalString(value.nextCursor),
    workspaces,
    total: optionalNumber(value.total),
  };
}

function decodeUsage(raw: unknown): TokenUsageDTO | undefined {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return undefined;
  const row = raw as JsonRecord;
  const inputTokens = numberValue(row.inputTokens);
  const outputTokens = numberValue(row.outputTokens);
  const cacheReadTokens = numberValue(row.cacheReadTokens);
  const cacheWriteTokens = numberValue(row.cacheWriteTokens);
  const reasoningTokens = numberValue(row.reasoningTokens);
  const explicitTotal = optionalNumber(row.totalTokens);
  const totalTokens =
    explicitTotal !== undefined && explicitTotal > 0
      ? explicitTotal
      : inputTokens + outputTokens + cacheReadTokens + cacheWriteTokens;
  return {
    inputTokens,
    outputTokens,
    cacheReadTokens,
    cacheWriteTokens,
    reasoningTokens,
    totalTokens,
  };
}

function decodeItem(raw: unknown, index: number): ThreadItemDTO {
  const row = recordOf(raw, `item ${index}`);
  return {
    id:
      typeof row.id === "string" && row.id.length > 0
        ? row.id
        : `item-${index}`,
    type: asItemType(row.type),
    text: typeof row.text === "string" ? row.text : undefined,
    summary: typeof row.summary === "string" ? row.summary : undefined,
    callId: optionalString(row.callId),
    toolName: optionalString(row.toolName),
    arguments:
      typeof row.arguments === "string"
        ? row.arguments
        : row.arguments !== undefined
          ? JSON.stringify(row.arguments, null, 2)
          : undefined,
    output: typeof row.output === "string" ? row.output : undefined,
    isError: typeof row.isError === "boolean" ? row.isError : undefined,
    status: optionalString(row.status),
  };
}

function decodeTurn(raw: unknown, index: number): ThreadTurnDTO {
  const row = recordOf(raw, `turn ${index}`);
  const itemsRaw = Array.isArray(row.items) ? row.items : [];
  return {
    id:
      typeof row.id === "string" && row.id.length > 0
        ? row.id
        : `turn-${index}`,
    index: numberValue(row.index, index),
    turnNumber: numberValue(row.turnNumber, index + 1),
    status: typeof row.status === "string" ? row.status : "completed",
    provider: optionalString(row.provider),
    model: optionalString(row.model),
    startedAt: optionalTimestampMillis(row.startedAt),
    completedAt: optionalTimestampMillis(row.completedAt),
    items: itemsRaw.map(decodeItem),
    usage: decodeUsage(row.usage),
  };
}

function decodeQuestionOptions(raw: unknown): QuestionOptionDTO[] | undefined {
  if (!Array.isArray(raw)) return undefined;
  const options = raw
    .filter(
      (entry): entry is JsonRecord =>
        typeof entry === "object" && entry !== null && !Array.isArray(entry),
    )
    .map((entry) => ({
      label: typeof entry.label === "string" ? entry.label : "",
      description: optionalString(entry.description),
    }))
    .filter((entry) => entry.label.length > 0);
  return options.length > 0 ? options : undefined;
}

function decodeQuestions(raw: unknown): UserQuestionDTO[] | undefined {
  if (!Array.isArray(raw)) return undefined;
  const questions = raw
    .filter(
      (entry): entry is JsonRecord =>
        typeof entry === "object" && entry !== null && !Array.isArray(entry),
    )
    .map((entry, index): UserQuestionDTO => ({
      id:
        typeof entry.id === "string" && entry.id.length > 0
          ? entry.id
          : `question-${index}`,
      header: optionalString(entry.header),
      question: typeof entry.question === "string" ? entry.question : "",
      detail: optionalString(entry.detail),
      multiSelect:
        typeof entry.multiSelect === "boolean" ? entry.multiSelect : undefined,
      options: decodeQuestionOptions(entry.options),
      intentKind:
        entry.intentKind === "plan-review" || entry.intentKind === "approval"
          ? entry.intentKind
          : undefined,
      approveLabel: optionalString(entry.approveLabel),
      rejectLabel: optionalString(entry.rejectLabel),
    }));
  return questions.length > 0 ? questions : undefined;
}

function decodeApproval(raw: unknown, index: number): PendingApprovalDTO {
  const row = recordOf(raw, `approval ${index}`);
  return {
    approvalId: stringValue(row.approvalId, `approval ${index} approvalId`),
    threadId: typeof row.threadId === "string" ? row.threadId : "",
    turnId: optionalString(row.turnId),
    kind: asApprovalKind(row.kind),
    title: typeof row.title === "string" ? row.title : "",
    summary: typeof row.summary === "string" ? row.summary : "",
    toolName: optionalString(row.toolName),
    callId: optionalString(row.callId),
    reason: optionalString(row.reason),
    questions: decodeQuestions(row.questions),
    createdAt: timestampMillis(row.createdAt),
  };
}

function decodeActiveTurn(raw: unknown): ActiveTurnDTO | undefined {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return undefined;
  const row = raw as JsonRecord;
  if (typeof row.turnId !== "string" || !row.turnId) return undefined;
  return {
    turnId: row.turnId,
    state: typeof row.state === "string" ? row.state : "idle",
    cursor: numberValue(row.cursor),
    startedAt: optionalTimestampMillis(row.startedAt),
  };
}

export function decodeThreadRead(
  result: ClientModuleToolResult,
): ThreadReadDTO {
  const value = toolValue(result);
  const turnsRaw = Array.isArray(value.turns) ? value.turns : [];
  const approvalsRaw = Array.isArray(value.pendingApprovals)
    ? value.pendingApprovals
    : [];
  return {
    homeId: stringValue(value.homeId, "thread read homeId"),
    thread: decodeThreadSummary(value.thread, "thread"),
    turns: turnsRaw.map(decodeTurn),
    totalTurns: numberValue(value.totalTurns, turnsRaw.length),
    hasMore: booleanValue(value.hasMore),
    activeTurn: decodeActiveTurn(value.activeTurn),
    pendingApprovals: approvalsRaw.map(decodeApproval),
    permissionPreset: optionalString(value.permissionPreset),
    writerHeld: booleanValue(value.writerHeld),
  };
}

function decodePollEvent(raw: unknown, index: number): PollEventDTO {
  const row = recordOf(raw, `poll event ${index}`);
  return {
    cursor: numberValue(row.cursor),
    type: stringValue(row.type, `poll event ${index} type`),
    itemId: optionalString(row.itemId),
    turnId: optionalString(row.turnId),
    text: typeof row.text === "string" ? row.text : undefined,
    item:
      row.item && typeof row.item === "object" && !Array.isArray(row.item)
        ? decodeItem(row.item, index)
        : undefined,
    usage: decodeUsage(row.usage),
    approval:
      row.approval &&
      typeof row.approval === "object" &&
      !Array.isArray(row.approval)
        ? decodeApproval(row.approval, index)
        : undefined,
    error: optionalString(row.error),
    timestamp: optionalTimestampMillis(row.timestamp),
  };
}

export function decodeTurnPoll(result: ClientModuleToolResult): TurnPollDTO {
  const value = toolValue(result);
  const eventsRaw = Array.isArray(value.events) ? value.events : [];
  const approvalsRaw = Array.isArray(value.pendingApprovals)
    ? value.pendingApprovals
    : [];
  return {
    homeId: stringValue(value.homeId, "poll homeId"),
    threadId: stringValue(value.threadId, "poll threadId"),
    turnId: optionalString(value.turnId),
    state: typeof rowState(value.state) === "string" ? rowState(value.state) : "idle",
    cursor: numberValue(value.cursor),
    events: eventsRaw.map(decodePollEvent),
    pendingApprovals: approvalsRaw.map(decodeApproval),
    writerHeld: booleanValue(value.writerHeld),
    truncated: typeof value.truncated === "boolean" ? value.truncated : undefined,
  };
}

function rowState(value: unknown): string {
  return typeof value === "string" && value.length > 0 ? value : "idle";
}

export function decodeModelsList(
  result: ClientModuleToolResult,
): ModelsListDTO {
  const value = toolValue(result);
  const modelsRaw = Array.isArray(value.models) ? value.models : [];
  const presetsRaw = Array.isArray(value.permissionPresets)
    ? value.permissionPresets
    : [];
  return {
    homeId: stringValue(value.homeId, "models homeId"),
    defaultProvider: optionalString(value.defaultProvider),
    defaultModel: optionalString(value.defaultModel),
    defaultEffort: optionalString(value.defaultEffort),
    models: modelsRaw
      .filter(
        (entry): entry is JsonRecord =>
          typeof entry === "object" && entry !== null && !Array.isArray(entry),
      )
      .map(
        (entry): ModelDescriptorDTO => ({
          id: typeof entry.id === "string" ? entry.id : "",
          provider: typeof entry.provider === "string" ? entry.provider : "",
          providerName:
            typeof entry.providerName === "string"
              ? entry.providerName
              : typeof entry.provider === "string"
                ? entry.provider
                : "",
          displayName:
            typeof entry.displayName === "string"
              ? entry.displayName
              : typeof entry.id === "string"
                ? entry.id
                : "",
          description: optionalString(entry.description),
          efforts: stringArray(entry.efforts),
          defaultEffort: optionalString(entry.defaultEffort),
        }),
      )
      .filter((entry) => entry.id.length > 0),
    defaultPermissionPreset: optionalString(value.defaultPermissionPreset),
    permissionPresets: presetsRaw
      .filter(
        (entry): entry is JsonRecord =>
          typeof entry === "object" && entry !== null && !Array.isArray(entry),
      )
      .map(
        (entry): PermissionPresetDTO => ({
          value: typeof entry.value === "string" ? entry.value : "",
          name:
            typeof entry.name === "string"
              ? entry.name
              : typeof entry.value === "string"
                ? entry.value
                : "",
          description: optionalString(entry.description),
        }),
      )
      .filter((entry) => entry.value.length > 0),
  };
}

export function decodeAuthLoginState(
  result: ClientModuleToolResult,
): AuthLoginStateDTO {
  const value = toolValue(result);
  const decoded = decodeLoginObject(value);
  if (!decoded) {
    throw new Error("Invalid deepseek-harness auth login state");
  }
  return decoded;
}

export function decodeAuthLoginCancel(
  result: ClientModuleToolResult,
): AuthLoginCancelResultDTO {
  const value = toolValue(result);
  return {
    homeId: typeof value.homeId === "string" ? value.homeId : "",
    loginId: stringValue(value.loginId, "loginId"),
    cancelled: booleanValue(value.cancelled),
  };
}

export function decodeTaskStatus(
  result: ClientModuleToolResult,
): TaskStatusDTO {
  const value = toolValue(result);
  return {
    homeId: stringValue(value.homeId, "task status homeId"),
    threadId: stringValue(value.threadId, "task status threadId"),
    turnId: optionalString(value.turnId),
    state: rowState(value.state),
    answer: optionalString(value.answer),
    pendingApprovalsCount: numberValue(value.pendingApprovalsCount),
    tokensUsed: numberValue(value.tokensUsed),
    writerHeld: booleanValue(value.writerHeld),
    error: optionalString(value.error),
  };
}

export function decodeTurnStart(
  result: ClientModuleToolResult,
): TurnStartResultDTO {
  const value = toolValue(result);
  return {
    homeId: stringValue(value.homeId, "turn start homeId"),
    threadId: stringValue(value.threadId, "turn start threadId"),
    turnId: stringValue(value.turnId, "turn start turnId"),
    state: rowState(value.state),
    cursor: numberValue(value.cursor),
    writerHeld:
      typeof value.writerHeld === "boolean" ? value.writerHeld : undefined,
  };
}

export function decodeTurnSteer(
  result: ClientModuleToolResult,
): TurnSteerResultDTO {
  const value = toolValue(result);
  return {
    homeId: stringValue(value.homeId, "turn steer homeId"),
    threadId: stringValue(value.threadId, "turn steer threadId"),
    turnId: stringValue(value.turnId, "turn steer turnId"),
    accepted: booleanValue(value.accepted),
  };
}

export function decodeTurnCancel(
  result: ClientModuleToolResult,
): TurnCancelResultDTO {
  const value = toolValue(result);
  return {
    homeId: stringValue(value.homeId, "turn cancel homeId"),
    threadId: stringValue(value.threadId, "turn cancel threadId"),
    turnId: optionalString(value.turnId),
    cancelled: booleanValue(value.cancelled),
  };
}

export function decodeApprovalRespond(
  result: ClientModuleToolResult,
): ApprovalRespondResultDTO {
  const value = toolValue(result);
  return {
    homeId: stringValue(value.homeId, "approval respond homeId"),
    threadId: stringValue(value.threadId, "approval respond threadId"),
    approvalId: stringValue(value.approvalId, "approval respond approvalId"),
    decision: asApprovalDecision(value.decision),
    resolved: booleanValue(value.resolved),
  };
}

export function decodeThreadManage(
  result: ClientModuleToolResult,
): ThreadManageResultDTO {
  const value = toolValue(result);
  const action = value.action;
  if (
    action !== "rename" &&
    action !== "fork" &&
    action !== "archive" &&
    action !== "unarchive" &&
    action !== "pin" &&
    action !== "unpin"
  ) {
    throw new Error("Invalid deepseek-harness thread manage action");
  }
  return {
    homeId: stringValue(value.homeId, "thread manage homeId"),
    threadId: stringValue(value.threadId, "thread manage threadId"),
    action: action as ThreadManageAction,
    newThreadId: optionalString(value.newThreadId),
    title: optionalString(value.title),
    archived: typeof value.archived === "boolean" ? value.archived : undefined,
    pinned: typeof value.pinned === "boolean" ? value.pinned : undefined,
  };
}
