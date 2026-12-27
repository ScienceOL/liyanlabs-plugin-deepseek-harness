---
name: deepseek-harness-setup
description: Configure and verify the local DeepSeek Harness plugin on the explicitly selected online device.
---

# Configure Local DeepSeek Harness

Use the installation and device in the current setup context. The selected
online Desktop or Runner communicates directly with the local DeepSeek Harness
CLI (`dsh` / `dsh web`) and the user's `$DSH_HOME` data stores on that device.

1. Call `plugin_setup` with `action: "status"`, this installation ID, and the
   user's `language` (`zh`, `en`, or `ja`). If the plugin is disabled or the
   selected device is offline, explain how to bring that exact device back
   online. Do not switch devices or fall back to server execution.
2. If status returns `questions`, pass the exact array unchanged to
   `ask_user_question` as the only tool call, then apply the answers with
   `action: "configure"` and the current revision.
3. DeepSeek Harness uses `connectionModes: ["none"]` and requires no separate
   provider connection. Once enabled with permissions approved on the selected
   online device, it automatically discovers `$DSH_HOME` (default `~/.dsh`, plus
   sibling profile directories and running WSL homes on Windows) and the local
   `dsh` CLI binary.
4. Verify readiness with `deepseek_harness.overview` and
   `deepseek_harness.account.status`. If the selected home is signed out and no
   API key is configured, guide the user to sign in using the DeepSeek Harness
   tab (`deepseek_harness.auth.login_start`) or configure credentials in their
   local `$DSH_HOME` on that device.

Credentials stay strictly inside `$DSH_HOME/.credentials.yaml` or the local
environment on the selected device and never enter chat or server state.
Use the separate `deepseek-harness-usage` skill for browsing sessions, running
tasks, handling approvals and user questions, and tracking local token usage.
