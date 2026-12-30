import type {
  AccountStatusDTO,
  AuthMode,
  HomeKind,
  ThreadStatus,
  WalletBalanceDTO,
} from "./contractTypes";

export interface DeepSeekHarnessLabels {
  title: string;
  refresh: string;
  refreshing: string;
  refreshed: string;
  retry: string;
  home: string;
  chooseHome: string;
  allThreads: string;
  switchThread: string;
  recentThreads: string;
  archivedThreads: string;
  allWorkspaces: string;
  defaultWorkspace: string;
  searchPlaceholder: string;
  loadingThreads: string;
  loadingThread: string;
  loadingUsage: string;
  noThreads: string;
  untitledThread: string;
  loadMore: string;
  loadEarlier: string;
  loadEarlierCount: (remaining: number) => string;
  moreActions: string;
  rename: string;
  renamePlaceholder: string;
  fork: string;
  pin: string;
  unpin: string;
  pinnedBadge: string;
  archive: string;
  unarchive: string;
  save: string;
  cancel: string;
  send: string;
  steer: string;
  cancelTurn: string;
  hubPromptPlaceholder: string;
  threadPromptPlaceholder: string;
  steerPlaceholder: string;
  workspaceDir: string;
  workspaceDirPlaceholder: string;
  composerOptions: string;
  modelLabel: string;
  effortLabel: string;
  permissionPresetLabel: string;
  defaultOption: string;
  usage: string;
  usageTrends: string;
  hideTrends: string;
  recent14Days: string;
  dailyUsageTitle: string;
  localThreads: string;
  activeThreads: string;
  tokensLabel: string;
  peakDaily: string;
  inputTokens: string;
  outputTokens: string;
  cacheReadTokens: string;
  cacheWriteTokens: string;
  reasoningTokens: string;
  walletBalance: string;
  bonusBalance: string;
  balanceUnavailable: string;
  balanceFailed: string;
  signedOutLabel: string;
  accountConnected: string;
  apiKeyConfigured: string;
  apiKeyEnvActive: string;
  cordisPatchActive: string;
  signInAccount: string;
  openAuthorizeUrl: string;
  cancelSignIn: string;
  loginPending: string;
  loginCompleted: string;
  loginCancelled: string;
  loginFailed: string;
  usageLink: string;
  topUpLink: string;
  updatedAt: string;
  tabsThreads: string;
  tabsChat: string;
  statusRunning: string;
  statusExternal: string;
  statusError: string;
  statusIdle: string;
  writerHeldBanner: string;
  reasoningTitle: string;
  toolCallTitle: string;
  traceGroupSteps: string;
  traceGroupTools: string;
  traceGroupThoughts: string;
  errorTitle: string;
  approvalRequired: string;
  approvalToolTitle: string;
  approvalQuestionsTitle: string;
  allowOnce: string;
  reject: string;
  submitAnswers: string;
  answerPlaceholder: string;
  overviewFailed: string;
  runtimeMissing: string;
  runtimeNoWeb: string;
  homeKindDefault: string;
  homeKindProfile: string;
  homeKindWsl: string;
  authAccount: string;
  authApiKey: string;
  authNone: string;
  settingsTitle: string;
  settingsSubtitle: string;
  settingsRuntimeSection: string;
  settingsRuntimeReady: string;
  settingsRuntimeUnavailable: string;
  settingsWebReady: string;
  settingsWebMissing: string;
  settingsChecking: string;
  settingsInstallHint: string;
  settingsHomesSection: string;
  settingsHomesEmpty: string;
  settingsDefaultBadge: string;
  settingsAccountSection: string;
  settingsCredentialsLabel: string;
  justNow: string;
  minutesAgo: (minutes: number) => string;
  hoursAgo: (hours: number) => string;
  daysAgo: (days: number) => string;
}

