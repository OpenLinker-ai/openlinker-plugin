# Changelog

All notable changes to the OpenLinker Skills and native plugins are documented
here. This package is pre-1.0 and remains Developer Preview until its pinned
CLI release and cross-platform installation matrix pass.

## Unreleased

- Pin Go SDK `v0.2.1-0.20270101182927-44d9ef0f2ac2` (openlinker-go main
  `44d9ef0f`) and Agent Node protocol leaves
  `v0.2.1-rc.8.0.20270101190659-ddc72dd3fff9` (agent-node main `ddc72dd3`), and
  the Provider image SDK pin to match. The host gains the SDK's registration
  journal durability/replay fixes and Runtime Worker hardening.
- Show validated Browser attachment evidence to MCP clients that read only text
  results.
- Add optional user questions and approvals, batch delegation and isolated
  read-only turns. They are off by default; the default Runtime features are
  unchanged. See [Serving as an Agent](docs/serving-as-agent.md).
- Lock the native host to the public `v0.2.4-rc.7` test release. The caller CLI
  stays locked to the public `v0.2.0-rc.20` test release, which uses the earlier
  SDK pin `2c5fa0b1`.

## v0.2.3 — 2026-10-05 (Native delivery)

- Publish Codex/Claude native packages and standalone Skills with `0.2.3`
  metadata and three identical locks for the actual Host `v0.2.2` archives.
  Caller CLI locks remain `v0.2.0` and the exact SDK pin remains unchanged.
- Host `v0.2.2` consumes the formal Node `v0.2.0` public protocol leaves. The
  consumed Go code, embedded resources, contract and generator are unchanged
  from the previous Node pin. This updates artifact provenance, not execution
  policy, session scope, identities or persistent paths.
- Install the locked host explicitly after updating the native package; package
  publication does not replace a running Worker or provide automatic rollback.

## v0.2.2 — 2026-10-05 (Host source release)

- Pin the public Node protocol leaves to formal `v0.2.0` (source `6a232b21`).
  Their Go sources and module dependencies are unchanged from the previous pin.
  Keep the exact SDK pin, Provider execution, session scopes, identities and
  persistent paths unchanged.
- Publish new Host archives for the changed dependency lock. Native package
  metadata remains `0.2.1` in this source tag; a subsequent delivery tag must
  adopt the real Host archive checksums before publishing new native packages.
  Publishing or installing an archive does not switch a running Agent.

## v0.2.1 — 2026-10-05

- Publish Codex/Claude native plugin and standalone Skill packages with stable
  `0.2.1` manifest metadata. All three Host locks use the verified six-platform
  Host `v0.2.0` archives; caller CLI locks remain `v0.2.0`.
- This is a delivery update. Host execution sources, Runtime identities and
  Runtime state paths are unchanged. After updating, run `$setup-plugin-host`
  (Codex) or `/openlinker:install-plugin-host` (Claude) to install Host `v0.2.0`
  into its versioned cache. Installing a package does not switch a running Agent.
- Release CI checks both the committed Host locks used by native packages and
  the new tag's Host artifacts. Native publication requires the selected tag to
  match the package version. Package `v0.2.1` continues to install Host `v0.2.0`.

## v0.2.0 — 2026-10-04

- Pin the formal CLI `v0.2.0` caller archives and their public SHA-256 digests
  in all three CLI locks. With no API override, this caller CLI now uses
  `https://openlinker.ai`; local/self-hosted callers must set `--api` or the
  existing API environment variables explicitly. Browser login credentials
  remain bound to their API instance.
- Plugin host defaults, Runtime identity, Provider sessions, Browser Profiles,
  host installation locks and persistent paths are unchanged by this lock update.
  Publishing a new host does not switch an installed host or running Agent.
- The behavior and compatibility entries below are included in this source
  release; Provider/Browser image publication is a separate workflow.

