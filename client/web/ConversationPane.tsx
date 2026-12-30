import { memo, useLayoutEffect, useMemo, useRef } from "react";
import { Loader } from "@liyanlabs/plugin-ui";
import type { ThreadTurnDTO, TokenUsageDTO } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import { groupTurnItems } from "../shared/traceGroup";
import {
  formatTokens,
  type DeepSeekHarnessLabels,
} from "../shared/translations";
import { ApprovalCard } from "./ApprovalCard";
import { ComposerBar } from "./ComposerBar";
import { TraceGroupView, TurnItemView } from "./TurnItemView";

interface ConversationPaneProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
}

function formatTurnUsage(
  copy: DeepSeekHarnessLabels,
  usage: TokenUsageDTO,
): string {
  const parts = [`${formatTokens(usage.totalTokens)} ${copy.tokensLabel}`];
  if (usage.inputTokens > 0) {
    parts.push(`${copy.inputTokens} ${formatTokens(usage.inputTokens)}`);
  }
  if (usage.outputTokens > 0) {
    parts.push(`${copy.outputTokens} ${formatTokens(usage.outputTokens)}`);
  }
  if (usage.cacheReadTokens > 0) {
    parts.push(
      `${copy.cacheReadTokens} ${formatTokens(usage.cacheReadTokens)}`,
    );
  }
  if (usage.cacheWriteTokens > 0) {
    parts.push(
      `${copy.cacheWriteTokens} ${formatTokens(usage.cacheWriteTokens)}`,
    );
  }
  if (usage.reasoningTokens > 0) {
    parts.push(
      `${copy.reasoningTokens} ${formatTokens(usage.reasoningTokens)}`,
    );
  }
  return parts.join(" · ");
}

const TurnBlockView = memo(function TurnBlockView({
  turn,
  copy,
}: {
  turn: ThreadTurnDTO;
  copy: DeepSeekHarnessLabels;
}) {
  const entries = useMemo(() => groupTurnItems(turn.items), [turn.items]);
  const showMeta =
    turn.status === "running" ||
    Boolean(turn.model) ||
    Boolean(turn.usage && turn.usage.totalTokens > 0);
  return (
    <div className="dsh-plugin-turn">
      {entries.map((entry) =>
        entry.kind === "trace_group" ? (
          <TraceGroupView key={entry.id} items={entry.items} copy={copy} />
        ) : (
          <TurnItemView key={entry.item.id} item={entry.item} copy={copy} />
        ),
      )}
      {showMeta ? (
        <div className="dsh-plugin-turn-meta">
          {turn.status === "running" ? (
            <>
              <Loader size={12} aria-hidden />
              <span>{copy.statusRunning}</span>
            </>
          ) : null}
          {turn.model ? (
            <span className="dsh-plugin-mono">{turn.model}</span>
          ) : null}
          {turn.usage && turn.usage.totalTokens > 0 ? (
            <span className="dsh-plugin-mono">
              {formatTurnUsage(copy, turn.usage)}
            </span>
          ) : null}
        </div>
      ) : null}
    </div>
  );
});

export function ConversationPane({ model, copy }: ConversationPaneProps) {
  const threadRead = model.conversation.threadRead;
  const timelineRef = useRef<HTMLDivElement | null>(null);
  const prependAnchorRef = useRef<{
    scrollHeight: number;
    scrollTop: number;
  } | null>(null);
  const lastThreadIdRef = useRef<string | null>(null);

  const threadId = threadRead?.thread.id ?? null;
  const turnCount = threadRead?.turns.length ?? 0;

  useLayoutEffect(() => {
    const el = timelineRef.current;
    if (!el || !threadId) return;
    if (prependAnchorRef.current) {
      const { scrollHeight, scrollTop } = prependAnchorRef.current;
      prependAnchorRef.current = null;
      const delta = el.scrollHeight - scrollHeight;
      if (delta > 0) {
        el.scrollTop = scrollTop + delta;
      }
      return;
    }
    if (lastThreadIdRef.current !== threadId) {
      lastThreadIdRef.current = threadId;
      el.scrollTop = el.scrollHeight;
    }
  }, [threadId, turnCount]);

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

  const handleLoadEarlier = () => {
    const el = timelineRef.current;
    if (el) {
      prependAnchorRef.current = {
        scrollHeight: el.scrollHeight,
        scrollTop: el.scrollTop,
      };
    }
    void model.conversation.loadEarlierTurns();
  };

  return (
    <main className="dsh-plugin-thread-view" aria-label={copy.tabsChat}>
      {threadRead?.writerHeld ? (
        <div className="dsh-plugin-banner" data-tone="warn" role="status">
          <span>{copy.writerHeldBanner}</span>
        </div>
      ) : null}

      <div ref={timelineRef} className="dsh-plugin-timeline">
        <div className="dsh-plugin-reading-col">
          {model.conversation.loading && !threadRead ? (
            <div className="dsh-plugin-thread-meta">
              <Loader size={15} aria-hidden />
              <span>{copy.loadingThread}</span>
            </div>
          ) : null}

          {threadRead?.hasMore ? (
            <button
              type="button"
              className="dsh-plugin-load-more"
              disabled={model.conversation.loadingEarlier}
              onClick={handleLoadEarlier}
            >
              {model.conversation.loadingEarlier ? (
                <Loader size={13} aria-hidden />
              ) : null}
              <span>{loadEarlierLabel}</span>
            </button>
          ) : null}

          {threadRead?.turns.map((turn) => (
            <TurnBlockView key={turn.id} turn={turn} copy={copy} />
          ))}

          {threadRead?.pendingApprovals.map((approval) => (
            <ApprovalCard
              key={approval.approvalId}
              approval={approval}
              copy={copy}
              busy={
                model.conversation.resolvingApprovalId === approval.approvalId
              }
              onRespond={model.conversation.respondApproval}
            />
          ))}
        </div>
      </div>

      <div className="dsh-plugin-thread-composer-wrap">
        <div className="dsh-plugin-thread-composer-inner">
          <ComposerBar model={model} copy={copy} mode="thread" />
        </div>
      </div>
    </main>
  );
}
