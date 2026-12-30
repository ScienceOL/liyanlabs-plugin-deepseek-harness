import { memo, useMemo, useState } from "react";
import {
  Button,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import type { ThreadItemDTO, ThreadTurnDTO } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import {
  formatStructuredDetail,
  formatToolCallSummary,
  formatTraceGroupSummary,
  groupTurnItems,
  singleLinePreview,
  summarizeTraceGroupCounts,
} from "../shared/traceGroup";
import {
  formatTokens,
  type DeepSeekHarnessLabels,
} from "../shared/translations";
import { ApprovalCardNative } from "./ApprovalCardNative";
import { ComposerNative } from "./ComposerNative";
import { MarkdownNative } from "./MarkdownNative";

interface ConversationNativeProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
}

const TurnItemNative = memo(function TurnItemNative({
  item,
  copy,
}: {
  item: ThreadItemDTO;
  copy: DeepSeekHarnessLabels;
}) {
  const { colors } = useThemeColors();
  const [expanded, setExpanded] = useState(false);

  if (item.type === "user_message") {
    return (
      <View
        style={[
          styles.userBubble,
          {
            backgroundColor: colors.surfaceRaised,
            borderColor: colors.separator,
          },
        ]}
      >
        <Text selectable style={[typography.body, { color: colors.text }]}>
          {item.text ?? ""}
        </Text>
      </View>
    );
  }

  if (item.type === "agent_message") {
    return <MarkdownNative text={item.text ?? ""} />;
  }

  if (item.type === "error") {
    return (
      <View
        style={[
          styles.errorCard,
          { backgroundColor: colors.surfaceRaised, borderColor: colors.error },
        ]}
      >
        <Text selectable style={[typography.caption, { color: colors.error }]}>
          {copy.errorTitle}: {item.text ?? ""}
        </Text>
      </View>
    );
  }

  const kindLabel =
    item.type === "reasoning" ? copy.reasoningTitle : copy.toolCallTitle;
  const previewText =
    item.type === "tool_call"
      ? formatToolCallSummary(item)
      : singleLinePreview(item.summary ?? item.text);

  const normalizedStatus = (item.status ?? "").toLowerCase();
  const isError =
    Boolean(item.isError) ||
    normalizedStatus === "error" ||
    normalizedStatus === "failed";
  const isRunning =
    normalizedStatus === "running" || normalizedStatus === "pending";
  const statusText =
    item.type === "tool_call"
      ? isError
        ? "✕"
        : isRunning
          ? "…"
          : item.output !== undefined || normalizedStatus === "completed"
            ? "✓"
            : item.status ?? ""
      : "";

  const detailBody =
    item.type === "tool_call"
      ? [
          formatStructuredDetail(item.arguments),
          formatStructuredDetail(item.output),
        ]
          .filter(Boolean)
          .join("\n\n")
      : item.summary ?? item.text ?? "";

  return (
    <View style={styles.smallGap}>
      <Pressable
        accessibilityRole="button"
        onPress={() => detailBody && setExpanded((current) => !current)}
        style={styles.traceTrigger}
      >
        <Text style={[typography.caption, { color: colors.textTertiary }]}>
          {expanded ? "▾" : "▸"}
        </Text>
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {kindLabel}
        </Text>
        {previewText ? (
          <Text
            numberOfLines={1}
            style={[
              typography.footnote,
              styles.tracePreview,
              { color: colors.textTertiary },
            ]}
          >
            {previewText}
          </Text>
        ) : null}
        {statusText ? (
          <Text
            style={[
              typography.footnote,
              {
                color: isError
                  ? colors.error
                  : statusText === "✓"
                    ? colors.success
                    : colors.textTertiary,
              },
            ]}
          >
            {statusText}
          </Text>
        ) : null}
      </Pressable>

      {expanded && detailBody ? (
        item.type === "reasoning" ? (
          <View
            style={[
              styles.reasoningBody,
              { borderColor: colors.separator },
            ]}
          >
            <MarkdownNative text={detailBody} />
          </View>
        ) : (
          <Text
            selectable
            style={[
              styles.code,
              {
                backgroundColor: colors.surfaceRaised,
                borderColor: colors.separator,
                color: colors.textSecondary,
              },
            ]}
          >
            {detailBody}
          </Text>
        )
      ) : null}
    </View>
  );
});

const TraceGroupNative = memo(function TraceGroupNative({
  items,
  copy,
}: {
  items: readonly ThreadItemDTO[];
  copy: DeepSeekHarnessLabels;
}) {
  const { colors } = useThemeColors();
  const [expanded, setExpanded] = useState(false);
  const counts = summarizeTraceGroupCounts(items);
  const summary = formatTraceGroupSummary(items, {
    tools: copy.traceGroupTools,
    thoughts: copy.traceGroupThoughts,
  });

  return (
    <View style={styles.smallGap}>
      <Pressable
        accessibilityRole="button"
        onPress={() => setExpanded((current) => !current)}
        style={styles.traceTrigger}
      >
        <Text style={[typography.caption, { color: colors.textTertiary }]}>
          {expanded ? "▾" : "▸"}
        </Text>
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {items.length} {copy.traceGroupSteps}
        </Text>
        {summary ? (
          <Text
            numberOfLines={1}
            style={[
              typography.footnote,
              styles.tracePreview,
              { color: colors.textTertiary },
            ]}
          >
            {summary}
          </Text>
        ) : null}
        {counts.errors > 0 ? (
          <Text style={[typography.footnote, { color: colors.error }]}>✕</Text>
        ) : counts.running > 0 ? (
          <Text style={[typography.footnote, { color: colors.textTertiary }]}>
            …
          </Text>
        ) : null}
      </Pressable>
      {expanded ? (
        <View
          style={[
            styles.traceGroupList,
            { borderColor: colors.separator },
          ]}
        >
          {items.map((item) => (
            <TurnItemNative key={item.id} item={item} copy={copy} />
          ))}
        </View>
      ) : null}
    </View>
  );
});

