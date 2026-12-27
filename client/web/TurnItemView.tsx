import { useState, type ReactNode } from "react";
import type { ThreadItemDTO } from "../shared/contract";
import type { DeepSeekHarnessLabels } from "../shared/translations";

interface TurnItemViewProps {
  item: ThreadItemDTO;
  copy: DeepSeekHarnessLabels;
}

function singleLinePreview(text: string | undefined): string {
  if (!text) return "";
  return text.replace(/\s+/g, " ").trim();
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

export function TurnItemView({ item, copy }: TurnItemViewProps) {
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
        {item.text ?? ""}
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
        {body ? <pre className="dsh-plugin-codeblock">{body}</pre> : undefined}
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
    const hasDetails = Boolean(item.arguments || item.output);

    return (
      <TraceDisclosure
        kind={copy.toolCallTitle}
        summary={item.toolName || item.callId}
        monoSummary
        badge={badge}
        badgeTone={badgeTone}
        monoBadge
      >
        {hasDetails ? (
          <>
            {item.arguments ? (
              <pre className="dsh-plugin-codeblock dsh-plugin-mono">
                {item.arguments}
              </pre>
            ) : null}
            {item.output ? (
              <pre className="dsh-plugin-codeblock dsh-plugin-mono">
                {item.output}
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
}
