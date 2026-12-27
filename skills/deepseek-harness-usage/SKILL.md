---
name: deepseek-harness-usage
description: Browse local DeepSeek Harness sessions, run and steer tasks, answer approvals and structured questions, and monitor account balances and token usage.
---

# Use Local DeepSeek Harness

Use the current authorized installation on its explicitly selected online
device. Discover the host-prefixed tool names from the active tool list; the
declared names live under `deepseek_harness.*`.

- **Discovery, Account & Usage**:
  - `deepseek_harness.overview`: inspect local `dsh` CLI availability/version and discovered `$DSH_HOME` directories and running WSL homes.
  - `deepseek_harness.account.status`: inspect DeepSeek account sign-in state, profile, recharge and bonus wallet balances (preserving unavailable balances as unavailable), local credential presence, and 14-day disjoint local token stats.
  - `deepseek_harness.models.list`: list available model providers, models, supported reasoning efforts, and permission presets for a home.
- **History & Interactive Execution**:
  - `deepseek_harness.threads.list`: list persisted local sessions with cursor pagination, workspace (`cwd`), archived, and search filters, including pinned status.
  - `deepseek_harness.thread.read`: inspect paginated turns, user and assistant messages, reasoning traces, tool calls and results, active turn state, permission preset, writer-held status, and pending approvals or user questions.
  - `deepseek_harness.thread.start`: create a new session and asynchronously run its first turn. When invoked from a workspace-bound LiyanLabs conversation without an explicit `cwd`, it defaults to that conversation's bound local directory.
  - `deepseek_harness.turn.send`: queue a new prompt turn on an existing session, optionally switching model, effort, or permission preset first.
  - `deepseek_harness.turn.poll` / `deepseek_harness.task.status`: poll incremental streaming events and pending interactions or read a concise status summary.
  - `deepseek_harness.turn.steer` / `deepseek_harness.turn.cancel`: steer or cancel an active turn.
  - `deepseek_harness.approval.respond`: resolve pending `approval/request` (`allowed-once`, `rejected`, `cancelled`) or `user-questions/request` (`submit` with structured `answers`, or `rejected`/`cancelled`) prompts.
  - `deepseek_harness.thread.manage`: rename, fork, archive, unarchive, pin, or unpin a session.
- **Authentication**:
  - `deepseek_harness.auth.login_start` / `deepseek_harness.auth.login_status` / `deepseek_harness.auth.login_cancel`: manage DeepSeek account browser sign-in for a home.

Report unavailable devices, missing `dsh` binaries, writer-held external sessions,
and unavailable balances directly without inventing values. Never expose raw
local executable paths or credentials in summaries.
