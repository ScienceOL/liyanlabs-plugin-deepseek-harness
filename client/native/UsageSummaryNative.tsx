import { useState } from "react";
import {
  Button,
  Pressable,
  StyleSheet,
  Text,
  View,
  openExternalUrl,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import { sanitizeExternalUrl } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import {
  formatAccountHeadline,
  formatTokens,
  formatWalletEntry,
  formatWalletSummary,
  type DeepSeekHarnessLabels,
} from "../shared/translations";
import { SignInNative } from "./SignInNative";

interface UsageSummaryNativeProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
  defaultExpanded?: boolean;
}

export function UsageSummaryNative({
  model,
  copy,
  defaultExpanded = false,
}: UsageSummaryNativeProps) {
  const { colors } = useThemeColors();
  const [expanded, setExpanded] = useState(defaultExpanded);
  const account = model.accountStatus;
  const runtime = model.overview.value?.overview.runtime;

  if (model.accountResource.status === "loading" && !account) {
    return (
      <View
        style={[
          styles.strip,
          { backgroundColor: colors.surfaceRaised, borderColor: colors.separator },
        ]}
      >
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {copy.loadingUsage}
        </Text>
      </View>
    );
  }

  if (!account) return null;

  const isSignedOut = account.authMode === "none";
  const showInlineSignIn = account.accountStatus !== "credential-stored";
  const isDetailOpen = expanded || Boolean(model.loginState);
  const stats = account.localStats;
  const dailyBuckets = stats.daily.slice(-14);
  const peakBucket = dailyBuckets.reduce(
    (highest, bucket) => Math.max(highest, bucket.tokens),
    0,
  );
  const denominator = Math.max(peakBucket, 1);

  const hasReadyWallets =
    account.balanceStatus === "ready" &&
    Boolean(account.wallets && account.wallets.length > 0);
  const hasBonusWallets =
    account.balanceStatus === "ready" &&
    Boolean(account.bonusWallets && account.bonusWallets.length > 0);
  const safeUsageUrl = sanitizeExternalUrl(account.links?.usageUrl);
  const safeTopUpUrl = sanitizeExternalUrl(account.links?.topUpUrl);

  const credentialChips = [
    account.apiKeyConfigured ? copy.apiKeyConfigured : null,
    account.hasDeepSeekApiKeyEnv ? copy.apiKeyEnvActive : null,
    account.cordisPatchPresent ? copy.cordisPatchActive : null,
  ].filter((entry): entry is string => Boolean(entry));

  const breakdownLine = [
    stats.inputTokens > 0
      ? `${copy.inputTokens} ${formatTokens(stats.inputTokens)}`
      : null,
    stats.outputTokens > 0
      ? `${copy.outputTokens} ${formatTokens(stats.outputTokens)}`
      : null,
    stats.cacheReadTokens > 0
      ? `${copy.cacheReadTokens} ${formatTokens(stats.cacheReadTokens)}`
      : null,
    stats.cacheWriteTokens > 0
      ? `${copy.cacheWriteTokens} ${formatTokens(stats.cacheWriteTokens)}`
      : null,
    stats.reasoningTokens > 0
      ? `${copy.reasoningTokens} ${formatTokens(stats.reasoningTokens)}`
      : null,
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <View
      style={[
        styles.strip,
        { backgroundColor: colors.surfaceRaised, borderColor: colors.separator },
      ]}
    >
      {account.warnings && account.warnings.length > 0 ? (
        <Text style={[typography.caption, { color: colors.warning }]}>
          {account.warnings.join(" · ")}
        </Text>
      ) : null}

      <View style={styles.between}>
        <View style={styles.planBlock}>
          <View style={styles.planRow}>
            <View
              style={[
                styles.dot,
                {
                  backgroundColor: isSignedOut
                    ? colors.warning
                    : colors.success,
                },
              ]}
            />
            <Text style={[typography.bodySemibold, { color: colors.text }]}>
              {formatAccountHeadline(copy, account)}
            </Text>
          </View>
          {account.profile?.contact ? (
            <Text
              numberOfLines={1}
              style={[typography.footnote, { color: colors.textTertiary }]}
            >
              {account.profile.contact}
            </Text>
          ) : null}
        </View>

        <Pressable
          accessibilityRole="button"
          onPress={() => setExpanded((current) => !current)}
          style={styles.toggleBtn}
        >
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {isDetailOpen ? `${copy.hideTrends} ▴` : `${copy.usageTrends} ▾`}
          </Text>
        </Pressable>
      </View>

      {hasReadyWallets ? (
        <View style={styles.walletRow}>
          <Text style={[typography.captionMedium, { color: colors.text }]}>
            {copy.walletBalance}:{" "}
            {account.wallets!.map(formatWalletEntry).join(" · ")}
          </Text>
          {hasBonusWallets ? (
            <Text style={[typography.footnote, { color: colors.textSecondary }]}>
              {copy.bonusBalance}:{" "}
              {account.bonusWallets!.map(formatWalletEntry).join(" · ")}
            </Text>
          ) : null}
        </View>
      ) : (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {formatWalletSummary(copy, account)}
        </Text>
      )}

      {credentialChips.length > 0 ? (
        <Text style={[typography.footnote, { color: colors.textTertiary }]}>
          {credentialChips.join(" · ")}
        </Text>
      ) : null}

      {safeUsageUrl || safeTopUpUrl ? (
        <View style={styles.linksRow}>
          {safeUsageUrl ? (
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              onPress={() =>
                void openExternalUrl(safeUsageUrl, {
                  accent: colors.accent,
                  surface: colors.surface,
                })
              }
            >
              {copy.usageLink}
            </Button>
          ) : null}
          {safeTopUpUrl ? (
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              onPress={() =>
                void openExternalUrl(safeTopUpUrl, {
                  accent: colors.accent,
                  surface: colors.surface,
                })
              }
            >
              {copy.topUpLink}
            </Button>
          ) : null}
        </View>
      ) : null}

      {showInlineSignIn ? <SignInNative model={model} copy={copy} /> : null}

      {isDetailOpen ? (
        <View
          style={[styles.extraSection, { borderTopColor: colors.separator }]}
        >
          <View style={styles.smallGap}>
            <Text
              style={[typography.captionMedium, { color: colors.textSecondary }]}
            >
              {copy.recent14Days}
            </Text>
            <Text style={[typography.footnote, { color: colors.textTertiary }]}>
              {stats.totalThreads} {copy.localThreads} ·{" "}
              {formatTokens(stats.totalTokens)} {copy.tokensLabel}
              {stats.peakDayTokens > 0
                ? ` · ${copy.peakDaily} ${formatTokens(stats.peakDayTokens)}`
                : ""}
            </Text>
            {breakdownLine ? (
              <Text
                style={[typography.footnote, { color: colors.textTertiary }]}
              >
                {breakdownLine}
              </Text>
            ) : null}
          </View>

          {dailyBuckets.length > 0 ? (
            <View style={styles.barsRow}>
              {dailyBuckets.map((bucket) => (
                <View
                  key={bucket.date}
                  style={[
                    styles.barItem,
                    {
                      height:
                        bucket.tokens <= 0
                          ? 3
                          : Math.max(
                              4,
                              Math.round((bucket.tokens / denominator) * 28),
                            ),
                      backgroundColor:
                        peakBucket > 0 && bucket.tokens === peakBucket
                          ? colors.accent
                          : colors.separatorStrong,
                    },
                  ]}
                />
              ))}
            </View>
          ) : null}

          {!showInlineSignIn ? (
            <SignInNative model={model} copy={copy} />
          ) : null}

          {runtime?.version ? (
            <Text style={[typography.footnote, { color: colors.textTertiary }]}>
              DeepSeek Harness CLI v{runtime.version}
            </Text>
          ) : null}
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  strip: {
    borderWidth: 1,
    borderRadius: 12,
    padding: spacing.md,
    gap: spacing.sm,
  },
  between: {
    flexDirection: "row",
    justifyContent: "space-between",
    alignItems: "center",
    gap: spacing.sm,
  },
  planBlock: { flex: 1, gap: 2 },
  planRow: { flexDirection: "row", alignItems: "center", gap: 6 },
  dot: { width: 6, height: 6, borderRadius: 3 },
  toggleBtn: { paddingVertical: 4, paddingHorizontal: 6 },
  walletRow: { gap: 2 },
  linksRow: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  extraSection: {
    borderTopWidth: StyleSheet.hairlineWidth,
    paddingTop: spacing.sm,
    gap: spacing.sm,
  },
  smallGap: { gap: 2 },
  barsRow: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: 4,
    height: 30,
  },
  barItem: { flex: 1, borderRadius: 2 },
});
