import { useEffect, useMemo, useState } from "react";
import {
  Button,
  Input,
  Pressable,
  Select,
  StyleSheet,
  Text,
  TextInput,
  View,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import type { ModelDescriptorDTO } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  type DeepSeekHarnessLabels,
} from "../shared/translations";

const defaultSentinel = "__default__";

function modelKey(provider: string, modelId: string): string {
  return `${provider}\u0000${modelId}`;
}

interface ComposerNativeProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
  mode: "hub" | "thread";
}

export function ComposerNative({ model, copy, mode }: ComposerNativeProps) {
  const { colors } = useThemeColors();
  const [prompt, setPrompt] = useState("");
  const [selectedWorkspaceId, setSelectedWorkspaceId] =
    useState(defaultSentinel);
  const [cwdDraft, setCwdDraft] = useState("");
  const [selectedModel, setSelectedModel] = useState(defaultSentinel);
  const [selectedEffort, setSelectedEffort] = useState(defaultSentinel);
  const [permissionPreset, setPermissionPreset] = useState(defaultSentinel);
  const [optionsOpen, setOptionsOpen] = useState(false);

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
    if (selectedModel === defaultSentinel) return undefined;
    return modelList.find(
      (entry) => modelKey(entry.provider, entry.id) === selectedModel,
    );
  }, [modelList, selectedModel]);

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
    if (
      selectedEffort !== defaultSentinel &&
      !efforts.includes(selectedEffort)
    ) {
      setSelectedEffort(defaultSentinel);
    }
  }, [efforts, selectedEffort]);

  const modelOptions = [
    {
      value: defaultSentinel,
      label:
        defaultModelEntry?.displayName ??
        catalog?.defaultModel ??
        copy.defaultOption,
    },
    ...modelList
      .filter(
        (entry) =>
          !defaultModelEntry ||
          modelKey(entry.provider, entry.id) !==
            modelKey(defaultModelEntry.provider, defaultModelEntry.id),
      )
      .map((entry) => ({
        value: modelKey(entry.provider, entry.id),
        label: entry.displayName,
      })),
  ];

  const effortOptions = [
    { value: defaultSentinel, label: copy.defaultOption },
    ...efforts.map((effort) => ({ value: effort, label: effort })),
  ];

  const presetOptions = [
    {
      value: defaultSentinel,
      label:
        presetList.find(
          (preset) => preset.value === catalog?.defaultPermissionPreset,
        )?.name ?? copy.defaultOption,
    },
    ...presetList
      .filter((preset) => preset.value !== catalog?.defaultPermissionPreset)
      .map((preset) => ({ value: preset.value, label: preset.name })),
  ];

  const workspaceOptions = [
    { value: defaultSentinel, label: copy.defaultWorkspace },
    ...model.threadsList.workspaces.map((workspace) => ({
      value: workspace.id,
      label: workspace.title || folderBaseName(workspace.path),
    })),
  ];

  const modelLabel =
    modelOptions.find((entry) => entry.value === selectedModel)?.label ??
    copy.defaultOption;
  const presetLabel =
    presetOptions.find((entry) => entry.value === permissionPreset)?.label ??
    copy.defaultOption;
  const workspaceSummary =
    selectedWorkspaceId !== defaultSentinel
      ? workspaceOptions.find((entry) => entry.value === selectedWorkspaceId)
          ?.label
      : cwdDraft.trim()
        ? folderBaseName(cwdDraft.trim())
        : null;

  const summaryText = [
    mode === "hub" ? workspaceSummary : null,
    modelLabel,
    selectedEffort !== defaultSentinel ? selectedEffort : null,
    presetLabel,
  ]
    .filter(Boolean)
    .join(" · ");

  const submitPrompt = async () => {
    const trimmed = prompt.trim();
    if (!trimmed || inputDisabled) return;
    setOptionsOpen(false);
    const chosenEffort =
      selectedEffort === defaultSentinel ? undefined : selectedEffort;
    const chosenPreset =
      permissionPreset === defaultSentinel ? undefined : permissionPreset;
    const chosenWorkspaceId =
      selectedWorkspaceId === defaultSentinel ? undefined : selectedWorkspaceId;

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
        effort: chosenEffort,
        permissionPreset: chosenPreset,
      });
      if (sent) setPrompt("");
      return;
    }
    const matchedWorkspace = model.threadsList.workspaces.find(
      (workspace) => workspace.id === chosenWorkspaceId,
    );
    const started = await model.conversation.startThread({
      prompt: trimmed,
      workspaceId: chosenWorkspaceId,
      cwd: matchedWorkspace?.path ?? (cwdDraft.trim() || undefined),
      provider: selectedModelEntry?.provider,
      model: selectedModelEntry?.id,
      effort: chosenEffort,
      permissionPreset: chosenPreset,
    });
    if (started) setPrompt("");
  };

  return (
    <View
      style={[
        mode === "hub" ? styles.hubCard : styles.threadComposer,
        {
          backgroundColor: colors.surfaceRaised,
          borderColor: colors.separatorStrong,
        },
      ]}
    >
      {model.conversation.error ? (
        <Text
          accessibilityRole="alert"
          style={[typography.caption, { color: colors.error }]}
        >
          {model.conversation.error}
        </Text>
      ) : null}

      <TextInput
        multiline
        value={prompt}
        onChangeText={setPrompt}
        editable={!inputDisabled}
        placeholder={
          isWriterHeld
            ? copy.writerHeldBanner
            : isRunning
              ? copy.steerPlaceholder
              : mode === "hub"
                ? copy.hubPromptPlaceholder
                : copy.threadPromptPlaceholder
        }
        placeholderTextColor={colors.textPlaceholder}
        accessibilityLabel={isRunning ? copy.steer : copy.send}
        style={[styles.promptInput, { color: colors.text }]}
      />

      {optionsOpen && !inputDisabled ? (
        <View
          style={[styles.optionsDrawer, { borderTopColor: colors.separator }]}
        >
          {mode === "hub" ? (
            <>
              {model.threadsList.workspaces.length > 0 ? (
                <Select
                  label={copy.workspaceDir}
                  value={selectedWorkspaceId}
                  options={workspaceOptions}
                  onChange={(value) => {
                    setSelectedWorkspaceId(value);
                    const matched = model.threadsList.workspaces.find(
                      (workspace) => workspace.id === value,
                    );
                    setCwdDraft(matched?.path ?? "");
                  }}
                />
              ) : null}
              <Input
                value={cwdDraft}
                onChangeText={(text) => {
                  setCwdDraft(text);
                  setSelectedWorkspaceId(defaultSentinel);
                }}
                placeholder={copy.workspaceDirPlaceholder}
                size="sm"
              />
            </>
          ) : null}
          <View style={styles.selectGrid}>
            <Select
              label={copy.modelLabel}
              value={selectedModel}
              options={modelOptions}
              onChange={setSelectedModel}
              style={styles.selectCell}
            />
            {efforts.length > 0 ? (
              <Select
                label={copy.effortLabel}
                value={selectedEffort}
                options={effortOptions}
                onChange={setSelectedEffort}
                style={styles.selectCell}
              />
            ) : null}
            {presetList.length > 0 ? (
              <Select
                label={copy.permissionPresetLabel}
                value={permissionPreset}
                options={presetOptions}
                onChange={setPermissionPreset}
                style={styles.selectCell}
              />
            ) : null}
          </View>
        </View>
      ) : null}

      <View style={styles.footerRow}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={copy.composerOptions}
          disabled={inputDisabled}
          onPress={() => setOptionsOpen((current) => !current)}
          style={styles.optionsTrigger}
        >
          <Text
            numberOfLines={1}
            style={[typography.footnote, { color: colors.textTertiary }]}
          >
            {summaryText} {optionsOpen ? "▴" : "▾"}
          </Text>
        </Pressable>

        <View style={styles.rowWrap}>
          {isRunning && threadRead ? (
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              onPress={() =>
                void model.conversation.cancelTurn(
                  threadRead.thread.id,
                  threadRead.activeTurn?.turnId,
                )
              }
            >
              {copy.cancelTurn}
            </Button>
          ) : null}
          <Button
            size="sm"
            variant="primary"
            fullWidth={false}
            loading={model.conversation.sending}
            disabled={inputDisabled || !prompt.trim()}
            onPress={() => void submitPrompt()}
          >
            {isRunning ? copy.steer : copy.send}
          </Button>
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  hubCard: {
    borderWidth: 1,
    borderRadius: 14,
    padding: spacing.md,
    gap: spacing.sm,
  },
  threadComposer: {
    borderTopWidth: 1,
    padding: spacing.md,
    gap: spacing.sm,
  },
  optionsDrawer: {
    borderTopWidth: StyleSheet.hairlineWidth,
    paddingTop: spacing.sm,
    gap: spacing.sm,
  },
  selectGrid: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  selectCell: { flex: 1, minWidth: 110 },
  promptInput: {
    minHeight: 44,
    maxHeight: 140,
    textAlignVertical: "top",
    fontSize: 14,
    lineHeight: 20,
  },
  footerRow: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: spacing.sm,
  },
  optionsTrigger: { flex: 1, paddingVertical: 4 },
  rowWrap: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
});
