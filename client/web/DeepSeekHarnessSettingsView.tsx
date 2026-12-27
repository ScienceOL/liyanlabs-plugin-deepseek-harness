import { useState } from "react";
import {
  StatefulButton,
  useIsDarkMode,
  useTranslation,
} from "@liyanlabs/plugin-ui";
import type { OverviewSnapshot } from "../shared/contract";
import type { DeepSeekHarnessClientContext } from "../shared/hostTypes";
import { overviewResourceAddress } from "../shared/resources";
import {
  authModeLabel,
  homeKindLabel,
  labels,
} from "../shared/translations";
import { useStickyResource } from "../shared/useDeepSeekHarnessResources";

export interface DeepSeekHarnessSettingsViewProps {
  context: DeepSeekHarnessClientContext;
}

export function DeepSeekHarnessSettingsView({
  context,
}: DeepSeekHarnessSettingsViewProps) {
  const { i18n } = useTranslation();
  const isDark = useIsDarkMode();
  const copy = labels(i18n.resolvedLanguage);
  const [refreshTick, setRefreshTick] = useState(0);

  const overview = useStickyResource<OverviewSnapshot>(
    context,
    overviewResourceAddress(refreshTick),
    "deepseek-harness:settings",
  );

  const runtime = overview.value?.overview.runtime;
  const homes = overview.value?.overview.homes ?? [];
  const defaultHomeId = overview.value?.overview.defaultHomeId ?? "";
  const failureMessage =
    overview.status === "failed" && overview.failure
      ? overview.failure instanceof Error
        ? overview.failure.message
        : String(overview.failure)
      : null;

  const refreshState =
    overview.status === "failed"
      ? "error"
      : overview.status === "loading"
        ? "loading"
        : "idle";

  return (
    <div
      className="dsh-plugin-root dsh-plugin-settings"
      data-theme={isDark ? "dark" : "light"}
    >
      <div className="dsh-plugin-settings-head">
        <div className="dsh-plugin-settings-title">
          <h3>{copy.settingsTitle}</h3>
          <p className="dsh-plugin-muted">{copy.settingsSubtitle}</p>
        </div>
        <StatefulButton
          type="button"
          size="sm"
          variant="outline"
          state={refreshState}
          loadingText={copy.refreshing}
          errorText={copy.retry}
          successText={copy.refreshed}
          onClick={() => setRefreshTick((tick) => tick + 1)}
        >
          {copy.refresh}
        </StatefulButton>
      </div>

      {failureMessage ? (
        <div className="dsh-plugin-banner" data-tone="error" role="alert">
          {failureMessage || copy.overviewFailed}
        </div>
      ) : null}

      <div className="dsh-plugin-section">
        <div className="dsh-plugin-section-head">
          <span>{copy.settingsRuntimeSection}</span>
          {runtime ? (
            <span
              className="dsh-plugin-chip"
              data-tone={runtime.available ? "ok" : "error"}
            >
              {runtime.available
                ? copy.settingsRuntimeReady
                : copy.settingsRuntimeUnavailable}
            </span>
          ) : null}
        </div>
        {!runtime && overview.status === "loading" ? (
          <p className="dsh-plugin-muted">{copy.settingsChecking}</p>
        ) : runtime ? (
          <div className="dsh-plugin-settings-chips">
            {runtime.version ? (
              <span className="dsh-plugin-chip dsh-plugin-mono">
                v{runtime.version}
              </span>
            ) : null}
            <span
              className="dsh-plugin-chip"
              data-tone={runtime.webSupported ? "ok" : "warn"}
            >
              {runtime.webSupported
                ? copy.settingsWebReady
                : copy.settingsWebMissing}
            </span>
            {!runtime.available ? (
              <p className="dsh-plugin-muted">
                {runtime.error || copy.settingsInstallHint}
              </p>
            ) : null}
          </div>
        ) : (
          <p className="dsh-plugin-muted">{copy.settingsInstallHint}</p>
        )}
      </div>

      <div className="dsh-plugin-section">
        <div className="dsh-plugin-section-head">
          <span>{copy.settingsHomesSection}</span>
          <span className="dsh-plugin-chip">{homes.length}</span>
        </div>
        {homes.length === 0 ? (
          <p className="dsh-plugin-muted">{copy.settingsHomesEmpty}</p>
        ) : (
          <div className="dsh-plugin-settings-homes">
            {homes.map((home) => (
              <div key={home.homeId} className="dsh-plugin-settings-home">
                <div className="dsh-plugin-settings-home-row">
                  <strong>{home.label}</strong>
                  <span className="dsh-plugin-chip">
                    {homeKindLabel(copy, home.kind)}
                  </span>
                  {home.homeId === defaultHomeId ? (
                    <span className="dsh-plugin-chip" data-tone="ok">
                      {copy.settingsDefaultBadge}
                    </span>
                  ) : null}
                  <span className="dsh-plugin-chip">
                    {authModeLabel(copy, home.authMode)}
                  </span>
                </div>
                <div className="dsh-plugin-settings-home-meta dsh-plugin-muted">
                  {home.accountGrantConfigured ? (
                    <span className="dsh-plugin-chip" data-tone="ok">
                      {copy.accountConnected}
                    </span>
                  ) : null}
                  {home.apiKeyConfigured ? (
                    <span className="dsh-plugin-chip" data-tone="ok">
                      {copy.apiKeyConfigured}
                    </span>
                  ) : null}
                  {home.hasDeepSeekApiKeyEnv ? (
                    <span className="dsh-plugin-chip" data-tone="accent">
                      {copy.apiKeyEnvActive}
                    </span>
                  ) : null}
                  {home.cordisPatchPresent ? (
                    <span className="dsh-plugin-chip">
                      {copy.cordisPatchActive}
                    </span>
                  ) : null}
                  {home.distro ? <span>WSL: {home.distro}</span> : null}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