- **Behavior change:** Codex/Claude private session reuse now requires the
  SDK-provided trusted principal, Agent and current Core conversation. Legacy
  unbound mappings remain on disk but are not resumed; the first call under the
  new scope starts a fresh private session using available Core history, and
  later calls can resume it normally. Calls without trusted context still
  execute without reading or writing reuse mappings. Defaults, credentials,
  persistent paths and Plugin-owned Browser policy are unchanged.
- Adopt Node's bounded message-limit EOF shutdown: after interrupting Codex,
  close stdin and allow up to 500 ms for shutdown and pending rollout writes
  before bounded cleanup. The Run still fails without automatic replay or
  partial success. Provider child environments now also derive `LOGNAME`
  (alongside `USER`) from the effective OS identity, replacing supplied values;
  the UID-switching launcher derives both after the drop. Codex tool environments
  remain separately configured. New Host publication and regenerated marketplace
  locks are required before merging.

- Add version-pinned private skill packages for native Codex/Claude hosts using
  Core schema 093. Verify and materialize immutable files, check prerequisites,
  inject instructions into new native sessions, and report durable load evidence.
  Provider images and the official UID-switching launcher disable this feature
  until a shared readable cache is implemented. Native workspace caches are
  locally excluded from Git; automatic cleanup and compaction reinjection are
  not implemented. Adoption requires a new Host release and updated install locks.

- **Behavior change:** provider web search is on by default for Codex and
  Claude. A fresh `agent configure`, a config file without `web_search`, and
  packaged containers/compose files that do not set
  `OPENLINKER_CODEX_WEB_SEARCH` / `OPENLINKER_CLAUDE_WEB_SEARCH` now use `true`;
  `agent configure --web-search` defaults to true. Saved files that record
  `false` keep search off. Because Claude runs with `dontAsk`, enabling search
  adds exactly `WebSearch` and `WebFetch` to its allowed tools; turning it off
  still passes `--disallowedTools WebSearch,WebFetch`. Set the provider variable
  to `false` before recreating a container to keep search off.

