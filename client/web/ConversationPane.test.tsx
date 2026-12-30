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

describe("DeepSeekHarnessWorkspaceView history rendering", () => {
  it("renders assistant Markdown, groups 4+ traces, shows tool arg preview, and shows remaining earlier count", async () => {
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
                  label: "Default (~/.dsh)",
                  kind: "default",
                  authMode: "account",
                  hasCredentialsFile: true,
                  hasApiKeyEnv: false,
                  cordisPatchPresent: false,
                },
              ],
            });
          case "deepseek_harness.account.status":
            return jsonResult({
              homeId: "default",
              authMode: "account",
              accountStatus: "signed-in",
              profileStatus: "ready",
              profile: { name: "Tester" },
              balanceStatus: "unavailable",
              wallets: [],
              bonusWallets: [],
              localStats: {
                totalThreads: 1,
                activeThreads: 1,
                totalTokens: 1000,
                inputTokens: 500,
                outputTokens: 500,
                cacheReadTokens: 0,
                cacheWriteTokens: 0,
                reasoningTokens: 0,
                peakDayTokens: 1000,
                daily: [],
              },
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
              threads: [
                {
                  id: "sess-md",
                  title: "Rich Markdown Session",
                  preview: "Done",
                  cwd: "/work/repo",
                  createdAt: 1766300000000,
                  updatedAt: 1766300005000,
                  archived: false,
                  pinned: false,
                  tokensUsed: 1000,
                  status: "idle",
                  writerHeld: false,
                },
              ],
              workspaces: [],
              total: 1,
            });
          case "deepseek_harness.thread.read":
            return jsonResult({
              homeId: "default",
              thread: {
                id: "sess-md",
                title: "Rich Markdown Session",
                preview: "Done",
                cwd: "/work/repo",
                createdAt: 1766300000000,
                updatedAt: 1766300005000,
                archived: false,
                pinned: false,
                tokensUsed: 1000,
                status: "idle",
                writerHeld: false,
              },
              turns: [
                {
                  id: "turn-20",
                  index: 19,
                  turnNumber: 20,
                  status: "completed",
                  items: [
                    { id: "u-20", type: "user_message", text: "Summarize status" },
                    { id: "r-1", type: "reasoning", text: "Checking build logs" },
                    {
                      id: "t-1",
                      type: "tool_call",
                      callId: "c-1",
                      toolName: "shell_exec",
                      arguments: '{"cmd":"go test ./..."}',
                      output: "PASS",
                      status: "completed",
                    },
                    {
                      id: "t-2",
                      type: "tool_call",
                      callId: "c-2",
                      toolName: "read_file",
                      arguments: '{"path":"internal/service/bounds.go"}',
                      output: "ok",
                      status: "completed",
                    },
                    {
                      id: "t-3",
                      type: "tool_call",
                      callId: "c-3",
                      toolName: "edit_file",
                      arguments: '{"path":"README.md"}',
                      output: "updated",
                      status: "completed",
                    },
                    {
                      id: "a-20",
                      type: "agent_message",
                      text: "## Summary\n\nAll **checks** passed.\n\n```go\nfmt.Println(\"ok\")\n```",
                    },
                  ],
                },
              ],
              totalTurns: 20,
              hasMore: true,
              pendingApprovals: [],
              writerHeld: false,
            });
          default:
            throw new Error(`Unexpected read tool ${input.toolName}`);
        }
      },
      async () => jsonResult({}),
    );

    const { container } = render(
      <DeepSeekHarnessWorkspaceView context={ctx} />,
    );

    await waitFor(() => {
      expect(screen.getByText("Rich Markdown Session")).toBeTruthy();
    });
    fireEvent.click(screen.getByText("Rich Markdown Session"));

    await waitFor(() => {
      expect(screen.getByRole("heading", { level: 2, name: "Summary" })).toBeTruthy();
    });
    expect(container.querySelector(".dsh-plugin-md-strong")?.textContent).toBe("checks");
    expect(container.querySelector("pre code")?.textContent).toContain(
      'fmt.Println("ok")',
    );
    expect(screen.getByText(/Load earlier turns \(19 earlier\)/)).toBeTruthy();

    const groupBtn = screen.getByRole("button", {
      name: /4 steps.*3 tools.*1 thoughts/i,
    });
    expect(groupBtn.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(groupBtn);
    expect(groupBtn.getAttribute("aria-expanded")).toBe("true");
    expect(
      screen.getByRole("button", { name: /Tool.*shell_exec · go test/i }),
    ).toBeTruthy();

    dispose();
  });
});