const enLabels: DeepSeekHarnessLabels = {
  title: "DeepSeek Harness",
  refresh: "Refresh",
  refreshing: "Refreshing",
  refreshed: "Refreshed",
  retry: "Retry",
  home: "Home",
  chooseHome: "Select home",
  allThreads: "All sessions",
  switchThread: "Switch session",
  recentThreads: "Recent",
  archivedThreads: "Archived",
  allWorkspaces: "All folders",
  defaultWorkspace: "Workspace",
  searchPlaceholder: "Search sessions",
  loadingThreads: "Loading sessions…",
  loadingThread: "Loading session…",
  loadingUsage: "Loading usage…",
  noThreads: "No sessions yet.",
  untitledThread: "Untitled session",
  loadMore: "Load more",
  loadEarlier: "Load earlier turns",
  loadEarlierCount: (remaining) => `Load earlier turns (${remaining} earlier)`,
  moreActions: "Session actions",
  rename: "Rename",
  renamePlaceholder: "New session title",
  fork: "Fork",
  pin: "Pin",
  unpin: "Unpin",
  pinnedBadge: "Pinned",
  archive: "Archive",
  unarchive: "Unarchive",
  save: "Save",
  cancel: "Cancel",
  send: "Send",
  steer: "Steer",
  cancelTurn: "Cancel",
  hubPromptPlaceholder: "Start a new DeepSeek Harness session…",
  threadPromptPlaceholder: "Send a follow-up prompt…",
  steerPlaceholder: "Send steering input to the running turn…",
  workspaceDir: "Folder",
  workspaceDirPlaceholder: "Working directory path",
  composerOptions: "Model & permissions",
  modelLabel: "Model",
  effortLabel: "Reasoning effort",
  permissionPresetLabel: "Permissions",
  defaultOption: "Default",
  usage: "Usage & Account",
  usageTrends: "Usage",
  hideTrends: "Hide",
  recent14Days: "Last 14 days (local)",
  dailyUsageTitle: "14-day local token usage",
  localThreads: "sessions",
  activeThreads: "active",
  tokensLabel: "tokens",
  peakDaily: "Peak",
  inputTokens: "Input",
  outputTokens: "Output",
  cacheReadTokens: "Cache read",
  cacheWriteTokens: "Cache write",
  reasoningTokens: "Reasoning",
  walletBalance: "Balance",
  bonusBalance: "Bonus",
  balanceUnavailable: "Balance unavailable",
  balanceFailed: "Balance check failed",
  signedOutLabel: "Signed out",
  accountConnected: "DeepSeek Account",
  apiKeyConfigured: "API key",
  apiKeyEnvActive: "DEEPSEEK_API_KEY env",
  cordisPatchActive: "cordis.patch.yml",
  signInAccount: "Sign in with DeepSeek",
  openAuthorizeUrl: "Open browser sign-in",
  cancelSignIn: "Cancel sign-in",
  loginPending: "Waiting for DeepSeek sign-in in browser…",
  loginCompleted: "Signed in to DeepSeek.",
  loginCancelled: "Sign-in cancelled.",
  loginFailed: "Sign-in failed.",
  usageLink: "Usage console",
  topUpLink: "Top up",
  updatedAt: "Updated",
  tabsThreads: "Sessions",
  tabsChat: "Session",
  statusRunning: "Running",
  statusExternal: "Active elsewhere",
  statusError: "Error",
  statusIdle: "Idle",
  writerHeldBanner:
    "This session is currently active in another DeepSeek Harness process and is read-only here.",
  reasoningTitle: "Reasoning",
  toolCallTitle: "Tool",
  traceGroupSteps: "steps",
  traceGroupTools: "tools",
  traceGroupThoughts: "thoughts",
  errorTitle: "Error",
  approvalRequired: "Input required",
  approvalToolTitle: "Tool approval",
  approvalQuestionsTitle: "Questions",
  allowOnce: "Allow once",
  reject: "Reject",
  submitAnswers: "Submit",
  answerPlaceholder: "Optional custom answer…",
  overviewFailed: "Could not inspect DeepSeek Harness runtime.",
  runtimeMissing:
    "DeepSeek Harness CLI (dsh) was not found. Install DeepSeek Harness to run live sessions.",
  runtimeNoWeb: "This DeepSeek Harness CLI build does not support dsh web.",
  homeKindDefault: "Default",
  homeKindProfile: "Profile",
  homeKindWsl: "WSL",
  authAccount: "Account",
  authApiKey: "API key",
  authNone: "Signed out",
  settingsTitle: "DeepSeek Harness",
  settingsSubtitle:
    "Local DeepSeek Harness CLI, discovered $DSH_HOME directories, and credential presence.",
  settingsRuntimeSection: "Local runtime",
  settingsRuntimeReady: "Ready",
  settingsRuntimeUnavailable: "Unavailable",
  settingsWebReady: "dsh web ready",
  settingsWebMissing: "dsh web unavailable",
  settingsChecking: "Inspecting local runtime…",
  settingsInstallHint:
    "Install DeepSeek Harness CLI (`dsh`) or set DSH_BIN so this Runner can inspect and run sessions.",
  settingsHomesSection: "Discovered homes",
  settingsHomesEmpty: "No local $DSH_HOME directories found.",
  settingsDefaultBadge: "Default",
  settingsAccountSection: "Active account & usage",
  settingsCredentialsLabel: "Local credentials",
  justNow: "just now",
  minutesAgo: (minutes) => `${minutes}m`,
  hoursAgo: (hours) => `${hours}h`,
  daysAgo: (days) => `${days}d`,
};

