import { describe, expect, it } from "vitest";
import {
  decodeAccountStatus,
  decodeApprovalRespond,
  decodeAuthLoginCancel,
  decodeAuthLoginState,
  decodeModelsList,
  decodeOverview,
  decodeTaskStatus,
  decodeThreadManage,
  decodeThreadRead,
  decodeThreadsList,
  decodeTurnCancel,
  decodeTurnPoll,
  decodeTurnStart,
  decodeTurnSteer,
  sanitizeExternalUrl,
} from "./contract";
import { isConfirmationCancelled } from "./hostTypes";
import {
  deepseekHarnessPanel,
  parseDeepSeekHarnessAddress,
  threadAddress,
  workspaceAddress,
} from "./panel";
import {
  formatTokens,
  formatWalletSummary,
  labels,
} from "./translations";

function jsonReply(json: Record<string, unknown>) {
  return { content: [{ type: "json" as const, json }], isError: false };
}

describe("deepseek-harness contract decoders", () => {
  it("decodes overview with multi-home, wsl, and credential presence metadata", () => {
    const overview = decodeOverview(
      jsonReply({
        runtime: {
          available: true,
          version: "0.4.2",
          webSupported: true,
        },
        defaultHomeId: "default",
        homes: [
          {
            homeId: "default",
            label: "Default Home",
            kind: "default",
            authMode: "account",
            accountGrantConfigured: true,
            apiKeyConfigured: true,
            hasDeepSeekApiKeyEnv: false,
            cordisPatchPresent: true,
          },
          {
            homeId: "wsl:Ubuntu",
            label: "Ubuntu",
            kind: "wsl",
            distro: "Ubuntu",
            authMode: "api_key",
            accountGrantConfigured: false,
            apiKeyConfigured: false,
            hasDeepSeekApiKeyEnv: true,
            cordisPatchPresent: false,
          },
        ],
      }),
    );
    expect(overview.runtime.version).toBe("0.4.2");
    expect(overview.runtime.webSupported).toBe(true);
    expect(overview.homes).toHaveLength(2);
    expect(overview.homes[0]?.cordisPatchPresent).toBe(true);
    expect(overview.homes[1]?.kind).toBe("wsl");
    expect(overview.homes[1]?.hasDeepSeekApiKeyEnv).toBe(true);
  });

  it("decodes ready account balance and drops wallets when balance is unavailable or failed", () => {
    const ready = decodeAccountStatus(
      jsonReply({
        homeId: "default",
        authMode: "account",
        accountStatus: "credential-stored",
        profileStatus: "ready",
        profile: {
          id: "u-1",
          name: "Ada",
          contact: "ada@example.com",
        },
        balanceStatus: "ready",
        wallets: [{ currency: "CNY", balance: "42.50" }],
        bonusWallets: [{ currency: "USD", balance: "5.00" }],
        links: {
          usageUrl: "https://platform.deepseek.com/usage",
          topUpUrl: "https://platform.deepseek.com/top_up",
        },
        apiKeyConfigured: true,
        hasDeepSeekApiKeyEnv: false,
        cordisPatchPresent: true,
        localStats: {
          totalThreads: 8,
          activeThreads: 1,
          totalTokens: 150000,
          inputTokens: 90000,
          outputTokens: 30000,
          cacheReadTokens: 25000,
          cacheWriteTokens: 5000,
          reasoningTokens: 12000,
          peakDayTokens: 64000,
          daily: [
            {
              date: "2026-12-20",
              tokens: 64000,
              inputTokens: 40000,
              outputTokens: 14000,
              cacheReadTokens: 10000,
              cacheWriteTokens: 0,
              reasoningTokens: 6000,
            },
          ],
        },
        fetchedAt: 1766311200000,
      }),
    );
    expect(ready.profile?.name).toBe("Ada");
    expect(ready.wallets).toEqual([{ currency: "CNY", balance: "42.50" }]);
    expect(ready.bonusWallets).toEqual([{ currency: "USD", balance: "5.00" }]);
    expect(formatWalletSummary(labels("en"), ready)).toBe("¥42.50");

    const failed = decodeAccountStatus(
      jsonReply({
        homeId: "default",
        authMode: "account",
        accountStatus: "credential-stored",
        profileStatus: "unavailable",
        profile: { id: "ignored", name: "Ignored", contact: "" },
        balanceStatus: "failed",
        wallets: [{ currency: "CNY", balance: "0.00" }],
        bonusWallets: [{ currency: "CNY", balance: "0.00" }],
        apiKeyConfigured: false,
        hasDeepSeekApiKeyEnv: false,
        cordisPatchPresent: false,
        localStats: { totalThreads: 0, totalTokens: 0, daily: [] },
        fetchedAt: 1766311200000,
      }),
    );
    expect(failed.profile).toBeUndefined();
    expect(failed.wallets).toBeUndefined();
    expect(failed.bonusWallets).toBeUndefined();
    const summary = formatWalletSummary(labels("en"), failed);
    expect(summary).toBe("Balance check failed");
    expect(summary).not.toContain("0.00");

    const signedOut = decodeAccountStatus(
      jsonReply({
        homeId: "default",
        authMode: "none",
        accountStatus: "signed-out",
        profileStatus: "unavailable",
        balanceStatus: "unavailable",
        apiKeyConfigured: false,
        hasDeepSeekApiKeyEnv: false,
        cordisPatchPresent: false,
        localStats: { totalThreads: 0, totalTokens: 0, daily: [] },
        fetchedAt: 1766311200000,
      }),
    );
    expect(formatWalletSummary(labels("en"), signedOut)).toBe("Signed out");
    expect(formatWalletSummary(labels("en"), signedOut)).not.toContain("0.00");
  });

  it("decodes all read and write tool payloads with disjoint token sums", () => {
    const list = decodeThreadsList(
      jsonReply({
        homeId: "default",
        threads: [
          {
            id: "sess-1",
            title: "Refactor Zstd reader",
            preview: "Streaming frame decoder",
            cwd: "/workspace/harness",
            workspaceId: "ws-1",
            provider: "deepseek",
            model: "deepseek-reasoner",
            createdAt: 1766200000000,
            updatedAt: 1766300000000,
            archived: false,
            pinned: true,
            tokensUsed: 9400,
            status: "idle",
            writerHeld: false,
          },
        ],
        nextCursor: "cursor-2",
        workspaces: [{ id: "ws-1", path: "/workspace/harness", title: "Harness" }],
        total: 1,
      }),
    );
    expect(list.threads[0]?.pinned).toBe(true);
    expect(list.workspaces[0]?.title).toBe("Harness");

    const read = decodeThreadRead(
      jsonReply({
        homeId: "default",
        thread: list.threads[0],
        turns: [
          {
            id: "turn-1",
            index: 0,
            turnNumber: 1,
            status: "completed",
            provider: "deepseek",
            model: "deepseek-reasoner",
            items: [
              { id: "item-1", type: "user_message", text: "Hello" },
              {
                id: "item-2",
                type: "tool_call",
                callId: "call-1",
                toolName: "read_file",
                arguments: "{\"path\":\"go.mod\"}",
                output: "module ...",
                isError: false,
                status: "completed",
              },
            ],
            usage: {
              inputTokens: 100,
              outputTokens: 50,
              cacheReadTokens: 30,
              cacheWriteTokens: 10,
              reasoningTokens: 20,
            },
          },
        ],
        totalTurns: 1,
        hasMore: false,
        pendingApprovals: [
          {
            approvalId: "ev-q1",
            threadId: "sess-1",
            kind: "user_questions",
            title: "Confirm deployment",
            summary: "Select target",
            questions: [
              {
                id: "env",
                question: "Target environment?",
                multiSelect: true,
                options: [{ label: "staging" }, { label: "prod" }],
              },
            ],
            createdAt: 1766300001000,
          },
        ],
        permissionPreset: "auto-edit",
        writerHeld: true,
      }),
    );
    expect(read.writerHeld).toBe(true);
    expect(read.turns[0]?.usage?.totalTokens).toBe(190);
    expect(read.turns[0]?.usage?.reasoningTokens).toBe(20);
    expect(read.pendingApprovals[0]?.kind).toBe("user_questions");

    const poll = decodeTurnPoll(
      jsonReply({
        homeId: "default",
        threadId: "sess-1",
        turnId: "turn-2",
        state: "running",
        cursor: 7,
        events: [{ cursor: 7, type: "item.delta", itemId: "a1", text: "Hi" }],
        pendingApprovals: [],
        writerHeld: false,
      }),
    );
    expect(poll.cursor).toBe(7);

    const models = decodeModelsList(
      jsonReply({
        homeId: "default",
        defaultProvider: "deepseek",
        defaultModel: "deepseek-reasoner",
        defaultEffort: "high",
        models: [
          {
            id: "deepseek-reasoner",
            provider: "deepseek",
            providerName: "DeepSeek",
            displayName: "DeepSeek Reasoner",
            efforts: ["low", "medium", "high"],
          },
        ],
        defaultPermissionPreset: "default",
        permissionPresets: [
          { value: "default", name: "Default" },
          { value: "auto-edit", name: "Auto Edit" },
        ],
      }),
    );
    expect(models.models[0]?.efforts).toEqual(["low", "medium", "high"]);
    expect(models.permissionPresets).toHaveLength(2);

    const task = decodeTaskStatus(
      jsonReply({
        homeId: "default",
        threadId: "sess-1",
        turnId: "turn-2",
        state: "completed",
        answer: "Done",
        pendingApprovalsCount: 0,
        tokensUsed: 190,
        writerHeld: false,
      }),
    );
    expect(task.answer).toBe("Done");

    const login = decodeAuthLoginState(
      jsonReply({
        loginId: "attempt-1",
        homeId: "default",
        state: "pending",
        authorizeUrl: "https://platform.deepseek.com/oauth/authorize",
      }),
    );
    expect(login.authorizeUrl).toContain("deepseek.com");

    expect(
      decodeAuthLoginCancel(
        jsonReply({ homeId: "default", loginId: "attempt-1", cancelled: true }),
      ).cancelled,
    ).toBe(true);

    expect(
      decodeTurnStart(
        jsonReply({
          homeId: "default",
          threadId: "sess-1",
          turnId: "turn-2",
          cursor: 0,
          state: "running",
        }),
      ).turnId,
    ).toBe("turn-2");

    expect(
      decodeTurnSteer(
        jsonReply({
          homeId: "default",
          threadId: "sess-1",
          turnId: "turn-2",
          accepted: true,
        }),
      ).accepted,
    ).toBe(true);

    expect(
      decodeTurnCancel(
        jsonReply({
          homeId: "default",
          threadId: "sess-1",
          turnId: "turn-2",
          cancelled: true,
        }),
      ).cancelled,
    ).toBe(true);

    expect(
      decodeApprovalRespond(
        jsonReply({
          homeId: "default",
          threadId: "sess-1",
          approvalId: "ev-q1",
          decision: "submit",
          resolved: true,
        }),
      ).resolved,
    ).toBe(true);

    const managed = decodeThreadManage(
      jsonReply({
        homeId: "default",
        threadId: "sess-1",
        action: "pin",
        pinned: true,
      }),
    );
    expect(managed.action).toBe("pin");
    expect(managed.pinned).toBe(true);
  });

  it("throws on tool error or missing structured payload and detects confirmation cancel", () => {
    expect(() =>
      decodeOverview({
        content: [{ type: "text", text: "dsh binary missing" }],
        isError: true,
      }),
    ).toThrow("dsh binary missing");

    expect(() =>
      decodeOverview({
        content: [{ type: "text", text: "plain text" }],
        isError: false,
      }),
    ).toThrow("no structured content");

    const cancelled = new Error("User declined");
    cancelled.name = "ClientModuleConfirmationCancelled";
    expect(isConfirmationCancelled(cancelled)).toBe(true);
    expect(isConfirmationCancelled(new Error("other"))).toBe(false);
  });

  it("enforces strict https URL scheme validation and strips javascript/data/http URLs", () => {
    expect(sanitizeExternalUrl("https://platform.deepseek.com/usage")).toBe(
      "https://platform.deepseek.com/usage",
    );
    expect(sanitizeExternalUrl("javascript:alert(1)")).toBeUndefined();
    expect(sanitizeExternalUrl("JAVASCRIPT:alert(1)")).toBeUndefined();
    expect(
      sanitizeExternalUrl("data:text/html,<script>alert(1)</script>"),
    ).toBeUndefined();
    expect(sanitizeExternalUrl("http://platform.deepseek.com/usage")).toBeUndefined();
    expect(sanitizeExternalUrl("https://user:pass@evil.example/a")).toBeUndefined();

    const account = decodeAccountStatus(
      jsonReply({
        homeId: "default",
        authMode: "account",
        accountStatus: "credential-stored",
        profileStatus: "ready",
        profile: {
          id: "u-1",
          name: "Ada",
          contact: "ada@example.com",
          avatarUrl: "javascript:alert(1)",
        },
        balanceStatus: "ready",
        wallets: [{ currency: "CNY", balance: "10.00" }],
        links: {
          usageUrl: "javascript:alert(1)",
          topUpUrl: "data:text/html,boom",
        },
        attempt: {
          loginId: "attempt-bad",
          homeId: "default",
          state: "pending",
          authorizeUrl: "javascript:alert(2)",
        },
        apiKeyConfigured: false,
        hasDeepSeekApiKeyEnv: false,
        cordisPatchPresent: false,
        localStats: { totalThreads: 0, totalTokens: 0, daily: [] },
        fetchedAt: 1766311200000,
      }),
    );
    expect(account.links).toBeUndefined();
    expect(account.profile?.avatarUrl).toBeUndefined();
    expect(account.attempt?.authorizeUrl).toBeUndefined();

    const login = decodeAuthLoginState(
      jsonReply({
        loginId: "attempt-2",
        homeId: "default",
        state: "pending",
        authorizeUrl: "javascript:alert(1)",
      }),
    );
    expect(login.authorizeUrl).toBeUndefined();
  });
});

describe("deepseek-harness panel routing and formatting", () => {
  it("builds and parses workspace and encoded thread addresses while rejecting foreign ones", () => {
    expect(deepseekHarnessPanel.workspaceAddress).toBe(workspaceAddress);
    expect(deepseekHarnessPanel.keepMounted).toBe(true);
    expect(deepseekHarnessPanel.canOpen?.(workspaceAddress)).toBe(true);
    const deepLink = threadAddress("wsl:Ubuntu 24.04", "sess/abc");
    expect(deepseekHarnessPanel.canOpen?.(deepLink)).toBe(true);
    expect(parseDeepSeekHarnessAddress(deepLink)).toEqual({
      kind: "thread",
      homeId: "wsl:Ubuntu 24.04",
      threadId: "sess/abc",
    });
    expect(
      deepseekHarnessPanel.canOpen?.("liyanlabs-resource://other/workspace"),
    ).toBe(false);
  });

  it("formats trilingual labels and compact token counts", () => {
    expect(labels("zh-CN").pin).toBe("置顶");
    expect(labels("ja").pin).toBe("ピン留め");
    expect(formatTokens(15400)).toBe("15.4K");
    expect(formatTokens(2_500_000)).toBe("2.5M");
  });
});
