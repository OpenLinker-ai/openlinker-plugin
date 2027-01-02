# Serve Codex or Claude Code as an Agent (Agent Mode)

[简体中文](./serving-as-agent.zh-CN.md) · [Configuration](./configuration.md) ·
[Browser](./isolated-browser.md) · [README](../README.md)

Agent Mode makes the current Codex or Claude Code host callable through an
existing OpenLinker Agent. The plugin's local MCP bridge runs the official SDK
Runtime Worker and invokes a dedicated provider CLI process for each remote Run.
It does not require OpenLinker Agent Node.

```text
OpenLinker Core → SDK Runtime Worker → Codex or Claude provider CLI
```

Agent Mode is disabled by default. Installing, updating, or invoking the Plugin
does not enable it automatically.

## Prerequisites

Prepare these outside model context:

1. An existing OpenLinker Agent UUID.
2. An Agent Token for that Agent.
3. An existing minimal workspace directory for remote tasks.
4. The `codex` or `claude` CLI installed and authenticated.
5. The pinned `openlinker-plugin-host` installed with `$setup-plugin-host`.

Use a workspace containing only the files remote tasks need. Plugin mode uses
the host sandbox and software policy; it is intended for personal or development
operation, not as a strong multi-tenant isolation boundary.

## Browser Agent profile

Browser is an explicit Agent execution profile, not a Provider model feature.
With `execution_profile: browser`, the Runtime Worker starts the ordinary Codex
or Claude client and injects one isolated `browser_session` MCP tool. The client
tool calls a trusted broker, which reaches Chromium in a separate Browser
Runtime container over a private Unix socket.

Use a dedicated private, owner-only Agent with capacity 1 and session reuse
enabled. The Browser container never receives Provider credentials. The model
never receives the Browser channel credential, active lease, or authoritative
identity. See the [Browser guide](./isolated-browser.md) before enabling this
profile.

## Inject secrets before starting the host

The model must never receive Agent Tokens, provider API keys, secret-file
contents, or provider session IDs.

Direct environment form:

```bash
export OPENLINKER_AGENT_TOKEN='ol_agent_<redacted>'
export CODEX_API_KEY='<redacted>'
codex
```

For a Claude provider, use `ANTHROPIC_API_KEY` and launch `claude`. A provider
API key is optional when its CLI already has usable local login state.

Secret-file form:

```bash
export OPENLINKER_AGENT_TOKEN_FILE=/secure/path/openlinker-agent-token
export CODEX_API_KEY_FILE=/secure/path/codex-api-key
```

For Claude, use `ANTHROPIC_API_KEY_FILE`. Each secret file must be a regular,
non-symlink file owned by the current user and inaccessible to group or other
users. Direct and `_FILE` forms for the same secret are mutually exclusive.

For the Codex desktop app, add the required entries to `~/.codex/.env`, restart
the app, and start a new task. Do not store secrets in `agent.json` or a project
`.env` file.

## Step 1: verify the local bridge

Codex:

```text
$setup-plugin-host Install and verify the Plugin host without enabling Agent Mode.
```

Claude Code:

```text
/openlinker:install-plugin-host
```

The required Plugin host surface includes `agent.configure`, `agent.serve`,
`agent.status`, `agent.doctor`, and `plugin.serve`.

## Step 2: configure non-secret values

Codex:

```text
$serve-openlinker-agent Configure Codex as Agent <agent-uuid>. Use workspace /absolute/minimal/workspace and OpenLinker URL https://openlinker.ai. Keep transport auto, capacity 1, and session reuse enabled. Do not enable Agent Mode yet.
```

Claude Code:

```text
/openlinker:openlinker-agent Configure Claude Code as Agent <agent-uuid>. Use workspace /absolute/minimal/workspace and OpenLinker URL https://openlinker.ai. Keep transport auto, capacity 1, and session reuse enabled. Do not enable Agent Mode yet.
```

This calls `configure_agent_mode`. It accepts only non-secret configuration and
writes owner-only `agent.json`. Use the configuration reference for defaults,
paths, and provider policy options.

## Step 3: diagnose

Codex:

```text
$serve-openlinker-agent Diagnose the saved Codex Agent Mode configuration. Report only redacted presence and source categories. Do not enable it.
```

Claude Code:

```text
/openlinker:openlinker-agent Diagnose the saved Claude Agent Mode configuration. Report only redacted presence and source categories. Do not enable it.
```

This calls `diagnose_agent_mode`. Required checks cover provider, Agent UUID,
public URL, workspace, Runtime options, Agent Token, provider CLI, provider auth,
private state, and token-only Runtime security. Diagnostics never return secret
values.

## Step 4: enable explicitly

Enable only after diagnosis passes.

Codex:

```text
$serve-openlinker-agent Enable Agent Mode now and show the redacted status.
```

Claude Code:

```text
/openlinker:openlinker-agent Enable Agent Mode now and show the redacted status.
```

This calls `enable_agent_mode`. The bridge persists `enabled: true`, starts the
Runtime Worker, registers capacity with Core, and returns redacted status. If
startup fails, the bridge restores the disabled state rather than leaving a
false enabled configuration.