- Adopt Node's macOS native Codex descendant cleanup (Node #46) and its bound
  fix (Node #47). Plugin's Codex provider now keeps observed tool children and
  grandchildren from surviving cancellation after they leave the original
  process group, and long successful turns with many short-lived commands no
  longer fail the tracking bound. A canceled or timed-out request preserves
  `ErrProcessCleanup` instead of hiding incomplete cleanup, and a resume
  attempt that reports both a missing session and incomplete cleanup returns
  that failure instead of retrying with a new session (Node #48). This is bounded
  observed-ancestry cleanup, not hostile double-fork containment; Linux and
  Windows keep their existing process-group behavior. Execution sources change,
  so adoption requires a newly published host and regenerated marketplace locks.

- Fix the Linux Profile migration test's premature goroutine-leak assertion:
  allow a bounded exit interval after receiving the final conversion result,
  with a real blocked-converter negative control and repeated race checks in CI.
  Production migration behavior is unchanged. Package tests participate in the
  host source digest, so adoption still requires a newly published host and
  regenerated marketplace locks. Keep the pinned official Codex local API
  regression on upgrades; the live upstream `max_messages` limit remains open.

- Adopt Node's shared Codex message-limit stop: interrupt the active turn at
  the first scoped `max_messages` diagnostic and return a fixed failure without
  repeated native retries or partial success. Preserve the native session for
  an explicit follow-up when reuse is enabled. Ordinary transient retries remain
  unchanged. The installed Codex local API regression separately checks both
  paths after an actual Browser MCP result, including session continuation and
  no extra automatic model request. No real model credentials are required.
  This limits retry waste; the upstream cause remains unconfirmed. Publish a
  new host and regenerate all installation locks before merging.

- Return `BROWSER_PROTOCOL_INVALID` with fixed, actionable messages for invalid
  Browser MCP arguments, including actions on observe and oversized or unsafe
  batches. Rejected calls do not execute Browser actions or poison the MCP
  connection. Unexpected internal errors remain redacted; action limits and
  authority/policy checks are unchanged. New host publication is required.

- Preserve Browser action deadline errors through the local Runtime transport.
  After the action deadline, the client allows up to five seconds to receive
  Runtime cleanup and its structured response. Caller cancellation/deadlines
  still interrupt immediately; unresponsive transports remain bounded and are
  not reported as confirmed action failures. No action is automatically retried.

- Report configured/effective WebSearch policy and override source through CLI
  and MCP configuration, doctor and Worker status. Preserve requested file values,
  reject invalid search overrides before writing, and retain the last Worker
  snapshot when the status caller uses a different environment. Older status
  files leave the policy unknown. Search remains opt-in; diagnostics do not prove
  model/gateway availability. Execution-source adoption requires a new published
  host and regenerated installation locks.

- Add an offline Linux-only Browser Profile v1-to-v2 migration command with exact
  identity/source preconditions, authenticated archive preservation, a fresh
  encrypted destination, pending-activation guard and operation-bound reports.
  Read-only authentication failures preserve the target in place. Initial
  `--check`/`--finalize` verification refuses after normal checkpoint or mtime
  advancement; retain the receipt and encrypted pre-use baseline. Approval hashes
  are format-checked audit associations, not approval verification or Core
  authorization: the trusted operator owns approval binding. Legacy, unknown and
  malformed expired Profiles require explicit operator cleanup and capacity
  management; normal valid inactive v2 expiry is retained. Non-Linux platforms,
  including Windows, report a fixed refusal rather than enabling migration.
  Browser Runtime image acceptance and a newly published Host/marketplace lock
  remain separate release gates; this unreleased entry does not advance either.

- Pin the verified Go SDK module at `63fc87d73406`, adopting the gRPC
  1.83.2 and protobuf dependency updates while retaining the SDK Go 1.25 baseline.
  Pin Node `v0.1.58-rc.3` for the shared protocol leaves. Command, credential,
  session and persistent-state contracts are unchanged. The caller CLI locks
  adopt the six-platform public `v0.2.0-rc.16` release. Pin Host `v0.1.58-rc.9`
  from its public archives and checksums; source marketplace installation is
  verified on Linux, macOS and Windows.

- Align the SDK module, Node leaf module, and Provider build pin with the shared
  SDK contract synchronization. Production Go sources retain their existing
  behavior. Pin CLI `v0.2.0-rc.15` and Plugin host `v0.1.58-rc.8` using locks
  generated from their verified public six-platform release artifacts.

- Use Node's shared `codexturn` leaf for Codex app-server preparation, turn
  events, cancellation and shutdown. Plugin retains Browser installation,
  launch flags and progress policy. Canceled requests no longer start a new
  app-server; failed Browser installation still prevents thread/turn creation.
- Add minimal Codex and Claude Agent Runtime Browser Plugin artifacts for
  packaged Provider images.
- Document restricted/full Browser interaction, exact mutation-origin scopes,
  side-effect uncertainty, and the rule that page content cannot grant broader
  authority to an Agent.
- Document mutually exclusive `auto`, `native`, and `mcp` Browser client modes.
- Keep caller and Agent-control surfaces, User Tokens, and Provider credentials
  out of the packaged Agent Runtime artifacts.

## 0.1.0 - 2026-07-22

- Added standalone Agent discovery/invocation and Run inspection Skills.
- Added native Codex and Claude Code plugin manifests, marketplaces, Claude
  slash commands, and separate native packages backed by a shared local-CLI
  workflow surface.
- Added explicit bidirectional Agent Mode with token-only Runtime registration,
  Core-owned conversation continuity, and private provider-session reuse.
- Added explicit, checksum-verified CLI setup for six OS/architecture targets.
- Added ChatGPT App OAuth readiness gates and a host Browser composition Skill
  without publishing a placeholder connector ID.
- Added complete English-first, Chinese-secondary native initialization and
  usage guides for caller and Agent modes, including configuration contracts.
- Fixed native Codex MCP startup to use the installed Plugin root, explicitly
  inherit only supported host variables, and support validated Codex API Base
  URLs, non-Git workspaces, and Codex client tool metadata through the pinned CLI.
