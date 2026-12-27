import { useState } from "react";
import { Loader } from "@liyanlabs/plugin-ui";
import {
  sanitizeExternalUrl,
  type AccountStatusDTO,
  type LocalUsageStatsDTO,
} from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import {
  authModeLabel,
  formatAccountHeadline,
  formatClockTime,
  formatTokens,
  formatWalletEntry,
  formatWalletSummary,
  type DeepSeekHarnessLabels,
} from "../shared/translations";
import { SignInSection } from "./SignInSection";

function SparklineBars({
  stats,
  copy,
  compact,
}: {
  stats: LocalUsageStatsDTO;
  copy: DeepSeekHarnessLabels;
  compact?: boolean;
}) {
  const buckets = stats.daily.slice(-14);
  if (buckets.length === 0) return null;
  const peak = buckets.reduce((max, item) => Math.max(max, item.tokens), 0);
  const denominator = Math.max(peak, 1);
  return (
    <div
      className="dsh-plugin-bars"
      data-compact={compact ? "true" : "false"}
      aria-label={copy.dailyUsageTitle}
    >
      {buckets.map((bucket) => {
        const heightPct =
          bucket.tokens <= 0
            ? 10
            : Math.max(12, Math.round((bucket.tokens / denominator) * 100));
        return (
          <div
            key={bucket.date}
            className="dsh-plugin-bar-col"
            data-peak={peak > 0 && bucket.tokens === peak ? "true" : "false"}
            title={`${bucket.date}: ${formatTokens(bucket.tokens)}`}
            style={{ height: `${heightPct}%` }}
          />
        );
      })}
    </div>
  );
}

function DisjointTokenBreakdown({
  stats,
  copy,
}: {
  stats: LocalUsageStatsDTO;
  copy: DeepSeekHarnessLabels;
}) {
  const entries = [
    { label: copy.inputTokens, value: stats.inputTokens },
    { label: copy.outputTokens, value: stats.outputTokens },
    { label: copy.cacheReadTokens, value: stats.cacheReadTokens },
    { label: copy.cacheWriteTokens, value: stats.cacheWriteTokens },
    { label: copy.reasoningTokens, value: stats.reasoningTokens },
  ].filter((entry) => entry.value > 0);

  if (entries.length === 0) return null;

  return (
    <div className="dsh-plugin-breakdown-grid">
      {entries.map((entry) => (
        <span
          key={entry.label}
          className="dsh-plugin-chip dsh-plugin-mono"
        >
          {entry.label}: {formatTokens(entry.value)}
        </span>
      ))}
    </div>
  );
}

function CredentialPresenceChips({
  account,
  copy,
}: {
  account: AccountStatusDTO;
  copy: DeepSeekHarnessLabels;
}) {
  const hasAny =
    account.apiKeyConfigured ||
    account.hasDeepSeekApiKeyEnv ||
    account.cordisPatchPresent;
  if (!hasAny) return null;

  return (
    <div className="dsh-plugin-settings-chips">
      {account.apiKeyConfigured ? (
        <span className="dsh-plugin-chip" data-tone="ok">
          {copy.apiKeyConfigured}
        </span>
      ) : null}
      {account.hasDeepSeekApiKeyEnv ? (
        <span className="dsh-plugin-chip" data-tone="accent">
          {copy.apiKeyEnvActive}
        </span>
      ) : null}
      {account.cordisPatchPresent ? (
        <span className="dsh-plugin-chip">{copy.cordisPatchActive}</span>
      ) : null}
    </div>
  );
}

