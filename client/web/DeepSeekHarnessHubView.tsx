import { useEffect, useState } from "react";
import { Button, Input, Loader } from "@liyanlabs/plugin-ui";
import type { ThreadSummaryDTO } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  formatRelativeTime,
  threadStatusLabel,
  type DeepSeekHarnessLabels,
} from "../shared/translations";
import { ComposerBar } from "./ComposerBar";
import { UsageStatusStrip } from "./UsageSummary";

interface DeepSeekHarnessHubViewProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
  onSelectThread: (threadId: string) => void;
}

function statusTone(
  status: ThreadSummaryDTO["status"],
): "busy" | "warn" | "error" | undefined {
  if (status === "running") return "busy";
  if (status === "external_active") return "warn";
  if (status === "error") return "error";
  return undefined;
}

export function DeepSeekHarnessHubView({
  model,
  copy,
  onSelectThread,
}: DeepSeekHarnessHubViewProps) {
  const [menuThreadId, setMenuThreadId] = useState<string | null>(null);
  const [renamingId, setRenamingId] = useState<string | null>(null);
  const [renameDraft, setRenameDraft] = useState("");
  const [cwdFilterOpen, setCwdFilterOpen] = useState(false);

  useEffect(() => {
    if (!menuThreadId && !cwdFilterOpen) return;
    const onPointerDown = (event: MouseEvent) => {
      const target = event.target as HTMLElement | null;
      if (!target?.closest("[data-dsh-menu]")) {
        setMenuThreadId(null);
        setCwdFilterOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setMenuThreadId(null);
        setCwdFilterOpen(false);
      }
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [cwdFilterOpen, menuThreadId]);

  const startRename = (thread: ThreadSummaryDTO) => {
    setMenuThreadId(null);
    setRenamingId(thread.id);
    setRenameDraft(thread.title);
  };

  const commitRename = async (threadId: string) => {
    const trimmed = renameDraft.trim();
    if (!trimmed) return;
    const updated = await model.manageThread(threadId, "rename", trimmed);
    if (updated) {
      setRenamingId(null);
      setRenameDraft("");
    }
  };

  const selectedWorkspace = model.threadsList.workspaces.find(
    (workspace) => workspace.path === model.threadQuery.cwd,
  );

  return (
    <main className="dsh-plugin-hub" aria-label={copy.title}>
      <div className="dsh-plugin-hub-inner">
        <UsageStatusStrip model={model} copy={copy} />

        <ComposerBar model={model} copy={copy} mode="hub" />

        <section
          className="dsh-plugin-list-section"
          aria-label={copy.tabsThreads}
        >
          <div className="dsh-plugin-list-toolbar">
            <div className="dsh-plugin-seg-tabs" role="group">
              <button
                type="button"
                className="dsh-plugin-seg-tab"
                aria-pressed={!model.threadQuery.archived}
                onClick={() =>
                  model.setThreadQuery((current) => ({
                    ...current,
                    archived: false,
                  }))
                }
              >
                {copy.recentThreads}
              </button>
              <button
                type="button"
                className="dsh-plugin-seg-tab"
                aria-pressed={model.threadQuery.archived}
                onClick={() =>
                  model.setThreadQuery((current) => ({
                    ...current,
                    archived: true,
                  }))
                }
              >
                {copy.archivedThreads}
              </button>
            </div>

            <div className="dsh-plugin-list-filters">
              {model.threadsList.workspaces.length > 1 ? (
                <div style={{ position: "relative" }} data-dsh-menu="cwd">
                  <button
                    type="button"
                    className="dsh-plugin-quiet-btn"
                    data-open={cwdFilterOpen ? "true" : "false"}
                    onClick={() => setCwdFilterOpen((current) => !current)}
                  >
                    <span>
                      {selectedWorkspace
                        ? selectedWorkspace.title ||
                          folderBaseName(selectedWorkspace.path)
                        : model.threadQuery.cwd
                          ? folderBaseName(model.threadQuery.cwd)
                          : copy.allWorkspaces}
                    </span>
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
                  {cwdFilterOpen ? (
                    <div
                      className="dsh-plugin-popover dsh-plugin-menu-popover"
                      style={{ top: 32, right: 0, width: 204 }}
                    >
                      <button
                        type="button"
                        className="dsh-plugin-menu-item"
                        onClick={() => {
                          model.setThreadQuery((current) => ({
                            ...current,
                            cwd: "",
                          }));
                          setCwdFilterOpen(false);
                        }}
                      >
                        <span>{copy.allWorkspaces}</span>
                        <span>{!model.threadQuery.cwd ? "✓" : ""}</span>
                      </button>
                      {model.threadsList.workspaces.map((workspace) => (
                        <button
                          key={workspace.id}
                          type="button"
                          className="dsh-plugin-menu-item"
                          title={workspace.path}
                          onClick={() => {
                            model.setThreadQuery((current) => ({
                              ...current,
                              cwd: workspace.path,
                            }));
                            setCwdFilterOpen(false);
                          }}
                        >
                          <span
                            style={{
                              overflow: "hidden",
                              textOverflow: "ellipsis",
                              whiteSpace: "nowrap",
                            }}
                          >
                            {workspace.title || folderBaseName(workspace.path)}
                          </span>
                          <span>
                            {model.threadQuery.cwd === workspace.path
                              ? "✓"
                              : ""}
                          </span>
                        </button>
                      ))}
                    </div>
                  ) : null}
                </div>
              ) : null}

              <div className="dsh-plugin-search-wrap">
                <svg
                  width="12"
                  height="12"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.5"
                  aria-hidden
                >
                  <circle cx="7" cy="7" r="4.5" />
                  <path d="M10.5 10.5L13.5 13.5" strokeLinecap="round" />
                </svg>
                <input
                  type="search"
                  className="dsh-plugin-search-input"
                  value={model.threadQuery.search}
                  onChange={(event) =>
                    model.setThreadQuery((current) => ({
                      ...current,
                      search: event.target.value,
                    }))
                  }
                  placeholder={copy.searchPlaceholder}
                  aria-label={copy.searchPlaceholder}
                />
              </div>
            </div>
          </div>

          {model.threadsList.error ? (
            <div role="alert" className="dsh-plugin-inline-alert">
              {model.threadsList.error}
            </div>
          ) : null}

          {model.threadsList.loading &&
          model.threadsList.threads.length === 0 ? (
            <div className="dsh-plugin-empty-state">
              <div
                className="dsh-plugin-thread-meta"
                style={{ justifyContent: "center" }}
              >
                <Loader size={14} aria-hidden />
                <span>{copy.loadingThreads}</span>
              </div>
            </div>
          ) : null}

          {!model.threadsList.loading &&
          model.threadsList.threads.length === 0 ? (
            <div className="dsh-plugin-empty-state">{copy.noThreads}</div>
          ) : null}

          {model.threadsList.threads.length > 0 ? (
            <div className="dsh-plugin-rows">
              {model.threadsList.threads.map((thread) => {
                const busy = model.managingThreadId === thread.id;
                const tone = statusTone(thread.status);
                const isMenuOpen = menuThreadId === thread.id;
                const relTime = formatRelativeTime(copy, thread.updatedAt);
                return (
                  <article
                    key={thread.id}
                    className="dsh-plugin-row"
                    data-menu-open={isMenuOpen ? "true" : "false"}
                  >
                    {renamingId === thread.id ? (
                      <div className="dsh-plugin-rename-row">
                        <Input
                          value={renameDraft}
                          onChange={(event) =>
                            setRenameDraft(event.target.value)
                          }
                          onKeyDown={(event) => {
                            if (event.key === "Enter") {
                              void commitRename(thread.id);
                            } else if (event.key === "Escape") {
                              setRenamingId(null);
                            }
                          }}
                          placeholder={copy.renamePlaceholder}
                          aria-label={copy.renamePlaceholder}
                        />
                        <Button
                          type="button"
                          size="xs"
                          disabled={busy}
                          onClick={() => void commitRename(thread.id)}
                        >
                          {copy.save}
                        </Button>
                        <Button
                          type="button"
                          size="xs"
                          variant="ghost"
                          onClick={() => setRenamingId(null)}
                        >
                          {copy.cancel}
                        </Button>
                      </div>
                    ) : (
                      <>
                        <button
                          type="button"
                          className="dsh-plugin-row-btn"
                          onClick={() => onSelectThread(thread.id)}
                        >
                          <div className="dsh-plugin-row-body">
                            <div className="dsh-plugin-row-title-line">
                              {thread.pinned ? (
                                <span className="dsh-plugin-pin-badge">
                                  {copy.pinnedBadge}
                                </span>
                              ) : null}
                              {tone ? (
                                <span
                                  className="dsh-plugin-status-pill"
                                  data-tone={tone}
                                >
                                  <span
                                    className="dsh-plugin-dot"
                                    data-tone={tone}
                                  />
                                  {threadStatusLabel(copy, thread.status)}
                                </span>
                              ) : null}
                              <span className="dsh-plugin-row-title">
                                {thread.title || copy.untitledThread}
                              </span>
                            </div>
                            {thread.preview ? (
                              <span className="dsh-plugin-row-snippet">
                                {thread.preview}
                              </span>
                            ) : null}
                          </div>

                          <div className="dsh-plugin-row-right">
                            {thread.cwd ? (
                              <span
                                className="dsh-plugin-row-folder"
                                title={thread.cwd}
                              >
                                {folderBaseName(thread.cwd)}
                              </span>
                            ) : null}
                            <span className="dsh-plugin-row-time">
                              {relTime}
                            </span>
                          </div>
                        </button>

                        <button
                          type="button"
                          className="dsh-plugin-row-more"
                          data-dsh-menu="row"
                          aria-label={copy.moreActions}
                          aria-expanded={isMenuOpen}
                          onClick={(event) => {
                            event.stopPropagation();
                            setMenuThreadId((current) =>
                              current === thread.id ? null : thread.id,
                            );
                          }}
                        >
                          <svg
                            width="14"
                            height="14"
                            viewBox="0 0 16 16"
                            fill="currentColor"
                            aria-hidden
                          >
                            <circle cx="3.5" cy="8" r="1.2" />
                            <circle cx="8" cy="8" r="1.2" />
                            <circle cx="12.5" cy="8" r="1.2" />
                          </svg>
                        </button>

                        {isMenuOpen ? (
                          <div
                            className="dsh-plugin-popover dsh-plugin-menu-popover"
                            data-dsh-menu="row"
                            role="menu"
                            style={{ top: 38, right: 10 }}
                          >
                            <button
                              type="button"
                              role="menuitem"
                              className="dsh-plugin-menu-item"
                              disabled={busy}
                              onClick={() => {
                                setMenuThreadId(null);
                                void model.manageThread(
                                  thread.id,
                                  thread.pinned ? "unpin" : "pin",
                                );
                              }}
                            >
                              {thread.pinned ? copy.unpin : copy.pin}
                            </button>
                            <button
                              type="button"
                              role="menuitem"
                              className="dsh-plugin-menu-item"
                              disabled={busy}
                              onClick={() => startRename(thread)}
                            >
                              {copy.rename}
                            </button>
                            <button
                              type="button"
                              role="menuitem"
                              className="dsh-plugin-menu-item"
                              disabled={busy}
                              onClick={() => {
                                setMenuThreadId(null);
                                void model.manageThread(thread.id, "fork");
                              }}
                            >
                              {copy.fork}
                            </button>
                            <button
                              type="button"
                              role="menuitem"
                              className="dsh-plugin-menu-item"
                              disabled={busy}
                              onClick={() => {
                                setMenuThreadId(null);
                                void model.manageThread(
                                  thread.id,
                                  thread.archived ? "unarchive" : "archive",
                                );
                              }}
                            >
                              {thread.archived ? copy.unarchive : copy.archive}
                            </button>
                          </div>
                        ) : null}
                      </>
                    )}
                  </article>
                );
              })}
            </div>
          ) : null}

          {model.threadsList.nextCursor ? (
            <button
              type="button"
              className="dsh-plugin-load-more"
              disabled={model.threadsList.loadingMore}
              onClick={() => void model.threadsList.loadMore()}
            >
              {model.threadsList.loadingMore ? (
                <Loader size={13} aria-hidden />
              ) : null}
              <span>{copy.loadMore}</span>
            </button>
          ) : null}
        </section>
      </div>
    </main>
  );
}