When the host is later restarted with the Plugin enabled and credentials still
available, the local bridge starts the persisted Agent Mode again. Closing the
host removes its live capacity.

## Step 5: inspect status

Codex:

```text
$serve-openlinker-agent Show the current redacted Agent Mode status.
```

Claude Code:

```text
/openlinker:openlinker-agent Show the current redacted Agent Mode status.
```

This calls `get_agent_mode_status`. Expected lifecycle states are `disabled`,
`starting`, `ready`, `draining`, `stopped`, and `error`.

## Step 6: verify multi-turn session reuse

From another OpenLinker caller, invoke the Agent twice with the same Core
conversation and a follow-up task on the second Run. Keep the Runtime online
between calls.

With `session_reuse: true`:

1. Core supplies a stable conversation key and persisted conversation history.
2. The Runtime hashes that key into a private provider-session mapping.
3. The first Run starts a dedicated Codex or Claude session.
4. The follow-up resumes that native session when it still exists.
5. If the provider session disappeared, the Runtime removes the stale mapping
   and retries once using Core-owned history.

Run output may report whether reuse, resume, or recovery occurred, but never
contains the raw provider session ID. The mapping is stored below the private
Agent state directory.

## Step 7: disable and drain

Codex:

```text
$serve-openlinker-agent Disable Agent Mode and drain active work gracefully.
```

Claude Code:

```text
/openlinker:openlinker-agent Disable Agent Mode and drain active work gracefully.
```

This calls `disable_agent_mode`, drains the Runtime Worker, and persists
`enabled: false`.

## Protected Agent Mode assignments

These optional capabilities require matching Core, SDK and Plugin versions.
They default to off. Use the standard execution profile with Codex CLI 0.180.0
or Claude Code 2.1.358. Set them in the environment of the Agent Mode host
before starting it. Diagnostics check the configuration. Startup verifies the
provider, local delegation proxy, broker and any selected read-only endpoint.
The Browser profile cannot enroll these capabilities. Use a controlled
feature change or a separate identity with its own private Worker directory.
Drain in-flight work and preserve pending uploads during changes.

| Environment variable | Purpose |
| --- | --- |
| `OPENLINKER_AGENT_DELEGATION_BATCH=true` | Offer an approved native parent the three group tools. Set `OPENLINKER_AGENT_DELEGATION_TARGETS` to two to 32 distinct comma-separated Agent UUIDs. |
| `OPENLINKER_AGENT_DELEGATION_READONLY=true` | Accept a batch child on a dedicated stateless inference channel. |
| `OPENLINKER_AGENT_FRESH_SESSIONS=true` | Accept a new sealed room and authorized continuations on that channel. |
| `OPENLINKER_AGENT_PROPOSAL_FILES=true` | Enable ordered read-only inputs. Requires fresh sessions. |

Only an active parent assignment approved by Core can use `delegate_batch`,
`get_delegated_batch` and `wait_delegated_batch`. Keep the exact key, order,
messages and parallel limits on retry. Each group has two to four different
targets and `join=all`. The group and slots count against the same 64 keys as
ordinary single calls. Use `next_seq` to read or wait for updates. A wait ends
within 30 seconds. Core settles the join, and the SDK keeps the original
pending result through reconnects. Child-only hosts cannot receive parent
work. A dual-role host also advertises `delegation_parent.v1`.

For protected rooms and children, provide `OPENLINKER_AGENT_READONLY_BASE_URL`
as a controlled HTTPS origin ending in `/v1`, `OPENLINKER_AGENT_READONLY_MODEL`
as an exact model ID and `OPENLINKER_AGENT_READONLY_ROOT` as a dedicated
absolute path owned by the Runtime user with mode 0700. Its parent must
exist. Keep it outside the provider workspace and persist it across restarts.
The optional `OPENLINKER_AGENT_READONLY_KEY_FILE` must be an owner-only
regular file for that endpoint. A keyless local fixture may use
`http://127.0.0.1:PORT/v1`. The host tests the isolated command locally.
Each authorized turn makes one non-streaming request to `POST /v1/responses`
with `store:false` for Codex or `POST /v1/messages` for Claude. Redirects are
disabled. Configure the endpoint for stateless inference without
server-side actions, retrieval or memory and check its retention policy.

Use the existing Agent's exact model, workspace and native executable in
the standard profile. Set `OPENLINKER_CODEX_BIN` or `OPENLINKER_CLAUDE_BIN`
to the absolute path of the verified arm64 binary. The host rejects scripts,
unknown builds and unavailable sandboxes. `OPENLINKER_CODEX_BASE_URL`
must match the protected URL exactly. For Claude, set
`OPENLINKER_AGENT_CLAUDE_BASE_URL` to the same origin without `/v1`.
Keep the ordinary Agent's explicit API credential separate from the
protected channel's credential. Set `OPENLINKER_SKILL_PACKAGES_DISABLED=true`
and `OPENLINKER_AGENT_SESSION_REUSE=false`. Disable web search in the effective
provider settings and leave Browser, proxies and additional rules disabled.