const zhLabels: DeepSeekHarnessLabels = {
  title: "DeepSeek Harness",
  refresh: "刷新",
  refreshing: "刷新中",
  refreshed: "已刷新",
  retry: "重试",
  home: "主目录",
  chooseHome: "选择主目录",
  allThreads: "全部会话",
  switchThread: "切换会话",
  recentThreads: "最近",
  archivedThreads: "已归档",
  allWorkspaces: "全部目录",
  defaultWorkspace: "工作区",
  searchPlaceholder: "搜索会话",
  loadingThreads: "正在加载会话…",
  loadingThread: "正在加载对话…",
  loadingUsage: "正在读取用量…",
  noThreads: "暂无会话。",
  untitledThread: "未命名会话",
  loadMore: "加载更多",
  loadEarlier: "加载更早轮次",
  loadEarlierCount: (remaining) => `加载更早轮次（还有 ${remaining} 轮）`,
  moreActions: "会话操作",
  rename: "重命名",
  renamePlaceholder: "输入新会话标题",
  fork: "分叉",
  pin: "置顶",
  unpin: "取消置顶",
  pinnedBadge: "置顶",
  archive: "归档",
  unarchive: "取消归档",
  save: "保存",
  cancel: "取消",
  send: "发送",
  steer: "引导",
  cancelTurn: "停止",
  hubPromptPlaceholder: "发起新的 DeepSeek Harness 会话…",
  threadPromptPlaceholder: "继续发送指令…",
  steerPlaceholder: "向运行中的轮次发送引导内容…",
  workspaceDir: "工作目录",
  workspaceDirPlaceholder: "输入工作目录路径",
  composerOptions: "模型与权限",
  modelLabel: "模型",
  effortLabel: "思考强度",
  permissionPresetLabel: "权限预设",
  defaultOption: "默认",
  usage: "账号与用量",
  usageTrends: "用量",
  hideTrends: "收起",
  recent14Days: "近 14 天（本地）",
  dailyUsageTitle: "近 14 天本地 Token 用量",
  localThreads: "会话",
  activeThreads: "活跃",
  tokensLabel: "tokens",
  peakDaily: "峰值",
  inputTokens: "输入",
  outputTokens: "输出",
  cacheReadTokens: "缓存读取",
  cacheWriteTokens: "缓存写入",
  reasoningTokens: "推理",
  walletBalance: "余额",
  bonusBalance: "赠金",
  balanceUnavailable: "余额不可用",
  balanceFailed: "余额获取失败",
  signedOutLabel: "未登录",
  accountConnected: "DeepSeek 账号",
  apiKeyConfigured: "API 密钥",
  apiKeyEnvActive: "DEEPSEEK_API_KEY 环境变量",
  cordisPatchActive: "cordis.patch.yml",
  signInAccount: "登录 DeepSeek 账号",
  openAuthorizeUrl: "在浏览器中完成登录",
  cancelSignIn: "取消登录",
  loginPending: "正在等待浏览器完成 DeepSeek 登录…",
  loginCompleted: "已登录 DeepSeek。",
  loginCancelled: "已取消登录。",
  loginFailed: "登录失败。",
  usageLink: "用量控制台",
  topUpLink: "充值",
  updatedAt: "更新于",
  tabsThreads: "会话列表",
  tabsChat: "会话",
  statusRunning: "运行中",
  statusExternal: "外部活跃",
  statusError: "异常",
  statusIdle: "空闲",
  writerHeldBanner:
    "该会话正在另一个 DeepSeek Harness 进程中运行，当前页面处于只读状态。",
  reasoningTitle: "思考过程",
  toolCallTitle: "工具",
  traceGroupSteps: "个步骤",
  traceGroupTools: "次工具",
  traceGroupThoughts: "次思考",
  errorTitle: "错误",
  approvalRequired: "需要确认",
  approvalToolTitle: "工具审批",
  approvalQuestionsTitle: "问题确认",
  allowOnce: "允许本次",
  reject: "拒绝",
  submitAnswers: "提交",
  answerPlaceholder: "可选补充说明…",
  overviewFailed: "无法检测本地 DeepSeek Harness 运行时。",
  runtimeMissing: "未找到 DeepSeek Harness CLI（dsh）。请安装后运行实时会话。",
  runtimeNoWeb: "当前 DeepSeek Harness CLI 版本不支持 dsh web。",
  homeKindDefault: "默认",
  homeKindProfile: "配置档",
  homeKindWsl: "WSL",
  authAccount: "账号",
  authApiKey: "API 密钥",
  authNone: "未登录",
  settingsTitle: "DeepSeek Harness",
  settingsSubtitle:
    "本地 DeepSeek Harness CLI 状态、已发现的 $DSH_HOME 目录以及凭据配置状态。",
  settingsRuntimeSection: "本地运行时",
  settingsRuntimeReady: "就绪",
  settingsRuntimeUnavailable: "不可用",
  settingsWebReady: "dsh web 就绪",
  settingsWebMissing: "不支持 dsh web",
  settingsChecking: "正在检测本地运行时…",
  settingsInstallHint:
    "安装 DeepSeek Harness CLI（`dsh`）或配置 DSH_BIN 环境变量以启用本地会话执行。",
  settingsHomesSection: "已发现主目录",
  settingsHomesEmpty: "未发现本地 $DSH_HOME 目录。",
  settingsDefaultBadge: "默认",
  settingsAccountSection: "当前账号与本地统计",
  settingsCredentialsLabel: "本地凭据",
  justNow: "刚刚",
  minutesAgo: (minutes) => `${minutes}分钟前`,
  hoursAgo: (hours) => `${hours}小时前`,
  daysAgo: (days) => `${days}天前`,
};

