import {
  Button,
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
import type { DeepSeekHarnessLabels } from "../shared/translations";

interface SignInNativeProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
}

export function SignInNative({ model, copy }: SignInNativeProps) {
  const { colors } = useThemeColors();
  const loginState = model.loginState;
  const isPending = loginState?.state === "pending";
  const safeAuthorizeUrl = sanitizeExternalUrl(loginState?.authorizeUrl);

  return (
    <View style={styles.section}>
      <View style={styles.rowWrap}>
        <Button
          size="sm"
          variant="secondary"
          fullWidth={false}
          disabled={!model.available || isPending}
          onPress={() => void model.startLogin()}
        >
          {copy.signInAccount}
        </Button>
      </View>
      {loginState ? (
        <View
          style={[
            styles.authBox,
            {
              backgroundColor: colors.surface,
              borderColor: colors.separatorStrong,
            },
          ]}
        >
          <Text style={[typography.caption, { color: colors.text }]}>
            {loginState.state === "pending"
              ? copy.loginPending
              : loginState.state === "completed"
                ? copy.loginCompleted
                : loginState.state === "cancelled"
                  ? copy.loginCancelled
                  : loginState.error || copy.loginFailed}
          </Text>
          {safeAuthorizeUrl ? (
            <Button
              size="sm"
              variant="primary"
              fullWidth={false}
              onPress={() =>
                void openExternalUrl(safeAuthorizeUrl, {
                  accent: colors.accent,
                  surface: colors.surface,
                })
              }
            >
              {copy.openAuthorizeUrl}
            </Button>
          ) : null}
          {isPending ? (
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              onPress={() => void model.cancelLogin()}
            >
              {copy.cancelSignIn}
            </Button>
          ) : null}
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  section: { gap: spacing.sm },
  authBox: {
    borderWidth: 1,
    borderRadius: 10,
    padding: spacing.sm,
    gap: spacing.xs,
  },
  rowWrap: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm },
});
