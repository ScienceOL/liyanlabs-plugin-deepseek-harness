import { Loader } from "@liyanlabs/plugin-ui";
import type { TokenUsageDTO } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import {
  formatTokens,
  type DeepSeekHarnessLabels,
} from "../shared/translations";
import { ApprovalCard } from "./ApprovalCard";
import { ComposerBar } from "./ComposerBar";
import { TurnItemView } from "./TurnItemView";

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

export function ConversationPane({ model, copy }: ConversationPaneProps) {
  const threadRead = model.conversation.threadRead;

  return (
    <main className="dsh-plugin-thread-view" aria-label={copy.tabsChat}>
      {threadRead?.writerHeld ? (
        <div className="dsh-plugin-banner" data-tone="warn" role="status">
          <span>{copy.writerHeldBanner}</span>
        </div>
      ) : null}

      <div className="dsh-plugin-timeline">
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
              onClick={() => void model.conversation.loadEarlierTurns()}
            >
              {model.conversation.loadingEarlier ? (
                <Loader size={13} aria-hidden />
              ) : null}
              <span>{copy.loadEarlier}</span>
            </button>
          ) : null}

          {threadRead?.turns.map((turn) => {
            const showMeta =
              turn.status === "running" ||
              Boolean(turn.model) ||
              Boolean(turn.usage && turn.usage.totalTokens > 0);
            return (
              <div key={turn.id} className="dsh-plugin-turn">
                {turn.items.map((item) => (
                  <TurnItemView key={item.id} item={item} copy={copy} />
                ))}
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
          })}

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
