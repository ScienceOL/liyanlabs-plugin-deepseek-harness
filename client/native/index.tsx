import type { ComponentType } from "react";
import type {
  CapsuleExtensionProps,
  ClientModuleContext,
} from "../shared/hostTypes";
import { deepseekHarnessPanel } from "../shared/panel";
import { registerDeepSeekHarnessResources } from "../shared/resources";
import { DeepSeekHarnessSettingsView } from "./DeepSeekHarnessSettingsView";
import { DeepSeekHarnessWorkspaceView } from "./DeepSeekHarnessWorkspaceView";

export function apply(
  ctx: ClientModuleContext<ComponentType<CapsuleExtensionProps>, ComponentType>,
  config: Record<string, unknown> = {},
): void {
  if (config && Object.keys(config).length > 0) {
    throw new Error("DeepSeek Harness client configuration must be empty");
  }
  registerDeepSeekHarnessResources(ctx);
  if (ctx.access?.mode !== "shared") {
    ctx.settings?.register(() => <DeepSeekHarnessSettingsView context={ctx} />);
  }
  ctx.sidebarRightTabs.register(deepseekHarnessPanel, (props) => (
    <DeepSeekHarnessWorkspaceView context={ctx} {...props} />
  ));
}