function WalletBalanceRow({
  account,
  copy,
}: {
  account: AccountStatusDTO;
  copy: DeepSeekHarnessLabels;
}) {
  const hasReadyWallets =
    account.balanceStatus === "ready" &&
    Boolean(account.wallets && account.wallets.length > 0);
  const hasBonusWallets =
    account.balanceStatus === "ready" &&
    Boolean(account.bonusWallets && account.bonusWallets.length > 0);
  const safeUsageUrl = sanitizeExternalUrl(account.links?.usageUrl);
  const safeTopUpUrl = sanitizeExternalUrl(account.links?.topUpUrl);

  return (
    <div className="dsh-plugin-wallets-row">
      <div className="dsh-plugin-wallets-list">
        {hasReadyWallets ? (
          <>
            {account.wallets!.map((wallet) => (
              <span
                key={`main-${wallet.currency}`}
                className="dsh-plugin-wallet-badge dsh-plugin-mono"
              >
                <span className="dsh-plugin-muted">{copy.walletBalance}</span>
                <strong>{formatWalletEntry(wallet)}</strong>
              </span>
            ))}
            {hasBonusWallets
              ? account.bonusWallets!.map((wallet) => (
                  <span
                    key={`bonus-${wallet.currency}`}
                    className="dsh-plugin-wallet-badge dsh-plugin-mono"
                  >
                    <span className="dsh-plugin-muted">{copy.bonusBalance}</span>
                    <strong>{formatWalletEntry(wallet)}</strong>
                  </span>
                ))
              : null}
          </>
        ) : (
          <span className="dsh-plugin-muted">
            {formatWalletSummary(copy, account)}
          </span>
        )}
      </div>

      {safeUsageUrl || safeTopUpUrl ? (
        <div className="dsh-plugin-link-row">
          {safeUsageUrl ? (
            <a
              href={safeUsageUrl}
              target="_blank"
              rel="noopener noreferrer"
            >
              {copy.usageLink}
            </a>
          ) : null}
          {safeTopUpUrl ? (
            <a
              href={safeTopUpUrl}
              target="_blank"
              rel="noopener noreferrer"
            >
              {copy.topUpLink}
            </a>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

export function UsageStatusStrip({
  model,
  copy,
}: {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
}) {
  const [expanded, setExpanded] = useState(false);
  const account = model.accountStatus;
  const runtime = model.overview.value?.overview.runtime;
  const activeHome = model.homes.find(
    (home) => home.homeId === model.activeHomeId,
  );
  const isDetailOpen = expanded || Boolean(model.loginState);

  if (model.accountResource.status === "loading" && !account) {
    return (
      <section className="dsh-plugin-status-strip" aria-label={copy.usage}>
        <div className="dsh-plugin-thread-meta">
          <Loader size={14} aria-hidden />
          <span>{copy.loadingUsage}</span>
        </div>
      </section>
    );
  }

  if (!account) {
    return null;
  }

  const isSignedOut = account.authMode === "none";
  const showInlineSignIn = account.accountStatus !== "credential-stored";
  const stats = account.localStats;

  return (
    <section className="dsh-plugin-status-strip" aria-label={copy.usage}>
      {account.warnings && account.warnings.length > 0 ? (
        <div className="dsh-plugin-inline-alert" role="status">
          {account.warnings.join(" · ")}
        </div>
      ) : null}

      <div className="dsh-plugin-status-top">
        <div className="dsh-plugin-plan-id">
          <span className="dsh-plugin-plan-badge">
            <span
              className="dsh-plugin-dot"
              data-tone={isSignedOut ? "warn" : "ok"}
            />
            {formatAccountHeadline(copy, account)}
          </span>
          {account.profile?.contact ? (
            <span className="dsh-plugin-plan-meta">
              {account.profile.contact}
            </span>
          ) : null}
          <CredentialPresenceChips account={account} copy={copy} />
        </div>

        <button
          type="button"
          className="dsh-plugin-quiet-btn"
          aria-expanded={isDetailOpen}
          onClick={() => setExpanded((current) => !current)}
        >
          <span>{isDetailOpen ? copy.hideTrends : copy.usageTrends}</span>
          <svg
            width="11"
            height="11"
            viewBox="0 0 12 12"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            style={{
              transform: isDetailOpen ? "rotate(180deg)" : undefined,
              transition: "transform 140ms ease",
            }}
            aria-hidden
          >
            <path
              d="M3 4.5l3 3 3-3"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        </button>
      </div>

      <WalletBalanceRow account={account} copy={copy} />

      {showInlineSignIn ? <SignInSection model={model} copy={copy} /> : null}

      {isDetailOpen ? (
        <div className="dsh-plugin-status-extra">
          <div className="dsh-plugin-extra-row">
            <div className="dsh-plugin-extra-stats">
              <span className="dsh-plugin-extra-title">
                {copy.recent14Days}
              </span>
              <span className="dsh-plugin-extra-nums">
                <strong>{stats.totalThreads}</strong> {copy.localThreads}
                {stats.activeThreads > 0 ? (
                  <>
                    {" "}
                    · <strong>{stats.activeThreads}</strong>{" "}
                    {copy.activeThreads}
                  </>
                ) : null}{" "}
                · <strong>{formatTokens(stats.totalTokens)}</strong>{" "}
                {copy.tokensLabel}
                {stats.peakDayTokens > 0 ? (
                  <>
                    {" "}
                    · {copy.peakDaily}{" "}
                    <strong>{formatTokens(stats.peakDayTokens)}</strong>
                  </>
                ) : null}
              </span>
            </div>
            <SparklineBars stats={stats} copy={copy} compact />
          </div>

          <DisjointTokenBreakdown stats={stats} copy={copy} />

          {!showInlineSignIn ? (
            <SignInSection model={model} copy={copy} />
          ) : null}

          <div className="dsh-plugin-env-foot">
            <span>
              {[
                runtime?.version
                  ? `DeepSeek Harness CLI v${runtime.version}`
                  : null,
                activeHome?.label,
              ]
                .filter(Boolean)
                .join(" · ")}
            </span>
            {account.fetchedAt ? (
              <span>
                {copy.updatedAt} {formatClockTime(account.fetchedAt)}
              </span>
            ) : null}
          </div>
        </div>
      ) : null}
    </section>
  );
}

export function UsagePopoverContent({
  model,
  copy,
}: {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
}) {
  const account = model.accountStatus;
  const runtime = model.overview.value?.overview.runtime;

  if (!account) {
    return (
      <div className="dsh-plugin-thread-meta">
        <Loader size={14} aria-hidden />
        <span>{copy.loadingUsage}</span>
      </div>
    );
  }

  const stats = account.localStats;

  return (
    <>
      {account.warnings && account.warnings.length > 0 ? (
        <div className="dsh-plugin-inline-alert" role="status">
          {account.warnings.join(" · ")}
        </div>
      ) : null}

      <div className="dsh-plugin-bpop-head">
        <div>
          <div className="dsh-plugin-bpop-name">
            {formatAccountHeadline(copy, account)}
          </div>
          {account.profile?.contact ? (
            <div className="dsh-plugin-bpop-sub">{account.profile.contact}</div>
          ) : null}
        </div>
        <span
          className="dsh-plugin-chip"
          data-tone={account.authMode === "none" ? "warn" : "ok"}
        >
          {authModeLabel(copy, account.authMode)}
        </span>
      </div>

      <div className="dsh-plugin-bpop-section">
        <WalletBalanceRow account={account} copy={copy} />
        <CredentialPresenceChips account={account} copy={copy} />
      </div>

      <div className="dsh-plugin-bpop-section">
        <div
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            gap: 8,
            fontSize: 12,
          }}
        >
          <span className="dsh-plugin-muted">{copy.recent14Days}</span>
          <span className="dsh-plugin-extra-nums">
            <strong>{stats.totalThreads}</strong> {copy.localThreads} ·{" "}
            <strong>{formatTokens(stats.totalTokens)}</strong>
          </span>
        </div>
        <SparklineBars stats={stats} copy={copy} />
        <DisjointTokenBreakdown stats={stats} copy={copy} />
      </div>

      <SignInSection model={model} copy={copy} />

      <div className="dsh-plugin-env-foot">
        <span>
          {runtime?.version ? `dsh v${runtime.version}` : copy.title}
        </span>
        <button
          type="button"
          className="dsh-plugin-quiet-btn"
          style={{ height: 22, padding: "0 6px" }}
          onClick={model.refreshAll}
        >
          {copy.refresh}
        </button>
      </div>
    </>
  );
}
