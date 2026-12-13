# Roadmap to a stable interoperability contract

[English](roadmap.md) | [日本語](roadmap.ja.md)

This roadmap translates the product principles in [Project direction](project-direction.md) into milestones, exit criteria, and explicit non-goals.

It is a planning contract, not a date commitment. Minor-version numbers describe the intended order of maturity work, but they do not force the project to ship an incomplete feature or weaken an evidence boundary. In particular, `v1.0.0` is **not** automatically the release after `v0.9.0` or `v0.10.0`. The project may ship `v0.11.0`, `v0.12.0`, and later `v0.x` releases for as long as necessary. `v1.0.0` is earned only when the stable-contract exit criteria below are satisfied.

## How this document relates to other project documents

- [Project direction](project-direction.md) defines the mission, evidence hierarchy, competitive boundary, and priority order.
- This roadmap defines the planned maturity sequence and the evidence required to declare a milestone complete.
- [Architecture](architecture.md) describes the implementation and trust boundaries that exist today.
- [Live result artifact schema v1](live-result-schema-v1.md) and [schema v2](live-result-schema-v2.md) define the shipped portable result formats; this roadmap does not silently revise either schema.
- [Conformance vs. mcp-interop](conformance-vs-interop.md) defines the boundary with official MCP Conformance.
- [CONTRIBUTING](../CONTRIBUTING.md) defines how roadmap/contract changes are proposed and reviewed.

When these documents differ in purpose, do not treat a roadmap aspiration as already-shipped behavior. Current code, released schemas, and the release documentation remain the source of truth for what a published version actually does.

## GitHub execution tracking

The roadmap is the canonical planning/exit-criteria document. GitHub Milestones and roadmap tracking Issues are the operational source of truth for **progress**. Focused implementation/research Issues should carry the matching GitHub Milestone and be linked from the tracker; completed Issues remain attached as milestone history rather than being recreated.

