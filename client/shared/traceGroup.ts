import type { ThreadItemDTO } from "./contract";

export const TRACE_GROUP_THRESHOLD = 4;

export type RenderedTurnEntry =
  | { kind: "item"; item: ThreadItemDTO }
  | { kind: "trace_group"; id: string; items: ThreadItemDTO[] };

export function isCollapsibleTraceItem(item: ThreadItemDTO): boolean {
  return item.type === "reasoning" || item.type === "tool_call";
}

export function groupTurnItems(
  items: readonly ThreadItemDTO[],
  threshold = TRACE_GROUP_THRESHOLD,
): RenderedTurnEntry[] {
  const entries: RenderedTurnEntry[] = [];
  let traceBuffer: ThreadItemDTO[] = [];

  const flushTraces = () => {
    if (traceBuffer.length === 0) return;
    if (traceBuffer.length >= threshold) {
      entries.push({
        kind: "trace_group",
        id: `trace-group-${traceBuffer[0]!.id}-${traceBuffer.length}`,
        items: traceBuffer,
      });
    } else {
      for (const item of traceBuffer) {
        entries.push({ kind: "item", item });
      }
    }
    traceBuffer = [];
  };

  for (const item of items) {
    if (isCollapsibleTraceItem(item)) {
      traceBuffer.push(item);
    } else {
      flushTraces();
      entries.push({ kind: "item", item });
    }
  }
  flushTraces();
  return entries;
}

export interface TraceGroupCounts {
  total: number;
  tools: number;
  thoughts: number;
  errors: number;
  running: number;
}

export function summarizeTraceGroupCounts(
  items: readonly ThreadItemDTO[],
): TraceGroupCounts {
  const counts: TraceGroupCounts = {
    total: items.length,
    tools: 0,
    thoughts: 0,
    errors: 0,
    running: 0,
  };
  for (const item of items) {
    if (item.type === "reasoning") {
      counts.thoughts += 1;
    } else {
      counts.tools += 1;
    }
    const status = (item.status ?? "").toLowerCase();
    if (item.isError || status === "error" || status === "failed") {
      counts.errors += 1;
    } else if (status === "running" || status === "pending") {
      counts.running += 1;
    }
  }
  return counts;
}

export function formatTraceGroupSummary(
  items: readonly ThreadItemDTO[],
  labels: {
    tools: string;
    thoughts: string;
  },
): string {
  const counts = summarizeTraceGroupCounts(items);
  const parts: string[] = [];
  if (counts.tools > 0) parts.push(`${counts.tools} ${labels.tools}`);
  if (counts.thoughts > 0) parts.push(`${counts.thoughts} ${labels.thoughts}`);
  return parts.join(" · ");
}

export function singleLinePreview(text: string | undefined): string {
  if (!text) return "";
  return text.replace(/\s+/g, " ").trim();
}

export function extractToolArgumentPreview(rawArgs: string | undefined): string {
  const trimmed = (rawArgs ?? "").trim();
  if (!trimmed) return "";
  if (trimmed.startsWith("{")) {
    try {
      const parsed = JSON.parse(trimmed) as Record<string, unknown>;
      if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
        const preferredKeys = [
          "command",
          "cmd",
          "path",
          "file_path",
          "filePath",
          "file",
          "pattern",
          "query",
          "url",
          "prompt",
        ];
        for (const key of preferredKeys) {
          const val = parsed[key];
          if (typeof val === "string" && val.trim()) {
            return firstNonEmptyLine(val, 80);
          }
        }
        for (const val of Object.values(parsed)) {
          if (typeof val === "string" && val.trim()) {
            return firstNonEmptyLine(val, 80);
          }
        }
      }
    } catch {
      // Fall back to plain preview below.
    }
  }
  return firstNonEmptyLine(trimmed, 80);
}

export function formatToolCallSummary(item: ThreadItemDTO): string {
  const baseName = singleLinePreview(item.toolName || item.callId);
  const argPreview = extractToolArgumentPreview(item.arguments);
  if (baseName && argPreview) {
    return `${baseName} · ${argPreview}`;
  }
  return baseName || argPreview;
}

export function formatStructuredDetail(raw: string | undefined): string {
  const trimmed = (raw ?? "").trim();
  if (!trimmed) return "";
  if (trimmed.startsWith("{") || trimmed.startsWith("[")) {
    try {
      return JSON.stringify(JSON.parse(trimmed), null, 2);
    } catch {
      return trimmed;
    }
  }
  return trimmed;
}

function firstNonEmptyLine(raw: string, maxLen: number): string {
  for (const line of raw.split(/\r?\n/)) {
    const clean = line.replace(/\s+/g, " ").trim();
    if (!clean) continue;
    return clean.length > maxLen ? `${clean.slice(0, maxLen).trimEnd()}…` : clean;
  }
  return "";
}
