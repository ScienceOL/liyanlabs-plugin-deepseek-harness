import { useCallback, useEffect, useRef, useState } from "react";
import {
  capabilityKey,
  decodeThreadRead,
  decodeTurnPoll,
  decodeTurnStart,
  type ApprovalDecision,
  type QuestionAnswerInput,
  type ThreadReadDTO,
} from "./contract";
import {
  isConfirmationCancelled,
  type DeepSeekHarnessClientContext,
} from "./hostTypes";
import { appendOptimisticTurn, applyPollEvents } from "./turnReducer";
import {
  invokeDeepSeekHarnessAction,
  linkAbortSignal,
} from "./useDeepSeekHarnessResources";

export const turnPollIntervalMs = 500;
const pageSize = 20;

export interface StartThreadInput {
  prompt: string;
  cwd?: string;
  workspaceId?: string;
  provider?: string;
  model?: string;
  effort?: string;
  permissionPreset?: string;
}

export interface SendTurnInput {
  threadId: string;
  prompt: string;
  provider?: string;
  model?: string;
  effort?: string;
  permissionPreset?: string;
}

export interface RespondApprovalInput {
  threadId: string;
  approvalId: string;
  decision: ApprovalDecision;
  answers?: QuestionAnswerInput[];
}

interface ConversationOptions {
  ctx: DeepSeekHarnessClientContext;
  available: boolean;
  homeId: string;
  selectedThreadId: string | null;
  visible: boolean;
  refreshTick: number;
  onThreadStarted: (threadId: string) => void;
  onTurnFinished: () => void;
}

