import React from "react";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type {
  ClientModuleToolCall,
  ClientModuleToolResult,
  DeepSeekHarnessClientContext,
  ResourceProvider,
  ResourceSnapshot,
} from "../shared/hostTypes";
import { registerDeepSeekHarnessResources } from "../shared/resources";
import { DeepSeekHarnessSettingsView } from "./DeepSeekHarnessSettingsView";
import { DeepSeekHarnessWorkspaceView } from "./DeepSeekHarnessWorkspaceView";
import { apply } from "./index";
import { SignInSection } from "./SignInSection";
import { UsageStatusStrip } from "./UsageSummary";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import { labels } from "../shared/translations";

function jsonResult(json: Record<string, unknown>): ClientModuleToolResult {
  return { content: [{ type: "json", json }], isError: false };
}

function createMockContext(
  onCall: (input: ClientModuleToolCall) => Promise<ClientModuleToolResult>,
  onAction: (input: ClientModuleToolCall) => Promise<ClientModuleToolResult>,
) {
  const controller = new AbortController();
  const providers = new Map<string, ResourceProvider>();
  const records = new Map<
    string,
    {
      snapshot: ResourceSnapshot<unknown>;
      listeners: Set<() => void>;
      abort?: AbortController;
    }
  >();

  function getRecord(address: string) {
    let record = records.get(address);
    if (!record) {
      record = {
        snapshot: { status: "loading", value: undefined, failure: undefined },
        listeners: new Set(),
      };
      records.set(address, record);
    }
    return record;
  }

  function startAddress(address: string) {
    const record = getRecord(address);
    if (record.abort) return;
    const protocol = new URL(address).hostname;
    const provider = providers.get(protocol);
    if (!provider) return;
    const runController = new AbortController();
    record.abort = runController;
    void (async () => {
      for await (const frame of provider.open(address, {
        signal: runController.signal,
      })) {
        if (runController.signal.aborted) break;
        record.snapshot = frame.ok
          ? { status: "live", value: frame.value, failure: undefined }
          : {
              status: "failed",
              value: record.snapshot.value,
              failure: frame.error,
            };
        for (const listener of [...record.listeners]) listener();
      }
    })();
  }

  const ctx: DeepSeekHarnessClientContext = {
    signal: controller.signal,
    effect: (factory) => {
      const cleanupFn = factory();
      return async () => {
        if (typeof cleanupFn === "function") await cleanupFn();
      };
    },
    resources: {
      register: (provider) => {
        providers.set(provider.protocol, provider);
        return async () => {
          providers.delete(provider.protocol);
        };
      },
      source: <Value,>(address: string) => {
        const record = getRecord(address);
        return {
          getSnapshot: () => record.snapshot as ResourceSnapshot<Value>,
          subscribe: (listener: () => void) => {
            record.listeners.add(listener);
            return () => record.listeners.delete(listener);
          },
        };
      },
      pin: (address, signal) => {
        startAddress(address);
        const release = () => {
          const record = records.get(address);
          record?.abort?.abort();
          if (record) record.abort = undefined;
        };
        signal.addEventListener("abort", release, { once: true });
        return release;
      },
    },
    tools: {
      call: async (input) => {
        expect("connectionId" in input).toBe(false);
        return onCall(input);
      },
      callAction: async (input) => {
        expect("connectionId" in input).toBe(false);
        return onAction(input);
      },
    },
  };

  registerDeepSeekHarnessResources(ctx);
  return { ctx, dispose: () => controller.abort() };
}

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("DeepSeekHarnessWorkspaceView", () => {
  it("renders Hub wallets + 14-day sparkline, polls sign-in, collapses traces, resolves tool approval, steers/cancels, and opens balance popover", async () => {
    let pollCount = 0;
    let loginChecks = 0;
    const actionsCalled: Array<{
      toolName: string;
      args: Record<string, unknown>;
    }> = [];

    const threadSummary = {
      id: "sess-1",
      title: "Implement Zstd reader",
      preview: "Streaming frame decoder",
      cwd: "/workspace/dsh-plugin",
      workspaceId: "ws-1",
      provider: "deepseek",
      model: "deepseek-reasoner",
      createdAt: 1766200000000,
      updatedAt: 1766300000000,
      archived: false,
      pinned: true,
      tokensUsed: 18500,
      status: "running",
      writerHeld: false,
    };

    const { ctx, dispose } = createMockContext(
      async (input) => {
        switch (input.toolName) {
          case "deepseek_harness.overview":
            return jsonResult({
              runtime: { available: true, version: "0.4.2", webSupported: true },
              defaultHomeId: "default",
              homes: [
                {
                  homeId: "default",
                  label: "Primary",
                  kind: "default",
                  authMode: "account",
                  accountGrantConfigured: true,
                  apiKeyConfigured: true,
                  hasDeepSeekApiKeyEnv: false,
                  cordisPatchPresent: true,
                },
              ],
            });
          case "deepseek_harness.account.status":
            return jsonResult({
              homeId: "default",
              authMode: "account",
              accountStatus: "credential-stored",
              profileStatus: "ready",
              profile: {
                id: "u-1",
                name: "DeepSeek Dev",
                contact: "dev@liyanlabs.com",
              },
              balanceStatus: "ready",
              wallets: [{ currency: "CNY", balance: "88.50" }],
              bonusWallets: [{ currency: "CNY", balance: "12.00" }],
              apiKeyConfigured: true,
              hasDeepSeekApiKeyEnv: false,
              cordisPatchPresent: true,
              localStats: {
                totalThreads: 6,
                activeThreads: 1,
                totalTokens: 120000,
                inputTokens: 70000,
                outputTokens: 30000,
                cacheReadTokens: 15000,
                cacheWriteTokens: 5000,
                reasoningTokens: 10000,
                peakDayTokens: 48000,
                daily: [
                  {
                    date: "2026-12-20",
                    tokens: 48000,
                    inputTokens: 28000,
                    outputTokens: 12000,
                    cacheReadTokens: 8000,
                    cacheWriteTokens: 0,
                    reasoningTokens: 4000,
                  },
                ],
              },
              fetchedAt: 1766300000000,
            });
          case "deepseek_harness.models.list":
            return jsonResult({
              homeId: "default",
              defaultProvider: "deepseek",
              defaultModel: "deepseek-reasoner",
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
            });
          case "deepseek_harness.threads.list":
            return jsonResult({
              homeId: "default",
              threads: [threadSummary],
              workspaces: [
                {
                  id: "ws-1",
                  path: "/workspace/dsh-plugin",
                  title: "DSH Plugin",
                },
              ],
            });
          case "deepseek_harness.thread.read":
            return jsonResult({
              homeId: "default",
              thread: threadSummary,
              turns: [
                {
                  id: "turn-1",
                  index: 0,
                  turnNumber: 1,
                  status: "running",
                  model: "deepseek-reasoner",
                  items: [
                    { id: "u-1", type: "user_message", text: "Run go test" },
                    {
                      id: "r-1",
                      type: "reasoning",
                      summary: "Checking zstd frames",
                    },
                    {
                      id: "t-1",
                      type: "tool_call",
                      callId: "call-1",
                      toolName: "shell_exec",
                      arguments: "{\"cmd\":\"go test ./...\"}",
                      output: "PASS",
                      isError: false,
                      status: "completed",
                    },
                  ],
                },
              ],
              totalTurns: 1,
              hasMore: false,
              activeTurn: { turnId: "turn-1", state: "running", cursor: 1 },
              pendingApprovals: [
                {
                  approvalId: "apr-tool",
                  threadId: "sess-1",
                  kind: "approval",
                  title: "Approve shell_exec",
                  summary: "Run go test in workspace",
                  toolName: "shell_exec",
                  createdAt: 1766300001000,
                },
              ],
              writerHeld: false,
            });
          case "deepseek_harness.turn.poll":
            pollCount += 1;
            return jsonResult({
              homeId: "default",
              threadId: "sess-1",
              turnId: "turn-1",
              state: "completed",
              cursor: 2,
              events: [
                {
                  cursor: 2,
                  type: "item.delta",
                  itemId: "msg-final",
                  text: "All tests pass!",
                },
                { cursor: 3, type: "turn.completed" },
              ],
              pendingApprovals: [],
              writerHeld: false,
            });
          case "deepseek_harness.auth.login_status":
            loginChecks += 1;
            return jsonResult({
              loginId: "login-7",
              homeId: "default",
              state: "completed",
            });
          default:
            throw new Error(`Unexpected read tool ${input.toolName}`);
        }
      },
      async (input) => {
        actionsCalled.push({ toolName: input.toolName, args: input.arguments });
        switch (input.toolName) {
          case "deepseek_harness.approval.respond":
            return jsonResult({
              homeId: "default",
              threadId: "sess-1",
              approvalId: "apr-tool",
              decision: input.arguments.decision,
              resolved: true,
            });
          case "deepseek_harness.turn.steer":
            return jsonResult({
              homeId: "default",
              threadId: "sess-1",
              turnId: "turn-1",
              accepted: true,
            });
          case "deepseek_harness.turn.cancel":
            return jsonResult({
              homeId: "default",
              threadId: "sess-1",
              turnId: "turn-1",
              cancelled: true,
            });
          case "deepseek_harness.auth.login_start":
            return jsonResult({
              loginId: "login-7",
              homeId: "default",
              state: "pending",
              authorizeUrl: "https://platform.deepseek.com/oauth/authorize",
            });
          default:
            return jsonResult({});
        }
      },
    );

    render(<DeepSeekHarnessWorkspaceView context={ctx} />);

    await waitFor(() => {
      expect(screen.getByText("Implement Zstd reader")).toBeTruthy();
      expect(screen.getByText("Pinned")).toBeTruthy();
      expect(screen.getByText("DeepSeek Dev")).toBeTruthy();
      expect(screen.getByText("¥88.50")).toBeTruthy();
      expect(screen.getByText("¥12.00")).toBeTruthy();
    });

    fireEvent.click(screen.getByRole("button", { name: "Usage" }));
    await waitFor(() => {
      expect(screen.getByLabelText("14-day local token usage")).toBeTruthy();
      expect(screen.getByText(/Input: 70\.0K/)).toBeTruthy();
      expect(screen.getByText(/Reasoning: 10\.0K/)).toBeTruthy();
    });

    fireEvent.click(
      screen.getByRole("button", { name: "Sign in with DeepSeek" }),
    );
    await waitFor(() => {
      expect(screen.getByText("Open browser sign-in")).toBeTruthy();
    });

    await waitFor(
      () => {
        expect(loginChecks).toBeGreaterThanOrEqual(1);
        expect(screen.getByText("Signed in to DeepSeek.")).toBeTruthy();
      },
      { timeout: 3000 },
    );

    fireEvent.click(screen.getByText("Implement Zstd reader"));

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "All sessions" })).toBeTruthy();
      expect(screen.getByText("Approve shell_exec")).toBeTruthy();
    });

    const toolTrace = screen.getByRole("button", { name: /Tool.*shell_exec/i });
    expect(toolTrace.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("PASS")).toBeNull();
    fireEvent.click(toolTrace);
    expect(toolTrace.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("PASS")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Allow once" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "deepseek_harness.approval.respond" &&
            entry.args.decision === "allowed-once",
        ),
      ).toBe(true);
    });

    const steerBox = screen.getByPlaceholderText(
      "Send steering input to the running turn…",
    );
    fireEvent.change(steerBox, { target: { value: "Focus on zstd package" } });
    fireEvent.click(screen.getByRole("button", { name: "Steer" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "deepseek_harness.turn.steer" &&
            entry.args.prompt === "Focus on zstd package",
        ),
      ).toBe(true);
    });

    await waitFor(
      () => {
        expect(screen.getByText("All tests pass!")).toBeTruthy();
      },
      { timeout: 2500 },
    );
    const pollsAtCompletion = pollCount;
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 650));
    });
    expect(pollCount).toBe(pollsAtCompletion);

    fireEvent.click(screen.getByRole("button", { name: "Usage & Account" }));
    await waitFor(() => {
      expect(
        screen.getByRole("dialog", { name: "Usage & Account" }),
      ).toBeTruthy();
      expect(screen.getByText("dev@liyanlabs.com")).toBeTruthy();
    });

    dispose();
  });

  it("never fabricates 0.00 balance, handles user_questions multi-select, writerHeld read-only banner, Hub actions, and startThread", async () => {
    const actionsCalled: Array<{
      toolName: string;
      args: Record<string, unknown>;
    }> = [];
    const readQueries: Array<{
      toolName: string;
      args: Record<string, unknown>;
    }> = [];

    const existingThread = {
      id: "sess-existing",
      title: "Review architecture",
      preview: "Check session writer lock",
      cwd: "/workspace/core",
      workspaceId: "ws-core",
      createdAt: 1766200000000,
      updatedAt: 1766300000000,
      archived: false,
      pinned: false,
      tokensUsed: 4200,
      status: "external_active",
      writerHeld: true,
    };

    const { ctx, dispose } = createMockContext(
      async (input) => {
        readQueries.push({ toolName: input.toolName, args: input.arguments });
        switch (input.toolName) {
          case "deepseek_harness.overview":
            return jsonResult({
              runtime: { available: true, version: "0.4.2", webSupported: true },
              defaultHomeId: "default",
              homes: [
                {
                  homeId: "default",
                  label: "Primary",
                  kind: "default",
                  authMode: "none",
                  accountGrantConfigured: false,
                  apiKeyConfigured: false,
                  hasDeepSeekApiKeyEnv: false,
                  cordisPatchPresent: false,
                },
              ],
            });
          case "deepseek_harness.account.status":
            return jsonResult({
              homeId: "default",
              authMode: "none",
              accountStatus: "signed-out",
              profileStatus: "unavailable",
              balanceStatus: "unavailable",
              apiKeyConfigured: false,
              hasDeepSeekApiKeyEnv: false,
              cordisPatchPresent: false,
              localStats: {
                totalThreads: 1,
                activeThreads: 0,
                totalTokens: 4200,
                inputTokens: 2000,
                outputTokens: 2200,
                cacheReadTokens: 0,
                cacheWriteTokens: 0,
                reasoningTokens: 0,
                peakDayTokens: 4200,
                daily: [],
              },
              fetchedAt: 1766300000000,
            });
          case "deepseek_harness.models.list":
            return jsonResult({
              homeId: "default",
              defaultProvider: "deepseek",
              defaultModel: "deepseek-chat",
              models: [
                {
                  id: "deepseek-chat",
                  provider: "deepseek",
                  providerName: "DeepSeek",
                  displayName: "DeepSeek Chat",
                  efforts: [],
                },
                {
                  id: "deepseek-reasoner",
                  provider: "deepseek",
                  providerName: "DeepSeek",
                  displayName: "DeepSeek Reasoner",
                  efforts: ["low", "high"],
                },
              ],
              defaultPermissionPreset: "default",
              permissionPresets: [
                { value: "default", name: "Default" },
                { value: "auto-edit", name: "Auto Edit" },
              ],
            });
          case "deepseek_harness.threads.list":
            return jsonResult({
              homeId: "default",
              threads: [existingThread],
              workspaces: [
                { id: "ws-core", path: "/workspace/core", title: "Core" },
              ],
            });
          case "deepseek_harness.thread.read":
            return jsonResult({
              homeId: "default",
              thread: existingThread,
              turns: [
                {
                  id: "turn-1",
                  index: 0,
                  turnNumber: 1,
                  status: "completed",
                  items: [
                    { id: "msg-u", type: "user_message", text: "Select options" },
                  ],
                },
              ],
              totalTurns: 1,
              hasMore: false,
              pendingApprovals: [
                {
                  approvalId: "apr-questions",
                  threadId: "sess-existing",
                  kind: "user_questions",
                  title: "Deployment options",
                  summary: "Choose target modules",
                  questions: [
                    {
                      id: "modules",
                      header: "Modules",
                      question: "Which modules to include?",
                      multiSelect: true,
                      options: [{ label: "web" }, { label: "native" }],
                    },
                  ],
                  createdAt: 1766300001000,
                },
              ],
              writerHeld: true,
            });
          case "deepseek_harness.turn.poll":
            return jsonResult({
              homeId: "default",
              threadId: String(input.arguments.threadId),
              state: "idle",
              cursor: 1,
              events: [],
              pendingApprovals: [],
              writerHeld: true,
            });
          default:
            return jsonResult({});
        }
      },
      async (input) => {
        actionsCalled.push({ toolName: input.toolName, args: input.arguments });
        if (input.toolName === "deepseek_harness.thread.start") {
          return jsonResult({
            homeId: "default",
            threadId: "sess-started",
            turnId: "turn-started",
            cursor: 0,
            state: "running",
          });
        }
        if (input.toolName === "deepseek_harness.thread.manage") {
          return jsonResult({
            homeId: "default",
            threadId: String(input.arguments.threadId),
            action: input.arguments.action,
            title: input.arguments.title,
            pinned: input.arguments.action === "pin",
          });
        }
        return jsonResult({
          homeId: "default",
          threadId: "sess-existing",
          approvalId: "apr-questions",
          decision: input.arguments.decision,
          resolved: true,
        });
      },
    );

    render(<DeepSeekHarnessWorkspaceView context={ctx} />);

    await waitFor(() => {
      expect(screen.getByText("Review architecture")).toBeTruthy();
      expect(screen.getAllByText("Signed out").length).toBeGreaterThanOrEqual(
        1,
      );
    });
    expect(screen.queryByText(/0\.00/)).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Session actions" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Pin" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "deepseek_harness.thread.manage" &&
            entry.args.action === "pin",
        ),
      ).toBe(true);
    });

    fireEvent.click(screen.getByRole("button", { name: "Session actions" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Rename" }));
    const renameInput = screen.getByPlaceholderText("New session title");
    fireEvent.change(renameInput, { target: { value: "Architecture v2" } });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "deepseek_harness.thread.manage" &&
            entry.args.action === "rename" &&
            entry.args.title === "Architecture v2",
        ),
      ).toBe(true);
    });

    fireEvent.click(screen.getByText("Review architecture"));
    await waitFor(() => {
      expect(
        screen.getByText(
          "This session is currently active in another DeepSeek Harness process and is read-only here.",
        ),
      ).toBeTruthy();
      expect(screen.getByText("Which modules to include?")).toBeTruthy();
    });

    const composerInput = screen.getByRole("textbox", { name: "Send" });
    expect((composerInput as HTMLTextAreaElement).disabled).toBe(true);

    fireEvent.click(screen.getByRole("button", { name: "web" }));
    fireEvent.click(screen.getByRole("button", { name: "native" }));
    fireEvent.change(
      screen.getByRole("textbox", { name: "Which modules to include?" }),
      { target: { value: "Include tests" } },
    );
    fireEvent.click(screen.getByRole("button", { name: "Submit" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "deepseek_harness.approval.respond" &&
            entry.args.decision === "submit" &&
            JSON.stringify(entry.args.answers) ===
              JSON.stringify([
                {
                  id: "modules",
                  selected: ["web", "native"],
                  custom: "Include tests",
                },
              ]),
        ),
      ).toBe(true);
    });

    fireEvent.click(screen.getByRole("button", { name: "All sessions" }));
    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Model & permissions" })).toBeTruthy();
    });

    fireEvent.click(screen.getByRole("button", { name: "Model & permissions" }));
    fireEvent.click(screen.getByRole("button", { name: "DeepSeek Reasoner" }));
    fireEvent.click(screen.getByRole("button", { name: "high" }));
    fireEvent.click(screen.getByRole("button", { name: "Auto Edit" }));

    const hubPrompt = screen.getByPlaceholderText(
      "Start a new DeepSeek Harness session…",
    );
    fireEvent.change(hubPrompt, { target: { value: "Audit session reader" } });
    fireEvent.click(screen.getByRole("button", { name: "Send" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "deepseek_harness.thread.start" &&
            entry.args.prompt === "Audit session reader" &&
            entry.args.provider === "deepseek" &&
            entry.args.model === "deepseek-reasoner" &&
            entry.args.effort === "high" &&
            entry.args.permissionPreset === "auto-edit",
        ),
      ).toBe(true);
    });

    fireEvent.click(screen.getByRole("button", { name: "All sessions" }));
    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Archived" })).toBeTruthy();
    });
    fireEvent.click(screen.getByRole("button", { name: "Archived" }));
    await waitFor(() => {
      expect(
        readQueries.some(
          (entry) =>
            entry.toolName === "deepseek_harness.threads.list" &&
            entry.args.archived === true,
        ),
      ).toBe(true);
    });

    dispose();
  });

  it("renders DeepSeekHarnessSettingsView with runtime version and credential presence chips", async () => {
    const { ctx, dispose } = createMockContext(
      async (input) => {
        expect(input.toolName).toBe("deepseek_harness.overview");
        return jsonResult({
          runtime: { available: true, version: "0.4.2", webSupported: true },
          defaultHomeId: "default",
          homes: [
            {
              homeId: "default",
              label: "Primary",
              kind: "default",
              authMode: "account",
              accountGrantConfigured: true,
              apiKeyConfigured: true,
              hasDeepSeekApiKeyEnv: true,
              cordisPatchPresent: true,
            },
          ],
        });
      },
      async () => {
        throw new Error("settings page must not call write actions");
      },
    );

    render(<DeepSeekHarnessSettingsView context={ctx} />);

    await waitFor(() => {
      expect(screen.getByText("v0.4.2")).toBeTruthy();
      expect(screen.getByText("dsh web ready")).toBeTruthy();
      expect(screen.getByText("Primary")).toBeTruthy();
      expect(screen.getByText("DeepSeek Account")).toBeTruthy();
      expect(screen.getByText("API key")).toBeTruthy();
      expect(screen.getByText("DEEPSEEK_API_KEY env")).toBeTruthy();
      expect(screen.getByText("cordis.patch.yml")).toBeTruthy();
    });

    dispose();
  });

  it("rejects non-empty config, registers panel/settings, injects scrollbar CSS, and cleans up", async () => {
    const cleanups: Array<() => void | Promise<void>> = [];
    const controller = new AbortController();
    const registeredPanels: string[] = [];
    let settingsRegistered = false;

    const hostCtx = {
      signal: controller.signal,
      effect: (factory: () => void | (() => void | Promise<void>)) => {
        const cleanupFn = factory();
        if (typeof cleanupFn === "function") cleanups.push(cleanupFn);
        return async () => {
          if (typeof cleanupFn === "function") await cleanupFn();
        };
      },
      resources: {
        register: () => async () => {},
        source: () => ({
          getSnapshot: () => ({
            status: "loading" as const,
            value: undefined,
            failure: undefined,
          }),
          subscribe: () => () => {},
        }),
        pin: () => () => {},
      },
      tools: {
        call: async () => jsonResult({}),
        callAction: async () => jsonResult({}),
      },
      sidebarRightTabs: {
        register: (definition: { id: string }) => {
          registeredPanels.push(definition.id);
          return async () => {};
        },
      },
      settings: {
        register: () => {
          settingsRegistered = true;
          return async () => {};
        },
      },
    };

    expect(() => apply(hostCtx, { unexpected: true })).toThrow(
      "configuration must be empty",
    );

    apply(hostCtx);
    expect(registeredPanels).toEqual(["deepseek-harness"]);
    expect(settingsRegistered).toBe(true);

    const styleNode = document.head.querySelector(
      'style[data-liyan-deepseek-harness="true"]',
    );
    expect(styleNode).toBeTruthy();
    const css = styleNode?.textContent ?? "";
    expect(css).toContain("color-scheme:light");
    expect(css).toContain("color-scheme:dark");
    expect(css).toContain("::-webkit-scrollbar{width:8px;height:8px}");
    expect(css).toContain(
      "::-webkit-scrollbar-button{display:none;width:0;height:0}",
    );
    expect(css).toContain("@supports not selector(::-webkit-scrollbar)");
    expect(css).toContain("overscroll-behavior:contain");

    for (const cleanupFn of cleanups) {
      await cleanupFn();
    }
    expect(
      document.head.querySelector('style[data-liyan-deepseek-harness="true"]'),
    ).toBeNull();
  });

  it("loads newest turns first and reaches turn 0 across a 30-turn thread via Load earlier turns", async () => {
    const totalTurns = 30;
    const allTurns = Array.from({ length: totalTurns }, (_, index) => ({
      id: `turn-${index + 1}`,
      index,
      turnNumber: index + 1,
      status: "completed",
      items: [
        {
          id: `u-${index}`,
          type: "user_message",
          text: `Turn ${index} user prompt`,
        },
        {
          id: `a-${index}`,
          type: "agent_message",
          text: `Turn ${index} assistant answer`,
        },
      ],
    }));
    const threadSummary = {
      id: "sess-30",
      title: "Long 30-turn session",
      preview: "Turn 29 assistant answer",
      cwd: "/workspace/long",
      createdAt: 1766200000000,
      updatedAt: 1766300000000,
      archived: false,
      pinned: false,
      tokensUsed: 9000,
      status: "idle",
      writerHeld: false,
    };
    const readCalls: Array<Record<string, unknown>> = [];

    const { ctx, dispose } = createMockContext(
      async (input) => {
        switch (input.toolName) {
          case "deepseek_harness.overview":
            return jsonResult({
              runtime: { available: true, version: "0.4.2", webSupported: true },
              defaultHomeId: "default",
              homes: [
                {
                  homeId: "default",
                  label: "Primary",
                  kind: "default",
                  authMode: "account",
                  accountGrantConfigured: true,
                  apiKeyConfigured: false,
                  hasDeepSeekApiKeyEnv: false,
                  cordisPatchPresent: false,
                },
              ],
            });
          case "deepseek_harness.account.status":
            return jsonResult({
              homeId: "default",
              authMode: "account",
              accountStatus: "credential-stored",
              profileStatus: "unavailable",
              balanceStatus: "unavailable",
              apiKeyConfigured: false,
              hasDeepSeekApiKeyEnv: false,
              cordisPatchPresent: false,
              localStats: { totalThreads: 1, totalTokens: 9000, daily: [] },
              fetchedAt: 1766300000000,
            });
          case "deepseek_harness.models.list":
            return jsonResult({
              homeId: "default",
              models: [],
              permissionPresets: [],
            });
          case "deepseek_harness.threads.list":
            return jsonResult({
              homeId: "default",
              threads: [threadSummary],
              workspaces: [],
            });
          case "deepseek_harness.thread.read": {
            readCalls.push(input.arguments);
            const turnOffset =
              typeof input.arguments.turnOffset === "number"
                ? input.arguments.turnOffset
                : 0;
            const limit =
              typeof input.arguments.limit === "number"
                ? input.arguments.limit
                : 50;
            const end = Math.max(0, totalTurns - turnOffset);
            const start = Math.max(0, end - limit);
            return jsonResult({
              homeId: "default",
              thread: threadSummary,
              turns: allTurns.slice(start, end),
              totalTurns,
              hasMore: start > 0,
              pendingApprovals: [],
              writerHeld: false,
            });
          }
          default:
            return jsonResult({});
        }
      },
      async () => jsonResult({}),
    );

    render(<DeepSeekHarnessWorkspaceView context={ctx} />);
    await waitFor(() => {
      expect(screen.getByText("Long 30-turn session")).toBeTruthy();
    });

    fireEvent.click(screen.getByText("Long 30-turn session"));
    await waitFor(() => {
      expect(screen.getByText("Turn 29 assistant answer")).toBeTruthy();
      expect(screen.getByText("Turn 10 user prompt")).toBeTruthy();
      expect(screen.queryByText("Turn 0 user prompt")).toBeNull();
      expect(
        screen.getByRole("button", { name: /Load earlier turns/ }),
      ).toBeTruthy();
    });

    fireEvent.click(screen.getByRole("button", { name: /Load earlier turns/ }));
    await waitFor(() => {
      expect(screen.getByText("Turn 0 user prompt")).toBeTruthy();
      expect(screen.getByText("Turn 9 assistant answer")).toBeTruthy();
      expect(screen.getByText("Turn 29 assistant answer")).toBeTruthy();
      expect(
        screen.queryByRole("button", { name: /Load earlier turns/ }),
      ).toBeNull();
    });

    expect(readCalls).toHaveLength(2);
    expect(readCalls[0]?.turnOffset).toBeUndefined();
    expect(readCalls[1]?.turnOffset).toBe(20);
    expect(readCalls[1]?.limit).toBe(20);

    dispose();
  });

  it("never renders unsafe javascript: or data: hrefs in UsageStatusStrip or SignInSection even with raw DTOs", () => {
    const unsafeModel = {
      available: true,
      homes: [],
      activeHomeId: "default",
      overview: { status: "live", value: undefined },
      accountResource: { status: "live", value: undefined },
      accountStatus: {
        homeId: "default",
        authMode: "account",
        accountStatus: "credential-stored",
        profileStatus: "unavailable",
        balanceStatus: "ready",
        wallets: [{ currency: "CNY", balance: "10.00" }],
        links: {
          usageUrl: "javascript:alert(1)",
          topUpUrl: "data:text/html,<script>alert(1)</script>",
        },
        apiKeyConfigured: false,
        hasDeepSeekApiKeyEnv: false,
        cordisPatchPresent: false,
        localStats: {
          totalThreads: 0,
          activeThreads: 0,
          totalTokens: 0,
          inputTokens: 0,
          outputTokens: 0,
          cacheReadTokens: 0,
          cacheWriteTokens: 0,
          reasoningTokens: 0,
          peakDayTokens: 0,
          daily: [],
        },
        fetchedAt: 1766300000000,
      },
      loginState: {
        loginId: "login-unsafe",
        homeId: "default",
        state: "pending",
        authorizeUrl: "javascript:alert(2)",
      },
      startLogin: async () => false,
      cancelLogin: async () => false,
      refreshAll: () => {},
    } as unknown as DeepSeekHarnessWorkspaceModel;

    const copy = labels("en");
    const { container } = render(
      <>
        <UsageStatusStrip model={unsafeModel} copy={copy} />
        <SignInSection model={unsafeModel} copy={copy} />
      </>,
    );

    expect(container.querySelectorAll("a")).toHaveLength(0);
    expect(screen.queryByText(copy.usageLink)).toBeNull();
    expect(screen.queryByText(copy.topUpLink)).toBeNull();
    expect(screen.queryByText(copy.openAuthorizeUrl)).toBeNull();
  });
});
