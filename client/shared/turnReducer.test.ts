import { describe, expect, it } from "vitest";
import type { ThreadReadDTO } from "./contract";
import { appendOptimisticTurn, applyPollEvents } from "./turnReducer";

function baseThread(): ThreadReadDTO {
  return {
    homeId: "default",
    thread: {
      id: "sess-1",
      title: "Fix tests",
      preview: "",
      cwd: "/repo",
      createdAt: 1766300000000,
      updatedAt: 1766300000000,
      archived: false,
      pinned: false,
      tokensUsed: 0,
      status: "running",
      writerHeld: false,
    },
    turns: [
      {
        id: "turn-1",
        index: 0,
        turnNumber: 1,
        status: "running",
        items: [{ id: "user-1", type: "user_message", text: "Run tests" }],
      },
    ],
    totalTurns: 1,
    hasMore: false,
    activeTurn: { turnId: "turn-1", state: "running", cursor: 0 },
    pendingApprovals: [],
    writerHeld: false,
  };
}

describe("applyPollEvents", () => {
  it("folds reasoning, tool calls, approvals, text deltas, and disjoint token usage", () => {
    const first = applyPollEvents(baseThread(), {
      homeId: "default",
      threadId: "sess-1",
      turnId: "turn-1",
      state: "running",
      cursor: 5,
      events: [
        { cursor: 1, type: "reasoning.delta", itemId: "r-1", text: "Inspecting " },
        { cursor: 2, type: "reasoning_delta", itemId: "r-1", text: "go.mod" },
        {
          cursor: 3,
          type: "tool.started",
          item: {
            id: "tool-1",
            type: "tool_call",
            callId: "call-1",
            toolName: "exec",
            arguments: "{\"cmd\":\"go test ./...\"}",
            status: "running",
          },
        },
        {
          cursor: 4,
          type: "tool.completed",
          item: {
            id: "tool-1-done",
            type: "tool_call",
            callId: "call-1",
            toolName: "exec",
            output: "ok",
            isError: false,
            status: "completed",
          },
        },
        {
          cursor: 5,
          type: "approval.requested",
          approval: {
            approvalId: "apr-1",
            threadId: "sess-1",
            kind: "approval",
            title: "Run deploy",
            summary: "Needs confirmation",
            toolName: "bash",
            createdAt: 1766300001000,
          },
        },
      ],
      pendingApprovals: [],
      writerHeld: false,
    });

    expect(first.turnFinished).toBe(false);
    expect(first.thread?.pendingApprovals).toHaveLength(1);
    const firstTurn = first.thread?.turns[0];
    expect(firstTurn?.items.find((item) => item.id === "r-1")?.summary).toBe(
      "Inspecting go.mod",
    );
    const toolItems = firstTurn?.items.filter((item) => item.type === "tool_call");
    expect(toolItems).toHaveLength(1);
    expect(toolItems?.[0]?.output).toBe("ok");
    expect(toolItems?.[0]?.status).toBe("completed");

    const second = applyPollEvents(first.thread, {
      homeId: "default",
      threadId: "sess-1",
      turnId: "turn-1",
      state: "completed",
      cursor: 9,
      events: [
        { cursor: 6, type: "approval.resolved", itemId: "apr-1" },
        { cursor: 7, type: "item.delta", itemId: "msg-1", text: "All " },
        { cursor: 8, type: "agent_delta", itemId: "msg-1", text: "green." },
        {
          cursor: 9,
          type: "turn.completed",
          usage: {
            inputTokens: 120,
            outputTokens: 60,
            cacheReadTokens: 40,
            cacheWriteTokens: 10,
            reasoningTokens: 25,
            totalTokens: 230,
          },
        },
      ],
      pendingApprovals: [],
      writerHeld: false,
    });

    expect(second.turnFinished).toBe(true);
    expect(second.thread?.activeTurn).toBeUndefined();
    expect(second.thread?.pendingApprovals).toEqual([]);
    expect(second.thread?.turns[0]?.usage).toEqual({
      inputTokens: 120,
      outputTokens: 60,
      cacheReadTokens: 40,
      cacheWriteTokens: 10,
      reasoningTokens: 25,
      totalTokens: 230,
    });
    expect(
      second.thread?.turns[0]?.items.find((item) => item.id === "msg-1")?.text,
    ).toBe("All green.");
  });

  it("marks session external_active when writer.held arrives and supports optimistic turns", () => {
    const held = applyPollEvents(baseThread(), {
      homeId: "default",
      threadId: "sess-1",
      turnId: "turn-1",
      state: "external_active",
      cursor: 2,
      events: [{ cursor: 2, type: "writer.held" }],
      pendingApprovals: [],
      writerHeld: true,
    });
    expect(held.thread?.writerHeld).toBe(true);
    expect(held.thread?.thread.status).toBe("external_active");

    const current = baseThread();
    const ignored = applyPollEvents(current, {
      homeId: "default",
      threadId: "other-session",
      state: "completed",
      cursor: 1,
      events: [],
      pendingApprovals: [],
      writerHeld: false,
    });
    expect(ignored.thread).toBe(current);

    const optimistic = appendOptimisticTurn(null, {
      homeId: "default",
      threadId: "sess-new",
      turnId: "turn-new",
      cursor: 0,
      prompt: "Build widget",
      cwd: "/repo",
      provider: "deepseek",
      model: "deepseek-reasoner",
      permissionPreset: "auto-edit",
    });
    expect(optimistic.activeTurn?.state).toBe("running");
    expect(optimistic.permissionPreset).toBe("auto-edit");
    expect(optimistic.turns[0]?.items[0]?.text).toBe("Build widget");
  });

  it("preserves paginated totalTurns when appending optimistic turns", () => {
    const paginated: ThreadReadDTO = {
      homeId: "default",
      thread: {
        id: "sess-paged",
        title: "Paged",
        preview: "",
        cwd: "/repo",
        createdAt: 1,
        updatedAt: 2,
        archived: false,
        pinned: false,
        tokensUsed: 0,
        status: "idle",
        writerHeld: false,
      },
      turns: [
        {
          id: "turn-25",
          index: 24,
          turnNumber: 25,
          status: "completed",
          items: [{ id: "u-25", type: "user_message", text: "Turn 25" }],
        },
      ],
      totalTurns: 25,
      hasMore: true,
      pendingApprovals: [],
      writerHeld: false,
    };

    const optimistic = appendOptimisticTurn(paginated, {
      homeId: "default",
      threadId: "sess-paged",
      turnId: "turn-26",
      cursor: 10,
      prompt: "Follow up",
    });
    expect(optimistic.turns[optimistic.turns.length - 1]?.index).toBe(25);
    expect(optimistic.totalTurns).toBe(26);
  });
});
