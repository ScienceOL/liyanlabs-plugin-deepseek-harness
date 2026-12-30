import { describe, expect, it } from "vitest";
import { parseMarkdown } from "./markdown";
import {
  extractToolArgumentPreview,
  formatStructuredDetail,
  formatToolCallSummary,
  formatTraceGroupSummary,
  groupTurnItems,
} from "./traceGroup";

describe("markdown parser", () => {
  it("parses headings, paragraphs, inline formatting, links, code blocks, lists, blockquotes, and tables", () => {
    const md = [
      "## Summary",
      "",
      "All **checks** and `go test` passed on [GitHub](https://github.com/example/repo).",
      "",
      "```go",
      'fmt.Println("ok")',
      "```",
      "",
      "- first item",
      "- second *italic* item",
      "",
      "> note line",
      "",
      "| Col A | Col B |",
      "| --- | --- |",
      "| 1 | 2 |",
    ].join("\n");

    const blocks = parseMarkdown(md);
    expect(blocks.map((b) => b.type)).toEqual([
      "heading",
      "paragraph",
      "code",
      "list",
      "blockquote",
      "table",
    ]);

    const heading = blocks[0];
    if (heading?.type === "heading") {
      expect(heading.level).toBe(2);
    }

    const code = blocks[2];
    if (code?.type === "code") {
      expect(code.language).toBe("go");
      expect(code.code).toBe('fmt.Println("ok")');
    }

    const table = blocks[5];
    if (table?.type === "table") {
      expect(table.headers).toHaveLength(2);
      expect(table.rows).toHaveLength(1);
    }
  });

  it("blocks javascript: URLs and preserves plain text", () => {
    const blocks = parseMarkdown("[click](javascript:alert(1))");
    expect(blocks).toHaveLength(1);
    const para = blocks[0];
    expect(para?.type).toBe("paragraph");
    if (para?.type === "paragraph") {
      expect(para.lines.flat().some((node) => node.type === "link")).toBe(false);
    }
  });
});

describe("trace grouping and detail formatting", () => {
  it("groups 4+ consecutive traces while leaving prose and short trace runs standalone", () => {
    const entries = groupTurnItems([
      { id: "u1", type: "user_message", text: "Fix bug" },
      { id: "r1", type: "reasoning", text: "Inspecting parser" },
      { id: "t1", type: "tool_call", toolName: "read_file", arguments: '{"path":"a.go"}' },
      { id: "t2", type: "tool_call", toolName: "shell_exec", arguments: '{"cmd":"go test ./..."}' },
      { id: "t3", type: "tool_call", toolName: "edit_file", arguments: '{"path":"b.go"}' },
      { id: "a1", type: "agent_message", text: "Done." },
    ]);

    expect(entries).toHaveLength(3);
    expect(entries[0]?.kind).toBe("item");
    expect(entries[1]?.kind).toBe("trace_group");
    expect(entries[2]?.kind).toBe("item");
    if (entries[1]?.kind === "trace_group") {
      expect(entries[1].items).toHaveLength(4);
      expect(
        formatTraceGroupSummary(entries[1].items, {
          tools: "tools",
          thoughts: "thoughts",
        }),
      ).toBe("3 tools · 1 thoughts");
    }
  });

  it("extracts readable tool argument previews and pretty-prints JSON details", () => {
    expect(extractToolArgumentPreview('{"cmd":"go test ./..."}')).toBe(
      "go test ./...",
    );
    expect(
      formatToolCallSummary({
        id: "t1",
        type: "tool_call",
        toolName: "shell_exec",
        arguments: '{"cmd":"go test ./..."}',
      }),
    ).toBe("shell_exec · go test ./...");
    expect(formatStructuredDetail('{"ok":true}')).toBe('{\n  "ok": true\n}');
  });
});