const jaLabels: DeepSeekHarnessLabels = {
  title: "DeepSeek Harness",
  refresh: "更新",
  refreshing: "更新中",
  refreshed: "更新済み",
  retry: "再試行",
  home: "ホーム",
  chooseHome: "ホームを選択",
  allThreads: "すべてのセッション",
  switchThread: "セッション切替",
  recentThreads: "最近",
  archivedThreads: "アーカイブ",
  allWorkspaces: "すべてのフォルダ",
  defaultWorkspace: "ワークスペース",
  searchPlaceholder: "セッションを検索",
  loadingThreads: "セッションを読み込み中…",
  loadingThread: "会話を読み込み中…",
  loadingUsage: "使用量を読み込み中…",
  noThreads: "セッションはまだありません。",
  untitledThread: "無題のセッション",
  loadMore: "さらに読み込む",
  loadEarlier: "以前のターンを読み込む",
  loadEarlierCount: (remaining) => `以前のターンを読み込む（残り ${remaining} 件）`,
  moreActions: "セッション操作",
  rename: "名前変更",
  renamePlaceholder: "新しいセッション名",
  fork: "フォーク",
  pin: "ピン留め",
  unpin: "ピン留め解除",
  pinnedBadge: "ピン留め",
  archive: "アーカイブ",
  unarchive: "アーカイブ解除",
  save: "保存",
  cancel: "キャンセル",
  send: "送信",
  steer: "誘導",
  cancelTurn: "停止",
  hubPromptPlaceholder: "新しい DeepSeek Harness セッションを開始…",
  threadPromptPlaceholder: "続けて入力…",
  steerPlaceholder: "実行中のターンに誘導メッセージを送る…",
  workspaceDir: "フォルダ",
  workspaceDirPlaceholder: "作業ディレクトリのパス",
  composerOptions: "モデルと権限",
  modelLabel: "モデル",
  effortLabel: "推論強度",
  permissionPresetLabel: "権限プリセット",
  defaultOption: "デフォルト",
  usage: "アカウントと使用量",
  usageTrends: "使用量",
  hideTrends: "閉じる",
  recent14Days: "過去 14 日間（ローカル）",
  dailyUsageTitle: "14 日間のローカルトークン使用量",
  localThreads: "セッション",
  activeThreads: "アクティブ",
  tokensLabel: "tokens",
  peakDaily: "ピーク",
  inputTokens: "入力",
  outputTokens: "出力",
  cacheReadTokens: "キャッシュ読取",
  cacheWriteTokens: "キャッシュ書込",
  reasoningTokens: "推論",
  walletBalance: "残高",
  bonusBalance: "ボーナス",
  balanceUnavailable: "残高取得不可",
  balanceFailed: "残高取得エラー",
  signedOutLabel: "サインアウト済み",
  accountConnected: "DeepSeek アカウント",
  apiKeyConfigured: "API キー",
  apiKeyEnvActive: "DEEPSEEK_API_KEY 環境変数",
  cordisPatchActive: "cordis.patch.yml",
  signInAccount: "DeepSeek でサインイン",
  openAuthorizeUrl: "ブラウザでサインインを開く",
  cancelSignIn: "サインインをキャンセル",
  loginPending: "ブラウザでの DeepSeek サインイン完了を待機中…",
  loginCompleted: "DeepSeek にサインインしました。",
  loginCancelled: "サインインをキャンセルしました。",
  loginFailed: "サインインに失敗しました。",
  usageLink: "使用量コンソール",
  topUpLink: "チャージ",
  updatedAt: "更新",
  tabsThreads: "セッション",
  tabsChat: "セッション",
  statusRunning: "実行中",
  statusExternal: "外部で実行中",
  statusError: "エラー",
  statusIdle: "待機中",
  writerHeldBanner:
    "このセッションは別の DeepSeek Harness プロセスで使用中のため、ここでは読み取り専用です。",
  reasoningTitle: "推論",
  toolCallTitle: "ツール",
  traceGroupSteps: "ステップ",
  traceGroupTools: "ツール",
  traceGroupThoughts: "思考",
  errorTitle: "エラー",
  approvalRequired: "確認が必要",
  approvalToolTitle: "ツール承認",
  approvalQuestionsTitle: "質問",
  allowOnce: "1 回許可",
  reject: "拒否",
  submitAnswers: "送信",
  answerPlaceholder: "任意の回答を入力…",
  overviewFailed: "DeepSeek Harness ランタイムを確認できませんでした。",
  runtimeMissing:
    "DeepSeek Harness CLI（dsh）が見つかりません。ライブセッションを実行するにはインストールしてください。",
  runtimeNoWeb: "この DeepSeek Harness CLI は dsh web に対応していません。",
  homeKindDefault: "デフォルト",
  homeKindProfile: "プロファイル",
  homeKindWsl: "WSL",
  authAccount: "アカウント",
  authApiKey: "API キー",
  authNone: "未サインイン",
  settingsTitle: "DeepSeek Harness",
  settingsSubtitle:
    "ローカルの DeepSeek Harness CLI、検出された $DSH_HOME、および認証情報の構成状態。",
  settingsRuntimeSection: "ローカルランタイム",
  settingsRuntimeReady: "利用可能",
  settingsRuntimeUnavailable: "利用不可",
  settingsWebReady: "dsh web 利用可能",
  settingsWebMissing: "dsh web 未対応",
  settingsChecking: "ローカルランタイムを確認中…",
  settingsInstallHint:
    "DeepSeek Harness CLI（`dsh`）をインストールするか DSH_BIN を設定してください。",
  settingsHomesSection: "検出されたホーム",
  settingsHomesEmpty: "ローカルの $DSH_HOME が見つかりません。",
  settingsDefaultBadge: "デフォルト",
  settingsAccountSection: "アカウントと使用量",
  settingsCredentialsLabel: "ローカル認証情報",
  justNow: "たった今",
  minutesAgo: (minutes) => `${minutes}分前`,
  hoursAgo: (hours) => `${hours}時間前`,
  daysAgo: (days) => `${days}日前`,
};

