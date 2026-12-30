import type {
  PendingApprovalDTO,
  PollEventDTO,
  ThreadItemDTO,
  ThreadItemType,
  ThreadReadDTO,
  ThreadStatus,
  ThreadTurnDTO,
  TokenUsageDTO,
  TurnPollDTO,
} from "./contractTypes";

export interface PollApplyResult {
  thread: ThreadReadDTO | null;
  turnFinished: boolean;
}

function upsertItem(
  items: readonly ThreadItemDTO[],
  nextItem: ThreadItemDTO,
): ThreadItemDTO[] {
  const existingIndex = items.findIndex((entry) => {
    if (entry.id === nextItem.id) return true;
    if (
      nextItem.callId &&
      entry.callId &&
      entry.callId === nextItem.callId &&
      entry.type === "tool_call" &&
      nextItem.type === "tool_call"
    ) {
      return true;
    }
    return false;
  });
  if (existingIndex === -1) {
    return [...items, nextItem];
  }
  const updated = items.slice();
  updated[existingIndex] = { ...updated[existingIndex]!, ...nextItem };
  return updated;
}

function appendItemDelta(
  items: readonly ThreadItemDTO[],
  itemId: string,
  itemType: ThreadItemType,
  field: "text" | "summary" | "output",
  delta: string,
): ThreadItemDTO[] {
  const existingIndex = items.findIndex((entry) => entry.id === itemId);
  if (existingIndex === -1) {
    return [...items, { id: itemId, type: itemType, [field]: delta }];
  }
  const existing = items[existingIndex]!;
  const current = existing[field] ?? "";
  const updated = items.slice();
  updated[existingIndex] = { ...existing, [field]: current + delta };
  return updated;
}