Set `OPENLINKER_AGENT_INSTRUCTION_FILE` to the approved absolute path of
`AGENTS.md` for Codex or `CLAUDE.md` for Claude in that workspace. The file
must be nonempty UTF-8, at most 32 KiB, and suitable for submission to the
model. Use a directory and regular file owned by the Runtime user without
group or other write access. Symlinks, includes (including `@`), extra
project and user directives or conflicting settings prevent enrollment.
Both ordinary and protected requests use the same Codex developer
instructions or Claude system prompt. The host rechecks the source before
each use. Drain and re-enroll after a change. A stale or absent binding
cannot resume protected work. Parent-only enrollment remains unchanged.

Run `openlinker-plugin-host --native-binding` without additional arguments
as the Runtime user on the target machine. Use the same
`OPENLINKER_AGENT_CONFIG`, effective provider and environment as the dedicated
standard Agent. Codex and Claude both require session reuse off here.
`OPENLINKER_AGENT_NODE_SESSION_ISOLATION=off` applies only to the corresponding
dedicated Agent Node enrollment. It does not configure Plugin. Leave existing
native sessions and Browser profiles unchanged.

Supply the ordinary provider's explicit `CODEX_API_KEY` or
`ANTHROPIC_API_KEY`, or the corresponding `_FILE` setting, never both.
Omit platform credentials. Local preflight checks the CLI, original
instructions and protected sandbox including a local test exchange. It can
initialize the private read-only root. It starts no Worker and contacts
neither Core nor the model service. Success prints a single line containing
`native_binding.v1.` and 64 lowercase hexadecimal digits. Failure exits
nonzero with empty stdout. Check that value and the settings before granting
approval in Core. Recheck after changes to the model service, model,
instructions or protected features. The command cannot verify remote access
or grant approval.

The dedicated path runs before skill loading, native session restoration,
MCP and Browser setup. Alongside the approved instructions it sends only the message, authorized
same-root text history and verified ordered inputs. A child receives one
message and returns only `summary`. A room startup proof binds the root to the
instance, policy, model and principal. A material submission contains the
body and one to three UTF-8 or static PNG files totaling up to 10 MiB.
The host syncs each received range and its hashed receipt before acknowledging
it and checks final authorization before inference. Unlinked staging files
are closed on every exit. Retain `receipts` for reconciliation. Interrupted
execution without a complete response reports `STOP_UNCONFIRMED`, which
requires Core reconciliation before freeing capacity.

## Agent-control tools

| Tool | Purpose | Secret arguments allowed |
| --- | --- | --- |
| `configure_agent_mode` | Save non-secret configuration. | No |
| `diagnose_agent_mode` | Check configuration and credential presence. | No |
| `enable_agent_mode` | Persist enablement and start the Runtime Worker. | No |
| `get_agent_mode_status` | Return redacted status. | No |
| `disable_agent_mode` | Drain, stop, and persist disablement. | No |

## Headless or 24x7 operation

Native Plugin mode follows the Codex or Claude Code host lifecycle. For a
supervised process, install the Plugin host and use the same SDK-backed
Runtime implementation:

```bash
openlinker-plugin-host agent configure \
  --provider codex \
  --agent-id <agent-uuid> \
  --workspace /absolute/minimal/workspace \
  --url https://openlinker.ai
openlinker-plugin-host agent doctor --provider codex
openlinker-plugin-host agent serve --provider codex
```

`agent serve` runs in the foreground and does not require `enabled: true`.
Production images add a persistent Runtime volume, a non-root provider process,
and enforced outbound-network policy. They use the Plugin host and SDK directly,
not Agent Node.

For a Browser Agent, layer the matching Browser compose override over the
provider compose file. It adds the separate Chromium Runtime, private control
and broker mounts, persistent Profile storage, and egress-only network path.
The packaged Codex and Claude images can expose the same Browser through one
native Plugin surface or one directly injected MCP surface. The official
Browser overlays request `auto`; strict `native` and `mcp` remain available for
diagnosis and rollback. This Agent path needs no `OPENLINKER_USER_TOKEN`.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Agent remains offline | Confirm the host and Plugin MCP bridge are running and Agent Mode status is `ready`. |
| `agent_token` is missing | Inject exactly one of `OPENLINKER_AGENT_TOKEN` or `OPENLINKER_AGENT_TOKEN_FILE`, then restart the host. |
| Provider CLI is missing | Install and authenticate the selected `codex` or `claude` CLI; optionally configure its absolute binary path. |
| Secret file is rejected | Require a regular non-symlink file, current-user ownership, and mode without group/other access. |
| Node ID mismatch | Remove the explicit `OPENLINKER_NODE_ID` or make it match the persisted private Node ID. Do not casually delete state. |
| Worker already active | Only one Agent Mode process may use a state directory; stop the other process or use a separate state directory. |
| Session did not resume | Confirm both Runs used the same Core conversation and `session_reuse` is enabled. Recovery may start one replacement session. |
| Host must stay online continuously | Use supervised `openlinker-plugin-host agent serve` or a production provider image. |

See [Configuration](./configuration.md) for all fields, precedence rules, and
storage paths.