export function labels(locale?: string): DeepSeekHarnessLabels {
  const normalized = (locale ?? "en").toLowerCase();
  if (normalized.startsWith("zh")) return zhLabels;
  if (normalized.startsWith("ja")) return jaLabels;
  return enLabels;
}

export function homeKindLabel(
  copy: DeepSeekHarnessLabels,
  kind: HomeKind,
): string {
  if (kind === "profile") return copy.homeKindProfile;
  if (kind === "wsl") return copy.homeKindWsl;
  return copy.homeKindDefault;
}

export function authModeLabel(
  copy: DeepSeekHarnessLabels,
  mode: AuthMode,
): string {
  if (mode === "account") return copy.authAccount;
  if (mode === "api_key") return copy.authApiKey;
  return copy.authNone;
}

export function threadStatusLabel(
  copy: DeepSeekHarnessLabels,
  status: ThreadStatus,
): string {
  if (status === "running") return copy.statusRunning;
  if (status === "external_active") return copy.statusExternal;
  if (status === "error") return copy.statusError;
  return copy.statusIdle;
}

export function formatTokens(count: number): string {
  if (!Number.isFinite(count) || count <= 0) return "0";
  if (count >= 1_000_000_000) return `${(count / 1_000_000_000).toFixed(1)}B`;
  if (count >= 1_000_000) return `${(count / 1_000_000).toFixed(1)}M`;
  if (count >= 1_000) return `${(count / 1_000).toFixed(1)}K`;
  return String(Math.round(count));
}