function mergeDisjointUsage(
  existing: TokenUsageDTO | undefined,
  incoming: TokenUsageDTO,
): TokenUsageDTO {
  if (!existing) return incoming;
  const inputTokens = Math.max(existing.inputTokens, incoming.inputTokens);
  const outputTokens = Math.max(existing.outputTokens, incoming.outputTokens);
  const cacheReadTokens = Math.max(
    existing.cacheReadTokens,
    incoming.cacheReadTokens,
  );
  const cacheWriteTokens = Math.max(
    existing.cacheWriteTokens,
    incoming.cacheWriteTokens,
  );
  const reasoningTokens = Math.max(
    existing.reasoningTokens,
    incoming.reasoningTokens,
  );
  const totalTokens =
    incoming.totalTokens > 0
      ? Math.max(existing.totalTokens, incoming.totalTokens)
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

function applySingleEvent(
  turn: ThreadTurnDTO,
  event: PollEventDTO,
): ThreadTurnDTO {
  const fallbackId = event.itemId ?? `${event.type}-${turn.id}`;
  switch (event.type) {
    case "item.delta":
    case "agent_delta":
    case "text.delta":
      return {
        ...turn,
        items: appendItemDelta(
          turn.items,
          fallbackId,
          "agent_message",
          "text",
          event.text ?? "",
        ),
      };
    case "reasoning.delta":
    case "reasoning_delta":
      return {
        ...turn,
        items: appendItemDelta(
          turn.items,
          fallbackId,
          "reasoning",
          "summary",
          event.text ?? "",
        ),
      };
    case "item.started":
    case "item.completed":
    case "item_started":
    case "item_completed":
    case "tool.started":
    case "tool.completed":
      if (!event.item) return turn;
      return {
        ...turn,
        items: upsertItem(turn.items, event.item),
      };
    case "usage.updated":
    case "token_usage":
      return event.usage
        ? { ...turn, usage: mergeDisjointUsage(turn.usage, event.usage) }
        : turn;
    case "turn.error":
    case "error":
      return {
        ...turn,
        items: upsertItem(turn.items, {
          id: event.itemId ?? `error-${event.cursor}`,
          type: "error",
          text: event.error ?? event.text ?? "Turn error",
        }),
      };
    default:
      return turn;
  }
}

function reconcileApprovals(
  events: readonly PollEventDTO[],
  authoritative: readonly PendingApprovalDTO[],
): PendingApprovalDTO[] {
  let next = authoritative.slice();
  for (const event of events) {
    if (
      (event.type === "approval.requested" ||
        event.type === "approval_requested") &&
      event.approval
    ) {
      const existingIndex = next.findIndex(
        (entry) => entry.approvalId === event.approval!.approvalId,
      );
      if (existingIndex === -1) next.push(event.approval);
      else next[existingIndex] = event.approval;
    } else if (
      event.type === "approval.resolved" ||
      event.type === "approval_resolved"
    ) {
      const resolvedId = event.approval?.approvalId ?? event.itemId;
      if (resolvedId) {
        next = next.filter((entry) => entry.approvalId !== resolvedId);
      }
    }
  }
  return next;
}

export function applyPollEvents(
  current: ThreadReadDTO | null,
  poll: TurnPollDTO,
): PollApplyResult {
  if (!current || current.thread.id !== poll.threadId) {
    return { thread: current, turnFinished: false };
  }
  const targetTurnId = poll.turnId ?? current.activeTurn?.turnId;
  let turns = current.turns.slice();
  let targetIndex = targetTurnId
    ? turns.findIndex((entry) => entry.id === targetTurnId)
    : -1;

  if (
    targetTurnId &&
    targetIndex === -1 &&
    (poll.events.length > 0 || poll.state === "running")
  ) {
    const lastLoadedIndex = turns.length > 0 ? turns[turns.length - 1]!.index : -1;
    const createdIndex = Math.max(current.totalTurns, lastLoadedIndex + 1);
    const created: ThreadTurnDTO = {
      id: targetTurnId,
      index: createdIndex,
      turnNumber: createdIndex + 1,
      status: poll.state,
      items: [],
      startedAt: Date.now(),
    };
    turns.push(created);
    targetIndex = turns.length - 1;
  }

  let sawTurnCompleted = false;
  let writerHeld = poll.writerHeld || current.writerHeld;
  if (poll.state === "running" && !poll.writerHeld) {
    writerHeld = false;
  }

  for (const event of poll.events) {
    if (event.type === "writer.held" || event.type === "writer_held") {
      writerHeld = true;
      continue;
    }
    if (
      event.type === "turn.completed" ||
      event.type === "turn_completed"
    ) {
      sawTurnCompleted = true;
      if (event.usage && targetIndex !== -1) {
        turns[targetIndex] = {
          ...turns[targetIndex]!,
          usage: mergeDisjointUsage(turns[targetIndex]!.usage, event.usage),
        };
      }
      continue;
    }
    if (targetIndex !== -1) {
      turns[targetIndex] = applySingleEvent(turns[targetIndex]!, event);
    }
  }

  const isFinished =
    sawTurnCompleted ||
    poll.state === "completed" ||
    poll.state === "failed" ||
    poll.state === "interrupted" ||
    poll.state === "idle";

  if (targetIndex !== -1) {
    const targetTurn = turns[targetIndex]!;
    turns[targetIndex] = {
      ...targetTurn,
      status:
        poll.state === "idle" && sawTurnCompleted ? "completed" : poll.state,
      completedAt:
        isFinished && !targetTurn.completedAt
          ? Date.now()
          : targetTurn.completedAt,
    };
  }

  const activeTurn =
    poll.state === "running" && targetTurnId
      ? {
          turnId: targetTurnId,
          state: poll.state,
          cursor: poll.cursor,
          startedAt: current.activeTurn?.startedAt,
        }
      : undefined;

  const pendingApprovals = reconcileApprovals(
    poll.events,
    poll.pendingApprovals,
  );

  const nextStatus: ThreadStatus = writerHeld
    ? "external_active"
    : poll.state === "running"
      ? "running"
      : poll.state === "failed"
        ? "error"
        : "idle";

  const totalTokens = turns.reduce(
    (sum, turn) => sum + (turn.usage?.totalTokens ?? 0),
    0,
  );

  return {
    thread: {
      ...current,
      thread: {
        ...current.thread,
        status: nextStatus,
        writerHeld,
        tokensUsed: Math.max(current.thread.tokensUsed, totalTokens),
        updatedAt: Date.now(),
      },
      turns,
      totalTurns: Math.max(
        current.totalTurns,
        turns.length > 0 ? turns[turns.length - 1]!.index + 1 : 0,
        turns.length,
      ),
      activeTurn,
      pendingApprovals,
      writerHeld,
    },
    turnFinished: isFinished && current.activeTurn?.state === "running",
  };
}

export function appendOptimisticTurn(
  current: ThreadReadDTO | null,
  input: {
    homeId: string;
    threadId: string;
    turnId: string;
    cursor: number;
    prompt: string;
    cwd?: string;
    workspaceId?: string;
    provider?: string;
    model?: string;
    permissionPreset?: string;
    writerHeld?: boolean;
  },
): ThreadReadDTO {
  const nowMs = Date.now();
  if (input.writerHeld) {
    if (current && current.thread.id === input.threadId) {
      return {
        ...current,
        thread: {
          ...current.thread,
          status: "external_active",
          writerHeld: true,
          updatedAt: nowMs,
        },
        activeTurn: undefined,
        writerHeld: true,
      };
    }
    return {
      homeId: input.homeId,
      thread: {
        id: input.threadId,
        title: input.prompt.slice(0, 60),
        preview: input.prompt.slice(0, 120),
        cwd: input.cwd ?? "",
        workspaceId: input.workspaceId,
        provider: input.provider,
        model: input.model,
        createdAt: nowMs,
        updatedAt: nowMs,
        archived: false,
        pinned: false,
        tokensUsed: 0,
        status: "external_active",
        writerHeld: true,
      },
      turns: [],
      totalTurns: 0,
      hasMore: false,
      activeTurn: undefined,
      pendingApprovals: [],
      permissionPreset: input.permissionPreset,
      writerHeld: true,
    };
  }
  const userItem: ThreadItemDTO = {
    id: `user-${input.turnId}`,
    type: "user_message",
    text: input.prompt,
  };
  const lastLoadedIndex =
    current && current.turns.length > 0
      ? current.turns[current.turns.length - 1]!.index
      : -1;
  const nextIndex = current
    ? Math.max(current.totalTurns, lastLoadedIndex + 1)
    : 0;
  const nextTurn: ThreadTurnDTO = {
    id: input.turnId,
    index: nextIndex,
    turnNumber: nextIndex + 1,
    status: "running",
    provider: input.provider,
    model: input.model,
    startedAt: nowMs,
    items: [userItem],
  };
  if (current && current.thread.id === input.threadId) {
    const existingIndex = current.turns.findIndex(
      (entry) => entry.id === input.turnId,
    );
    const turns =
      existingIndex === -1
        ? [...current.turns, nextTurn]
        : current.turns.slice();
    return {
      ...current,
      thread: {
        ...current.thread,
        status: "running",
        writerHeld: false,
        updatedAt: nowMs,
      },
      turns,
      totalTurns: Math.max(
        current.totalTurns,
        existingIndex === -1 ? nextIndex + 1 : current.totalTurns,
        turns.length,
      ),
      activeTurn: {
        turnId: input.turnId,
        state: "running",
        cursor: input.cursor,
        startedAt: nowMs,
      },
      permissionPreset: input.permissionPreset ?? current.permissionPreset,
      writerHeld: false,
    };
  }
  return {
    homeId: input.homeId,
    thread: {
      id: input.threadId,
      title: input.prompt.slice(0, 60),
      preview: input.prompt.slice(0, 120),
      cwd: input.cwd ?? "",
      workspaceId: input.workspaceId,
      provider: input.provider,
      model: input.model,
      createdAt: nowMs,
      updatedAt: nowMs,
      archived: false,
      pinned: false,
      tokensUsed: 0,
      status: "running",
      writerHeld: false,
    },
    turns: [nextTurn],
    totalTurns: 1,
    hasMore: false,
    activeTurn: {
      turnId: input.turnId,
      state: "running",
      cursor: input.cursor,
      startedAt: nowMs,
    },
    pendingApprovals: [],
    permissionPreset: input.permissionPreset,
    writerHeld: false,
  };
}
