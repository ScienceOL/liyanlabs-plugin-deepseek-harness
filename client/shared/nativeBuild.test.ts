// @vitest-environment node
import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { OverviewSnapshot } from "./contract";
import type {
  ClientModuleContext,
  ClientModuleToolCall,
  ClientModuleToolResult,
  ResourceProvider,
} from "./hostTypes";
import { resourcePollIntervalMs } from "./resources";

interface BuiltArtifactFile {
  readonly path: string;
  readonly sha256: string;
  readonly size: number;
  readonly mediaType: string;
}

interface BuiltArtifact {
  readonly platform: "web" | "native";
  readonly source: string;
  readonly bytes: Buffer;
  readonly file: BuiltArtifactFile;
}

interface BuiltClientModules {
  readonly metadata: {
    readonly schema: string;
    readonly modules: readonly Record<string, unknown>[];
  };
  readonly artifacts: readonly BuiltArtifact[];
}

interface BabelCoreModule {
  transformSync(
    code: string,
    options: {
      babelrc: boolean;
      configFile: boolean;
      plugins: unknown[];
    },
  ): { code?: string | null } | null;
}

interface RegisteredModule {
  readonly id: string;
  readonly factory: (
    requireFn: (specifier: string) => unknown,
  ) => {
    apply: (
      ctx: ClientModuleContext<unknown, unknown>,
      config?: Record<string, unknown>,
    ) => void;
  };
}

const sharedDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(sharedDir, "..", "..");
const repoRequire = createRequire(path.join(repoRoot, "package.json"));

const hermesBinaries: Partial<Record<NodeJS.Platform, string>> = {
  win32: "win64-bin/hermesc.exe",
  darwin: "osx-bin/hermesc",
  linux: "linux64-bin/hermesc",
};

const nativeUiExports = {
  getLocale: () => "en",
  useTranslation: () => ({ i18n: { resolvedLanguage: "en" } }),
  View: () => null,
  Text: () => null,
  ScrollView: () => null,
  TextInput: () => null,
  Pressable: () => null,
  StyleSheet: { create: (styles: unknown) => styles, hairlineWidth: 1 },
  useThemeColors: () => ({ colors: {}, isDark: false }),
  Button: () => null,
  Select: () => null,
  Input: () => null,
  ProgressBar: () => null,
  SegmentedControl: () => null,
  CapsuleContentViewport: () => null,
  openExternalUrl: async () => true,
  spacing: { xs: 4, sm: 8, md: 12, lg: 16, xl: 20, "2xl": 24 },
  typography: {
    body: {},
    bodyMedium: {},
    bodySemibold: {},
    caption: {},
    captionMedium: {},
    footnote: {},
  },
};

async function loadBuildClientModules(): Promise<
  (options?: { write?: boolean }) => Promise<BuiltClientModules>
> {
  const moduleUrl = pathToFileURL(path.join(repoRoot, "client", "build.mjs")).href;
  const loaded = (await import(moduleUrl)) as {
    buildClientModules: (options?: {
      write?: boolean;
    }) => Promise<BuiltClientModules>;
  };
  return loaded.buildClientModules;
}

function resolveHermescPath(): string | null {
  const binaryRelativePath = hermesBinaries[process.platform];
  if (!binaryRelativePath) {
    return null;
  }
  const compilerPackagePath = repoRequire.resolve(
    "hermes-compiler/package.json",
  );
  const hermesPath = path.join(
    path.dirname(compilerPackagePath),
    "hermesc",
    binaryRelativePath,
  );
  if (!existsSync(hermesPath)) {
    throw new Error(
      `Missing hermesc binary for platform "${process.platform}" at ${hermesPath}`,
    );
  }
  return hermesPath;
}

function overviewReply(version: string): ClientModuleToolResult {
  return {
    isError: false,
    content: [
      {
        type: "json",
        json: {
          runtime: {
            available: true,
            version,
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
              apiKeyConfigured: false,
              hasDeepSeekApiKeyEnv: false,
              cordisPatchPresent: false,
            },
          ],
        },
      },
    ],
  };
}

afterEach(() => {
  vi.useRealTimers();
});