const TurnBlockNative = memo(function TurnBlockNative({
  turn,
  copy,
}: {
  turn: ThreadTurnDTO;
  copy: DeepSeekHarnessLabels;
}) {
  const { colors } = useThemeColors();
  const entries = useMemo(() => groupTurnItems(turn.items), [turn.items]);
  return (
    <View style={styles.sectionGap}>
      {entries.map((entry) =>
        entry.kind === "trace_group" ? (
          <TraceGroupNative key={entry.id} items={entry.items} copy={copy} />
        ) : (
          <TurnItemNative key={entry.item.id} item={entry.item} copy={copy} />
        ),
      )}
      {turn.status === "running" ||
      turn.model ||
      (turn.usage && turn.usage.totalTokens > 0) ? (
        <Text style={[typography.footnote, { color: colors.textTertiary }]}>
          {[
            turn.status === "running" ? `${copy.statusRunning}…` : null,
            turn.model ?? null,
            turn.usage && turn.usage.totalTokens > 0
              ? `${formatTokens(turn.usage.totalTokens)} ${copy.tokensLabel}`
              : null,
          ]
            .filter(Boolean)
            .join(" · ")}
        </Text>
      ) : null}
    </View>
  );
});

export function ConversationNative({ model, copy }: ConversationNativeProps) {
  const { colors } = useThemeColors();
  const threadRead = model.conversation.threadRead;
  const earliestIndex = threadRead?.turns[0]?.index ?? 0;
  const remainingEarlier = Math.max(
    0,
    earliestIndex > 0
      ? earliestIndex
      : (threadRead?.totalTurns ?? 0) - (threadRead?.turns.length ?? 0),
  );
  const loadEarlierLabel =
    remainingEarlier > 0
      ? copy.loadEarlierCount(remainingEarlier)
      : copy.loadEarlier;

  return (
    <View style={styles.fill}>
      <ScrollView
        style={styles.fill}
        contentContainerStyle={styles.content}
        keyboardShouldPersistTaps="handled"
        automaticallyAdjustKeyboardInsets
      >
        {model.conversation.loading && !threadRead ? (
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {copy.loadingThread}
          </Text>
        ) : null}

        {threadRead?.writerHeld ? (
          <View
            style={[
              styles.warnBanner,
              {
                backgroundColor: colors.surfaceRaised,
                borderColor: colors.warning,
              },
            ]}
          >
            <Text style={[typography.caption, { color: colors.warning }]}>
              {copy.writerHeldBanner}
            </Text>
          </View>
        ) : null}

        {threadRead?.hasMore ? (
          <Button
            size="sm"
            variant="ghost"
            loading={model.conversation.loadingEarlier}
            onPress={() => void model.conversation.loadEarlierTurns()}
          >
            {loadEarlierLabel}
          </Button>
        ) : null}

        {threadRead?.turns.map((turn) => (
          <TurnBlockNative key={turn.id} turn={turn} copy={copy} />
        ))}

        {threadRead?.pendingApprovals.map((approval) => (
          <ApprovalCardNative
            key={approval.approvalId}
            approval={approval}
            copy={copy}
            busy={
              model.conversation.resolvingApprovalId === approval.approvalId
            }
            onRespond={model.conversation.respondApproval}
          />
        ))}
      </ScrollView>

      <ComposerNative model={model} copy={copy} mode="thread" />
    </View>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  content: { padding: spacing.md, gap: spacing.md },
  sectionGap: { gap: spacing.sm },
  smallGap: { gap: spacing.xs },
  warnBanner: {
    borderWidth: 1,
    borderRadius: 10,
    padding: spacing.sm,
  },
  userBubble: {
    alignSelf: "flex-end",
    maxWidth: "85%",
    borderWidth: 1,
    borderRadius: 14,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
  },
  errorCard: {
    borderWidth: 1,
    borderRadius: 10,
    padding: spacing.sm,
  },
  traceTrigger: {
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
    paddingVertical: 4,
  },
  tracePreview: {
    flex: 1,
    fontFamily: "monospace",
  },
  traceGroupList: {
    borderLeftWidth: 2,
    paddingLeft: spacing.sm,
    marginLeft: spacing.xs,
    gap: spacing.xs,
  },
  reasoningBody: {
    borderLeftWidth: 2,
    paddingLeft: spacing.sm,
    marginLeft: spacing.sm,
  },
  code: {
    fontFamily: "monospace",
    fontSize: 12,
    padding: spacing.sm,
    borderRadius: 8,
    borderWidth: 1,
    marginLeft: spacing.md,
  },
});
