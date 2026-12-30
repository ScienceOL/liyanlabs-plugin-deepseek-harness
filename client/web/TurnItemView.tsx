import { memo, useState, type ReactNode } from "react";
import type { ThreadItemDTO } from "../shared/contract";
import {
  formatStructuredDetail,
  formatToolCallSummary,
  formatTraceGroupSummary,
  singleLinePreview,
  summarizeTraceGroupCounts,
} from "../shared/traceGroup";
import type { DeepSeekHarnessLabels } from "../shared/translations";
import { MarkdownText } from "./MarkdownText";

interface TurnItemViewProps {
  item: ThreadItemDTO;
  copy: DeepSeekHarnessLabels;
}

function TraceDisclosure({
  kind,
  summary,
  monoSummary,
  badge,
  badgeTone,
  monoBadge,
  children,
}: {
  kind: string;
  summary?: string;
  monoSummary?: boolean;
  badge?: string;
  badgeTone?: "ok" | "error" | "busy";
  monoBadge?: boolean;
  children?: ReactNode;
}) {
  const [expanded, setExpanded] = useState(false);
  const expandable = Boolean(children);
  return (
    <div className="dsh-plugin-trace">
      <button
        type="button"
        className="dsh-plugin-trace-trigger"
        aria-expanded={expanded}
        onClick={() => expandable && setExpanded((current) => !current)}
      >
        <span className="dsh-plugin-trace-chev" aria-hidden>
          ▸
        </span>
        <span className="dsh-plugin-trace-kind">{kind}</span>
        {summary ? (
          <span
            className={
              monoSummary
                ? "dsh-plugin-trace-summary dsh-plugin-mono"
                : "dsh-plugin-trace-summary"
            }
          >
            {summary}
          </span>
        ) : null}
        {badge ? (
          <span
            className={
              monoBadge
                ? "dsh-plugin-trace-exit dsh-plugin-mono"
                : "dsh-plugin-trace-exit"
            }
            data-tone={badgeTone}
          >
            {badge}
          </span>
        ) : null}
      </button>
      {expanded && expandable ? (
        <div className="dsh-plugin-trace-body">{children}</div>
      ) : null}
    </div>
  );
}

export const TraceGroupView = memo(function TraceGroupView({
  items,
  copy,
}: {
  items: readonly ThreadItemDTO[];
  copy: DeepSeekHarnessLabels;
}) {
  const [expanded, setExpanded] = useState(false);
  const counts = summarizeTraceGroupCounts(items);
  const summary = formatTraceGroupSummary(items, {
    tools: copy.traceGroupTools,
    thoughts: copy.traceGroupThoughts,
  });
  const badgeTone: "ok" | "error" | "busy" | undefined =
    counts.errors > 0 ? "error" : counts.running > 0 ? "busy" : undefined;
  const badge =
    counts.errors > 0 ? "✕" : counts.running > 0 ? "…" : undefined;

  return (
    <div className="dsh-plugin-trace-group">
      <button
        type="button"
        className="dsh-plugin-trace-trigger"
        aria-expanded={expanded}
        onClick={() => setExpanded((current) => !current)}
      >
        <span className="dsh-plugin-trace-chev" aria-hidden>
          ▸
        </span>
        <span className="dsh-plugin-trace-kind">
          {items.length} {copy.traceGroupSteps}
        </span>
        {summary ? (
          <span className="dsh-plugin-trace-summary">{summary}</span>
        ) : null}
        {badge ? (
          <span
            className="dsh-plugin-trace-exit dsh-plugin-mono"
            data-tone={badgeTone}
          >
            {badge}
          </span>
        ) : null}
      </button>
      {expanded ? (
        <div className="dsh-plugin-trace-group-list">
          {items.map((item) => (
            <TurnItemView key={item.id} item={item} copy={copy} />
          ))}
        </div>
      ) : null}
    </div>
  );
});

export const TurnItemView = memo(function TurnItemView({
  item,
  copy,
}: TurnItemViewProps) {
  if (item.type === "user_message") {
    return (
      <div className="dsh-plugin-bubble-user" data-role="user">
        {item.text ?? ""}
      </div>
    );
  }

  if (item.type === "agent_message") {
    return (
      <div className="dsh-plugin-prose" data-role="assistant">
        <MarkdownText text={item.text ?? ""} />
      </div>
    );
  }

  if (item.type === "reasoning") {
    const body = item.summary ?? item.text ?? "";
    return (
      <TraceDisclosure
        kind={copy.reasoningTitle}
        summary={singleLinePreview(body)}
      >
        {body ? (
          <div className="dsh-plugin-trace-md">
            <MarkdownText text={body} />
          </div>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.type === "tool_call") {
    const normalizedStatus = (item.status ?? "").toLowerCase();
    const isError =
      Boolean(item.isError) ||
      normalizedStatus === "error" ||
      normalizedStatus === "failed";
    const isRunning =
      normalizedStatus === "running" || normalizedStatus === "pending";
    const badgeTone: "ok" | "error" | "busy" | undefined = isError
      ? "error"
      : isRunning
        ? "busy"
        : item.output !== undefined || normalizedStatus === "completed"
          ? "ok"
          : undefined;
    const badge = isError
      ? "✕"
      : isRunning
        ? "…"
        : badgeTone === "ok"
          ? "✓"
          : item.status;
    const formattedArgs = formatStructuredDetail(item.arguments);
    const formattedOut = formatStructuredDetail(item.output);
    const hasDetails = Boolean(formattedArgs || formattedOut);

    return (
      <TraceDisclosure
        kind={copy.toolCallTitle}
        summary={formatToolCallSummary(item)}
        monoSummary
        badge={badge}
        badgeTone={badgeTone}
        monoBadge
      >
        {hasDetails ? (
          <>
            {formattedArgs ? (
              <pre className="dsh-plugin-codeblock dsh-plugin-mono">
                {formattedArgs}
              </pre>
            ) : null}
            {formattedOut ? (
              <pre className="dsh-plugin-codeblock dsh-plugin-mono">
                {formattedOut}
              </pre>
            ) : null}
          </>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  return (
    <div className="dsh-plugin-error-card" role="alert">
      <strong>{copy.errorTitle}: </strong>
      {item.text ?? ""}
    </div>
  );
});