describe("native client build", () => {
  it("produces deterministic web and native artifacts that pass Babel and Hermes checks", async () => {
    const buildClientModules = await loadBuildClientModules();
    const firstBuild = await buildClientModules({ write: false });
    const secondBuild = await buildClientModules({ write: false });

    expect(firstBuild.metadata).toEqual(secondBuild.metadata);
    expect(firstBuild.artifacts.map((artifact) => artifact.platform)).toEqual([
      "web",
      "native",
    ]);
    for (let index = 0; index < firstBuild.artifacts.length; index += 1) {
      expect(firstBuild.artifacts[index].source).toBe(
        secondBuild.artifacts[index].source,
      );
      expect(firstBuild.artifacts[index].file).toEqual(
        secondBuild.artifacts[index].file,
      );
    }

    const nativeArtifact = firstBuild.artifacts.find(
      (artifact) => artifact.platform === "native",
    );
    expect(nativeArtifact).toBeDefined();
    if (!nativeArtifact) {
      throw new Error("Missing native artifact");
    }

    const babel = repoRequire("@babel/core") as BabelCoreModule;
    const transformBlockScoping = repoRequire(
      "@babel/plugin-transform-block-scoping",
    );
    expect(() =>
      babel.transformSync(nativeArtifact.source, {
        babelrc: false,
        configFile: false,
        plugins: [[transformBlockScoping, { throwIfClosureRequired: true }]],
      }),
    ).not.toThrow();

    const hermesPath = resolveHermescPath();
    if (
      process.platform === "win32" ||
      process.platform === "darwin" ||
      process.platform === "linux"
    ) {
      expect(hermesPath).not.toBeNull();
    }

    if (hermesPath) {
      const tempDir = await mkdtemp(
        path.join(tmpdir(), "liyanlabs-dsh-native-test-"),
      );
      try {
        const rawInputPath = path.join(tempDir, "native.js");
        const wrappedInputPath = path.join(tempDir, "native-wrapped.js");
        await writeFile(rawInputPath, nativeArtifact.source, "utf8");
        await writeFile(
          wrappedInputPath,
          `(function(register){"use strict";\n${nativeArtifact.source}})`,
          "utf8",
        );

        execFileSync(hermesPath, [
          "-w",
          "-ferror-limit=1",
          "-max-diagnostic-width=100",
          "-emit-binary",
          "-out",
          path.join(tempDir, "native.hbc"),
          rawInputPath,
        ]);

        execFileSync(hermesPath, [
          "-w",
          "-ferror-limit=1",
          "-max-diagnostic-width=100",
          "-emit-binary",
          "-out",
          path.join(tempDir, "native-wrapped.hbc"),
          wrappedInputPath,
        ]);
      } finally {
        await rm(tempDir, { recursive: true, force: true });
      }
    }
  }, 20_000);

  it("evaluates the native bundle via new Function and runs the overview async iterator with error recovery and clean abort", async () => {
    const buildClientModules = await loadBuildClientModules();
    const buildResult = await buildClientModules({ write: false });
    const nativeArtifact = buildResult.artifacts.find(
      (artifact) => artifact.platform === "native",
    );
    if (!nativeArtifact) {
      throw new Error("Missing native artifact");
    }

    vi.useFakeTimers();

    let registration: RegisteredModule | null = null;
    const evaluateBundle = new Function(
      "register",
      `"use strict";\n${nativeArtifact.source}`,
    ) as (registerFn: (value: RegisteredModule) => void) => void;
    evaluateBundle((value) => {
      registration = value;
    });

    expect(registration).not.toBeNull();
    if (!registration) {
      throw new Error("Native bundle did not call register()");
    }
    const registered: RegisteredModule = registration;
    expect(registered.id).toBe("deepseek-harness");
    expect(typeof registered.factory).toBe("function");

    const moduleExports = registered.factory((specifier) => {
      if (specifier === "react") return repoRequire("react");
      if (specifier === "react/jsx-runtime") {
        return repoRequire("react/jsx-runtime");
      }
      if (specifier === "@liyanlabs/plugin-ui") return nativeUiExports;
      throw new Error(`Unexpected external import "${specifier}"`);
    });
    expect(typeof moduleExports.apply).toBe("function");

    let registeredProvider: ResourceProvider<OverviewSnapshot> | null = null;
    const recordedCalls: ClientModuleToolCall[] = [];
    const transientFailure = new Error("overview temporarily unavailable");
    const moduleController = new AbortController();

    const ctx: ClientModuleContext<unknown, unknown> = {
      signal: moduleController.signal,
      effect(factory) {
        const cleanup = factory();
        return async () => {
          if (typeof cleanup === "function") {
            await cleanup();
          }
        };
      },
      sidebarRightTabs: {
        register() {
          return () => {};
        },
      },
      settings: {
        register() {
          return async () => {};
        },
      },
      resources: {
        register(provider) {
          registeredProvider = provider as unknown as ResourceProvider<OverviewSnapshot>;
          return async () => {};
        },
        source() {
          return {
            getSnapshot: () => ({
              status: "none",
              value: undefined,
              failure: undefined,
            }),
            subscribe: () => () => {},
          };
        },
        pin() {
          return () => {};
        },
      },
      tools: {
        async call(input) {
          recordedCalls.push(input);
          if (recordedCalls.length === 1) {
            return overviewReply("0.4.2");
          }
          if (recordedCalls.length === 2) {
            throw transientFailure;
          }
          if (recordedCalls.length === 3) {
            return overviewReply("0.4.3");
          }
          throw new Error("Unexpected extra tool call");
        },
      },
    };

    moduleExports.apply(ctx, {});

    expect(registeredProvider).not.toBeNull();
    if (!registeredProvider) {
      throw new Error("Native apply() did not register a resource provider");
    }
    const provider: ResourceProvider<OverviewSnapshot> = registeredProvider;
    expect(provider.protocol).toBe("deepseek-harness");

    const streamController = new AbortController();
    const iterable = provider.open(
      "liyanlabs-resource://deepseek-harness/overview?refresh=0",
      { signal: streamController.signal },
    );
    const iterator = iterable[Symbol.asyncIterator]();

    const firstResult = await iterator.next();
    expect(firstResult.done).toBe(false);
    expect(firstResult.value.ok).toBe(true);
    if (!firstResult.value.ok) {
      throw new Error("Expected first overview frame to succeed");
    }
    expect(firstResult.value.value.overview.runtime.version).toBe("0.4.2");
    expect(firstResult.value.value.overview.defaultHomeId).toBe("default");
    expect(firstResult.value.value.overview.homes).toHaveLength(1);
    expect(recordedCalls).toHaveLength(1);
    expect(recordedCalls[0].toolName).toBe("deepseek_harness.overview");
    expect(vi.getTimerCount()).toBe(0);

    const secondPromise = iterator.next();
    await vi.advanceTimersByTimeAsync(resourcePollIntervalMs);
    const secondResult = await secondPromise;
    expect(secondResult.done).toBe(false);
    expect(secondResult.value).toEqual({
      ok: false,
      error: transientFailure,
    });
    expect(recordedCalls).toHaveLength(2);
    expect(vi.getTimerCount()).toBe(0);

    const thirdPromise = iterator.next();
    await vi.advanceTimersByTimeAsync(resourcePollIntervalMs);
    const thirdResult = await thirdPromise;
    expect(thirdResult.done).toBe(false);
    expect(thirdResult.value.ok).toBe(true);
    if (!thirdResult.value.ok) {
      throw new Error("Expected third overview frame to recover");
    }
    expect(thirdResult.value.value.overview.runtime.version).toBe("0.4.3");
    expect(recordedCalls).toHaveLength(3);
    expect(vi.getTimerCount()).toBe(0);

    const fourthPromise = iterator.next();
    await vi.advanceTimersByTimeAsync(0);
    expect(vi.getTimerCount()).toBe(1);

    streamController.abort();
    const finalResult = await fourthPromise;
    expect(finalResult).toEqual({ done: true, value: undefined });
    expect(vi.getTimerCount()).toBe(0);

    moduleController.abort();
  }, 20_000);
});
