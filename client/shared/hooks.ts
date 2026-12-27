import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  capabilityKey,
  decodeAuthLoginState,
  decodeThreadManage,
  type AccountSnapshot,
  type AccountStatusDTO,
  type AuthLoginStateDTO,
  type OverviewSnapshot,
  type ThreadManageAction,
} from "./contract";
import {
  isConfirmationCancelled,
  type DeepSeekHarnessClientContext,
} from "./hostTypes";
import {
  parseDeepSeekHarnessAddress,
  threadAddress,
  workspaceAddress,
} from "./panel";
import { accountResourceAddress, overviewResourceAddress } from "./resources";
import { useDeepSeekHarnessConversation } from "./useDeepSeekHarnessConversation";
import {
  invokeDeepSeekHarnessAction,
  linkAbortSignal,
  useModelsList,
  useStickyResource,
  useThreadsList,
  type ThreadsQueryState,
} from "./useDeepSeekHarnessResources";

export type {
  RespondApprovalInput,
  SendTurnInput,
  StartThreadInput,
} from "./useDeepSeekHarnessConversation";

export const loginPollIntervalMs = 1500;

export interface DeepSeekHarnessWorkspaceHookOptions {
  address?: string;
  visible?: boolean;
  onAddressChange?: (address: string) => void;
}

