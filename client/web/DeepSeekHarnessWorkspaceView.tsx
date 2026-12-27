import { useEffect, useRef, useState } from "react";
import { useIsDarkMode, useTranslation } from "@liyanlabs/plugin-ui";
import { useDeepSeekHarnessWorkspace } from "../shared/hooks";
import type {
  CapsuleExtensionProps,
  DeepSeekHarnessClientContext,
} from "../shared/hostTypes";
import {
  folderBaseName,
  formatAccountHeadline,
  formatRelativeTime,
  formatWalletSummary,
  homeKindLabel,
  labels,
} from "../shared/translations";
import { ConversationPane } from "./ConversationPane";
import { DeepSeekHarnessHubView } from "./DeepSeekHarnessHubView";
import { UsagePopoverContent } from "./UsageSummary";

type HeaderPopover = "home" | "switcher" | "balance" | null;

export interface DeepSeekHarnessWorkspaceViewProps
  extends CapsuleExtensionProps {
  context: DeepSeekHarnessClientContext;
}

export function DeepSeekHarnessWorkspaceView({
  context,
  address,
  visible,
  onAddressChange,
}: DeepSeekHarnessWorkspaceViewProps) {
  const { i18n } = useTranslation();
  const isDark = useIsDarkMode();
  const copy = labels(i18n.resolvedLanguage);
  const model = useDeepSeekHarnessWorkspace(context, {
    address,
    visible,
    onAddressChange,
  });
  const [openPopover, setOpenPopover] = useState<HeaderPopover>(null);
  const headerRef = useRef<HTMLElement | null>(null);

  const runtime = model.overview.value?.overview.runtime;
  const activeHome = model.homes.find(
    (home) => home.homeId === model.activeHomeId,
  );
  const activeThreadSummary =
    model.conversation.threadRead?.thread ??
    model.threadsList.threads.find(
      (entry) => entry.id === model.selectedThreadId,
    );
  const inThread = Boolean(model.selectedThreadId);

  useEffect(() => {
    if (!openPopover) return;
    const onPointerDown = (event: MouseEvent) => {
      if (
        headerRef.current &&
        !headerRef.current.contains(event.target as Node)
      ) {
        setOpenPopover(null);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpenPopover(null);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [openPopover]);

  const openThread = (threadId: string) => {
    setOpenPopover(null);
    model.selectThread(threadId);
  };

  const goBackToHub = () => {
    setOpenPopover(null);
    model.selectThread(null);
  };

  return (
    <section
      className="dsh-plugin-root"
      data-theme={isDark ? "dark" : "light"}
      aria-label={copy.title}
    >
      <header className="dsh-plugin-topbar" ref={headerRef}>
        <div className="dsh-plugin-topbar-left">
          {inThread ? (
            <>
              <button
                type="button"
                className="dsh-plugin-quiet-btn"
                onClick={goBackToHub}
              >
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  aria-hidden
                >
                  <path
                    d="M10 3.5L5.5 8 10 12.5"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
                <span>{copy.allThreads}</span>
              </button>
              <span className="dsh-plugin-divider-v" />
              <button
                type="button"
                className="dsh-plugin-quiet-btn"
                data-open={openPopover === "switcher" ? "true" : "false"}
                aria-label={copy.switchThread}
                aria-expanded={openPopover === "switcher"}
                style={{ maxWidth: 460 }}
                onClick={() =>
                  setOpenPopover((current) =>
                    current === "switcher" ? null : "switcher",
                  )
                }
              >
                <span className="dsh-plugin-title">
                  {activeThreadSummary?.title || copy.untitledThread}
                </span>
                {activeThreadSummary?.cwd ? (
                  <span className="dsh-plugin-muted" style={{ fontSize: 12 }}>
                    {folderBaseName(activeThreadSummary.cwd)}
                  </span>
                ) : null}
                <svg
                  width="11"
                  height="11"
                  viewBox="0 0 12 12"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.5"
                  style={{ flexShrink: 0 }}
                  aria-hidden
                >
                  <path
                    d="M3 4.5l3 3 3-3"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
              </button>
            </>
          ) : (
            <>
              <h2 className="dsh-plugin-title">{copy.title}</h2>
              {model.homes.length > 0 ? (
                <>
                  <span className="dsh-plugin-divider-v" />
                  <div style={{ position: "relative" }}>
                    <button
                      type="button"
                      className="dsh-plugin-quiet-btn"
                      data-open={openPopover === "home" ? "true" : "false"}
                      aria-label={copy.home}
                      aria-expanded={openPopover === "home"}
                      onClick={() =>
                        setOpenPopover((current) =>
                          current === "home" ? null : "home",
                        )
                      }
                    >
                      <span>{activeHome?.label ?? copy.chooseHome}</span>
                      <svg
                        width="11"
                        height="11"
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
                    {openPopover === "home" ? (
                      <div
                        className="dsh-plugin-popover dsh-plugin-menu-popover"
                        role="menu"
                        style={{ top: 34, left: 0, width: 220 }}
                      >
                        {model.homes.map((home) => (
                          <button
                            key={home.homeId}
                            type="button"
                            role="menuitem"
                            className="dsh-plugin-menu-item"
                            onClick={() => {
                              model.selectHome(home.homeId);
                              setOpenPopover(null);
                            }}
                          >
                            <span>
                              {home.label} · {homeKindLabel(copy, home.kind)}
                            </span>
                            <span>
                              {home.homeId === model.activeHomeId ? "✓" : ""}
                            </span>
                          </button>
                        ))}
                      </div>
                    ) : null}
                  </div>
                </>
              ) : null}
            </>
          )}
        </div>

        <div className="dsh-plugin-topbar-right">
          {inThread && model.accountStatus ? (
            <button
              type="button"
              className="dsh-plugin-balance-pill"
              data-open={openPopover === "balance" ? "true" : "false"}
              aria-label={copy.usage}
              aria-expanded={openPopover === "balance"}
              onClick={() =>
                setOpenPopover((current) =>
                  current === "balance" ? null : "balance",
                )
              }
            >
              <span
                className="dsh-plugin-dot"
                data-tone={
                  model.accountStatus.authMode === "none" ? "warn" : "ok"
                }
              />
              <strong>
                {formatAccountHeadline(copy, model.accountStatus)}
              </strong>
              <span className="dsh-plugin-sep">·</span>
              <span>{formatWalletSummary(copy, model.accountStatus)}</span>
            </button>
          ) : null}

          <button
            type="button"
            className="dsh-plugin-icon-btn"
            aria-label={copy.refresh}
            title={copy.refresh}
            disabled={model.isRefreshing}
            onClick={model.refreshAll}
          >
            <svg
              width="14"
              height="14"
              viewBox="0 0 16 16"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.5"
              className={model.isRefreshing ? "dsh-plugin-spin" : undefined}
              aria-hidden
            >
              <path
                d="M13.2 8a5.2 5.2 0 1 1-1.3-3.4M13.2 2.8v2.6h-2.6"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </button>
        </div>

        {openPopover === "switcher" ? (
          <div
            className="dsh-plugin-popover dsh-plugin-switcher-popover"
            role="menu"
            aria-label={copy.switchThread}
          >
            <div className="dsh-plugin-switcher-label">
              {copy.switchThread}
            </div>
            {model.threadsList.threads.map((thread) => (
              <button
                key={thread.id}
                type="button"
                role="menuitem"
                className="dsh-plugin-switcher-item"
                data-active={
                  thread.id === model.selectedThreadId ? "true" : "false"
                }
                onClick={() => openThread(thread.id)}
              >
                <span className="dsh-plugin-switcher-title">
                  {thread.title || copy.untitledThread}
                </span>
                <span className="dsh-plugin-switcher-sub">
                  {[
                    thread.cwd ? folderBaseName(thread.cwd) : null,
                    formatRelativeTime(copy, thread.updatedAt),
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
              </button>
            ))}
          </div>
        ) : null}

        {openPopover === "balance" ? (
          <div
            className="dsh-plugin-popover dsh-plugin-balance-popover"
            role="dialog"
            aria-label={copy.usage}
          >
            <UsagePopoverContent model={model} copy={copy} />
          </div>
        ) : null}
      </header>

      {model.overviewError ? (
        <div className="dsh-plugin-banner" data-tone="error" role="alert">
          {model.overviewError || copy.overviewFailed}
        </div>
      ) : null}
      {runtime && !runtime.available ? (
        <div className="dsh-plugin-banner" data-tone="error" role="alert">
          {runtime.error || copy.runtimeMissing}
        </div>
      ) : runtime && !runtime.webSupported ? (
        <div className="dsh-plugin-banner" data-tone="warn">
          {copy.runtimeNoWeb}
        </div>
      ) : null}
      {model.actionError ? (
        <div className="dsh-plugin-banner" data-tone="error" role="alert">
          {model.actionError}
        </div>
      ) : null}

      {inThread ? (
        <ConversationPane model={model} copy={copy} />
      ) : (
        <DeepSeekHarnessHubView
          model={model}
          copy={copy}
          onSelectThread={openThread}
        />
      )}
    </section>
  );
}
