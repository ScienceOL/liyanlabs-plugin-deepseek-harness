import { Button, Loader } from "@liyanlabs/plugin-ui";
import { sanitizeExternalUrl } from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import type { DeepSeekHarnessLabels } from "../shared/translations";

interface SignInSectionProps {
  model: DeepSeekHarnessWorkspaceModel;
  copy: DeepSeekHarnessLabels;
}

export function SignInSection({ model, copy }: SignInSectionProps) {
  const loginState = model.loginState;
  const isPending = loginState?.state === "pending";
  const safeAuthorizeUrl = sanitizeExternalUrl(loginState?.authorizeUrl);

  return (
    <div className="dsh-plugin-turn">
      <div className="dsh-plugin-approval-actions">
        <Button
          type="button"
          size="xs"
          variant="outline"
          disabled={!model.available || isPending}
          onClick={() => void model.startLogin()}
        >
          {copy.signInAccount}
        </Button>
      </div>
      {loginState ? (
        <div className="dsh-plugin-auth-box" role="status">
          <div
            style={{
              display: "flex",
              alignItems: "center",
              justifyContent: "space-between",
              gap: 8,
            }}
          >
            <span>
              {loginState.state === "pending"
                ? copy.loginPending
                : loginState.state === "completed"
                  ? copy.loginCompleted
                  : loginState.state === "cancelled"
                    ? copy.loginCancelled
                    : loginState.error || copy.loginFailed}
            </span>
            {isPending ? <Loader size={14} aria-hidden /> : null}
          </div>
          {safeAuthorizeUrl ? (
            <a
              href={safeAuthorizeUrl}
              target="_blank"
              rel="noopener noreferrer"
            >
              {copy.openAuthorizeUrl}
            </a>
          ) : null}
          {isPending ? (
            <div>
              <Button
                type="button"
                size="xs"
                variant="ghost"
                onClick={() => void model.cancelLogin()}
              >
                {copy.cancelSignIn}
              </Button>
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