export function useDeepSeekHarnessConversation({
  ctx,
  available,
  homeId,
  selectedThreadId,
  visible,
  refreshTick,
  onThreadStarted,
  onTurnFinished,
}: ConversationOptions) {
  const [threadRead, setThreadRead] = useState<ThreadReadDTO | null>(null);
  const [loading, setLoading] = useState(false);
  const [loadingEarlier, setLoadingEarlier] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [resolvingApprovalId, setResolvingApprovalId] = useState<string | null>(
    null,
  );

  const cursorRef = useRef<number>(0);
  const skipNextReadForIdRef = useRef<string | null>(null);
  const actionControllerRef = useRef<AbortController | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    actionControllerRef.current = controller;
    const unlink = linkAbortSignal(ctx.signal, controller);
    return () => {
      controller.abort();
      if (actionControllerRef.current === controller) {
        actionControllerRef.current = null;
      }
      unlink();
    };
  }, [ctx, homeId]);

  useEffect(() => {
    if (!available || !selectedThreadId) {
      setThreadRead(null);
      setLoading(false);
      setError(null);
      cursorRef.current = 0;
      return;
    }
    if (skipNextReadForIdRef.current === selectedThreadId) {
      skipNextReadForIdRef.current = null;
      return;
    }
    const controller = new AbortController();
    const unlink = linkAbortSignal(ctx.signal, controller);
    setLoading(true);
    setError(null);
    const args: Record<string, unknown> = {
      threadId: selectedThreadId,
      limit: pageSize,
    };
    if (homeId) args.homeId = homeId;
    ctx.tools
      .call(
        {
          capabilityKey,
          toolName: "deepseek_harness.thread.read",
          arguments: args,
        },
        { signal: controller.signal },
      )
      .then((reply) => {
        if (controller.signal.aborted) return;
        const decoded = decodeThreadRead(reply);
        setThreadRead(decoded);
        cursorRef.current = decoded.activeTurn?.cursor ?? 0;
        setLoading(false);
      })
      .catch((caught) => {
        if (controller.signal.aborted) return;
        setError(caught instanceof Error ? caught.message : String(caught));
        setLoading(false);
      });
    return () => {
      controller.abort();
      unlink();
    };
  }, [ctx, available, homeId, selectedThreadId, refreshTick]);

  const shouldPoll = Boolean(
    visible &&
      available &&
      selectedThreadId &&
      threadRead?.thread.id === selectedThreadId &&
      (threadRead.activeTurn?.state === "running" ||
        threadRead.pendingApprovals.length > 0),
  );

  useEffect(() => {
    if (!shouldPoll || !selectedThreadId) return;
    const controller = new AbortController();
    const unlink = linkAbortSignal(ctx.signal, controller);
    let timerId: ReturnType<typeof setTimeout> | null = null;

    const pollOnce = async () => {
      if (controller.signal.aborted) return;
      const args: Record<string, unknown> = {
        threadId: selectedThreadId,
        afterCursor: cursorRef.current,
      };
      if (homeId) args.homeId = homeId;
      try {
        const reply = await ctx.tools.call(
          {
            capabilityKey,
            toolName: "deepseek_harness.turn.poll",
            arguments: args,
          },
          { signal: controller.signal },
        );
        if (controller.signal.aborted) return;
        const poll = decodeTurnPoll(reply);
        cursorRef.current = Math.max(cursorRef.current, poll.cursor);
        let finished = false;
        setThreadRead((current) => {
          const applied = applyPollEvents(current, poll);
          finished = applied.turnFinished;
          return applied.thread;
        });
        if (finished) {
          onTurnFinished();
        }
        if (poll.state === "running" || poll.pendingApprovals.length > 0) {
          timerId = setTimeout(() => void pollOnce(), turnPollIntervalMs);
        }
      } catch (caught) {
        if (controller.signal.aborted) return;
        setError(caught instanceof Error ? caught.message : String(caught));
      }
    };

    timerId = setTimeout(() => void pollOnce(), turnPollIntervalMs);
    return () => {
      controller.abort();
      if (timerId !== null) clearTimeout(timerId);
      unlink();
    };
  }, [shouldPoll, selectedThreadId, ctx, homeId, onTurnFinished]);

  const loadEarlierTurns = useCallback(async () => {
    if (!available || !threadRead || !threadRead.hasMore) return;
    if (loadingEarlier) return;
    const controller = actionControllerRef.current;
    if (!controller || controller.signal.aborted) return;
    setLoadingEarlier(true);
    const earliestIndex = Math.max(0, threadRead.turns[0]?.index ?? 0);
    const tailOffset = Math.max(0, threadRead.totalTurns - earliestIndex);
    const args: Record<string, unknown> = {
      threadId: threadRead.thread.id,
      turnOffset: tailOffset,
      limit: pageSize,
    };
    if (homeId) args.homeId = homeId;
    try {
      const reply = await ctx.tools.call(
        {
          capabilityKey,
          toolName: "deepseek_harness.thread.read",
          arguments: args,
        },
        { signal: controller.signal },
      );
      if (controller.signal.aborted) return;
      const older = decodeThreadRead(reply);
      setThreadRead((current) => {
        if (!current || current.thread.id !== older.thread.id) return current;
        const seen = new Set(current.turns.map((turn) => turn.id));
        const prepended = older.turns.filter((turn) => !seen.has(turn.id));
        const mergedTurns = [...prepended, ...current.turns];
        const nextEarliestIndex = mergedTurns[0]?.index ?? 0;
        return {
          ...current,
          turns: mergedTurns,
          totalTurns: Math.max(current.totalTurns, older.totalTurns, mergedTurns.length),
          hasMore: prepended.length > 0 && nextEarliestIndex > 0,
        };
      });
    } catch (caught) {
      if (!controller.signal.aborted) {
        setError(caught instanceof Error ? caught.message : String(caught));
      }
    } finally {
      setLoadingEarlier(false);
    }
  }, [available, ctx, homeId, loadingEarlier, threadRead]);

  const startThread = useCallback(
    async (input: StartThreadInput): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller || sending) return false;
      const prompt = input.prompt.trim();
      if (!prompt) return false;
      setSending(true);
      setError(null);
      const args: Record<string, unknown> = { prompt };
      if (homeId) args.homeId = homeId;
      if (input.workspaceId) args.workspaceId = input.workspaceId;
      else if (input.cwd?.trim()) args.cwd = input.cwd.trim();
      if (input.provider) args.provider = input.provider;
      if (input.model) args.model = input.model;
      if (input.effort) args.effort = input.effort;
      if (input.permissionPreset) args.permissionPreset = input.permissionPreset;
      try {
        const reply = await invokeDeepSeekHarnessAction(
          ctx,
          {
            capabilityKey,
            toolName: "deepseek_harness.thread.start",
            arguments: args,
          },
          controller.signal,
        );
        if (controller.signal.aborted) return false;
        const started = decodeTurnStart(reply);
        cursorRef.current = started.cursor;
        skipNextReadForIdRef.current = started.threadId;
        setThreadRead(
          appendOptimisticTurn(null, {
            homeId: started.homeId,
            threadId: started.threadId,
            turnId: started.turnId,
            cursor: started.cursor,
            prompt,
            cwd: input.cwd?.trim(),
            workspaceId: input.workspaceId,
            provider: input.provider,
            model: input.model,
            permissionPreset: input.permissionPreset,
            writerHeld: started.writerHeld,
          }),
        );
        onThreadStarted(started.threadId);
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      } finally {
        setSending(false);
      }
    },
    [available, ctx, homeId, onThreadStarted, sending],
  );

  const sendTurn = useCallback(
    async (input: SendTurnInput): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller || sending) return false;
      const prompt = input.prompt.trim();
      if (!prompt) return false;
      setSending(true);
      setError(null);
      const args: Record<string, unknown> = {
        threadId: input.threadId,
        prompt,
      };
      if (homeId) args.homeId = homeId;
      if (input.provider) args.provider = input.provider;
      if (input.model) args.model = input.model;
      if (input.effort) args.effort = input.effort;
      if (input.permissionPreset) args.permissionPreset = input.permissionPreset;
      try {
        const reply = await invokeDeepSeekHarnessAction(
          ctx,
          {
            capabilityKey,
            toolName: "deepseek_harness.turn.send",
            arguments: args,
          },
          controller.signal,
        );
        if (controller.signal.aborted) return false;
        const started = decodeTurnStart(reply);
        cursorRef.current = started.cursor;
        setThreadRead((current) =>
          appendOptimisticTurn(current, {
            homeId: started.homeId,
            threadId: started.threadId,
            turnId: started.turnId,
            cursor: started.cursor,
            prompt,
            provider: input.provider,
            model: input.model,
            permissionPreset: input.permissionPreset,
            writerHeld: started.writerHeld,
          }),
        );
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      } finally {
        setSending(false);
      }
    },
    [available, ctx, homeId, sending],
  );

  const steerTurn = useCallback(
    async (threadId: string, turnId: string, prompt: string): Promise<boolean> => {
      const controller = actionControllerRef.current;
      const trimmed = prompt.trim();
      if (!available || !controller || !trimmed) return false;
      setSending(true);
      setError(null);
      const args: Record<string, unknown> = {
        threadId,
        prompt: trimmed,
      };
      if (turnId) args.turnId = turnId;
      if (homeId) args.homeId = homeId;
      try {
        await invokeDeepSeekHarnessAction(
          ctx,
          {
            capabilityKey,
            toolName: "deepseek_harness.turn.steer",
            arguments: args,
          },
          controller.signal,
        );
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      } finally {
        setSending(false);
      }
    },
    [available, ctx, homeId],
  );

  const cancelTurn = useCallback(
    async (threadId: string, turnId?: string): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller) return false;
      setError(null);
      const args: Record<string, unknown> = { threadId };
      if (homeId) args.homeId = homeId;
      if (turnId) args.turnId = turnId;
      try {
        await invokeDeepSeekHarnessAction(
          ctx,
          {
            capabilityKey,
            toolName: "deepseek_harness.turn.cancel",
            arguments: args,
          },
          controller.signal,
        );
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      }
    },
    [available, ctx, homeId],
  );

  const respondApproval = useCallback(
    async (input: RespondApprovalInput): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller) return false;
      setResolvingApprovalId(input.approvalId);
      setError(null);
      const args: Record<string, unknown> = {
        threadId: input.threadId,
        approvalId: input.approvalId,
        decision: input.decision,
      };
      if (homeId) args.homeId = homeId;
      if (input.answers && input.answers.length > 0) args.answers = input.answers;
      try {
        await invokeDeepSeekHarnessAction(
          ctx,
          {
            capabilityKey,
            toolName: "deepseek_harness.approval.respond",
            arguments: args,
          },
          controller.signal,
        );
        if (!controller.signal.aborted) {
          setThreadRead((current) => {
            if (!current || current.thread.id !== input.threadId) return current;
            return {
              ...current,
              pendingApprovals: current.pendingApprovals.filter(
                (entry) => entry.approvalId !== input.approvalId,
              ),
            };
          });
        }
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      } finally {
        setResolvingApprovalId(null);
      }
    },
    [available, ctx, homeId],
  );

  return {
    threadRead,
    loading,
    loadingEarlier,
    sending,
    error,
    resolvingApprovalId,
    loadEarlierTurns,
    startThread,
    sendTurn,
    steerTurn,
    cancelTurn,
    respondApproval,
  };
}
