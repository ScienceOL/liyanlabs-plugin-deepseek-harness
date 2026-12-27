import type { ComponentType } from "react";
import type {
  CapsuleExtensionProps,
  ClientModuleContext,
} from "../shared/hostTypes";
import { deepseekHarnessPanel } from "../shared/panel";
import { registerDeepSeekHarnessResources } from "../shared/resources";
import { DeepSeekHarnessSettingsView } from "./DeepSeekHarnessSettingsView";
import { DeepSeekHarnessWorkspaceView } from "./DeepSeekHarnessWorkspaceView";
import { styles } from "./styles";

export function apply(
  ctx: ClientModuleContext<ComponentType<CapsuleExtensionProps>, ComponentType>,
  config: Record<string, unknown> = {},
): void {
  if (config && Object.keys(config).length > 0) {
    throw new Error("DeepSeek Harness client configuration must be empty");
  }
  registerDeepSeekHarnessResources(ctx);
  ctx.effect(() => {
    const styleElement = document.createElement("style");
    styleElement.dataset.liyanDeepseekHarness = "true";
    styleElement.textContent = styles;
    document.head.append(styleElement);
    return () => styleElement.remove();
  });
  if (ctx.access?.mode !== "shared") {
    ctx.settings?.register(() => <DeepSeekHarnessSettingsView context={ctx} />);
  }
  ctx.sidebarRightTabs.register(deepseekHarnessPanel, (props) => (
    <DeepSeekHarnessWorkspaceView context={ctx} {...props} />
  ));
}