export function useDeepSeekHarnessWorkspace(
  ctx: DeepSeekHarnessClientContext,
  options: DeepSeekHarnessWorkspaceHookOptions = {},
) {
  const { address, visible: visibleProp, onAddressChange } = options;
  const visible = visibleProp !== false;
  const parsedAddress = useMemo(
    () => parseDeepSeekHarnessAddress(address),
    [address],
  );

  const [refreshTick, setRefreshTick] = useState(0);
  const [accountForceRefresh, setAccountForceRefresh] = useState(false);
  const [threadsRefreshTick, setThreadsRefreshTick] = useState(0);
  const [selectedHomeId, setSelectedHomeId] = useState(
    parsedAddress?.kind === "thread" ? (parsedAddress.homeId ?? "") : "",
  );
  const [selectedThreadId, setSelectedThreadId] = useState<string | null>(
    parsedAddress?.kind === "thread" ? (parsedAddress.threadId ?? null) : null,
  );
  const [threadQuery, setThreadQuery] = useState<ThreadsQueryState>({
    search: "",
    archived: false,
    cwd: "",
  });
  const [loginState, setLoginState] = useState<AuthLoginStateDTO | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [managingThreadId, setManagingThreadId] = useState<string | null>(null);

  const actionControllerRef = useRef<AbortController | null>(null);

  useEffect(() => {
    if (parsedAddress?.kind === "thread" && parsedAddress.threadId) {
      if (parsedAddress.homeId) setSelectedHomeId(parsedAddress.homeId);
      setSelectedThreadId(parsedAddress.threadId);
    }
  }, [parsedAddress]);

  const available = true;
  const scopeKey = capabilityKey;

  useEffect(() => {
    const controller = new AbortController();
    actionControllerRef.current = controller;
    const unlink = linkAbortSignal(ctx.signal, controller);
    setLoginState(null);
    setActionError(null);
    return () => {
      controller.abort();
      if (actionControllerRef.current === controller) {
        actionControllerRef.current = null;
      }
      unlink();
    };
  }, [ctx]);

  const overview = useStickyResource<OverviewSnapshot>(
    ctx,
    visible ? overviewResourceAddress(refreshTick) : null,
    scopeKey,
  );

  const overviewError = useMemo(() => {
    if (overview.status !== "failed" || !overview.failure) return null;
    return overview.failure instanceof Error
      ? overview.failure.message
      : String(overview.failure);
  }, [overview.failure, overview.status]);

  const homes = overview.value?.overview.homes ?? [];
  const activeHomeId = useMemo(() => {
    if (
      selectedHomeId &&
      (homes.length === 0 ||
        homes.some((home) => home.homeId === selectedHomeId))
    ) {
      return selectedHomeId;
    }
    return overview.value?.overview.defaultHomeId ?? homes[0]?.homeId ?? "";
  }, [homes, overview.value?.overview.defaultHomeId, selectedHomeId]);

  const accountScopeKey = `${scopeKey}:${activeHomeId}`;
  const accountResource = useStickyResource<AccountSnapshot>(
    ctx,
    visible && activeHomeId
      ? accountResourceAddress(activeHomeId, refreshTick, accountForceRefresh)
      : null,
    accountScopeKey,
  );

  const accountStatus: AccountStatusDTO | undefined =
    accountResource.value?.account;

  useEffect(() => {
    if (!loginState && accountStatus?.attempt?.state === "pending") {
      setLoginState(accountStatus.attempt);
    }
  }, [accountStatus?.attempt, loginState]);

  const models = useModelsList(ctx, available, activeHomeId, refreshTick);

  const threadsList = useThreadsList(
    ctx,
    available,
    activeHomeId,
    threadQuery,
    refreshTick + threadsRefreshTick,
  );

  const handleThreadStarted = useCallback(
    (threadId: string) => {
      setSelectedThreadId(threadId);
      setThreadsRefreshTick((tick) => tick + 1);
      if (activeHomeId) {
        onAddressChange?.(threadAddress(activeHomeId, threadId));
      }
    },
    [activeHomeId, onAddressChange],
  );

  const handleTurnFinished = useCallback(() => {
    setThreadsRefreshTick((tick) => tick + 1);
    setRefreshTick((tick) => tick + 1);
  }, []);

  const conversation = useDeepSeekHarnessConversation({
    ctx,
    available,
    homeId: activeHomeId,
    selectedThreadId,
    visible,
    refreshTick,
    onThreadStarted: handleThreadStarted,
    onTurnFinished: handleTurnFinished,
  });

  const pendingLoginId =
    loginState?.state === "pending" ? loginState.loginId : null;

  useEffect(() => {
    if (!visible || !available || !pendingLoginId) {
      return;
    }
    const controller = new AbortController();
    const unlink = linkAbortSignal(ctx.signal, controller);
    let timerId: ReturnType<typeof setTimeout> | null = null;

    const pollLogin = async () => {
      if (controller.signal.aborted) return;
      try {
        const args: Record<string, unknown> = { loginId: pendingLoginId };
        if (activeHomeId) args.homeId = activeHomeId;
        const reply = await ctx.tools.call(
          {
            capabilityKey,
            toolName: "deepseek_harness.auth.login_status",
            arguments: args,
          },
          { signal: controller.signal },
        );
        if (controller.signal.aborted) return;
        const next = decodeAuthLoginState(reply);
        setLoginState(next);
        if (next.state === "pending") {
          timerId = setTimeout(() => void pollLogin(), loginPollIntervalMs);
        } else if (next.state === "completed") {
          setAccountForceRefresh(true);
          setRefreshTick((tick) => tick + 1);
        }
      } catch (caught) {
        if (!controller.signal.aborted) {
          setActionError(
            caught instanceof Error ? caught.message : String(caught),
          );
        }
      }
    };

    timerId = setTimeout(() => void pollLogin(), loginPollIntervalMs);
    return () => {
      controller.abort();
      if (timerId !== null) clearTimeout(timerId);
      unlink();
    };
  }, [visible, available, activeHomeId, ctx, pendingLoginId]);

  const selectHome = useCallback(
    (nextHomeId: string) => {
      setSelectedHomeId(nextHomeId);
      setSelectedThreadId(null);
      setAccountForceRefresh(false);
      setLoginState(null);
      setThreadQuery((current) => ({ ...current, cwd: "" }));
      onAddressChange?.(workspaceAddress);
    },
    [onAddressChange],
  );

  const selectThread = useCallback(
    (threadId: string | null) => {
      setSelectedThreadId(threadId);
      if (threadId && activeHomeId) {
        onAddressChange?.(threadAddress(activeHomeId, threadId));
      } else {
        onAddressChange?.(workspaceAddress);
      }
    },
    [activeHomeId, onAddressChange],
  );

  const refreshAll = useCallback(() => {
    setActionError(null);
    setAccountForceRefresh(true);
    setRefreshTick((tick) => tick + 1);
  }, []);

  const manageThread = useCallback(
    async (
      threadId: string,
      action: ThreadManageAction,
      title?: string,
    ): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller) return false;
      setManagingThreadId(threadId);
      setActionError(null);
      const args: Record<string, unknown> = { threadId, action };
      if (activeHomeId) args.homeId = activeHomeId;
      if (title !== undefined) args.title = title;
      try {
        const reply = await invokeDeepSeekHarnessAction(
          ctx,
          {
            capabilityKey,
            toolName: "deepseek_harness.thread.manage",
            arguments: args,
          },
          controller.signal,
        );
        if (controller.signal.aborted) return false;
        const managed = decodeThreadManage(reply);
        setThreadsRefreshTick((tick) => tick + 1);
        if (managed.action === "fork" && managed.newThreadId) {
          selectThread(managed.newThreadId);
        } else if (selectedThreadId === threadId) {
          setRefreshTick((tick) => tick + 1);
        }
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setActionError(
            caught instanceof Error ? caught.message : String(caught),
          );
        }
        return false;
      } finally {
        setManagingThreadId(null);
      }
    },
    [activeHomeId, available, ctx, selectThread, selectedThreadId],
  );

  const startLogin = useCallback(async (): Promise<boolean> => {
    const controller = actionControllerRef.current;
    if (!available || !controller) return false;
    setActionError(null);
    const args: Record<string, unknown> = {};
    if (activeHomeId) args.homeId = activeHomeId;
    try {
      const reply = await invokeDeepSeekHarnessAction(
        ctx,
        {
          capabilityKey,
          toolName: "deepseek_harness.auth.login_start",
          arguments: args,
        },
        controller.signal,
      );
      if (controller.signal.aborted) return false;
      setLoginState(decodeAuthLoginState(reply));
      return true;
    } catch (caught) {
      if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
        setActionError(
          caught instanceof Error ? caught.message : String(caught),
        );
      }
      return false;
    }
  }, [activeHomeId, available, ctx]);

  const cancelLogin = useCallback(async (): Promise<boolean> => {
    const controller = actionControllerRef.current;
    if (!available || !controller || !loginState?.loginId) {
      return false;
    }
    setActionError(null);
    const args: Record<string, unknown> = { loginId: loginState.loginId };
    if (activeHomeId) args.homeId = activeHomeId;
    try {
      await invokeDeepSeekHarnessAction(
        ctx,
        {
          capabilityKey,
          toolName: "deepseek_harness.auth.login_cancel",
          arguments: args,
        },
        controller.signal,
      );
      if (!controller.signal.aborted) {
        setLoginState((current) =>
          current ? { ...current, state: "cancelled" } : null,
        );
      }
      return true;
    } catch (caught) {
      if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
        setActionError(
          caught instanceof Error ? caught.message : String(caught),
        );
      }
      return false;
    }
  }, [activeHomeId, available, ctx, loginState?.loginId]);

  const isRefreshing =
    overview.status === "loading" ||
    accountResource.status === "loading" ||
    threadsList.loading;

  return {
    available,
    overview,
    overviewError,
    homes,
    activeHomeId,
    selectHome,
    accountResource,
    accountStatus,
    models,
    threadsList,
    threadQuery,
    setThreadQuery,
    selectedThreadId,
    selectThread,
    conversation,
    managingThreadId,
    manageThread,
    loginState,
    startLogin,
    cancelLogin,
    actionError,
    isRefreshing,
    refreshAll,
  };
}

export type DeepSeekHarnessWorkspaceModel = ReturnType<
  typeof useDeepSeekHarnessWorkspace
>;
