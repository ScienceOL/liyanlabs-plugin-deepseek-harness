import { useEffect, useMemo, useRef, useState } from "react";
import { Button, Input, Loader } from "@liyanlabs/plugin-ui";
import type { ModelDescriptorDTO } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  shortWorkspacePath,
  type DeepSeekHarnessLabels,
} from "../shared/translations";

interface ComposerBarProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
  mode: "hub" | "thread";
}

function modelKey(provider: string, modelId: string): string {
  return `${provider}\u0000${modelId}`;
}

export function ComposerBar({ model, copy, mode }: ComposerBarProps) {
  const [prompt, setPrompt] = useState("");
  const [selectedWorkspaceId, setSelectedWorkspaceId] = useState("");
  const [cwdDraft, setCwdDraft] = useState("");
  const [selectedModelKey, setSelectedModelKey] = useState("");
  const [selectedEffort, setSelectedEffort] = useState("");
  const [permissionPreset, setPermissionPreset] = useState("");
  const [openMenu, setOpenMenu] = useState<"cwd" | "options" | null>(null);
  const boxRef = useRef<HTMLDivElement | null>(null);

  const catalog = model.models.data;
  const modelList = catalog?.models ?? [];
  const presetList = catalog?.permissionPresets ?? [];

  const defaultModelEntry = useMemo<ModelDescriptorDTO | undefined>(() => {
    if (!catalog?.defaultModel) return modelList[0];
    return (
      modelList.find(
        (entry) =>
          entry.id === catalog.defaultModel &&
          (!catalog.defaultProvider ||
            entry.provider === catalog.defaultProvider),
      ) ?? modelList.find((entry) => entry.id === catalog.defaultModel)
    );
  }, [catalog?.defaultModel, catalog?.defaultProvider, modelList]);

  const selectedModelEntry = useMemo<ModelDescriptorDTO | undefined>(() => {
    if (!selectedModelKey) return undefined;
    return modelList.find(
      (entry) => modelKey(entry.provider, entry.id) === selectedModelKey,
    );
  }, [modelList, selectedModelKey]);

  const activeModelInfo = selectedModelEntry ?? defaultModelEntry;
  const efforts = activeModelInfo?.efforts ?? [];

  const threadRead = model.conversation.threadRead;
  const isWriterHeld = mode === "thread" && Boolean(threadRead?.writerHeld);
  const isRunning =
    mode === "thread" &&
    !isWriterHeld &&
    threadRead?.activeTurn?.state === "running";
  const inputDisabled = !model.available || isWriterHeld;

  useEffect(() => {
    if (mode === "hub" && model.threadQuery.cwd && !cwdDraft) {
      const matched = model.threadsList.workspaces.find(
        (workspace) => workspace.path === model.threadQuery.cwd,
      );
      setCwdDraft(model.threadQuery.cwd);
      setSelectedWorkspaceId(matched?.id ?? "");
    }
  }, [cwdDraft, mode, model.threadQuery.cwd, model.threadsList.workspaces]);

  useEffect(() => {
    if (
      mode === "thread" &&
      threadRead?.permissionPreset &&
      !permissionPreset
    ) {
      setPermissionPreset(threadRead.permissionPreset);
    }
  }, [mode, permissionPreset, threadRead?.permissionPreset]);

  useEffect(() => {
    if (selectedEffort && !efforts.includes(selectedEffort)) {
      setSelectedEffort("");
    }
  }, [efforts, selectedEffort]);

  useEffect(() => {
    if (!openMenu) return;
    const onPointerDown = (event: MouseEvent) => {
      if (boxRef.current && !boxRef.current.contains(event.target as Node)) {
        setOpenMenu(null);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpenMenu(null);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [openMenu]);

  const handleSubmit = async () => {
    const trimmed = prompt.trim();
    if (!trimmed || inputDisabled) return;
    setOpenMenu(null);
    if (mode === "thread" && threadRead && isRunning && threadRead.activeTurn) {
      const accepted = await model.conversation.steerTurn(
        threadRead.thread.id,
        threadRead.activeTurn.turnId,
        trimmed,
      );
      if (accepted) setPrompt("");
      return;
    }
    if (mode === "thread" && model.selectedThreadId && threadRead) {
      const sent = await model.conversation.sendTurn({
        threadId: threadRead.thread.id,
        prompt: trimmed,
        provider: selectedModelEntry?.provider,
        model: selectedModelEntry?.id,
        effort: selectedEffort || undefined,
        permissionPreset: permissionPreset || undefined,
      });
      if (sent) setPrompt("");
      return;
    }
    const started = await model.conversation.startThread({
      prompt: trimmed,
      workspaceId: selectedWorkspaceId || undefined,
      cwd: cwdDraft.trim() || undefined,
      provider: selectedModelEntry?.provider,
      model: selectedModelEntry?.id,
      effort: selectedEffort || undefined,
      permissionPreset: permissionPreset || undefined,
    });
    if (started) setPrompt("");
  };

  const effectivePresetValue =
    permissionPreset ||
    (mode === "thread" ? threadRead?.permissionPreset : undefined) ||
    catalog?.defaultPermissionPreset ||
    "";
  const effectivePresetLabel =
    presetList.find((preset) => preset.value === effectivePresetValue)?.name ||
    effectivePresetValue ||
    copy.defaultOption;

  const displayModel =
    activeModelInfo?.displayName ||
    catalog?.defaultModel ||
    copy.defaultOption;

  const optionsSummary = [
    displayModel,
    selectedEffort || null,
    effectivePresetLabel,
  ]
    .filter(Boolean)
    .join(" · ");

  const matchedWorkspace = model.threadsList.workspaces.find(
    (workspace) => workspace.id === selectedWorkspaceId,
  );
  const cwdLabel = matchedWorkspace
    ? matchedWorkspace.title || folderBaseName(matchedWorkspace.path)
    : cwdDraft.trim()
      ? folderBaseName(cwdDraft.trim())
      : model.threadsList.workspaces[0]
        ? model.threadsList.workspaces[0].title ||
          folderBaseName(model.threadsList.workspaces[0].path)
        : copy.defaultWorkspace;

  return (
    <div className="dsh-plugin-composer-box" data-mode={mode} ref={boxRef}>
      {model.conversation.error ? (
        <div role="alert" className="dsh-plugin-inline-alert">
          {model.conversation.error}
        </div>
      ) : null}

      <textarea
        className="dsh-plugin-composer-textarea"
        rows={2}
        value={prompt}
        onChange={(event) => setPrompt(event.target.value)}
        onKeyDown={(event) => {
          if (
            event.key === "Enter" &&
            !event.shiftKey &&
            !event.nativeEvent.isComposing
          ) {
            event.preventDefault();
            void handleSubmit();
          }
        }}
        placeholder={
          isWriterHeld
            ? copy.writerHeldBanner
            : isRunning
              ? copy.steerPlaceholder
              : mode === "hub"
                ? copy.hubPromptPlaceholder
                : copy.threadPromptPlaceholder
        }
        aria-label={isRunning ? copy.steer : copy.send}
        disabled={inputDisabled}
      />

      <div className="dsh-plugin-composer-bar">
        <div className="dsh-plugin-composer-meta">
          {mode === "hub" ? (
            <button
              type="button"
              className="dsh-plugin-meta-chip"
              data-open={openMenu === "cwd" ? "true" : "false"}
              aria-label={copy.workspaceDir}
              aria-expanded={openMenu === "cwd"}
              title={cwdDraft.trim() || copy.workspaceDir}
              disabled={inputDisabled}
              onClick={() =>
                setOpenMenu((current) => (current === "cwd" ? null : "cwd"))
              }
            >
              <svg
                width="13"
                height="13"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.4"
                aria-hidden
              >
                <path
                  d="M2.5 4.5h4l1.2 1.3h5.8v6.2H2.5z"
                  strokeLinejoin="round"
                />
              </svg>
              <span>{cwdLabel}</span>
            </button>
          ) : null}

          <button
            type="button"
            className="dsh-plugin-meta-chip"
            data-open={openMenu === "options" ? "true" : "false"}
            aria-label={copy.composerOptions}
            aria-expanded={openMenu === "options"}
            disabled={inputDisabled}
            onClick={() =>
              setOpenMenu((current) =>
                current === "options" ? null : "options",
              )
            }
          >
            <span>{optionsSummary}</span>
            <svg
              width="10"
              height="10"
              viewBox="0 0 12 12"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.5"
              aria-hidden
            >
              <path
                d="M3 4.5l3 3 3-3"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </button>
        </div>

        <div className="dsh-plugin-send-group">
          {isRunning && threadRead ? (
            <>
              <Button
                type="button"
                size="xs"
                variant="ghost"
                disabled={!model.available}
                onClick={() =>
                  void model.conversation.cancelTurn(
                    threadRead.thread.id,
                    threadRead.activeTurn?.turnId,
                  )
                }
              >
                {copy.cancelTurn}
              </Button>
              <button
                type="button"
                className="dsh-plugin-steer-btn"
                disabled={
                  inputDisabled ||
                  model.conversation.sending ||
                  !prompt.trim()
                }
                onClick={() => void handleSubmit()}
              >
                {model.conversation.sending ? (
                  <Loader size={12} aria-hidden />
                ) : null}
                {copy.steer}
              </button>
            </>
          ) : (
            <button
              type="button"
              className="dsh-plugin-send-btn"
              aria-label={copy.send}
              title={copy.send}
              disabled={
                inputDisabled ||
                model.conversation.sending ||
                !prompt.trim()
              }
              onClick={() => void handleSubmit()}
            >
              {model.conversation.sending ? (
                <Loader size={13} aria-hidden />
              ) : (
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  aria-hidden
                >
                  <path
                    d="M8 12.5V3.5M4 7.5L8 3.5l4 4"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
              )}
            </button>
          )}
        </div>
      </div>

      {mode === "hub" && openMenu === "cwd" ? (
        <div
          className="dsh-plugin-popover dsh-plugin-options-popover"
          role="dialog"
          aria-label={copy.workspaceDir}
        >
          <div className="dsh-plugin-opt-group">
            <span className="dsh-plugin-opt-label">{copy.workspaceDir}</span>
            <Input
              value={cwdDraft}
              onChange={(event) => {
                setCwdDraft(event.target.value);
                setSelectedWorkspaceId("");
              }}
              placeholder={copy.workspaceDirPlaceholder}
              aria-label={copy.workspaceDirPlaceholder}
            />
          </div>
          {model.threadsList.workspaces.length > 0 ? (
            <div className="dsh-plugin-opt-group">
              <div className="dsh-plugin-opt-pills">
                {model.threadsList.workspaces.slice(0, 8).map((workspace) => (
                  <button
                    key={workspace.id}
                    type="button"
                    className="dsh-plugin-opt-pill dsh-plugin-mono"
                    data-selected={
                      selectedWorkspaceId === workspace.id ||
                      cwdDraft === workspace.path
                        ? "true"
                        : "false"
                    }
                    title={workspace.path}
                    onClick={() => {
                      setSelectedWorkspaceId(workspace.id);
                      setCwdDraft(workspace.path);
                      setOpenMenu(null);
                    }}
                  >
                    {workspace.title || shortWorkspacePath(workspace.path)}
                  </button>
                ))}
              </div>
            </div>
          ) : null}
        </div>
      ) : null}

      {openMenu === "options" ? (
        <div
          className="dsh-plugin-popover dsh-plugin-options-popover"
          role="dialog"
          aria-label={copy.composerOptions}
        >
          <div className="dsh-plugin-opt-group">
            <span className="dsh-plugin-opt-label">{copy.modelLabel}</span>
            <div className="dsh-plugin-opt-pills">
              <button
                type="button"
                className="dsh-plugin-opt-pill"
                data-selected={!selectedModelKey ? "true" : "false"}
                onClick={() => setSelectedModelKey("")}
              >
                {defaultModelEntry?.displayName ??
                  catalog?.defaultModel ??
                  copy.defaultOption}
              </button>
              {modelList
                .filter(
                  (entry) =>
                    !defaultModelEntry ||
                    modelKey(entry.provider, entry.id) !==
                      modelKey(defaultModelEntry.provider, defaultModelEntry.id),
                )
                .map((entry) => {
                  const key = modelKey(entry.provider, entry.id);
                  return (
                    <button
                      key={key}
                      type="button"
                      className="dsh-plugin-opt-pill"
                      data-selected={
                        selectedModelKey === key ? "true" : "false"
                      }
                      title={entry.providerName}
                      onClick={() => setSelectedModelKey(key)}
                    >
                      {entry.displayName}
                    </button>
                  );
                })}
            </div>
          </div>

          {efforts.length > 0 ? (
            <div className="dsh-plugin-opt-group">
              <span className="dsh-plugin-opt-label">{copy.effortLabel}</span>
              <div className="dsh-plugin-opt-pills">
                <button
                  type="button"
                  className="dsh-plugin-opt-pill"
                  data-selected={!selectedEffort ? "true" : "false"}
                  onClick={() => setSelectedEffort("")}
                >
                  {copy.defaultOption}
                </button>
                {efforts.map((effort) => (
                  <button
                    key={effort}
                    type="button"
                    className="dsh-plugin-opt-pill"
                    data-selected={
                      selectedEffort === effort ? "true" : "false"
                    }
                    onClick={() => setSelectedEffort(effort)}
                  >
                    {effort}
                  </button>
                ))}
              </div>
            </div>
          ) : null}

          {presetList.length > 0 ? (
            <div className="dsh-plugin-opt-group">
              <span className="dsh-plugin-opt-label">
                {copy.permissionPresetLabel}
              </span>
              <div className="dsh-plugin-opt-pills">
                {presetList.map((preset) => (
                  <button
                    key={preset.value}
                    type="button"
                    className="dsh-plugin-opt-pill"
                    data-selected={
                      effectivePresetValue === preset.value ? "true" : "false"
                    }
                    title={preset.description}
                    onClick={() => setPermissionPreset(preset.value)}
                  >
                    {preset.name}
                  </button>
                ))}
              </div>
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