| Roadmap milestone | Tracking Issue | Current focused Issues |
| --- | --- | --- |
| v0.6.x | [#102](https://github.com/git-ksk/mcp-interop/issues/102) | **Completed:** [#87](https://github.com/git-ksk/mcp-interop/issues/87), [#99](https://github.com/git-ksk/mcp-interop/issues/99), [#100](https://github.com/git-ksk/mcp-interop/issues/100), [#101](https://github.com/git-ksk/mcp-interop/issues/101) |
| v0.7.x | [#103](https://github.com/git-ksk/mcp-interop/issues/103) | **Completed:** [#112](https://github.com/git-ksk/mcp-interop/issues/112), [#113](https://github.com/git-ksk/mcp-interop/issues/113), [#114](https://github.com/git-ksk/mcp-interop/issues/114), [#115](https://github.com/git-ksk/mcp-interop/issues/115) |
| v0.8.x | [#104](https://github.com/git-ksk/mcp-interop/issues/104) | **Completed:** [#125](https://github.com/git-ksk/mcp-interop/issues/125), [#126](https://github.com/git-ksk/mcp-interop/issues/126), [#127](https://github.com/git-ksk/mcp-interop/issues/127) |
| v0.9.x | [#105](https://github.com/git-ksk/mcp-interop/issues/105) | Research candidates: [#6](https://github.com/git-ksk/mcp-interop/issues/6), [#20](https://github.com/git-ksk/mcp-interop/issues/20), [#48](https://github.com/git-ksk/mcp-interop/issues/48), [#68](https://github.com/git-ksk/mcp-interop/issues/68) |
| v0.10.x | [#106](https://github.com/git-ksk/mcp-interop/issues/106) | Split into focused audit/fix Issues when contract review starts |
| v0.11.0 — [completed milestone](https://github.com/git-ksk/mcp-interop/milestone/6) | [#189](https://github.com/git-ksk/mcp-interop/issues/189) (release audit) | **Released:** [#186](https://github.com/git-ksk/mcp-interop/issues/186), [#187](https://github.com/git-ksk/mcp-interop/issues/187), [#188](https://github.com/git-ksk/mcp-interop/issues/188), [#202](https://github.com/git-ksk/mcp-interop/issues/202). Scope: stable macOS arm64 **non-OAuth core**; #168 remains open separately. |
| v0.11.1 | [#211](https://github.com/git-ksk/mcp-interop/issues/211) | **Released:** security maintenance, CI/release recovery |
| v0.11.2 | [#220](https://github.com/git-ksk/mcp-interop/issues/220) | README onboarding and visual report preview |
| v0.12.0 — [active milestone](https://github.com/git-ksk/mcp-interop/milestone/7) | [#205](https://github.com/git-ksk/mcp-interop/issues/205) | [#190](https://github.com/git-ksk/mcp-interop/issues/190) secure auth/diagnostics, [#191](https://github.com/git-ksk/mcp-interop/issues/191) optional capabilities, [#192](https://github.com/git-ksk/mcp-interop/issues/192) real-client OS qualification; optional research [#204](https://github.com/git-ksk/mcp-interop/issues/204); [#212](https://github.com/git-ksk/mcp-interop/issues/212) core regression first; optional research [#213](https://github.com/git-ksk/mcp-interop/issues/213). |
| v1.0.0 — [acceptance milestone](https://github.com/git-ksk/mcp-interop/milestone/8) | [#193](https://github.com/git-ksk/mcp-interop/issues/193) | **Open pre-v1 OAuth evidence/scope decision:** [#168](https://github.com/git-ksk/mcp-interop/issues/168). Representative real-client regression [#162](https://github.com/git-ksk/mcp-interop/issues/162) was completed previously. |

This mapping is intentionally bidirectional: roadmap work should have a GitHub Issue before implementation begins, and an Issue that changes roadmap scope/exit criteria should update the English/Japanese roadmap pair in the same PR.

## Roadmap invariants

Every milestone must preserve these invariants:

1. **Evidence correctness before feature count.** A convenient green result is never worth a weaker PASS meaning.
2. **Real-client-only live PASS.** Fixture, configuration, metadata, direct-server inspection, or diagnostic evidence cannot substitute for live evidence from the real shipping client under test.
3. **Unknown stays unknown.** Missing or ambiguous evidence is not inferred into success merely to complete a compatibility matrix.
4. **Safe graduation.** A client or capability graduates only after a supported or deliberately accepted direct automation/evidence boundary is proven. A version milestone never justifies weaker criteria.
5. **Backward compatibility by evidence, not assumption.** Preserve public contracts where practical. Introduce a new schema or incompatible contract only after a concrete requirement demonstrates that the existing one is insufficient.
6. **Local-first core.** A hosted backend, account, dashboard, or SaaS service is not required to obtain the core value of the project.
7. **No normal-user credential reuse.** A test must not copy normal browser/client credentials, tokens, Keychain entries, or persistent user state merely to make an adapter pass.

## Core interoperability profile

Before expanding capability count, `mcp-interop` should make the minimum claim behind a core live PASS explicit.

The intended core profile is **Remote Tool Interoperability**:

> The real client reached the target Remote MCP deployment, satisfied any required authentication boundary, established a usable MCP protocol path for the observed protocol era, and obtained real tool-inventory evidence through that client path.

The core profile deliberately does **not** require invoking an arbitrary production tool. Tool calls can have side effects and must not become a generic PASS prerequisite merely to prove discovery.

Resources, prompts, tasks, Multi Round-Trip Requests (MRTR), safe controlled-fixture tool calls, or future MCP extensions may become separate capability profiles. Adding such a profile must not silently broaden the meaning of the core profile.

The currently shipped public result model remains:

```text
reach -> auth -> init -> tools
```

That is an existing compatibility contract, not a declaration that `initialize` is a permanent wire-level phase in every future MCP protocol revision. Protocol-aware normalization must preserve the meaning of old output while avoiding false assumptions about new protocol eras.

## Protocol-era policy

The MCP protocol is evolving. The official `2026-07-28` revision removes the legacy `initialize` / `notifications/initialized` handshake and protocol-level session model. Requests in that revision are self-describing; servers implement `server/discover`, while clients may use discovery but are not required to do so.

`mcp-interop` must therefore separate **observed evidence** from the **normalized interoperability meaning**:

```text
real client execution
  -> observed protocol/client evidence, when available
  -> protocol-era-specific interpretation
  -> normalized core interoperability verdict
```

Protocol version or era is evidence, not a guessed property. A controlled fixture may observe the negotiated protocol revision directly while a production real-client surface may not expose it. In the latter case the protocol revision remains `unknown`. Fixture-observed protocol information must never be copied into a production run as if the production client proved it.

A future internal semantic state such as `protocol_ready` may normalize legacy initialization and modern request readiness. Any replacement or reinterpretation of the existing public `init` field requires an explicit compatibility design and migration plan.

### Remote transport boundary

The core project remains focused on **Remote MCP deployments**.

- Streamable HTTP is the primary modern remote transport.
- Legacy remote HTTP/SSE behavior may remain observable while real shipping clients still use it.
- Supporting every historical transport is not a goal.
- `stdio` interoperability remains outside the core deployment-specific Remote MCP scope unless the project direction is explicitly revised.

## v0.6.x — Protocol-aware core and deployment privacy

**GitHub tracking:** [#102](https://github.com/git-ksk/mcp-interop/issues/102), with focused work in [#99](https://github.com/git-ksk/mcp-interop/issues/99), [#100](https://github.com/git-ksk/mcp-interop/issues/100), and [#101](https://github.com/git-ksk/mcp-interop/issues/101). Protected-path deployment identity work [#87](https://github.com/git-ksk/mcp-interop/issues/87) is complete.

**Status:** completed. #87, #99, #100, and #101 satisfy the v0.6.x exit criteria. v0.7.x has also completed; the current next milestone is v0.8.x / #104.

### Goal

Make the core evidence model correct across legacy and modern MCP protocol eras without weakening the existing live-PASS invariant.

### Required work

- Re-observe current Codex, Cursor, and Antigravity real-client paths and record what protocol-era/version evidence is actually available from their supported or accepted automation surfaces.
- Define protocol-era-aware interpretation for the core Remote Tool Interoperability profile.
- Preserve `unknown` when the production real-client path cannot prove the negotiated protocol revision.
- Keep the existing public `init` stage as the compatibility projection for protocol readiness; a literal legacy `initialize` handshake is not required by the stable semantic meaning.
- Test legacy and modern protocol behavior against controlled fixtures, including fallback/unsupported-era behavior where practical.
- Re-run existing isolation, timeout, cancellation, process-cleanup, state-cleanup, and secret-redaction gates while protocol-aware changes are made.
- Maintain the documented deployment-identity privacy boundary before portable artifacts become routine baseline/CI inputs; schema v2 now removes credential-bearing paths through an explicit non-secret deployment ID, while private-origin sharing remains a separate concern.
- Preserve artifact schema v1 semantics for existing users. Schema v2 was introduced only after #87 demonstrated the protected-path limitation; any further schema revision still requires a concrete need plus explicit compatibility/migration rationale.

### Deployment identity privacy

The current portable artifact deliberately removes raw query values and credential-bearing URL material. That makes an artifact credential-safe, but a secret-safe hostname/path may still be operationally private.

```text
credential-safe != deployment-public
```

Schema v2 now provides an opaque user-defined target identity such as `production-a` for protected-path endpoints. It never hashes the protected path and pairs on the canonical public origin plus that non-secret identity. The canonical origin is still persisted, so this closes the credential-bearing-path gap but does not make a private hostname safe to publish. A deterministic hash alone must not be treated as sufficient privacy when likely deployment identities can be guessed and compared.

### Exit criteria

`v0.6.x` is complete when:

- lifecycle-model assumptions cannot create a false live PASS across the legacy/modern protocol behaviors covered by the project;
- unobserved protocol information remains explicitly unknown;
- the existing three adapters have protocol-aware controlled-fixture coverage appropriate to their actual observable surfaces;
- deployment identity has a documented secret/privacy model suitable for later baseline workflows;
- any artifact schema change has a demonstrated need and an explicit compatibility/migration rationale.

### Non-goals

- no new client is required to graduate;
- no hosted history service;
- no generic MCP conformance replacement;
- no production tool-call requirement.

## v0.7.x — Repeatable regression workflow

**GitHub tracking:** [#103](https://github.com/git-ksk/mcp-interop/issues/103), with completed focused work in [#112](https://github.com/git-ksk/mcp-interop/issues/112), [#113](https://github.com/git-ksk/mcp-interop/issues/113), [#114](https://github.com/git-ksk/mcp-interop/issues/114), and [#115](https://github.com/git-ksk/mcp-interop/issues/115).

**Status:** completed. #112 / #113 / #114 / #115 satisfy the v0.7.x exit criteria; the next active roadmap milestone is v0.8.x / #104.

### Goal

Turn the shipped artifact/compare primitives into an operational workflow that can execute multiple real clients, produce comparable evidence, and make a deterministic CI decision without repository-specific glue for every user.

### Required work

- Define a secret-safe suite/manifest model for selecting targets, clients, authentication modes, and allowed execution contexts.
- Execute multiple selected clients and produce a coherent portable artifact set.
- Generate compatibility/regression reports from evidence rather than maintaining a hand-written support matrix.
- Preserve stage/reason-code changes, client-version changes, protocol-evidence changes, and missing evidence in machine-readable output.
- Define retry and flake semantics. A retry must not erase the first failure. Mixed attempts must be represented as unstable/ambiguous evidence rather than silently converted to PASS.
- Define and enforce the CI trust boundary for real-client execution.

### CI trust boundary

Untrusted pull-request content must not turn a self-hosted real-client runner into an arbitrary network or credential execution surface.

Default policy:

- ordinary/untrusted pull-request CI uses hosted runners and controlled localhost fixtures only;
- self-hosted real-client execution is limited to trusted branches, explicit manual dispatch, or another deliberately approved execution path;
- suite/manifest content from an untrusted PR cannot redirect a privileged runner to private hosts or production-equivalent credential state;
- OAuth remains explicit opt-in and preserves the existing isolation and secret-safety guarantees.

### Exit criteria

`v0.7.x` is complete when a declared test suite can produce real-client artifacts, comparisons, evidence-derived compatibility reporting, and a deterministic CI exit decision while preserving the CI trust boundary.

## v0.8.x — Baselines and compatibility envelopes

**GitHub tracking:** [#104](https://github.com/git-ksk/mcp-interop/issues/104), with focused work in [#125](https://github.com/git-ksk/mcp-interop/issues/125), [#126](https://github.com/git-ksk/mcp-interop/issues/126), and [#127](https://github.com/git-ksk/mcp-interop/issues/127).

**Status:** completed. #125 / #126 / #127 satisfy the v0.8.x exit criteria; the next roadmap milestone is v0.9.x / #105.

### Goal

Make repeated regression testing maintainable across client auto-updates and multiple tested client versions/platforms.

### Required work

- Define a baseline lifecycle: create/select, compare, intentionally accept, and retire/supersede.
- Prevent accidental baseline replacement from hiding a regression.
- Detect stale or missing baseline evidence when it affects confidence.
- Define adapter compatibility envelopes using **observed tested points**, not inferred continuous version ranges.
- Distinguish at least `tested`, `untested`, `stale`, and `known-broken` where those states improve decisions.
- Surface useful adapter/client compatibility information from `mcp-interop clients` or an equivalent machine-readable command without claiming an untested version is compatible.
- Carry exact client version, runner platform/architecture, auth mode, test time/context, and relevant evidence provenance into compatibility reporting.

Example principle:

```text
Tested:
  Cursor X on runner macOS arm64 -> PASS
  Cursor Y on runner macOS arm64 -> PASS

Does not imply:
  every version between X and Y is supported
```

### Exit criteria

`v0.8.x` is complete when baseline changes are intentional/auditable and a client auto-update can be classified as tested, untested, stale, or regressed without fabricating a support range.

## v0.9.x — Coverage, capability profiles, and safe graduation

**Status:** completed. #133 through #139 satisfy the v0.9.x exit criteria; the next roadmap milestone is v0.10.x / #106.

**GitHub tracking:** [#105](https://github.com/git-ksk/mcp-interop/issues/105). Existing research candidates [#6](https://github.com/git-ksk/mcp-interop/issues/6), [#20](https://github.com/git-ksk/mcp-interop/issues/20), [#48](https://github.com/git-ksk/mcp-interop/issues/48), and [#68](https://github.com/git-ksk/mcp-interop/issues/68) are assigned here for eventual graduation decisions; research may continue earlier without implying shipped support.

### Goal

Deepen confidence in existing adapters and graduate additional product/capability support only where the evidence boundary is strong enough.

### Focused implementation issues

1. [#133](https://github.com/git-ksk/mcp-interop/issues/133) — cross-runner clock-skew chronology hardening
2. [#134](https://github.com/git-ksk/mcp-interop/issues/134) — runner platform vs real client executable architecture
3. [#136](https://github.com/git-ksk/mcp-interop/issues/136) — exact observed version/OS coverage matrix for shipped clients
4. [#135](https://github.com/git-ksk/mcp-interop/issues/135) — baseline authenticity / acceptance provenance boundary
5. [#137](https://github.com/git-ksk/mcp-interop/issues/137) — evidence-based adapter maturity and beta-to-stable criteria
6. [#138](https://github.com/git-ksk/mcp-interop/issues/138) — capability-profile evidence contract and precise PASS semantics
7. [#139](https://github.com/git-ksk/mcp-interop/issues/139) — equal-evidence graduation gate for new real clients

Dependency order: #133 -> #134 -> #136 -> #135 -> #137 -> #138 -> #139.

Baseline acceptance in v0.9 keeps baseline schema v1 local-first: its digest/fingerprint prove internal content consistency, not authenticated acceptance. Team/CI authenticity should bind the exact baseline fingerprint to an external reviewed/signed/attested record. Any future native signed provenance must use a separate versioned envelope rather than changing the meaning of baseline-v1 metadata.

The pre-v1 maturity review promotes Codex, Cursor, and Antigravity to `stable` for their evidence-backed macOS arm64 non-OAuth core paths after repeated exact-version acceptance. `tier=v1` remains a delivery/roadmap designation separate from evidence maturity; no version range or unobserved platform is implied.

Capability profile v1 is a separate additive evidence contract: direct capability `pass`/`fail`/`unknown` requires an accepted real-client evidence surface, while `unsupported` and `untested` remain distinct. No current shipped adapter gains an optional-capability PASS from this contract, and core `reach/auth/init/tools` semantics remain unchanged. See [Capability profile v1](capability-profile-v1.md).

The common [Real-client adapter graduation gate](adapter-graduation-gate.md) makes research -> beta eligibility explicit and fail-closed. Copilot CLI #48, VS Code #6, ChatGPT #20, and Claude web/Desktop #68 all remain `research_only`; zero new graduated clients is an acceptable v0.9 result. Live test, suite, and compatibility selection use the validated shipped maturity catalog, so a candidate cannot ship through a separate parser/manifest exception.

### Priority order

1. strengthen Codex, Cursor, and Antigravity across realistic current client versions;
2. broaden OS/platform coverage where the real client supports it and safe execution is practical;
3. decide beta-to-stable promotion from observed evidence rather than project age or product popularity;
4. add capability profiles such as resources, prompts, tasks, or MRTR only when their PASS claim can be stated precisely;
5. graduate a new real client only after it satisfies the same established adapter criteria.

Current research candidates such as GitHub Copilot CLI, VS Code, and ChatGPT remain research-only until a supported or deliberately accepted direct boundary can prove the required real-client evidence safely.

A `v0.9.x` release with **zero new clients** is a successful release if evidence quality, tested coverage, and adapter maturity improve materially.

### Exit criteria

Existing adapters have documented tested envelopes and maturity status. Any newly shipped client or capability meets the same evidence/isolation/cleanup standard instead of relying on a weaker special case.

## v0.10.x — Public contract candidate

**Status:** completed and released in v0.10.0. #149 through #152 complete the public-contract candidate audit with no fundamental CLI, schema, or evidence-model redesign required. v1.0 remains a separate stable-contract exit decision.

**GitHub tracking:** [#106](https://github.com/git-ksk/mcp-interop/issues/106). Focused audit/fix Issues are created when contract review starts.

### Goal

Prepare the public contracts that the project may eventually promise to keep stable across `v1.x`.

### Focused audit issues

1. [#149](https://github.com/git-ksk/mcp-interop/issues/149) — CLI / JSON / exit-code / reason-code contract candidate
2. [#150](https://github.com/git-ksk/mcp-interop/issues/150) — artifact schema / baseline / compatibility / deprecation policy
3. [#151](https://github.com/git-ksk/mcp-interop/issues/151) — adapter identity / core PASS / capability / protocol-era semantics
4. [#152](https://github.com/git-ksk/mcp-interop/issues/152) — security / privacy / cleanup / release guarantees

Dependency order: #149 -> #150 -> #151 -> #152.

### Required work

Review and, where necessary, stabilize:

- CLI command and flag semantics;
- primary JSON output compatibility;
- portable artifact schema evolution and cross-schema comparison/migration policy;
- reason-code naming and compatibility policy;
- exit-code contract;
- adapter identity and maturity-state semantics;
- core/capability-profile meanings;
- protocol-era compatibility policy;
- baseline and compatibility-report semantics;
- deprecation/removal policy;
- release, security, privacy, and cleanup guarantees.

Portable artifacts are evidence records, not cryptographic attestations by default. If provenance signing, attestations, or tamper evidence are later added, their trust model must be explicit. A v1 contract must not imply that an unsigned local artifact proves who executed it.

### Exit criteria

The public surface can be reviewed and the maintainers can reasonably say: **we are prepared to preserve these meanings across v1.x, or deliberately version/migrate them when evolution is necessary.**

If a fundamental CLI, schema, or evidence-model redesign still appears likely, the project remains in `v0.x`.

## v0.11.0 — Real-client usability and regression evidence

**Status: completed and released** as [v0.11.0](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.0) on 2026-10-10 JST. [GitHub milestone](https://github.com/git-ksk/mcp-interop/milestone/6) is closed. The **stable claim is macOS arm64 non-OAuth Remote MCP core only**; a shipped opt-in `--oauth` flag must not be confused with a stable OAuth claim.

- **Completed [#186](https://github.com/git-ksk/mcp-interop/issues/186):** directly observed, explicitly expected tool-name/count assertions and separately versioned, privacy-bounded drift evidence. Unobservable inventories stay `unknown`. Complete unlisted-name drift and Cursor/Antigravity direct-name surfaces are **not shipped**; follow-up [#204](https://github.com/git-ksk/mcp-interop/issues/204).
- **Completed [#187](https://github.com/git-ksk/mcp-interop/issues/187) and [#202](https://github.com/git-ksk/mcp-interop/issues/202):** bounded timeout, repeat controls, retained attempts, forced timeout/SIGINT and fail-closed cleanup acceptance.
- **Completed [#188](https://github.com/git-ksk/mcp-interop/issues/188):** privacy-safe offline HTML and CI summaries based on validated artifacts.
- **Completed [#189](https://github.com/git-ksk/mcp-interop/issues/189):** Go security/toolchain fixes, workflow, release-candidate audit and exact scope documentation. Local controlled-fixture **Codex and Cursor OAuth** paths were revalidated, but this did **not** finish all-client OAuth acceptance.

**Remaining outside the v0.11 release gate:** [#168](https://github.com/git-ksk/mcp-interop/issues/168) stays **open and assigned to the v1.0.0 acceptance milestone**. Antigravity's browser/Safari-backed real-client OAuth flow has not yet passed current-main acceptance. Do not infer Antigravity PASS from Codex/Cursor or from a controlled fixture alone. The existing test must avoid disrupting a normal Safari session; any future acceptance requires a safe operator-controlled flow or an explicit public support-scope decision.

Exit met for the published **non-OAuth core scope**: direct real-client evidence, unchanged four-stage PASS, compatible existing public artifacts/exit classes, security and CI green. Full OAuth support is *not* a retrospective requirement or a claimed v0.11 feature.

## v0.11.1 — Security maintenance and recovery

**Status: released on 2026-12-13 (JST).** [v0.11.1 release](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.1); all release jobs, archive checksums and attestations verified. Tracking [#211](https://github.com/git-ksk/mcp-interop/issues/211). Restore the security gate using Go 1.26.12 (December 8, 2026); keep the Go 1.24 module minimum and defer the Go 1.27 migration to a separate compatibility decision. Rebuild and audit release artifacts; no new capability or support claim. Revalidate vulnerability scans, source tests, race tests, release archives/native smoke and trusted real-client execution before release approval. Correct release metadata and refresh existing dependency PRs after the security baseline. Never bypass security checks.

## December 2026 development restart

- After the security baseline, [#212](https://github.com/git-ksk/mcp-interop/issues/212) is the first v0.12 acceptance task: exact-version Codex, Cursor and Antigravity core regression, isolation, timeout and cleanup; preserve prior evidence and report unknown/unsupported explicitly.
- Investigate Codex app-server structured capability evidence and Antigravity ACP HTTP MCP as candidate direct-client paths in [#212](https://github.com/git-ksk/mcp-interop/issues/212), [#190](https://github.com/git-ksk/mcp-interop/issues/190) and [#191](https://github.com/git-ksk/mcp-interop/issues/191). Capability declarations, server-only observations and fixture-only outcomes cannot establish real-client capability PASS.
- Assess dynamic/lazy discovery and inventory completeness in [#204](https://github.com/git-ksk/mcp-interop/issues/204) before changing any counting or drift semantics. Do not assume equal-count replacement detection or complete catalogs without evidence.
- Claude Code CLI [#213](https://github.com/git-ksk/mcp-interop/issues/213) is separate from Claude web/Desktop #68 and remains optional research; no client graduation or release dependency without equal-evidence acceptance.
- Retain [#192](https://github.com/git-ksk/mcp-interop/issues/192) for Windows/Linux exact-version evidence where safe; optional unsupported paths may be explicitly deferred. Preserve the v1 OAuth gate [#168](https://github.com/git-ksk/mcp-interop/issues/168).
- Monitor the [MCP roadmap](https://blog.modelcontextprotocol.io/posts/mcp-roadmap/) and [release cycle](https://blog.modelcontextprotocol.io/posts/mcp-release-cycle/). The next specification is targeted for 2027-03-30, not a committed product feature; evaluate final text and real-client adoption before implementation. Keep local-first remote interoperability, not a generic conformance tool or GUI automation framework.

## v0.12.0 — Authentication and optional capabilities

**Status: planned / active.** [Milestone](https://github.com/git-ksk/mcp-interop/milestone/7); tracking [#205](https://github.com/git-ksk/mcp-interop/issues/205). No v0.12 release is implied by planning.

- [#190](https://github.com/git-ksk/mcp-interop/issues/190): isolated non-OAuth auth inputs only for client-supported secure surfaces; improved OAuth diagnostics, without treating diagnostics as completed interactive authorization.
- [#191](https://github.com/git-ksk/mcp-interop/issues/191): Resources/Prompts optional direct-client capability evidence and separate regression output; Tasks/MRTR only if evidence is feasible.
- [#192](https://github.com/git-ksk/mcp-interop/issues/192): exact-version Windows/Linux real-client qualification; research-only clients remain research-only until safe evidence exists.
- [#204](https://github.com/git-ksk/mcp-interop/issues/204): optional privacy-reviewed complete tool-inventory research; defer if a secure direct-client name surface remains unavailable.

**OAuth dependency:** [#168](https://github.com/git-ksk/mcp-interop/issues/168) remains a **v1 pre-release acceptance/scope decision**, not a mandatory v0.12 capability PASS. v0.12 may improve the safe Antigravity interactive test path and diagnostics, but cannot silently mark #168 complete; failure to validate a client must remain unknown/untested or trigger a documented stable-scope exclusion.

Exit: capability verdicts stay independent of core PASS; no secrets in artifacts/logs; unsupported and untested paths are not advertised as PASS. Defer unsupported probes rather than fabricating coverage.

## v0.13.x — Conditional stabilization only

Reserve a further pre-1.0 release only for regressions, migration or client-surface changes discovered in acceptance; no fixed feature commitment.

## v1.0.0 — Stable-contract exit criteria

`v1.0.0` ships only when all of the following categories are satisfied, with the final review in [#193](https://github.com/git-ksk/mcp-interop/issues/193). The representative real-client regression acceptance is retained in [v1 real-client regression acceptance](v1-real-client-regression-acceptance.md) and was tracked to completion in [#162](https://github.com/git-ksk/mcp-interop/issues/162).

**OAuth pre-release gate [#168](https://github.com/git-ksk/mcp-interop/issues/168):** collect safe current release-candidate real-client acceptance for each OAuth path that v1 proposes to advertise; in particular Antigravity/Safari is **unverified** after v0.11. Either obtain direct accepted evidence without touching the user's browser/credential state, or explicitly decide and document which OAuth claims remain experimental/out of stable scope. A closed ticket or successful fixture alone is not permission to advertise OAuth as stable. #168 and this v1 scope decision remain open until reviewed.

### Evidence correctness

- The core live PASS has a precise documented meaning.
- PASS requires evidence from the real client under test; fixture/configuration/metadata/diagnostic evidence cannot substitute for deployment-specific real-client evidence.
- Protocol-era differences are normalized without pretending unobserved protocol details are known.
- Exact client version and relevant platform/runtime/auth context are retained wherever the client surface permits safe observation.
- Ambiguous evidence remains fail-closed or `unknown`.

### Stable real-client adapters

For every adapter declared stable:

- isolation from normal client configuration/credential state is documented and tested;
- exact version capture is bounded and deterministic;
- timeout/cancellation and owned-process cleanup are bounded;
- controlled fixtures prove the claimed measurement path;
- the adapter satisfies every `stable` criterion in the [Adapter maturity contract](adapter-maturity.md) for its advertised scope;
- client-surface changes fail conservatively rather than creating false PASS.

The number of supported clients is **not** itself a v1 exit criterion.

### Regression operation

The project provides a coherent local-first path for:

- portable versioned artifacts;
- suite/multi-client execution;
- run/baseline comparison;
- intentional baseline lifecycle;
- evidence-derived compatibility reports/matrices;
- CI regression gating;
- explicit retry/flake semantics;
- trusted execution policy for self-hosted real-client runs;
- at least one representative real-client regression workflow is exercised end-to-end on a release-candidate-equivalent build, covering baseline creation, a subsequent run, comparison, and regression gating without weakening retry/evidence semantics.

### Public stability

The project is prepared to preserve or deliberately version/migrate:

- CLI behavior;
- primary JSON contracts;
- artifact schemas;
- exit codes;
- stable reason codes;
- adapter IDs and maturity semantics;
- core/capability-profile meanings.

### Security and privacy

- secret-bearing values are rejected/redacted from output and portable evidence;
- normal-user credentials are not copied into test profiles merely to make tests pass;
- OAuth authorization material is not persisted or exposed outside the explicit safe flow;
- deployment identity privacy has a documented sharing/baseline model;
- self-hosted CI cannot be driven by untrusted changes into arbitrary privileged execution;
- cleanup targets only temporary state/processes owned by the test session;
- release provenance and security gates remain active.

### Scope boundary

A v1 release still does not claim to be:

- a replacement for official MCP Conformance;
- a security certification or scanner;
- an LLM tool-selection benchmark;
- a brittle GUI/DOM automation framework;
- a hosted SaaS requirement;
- proof that every MCP feature or every MCP client works;
- proof that arbitrary production tools are safe to invoke.

## Decision gate before every minor release

Before assigning a planned capability to the next minor release, ask:

1. Does it improve the trustworthiness or operational usefulness of deployment-specific real-client evidence?
2. Can it preserve the real-client-only PASS boundary?
3. Can it be implemented without copying normal-user credentials or creating an unsafe automation surface?
4. Does it belong here rather than in official MCP Conformance, an inspector, a security tool, or a model benchmark?
5. Is the evidence surface actually observed and stable enough to implement, or is the work still research?

If those answers are weak, defer the feature even if a roadmap milestone appears to have room for it.

## Protocol references informing the roadmap

The protocol-aware milestones are informed by the official MCP `2026-07-28` release and schema:

- [`2026-07-28` specification release](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/blog/content/posts/2026-07-28-spec-ga/index.md)
- [`2026-07-28` schema](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/schema/2026-07-28/schema.ts)

These references explain why this roadmap does not make the legacy initialization handshake a permanent universal interoperability stage.