export function formatWalletEntry(wallet: WalletBalanceDTO): string {
  const code = wallet.currency.toUpperCase();
  if (code === "CNY" || code === "RMB") return `¥${wallet.balance}`;
  if (code === "USD") return `$${wallet.balance}`;
  return `${wallet.balance} ${code}`;
}

export function formatWalletSummary(
  copy: DeepSeekHarnessLabels,
  account: AccountStatusDTO,
): string {
  if (account.balanceStatus === "ready" && account.wallets && account.wallets.length > 0) {
    return account.wallets.map(formatWalletEntry).join(" · ");
  }
  if (account.balanceStatus === "failed") {
    return copy.balanceFailed;
  }
  if (account.accountStatus === "signed-out" && account.authMode === "none") {
    return copy.signedOutLabel;
  }
  return copy.balanceUnavailable;
}

export function formatAccountHeadline(
  copy: DeepSeekHarnessLabels,
  account: AccountStatusDTO,
): string {
  if (account.profileStatus === "ready" && account.profile?.name) {
    return account.profile.name;
  }
  if (account.authMode === "account") {
    return copy.accountConnected;
  }
  if (account.authMode === "api_key") {
    return copy.apiKeyConfigured;
  }
  return copy.signedOutLabel;
}

export function formatRelativeTime(
  copy: DeepSeekHarnessLabels,
  timestampMs: number,
): string {
  if (!timestampMs || !Number.isFinite(timestampMs)) return "";
  const deltaSeconds = Math.max(0, Math.floor((Date.now() - timestampMs) / 1000));
  if (deltaSeconds < 60) return copy.justNow;
  const deltaMinutes = Math.floor(deltaSeconds / 60);
  if (deltaMinutes < 60) return copy.minutesAgo(deltaMinutes);
  const deltaHours = Math.floor(deltaMinutes / 60);
  if (deltaHours < 24) return copy.hoursAgo(deltaHours);
  return copy.daysAgo(Math.floor(deltaHours / 24));
}

export function formatClockTime(timestampMs: number): string {
  if (!timestampMs || !Number.isFinite(timestampMs)) return "";
  const date = new Date(timestampMs);
  const hours = String(date.getHours()).padStart(2, "0");
  const minutes = String(date.getMinutes()).padStart(2, "0");
  return `${hours}:${minutes}`;
}

export function folderBaseName(dirPath: string): string {
  const trimmed = dirPath.replace(/[\\/]+$/, "");
  if (!trimmed) return dirPath;
  const parts = trimmed.split(/[\\/]/);
  return parts[parts.length - 1] || trimmed;
}

export function shortWorkspacePath(dirPath: string): string {
  const trimmed = dirPath.replace(/[\\/]+$/, "");
  const parts = trimmed.split(/[\\/]/).filter(Boolean);
  if (parts.length <= 2) return trimmed;
  return `…/${parts.slice(-2).join("/")}`;
}
