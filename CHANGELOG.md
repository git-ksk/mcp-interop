# Changelog

All notable project changes will be summarized here. GitHub Releases remain the authoritative source for published release artifacts and checksums.

## Unreleased

## v0.11.2 — 2026-12-13 (JST)

[Published release](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.2); six archives and seven artifact attestations verified.

- Refresh bilingual README onboarding, failure examples, report preview and tool comparisons (#220).

## v0.11.1 — 2026-12-13 (JST)

[Published release](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.1); six archives and seven artifact attestations verified.

- Align CI, release and trusted real-client E2E toolchains on Go 1.26.12 for security maintenance (#211); keep the module minimum unchanged.
- Refresh the roadmap and distinguish optional research from release gates.
- Fix macOS Bash 3.2 compatibility in the real-client harness and cover default and explicit timeout invocation (#215, #216).
- Refresh SHA-pinned setup-go, upload-artifact and download-artifact actions (#217).
- Align manual real-client and OAuth acceptance scripts with the patched Go default; explicit operator overrides remain possible.

## v0.11.0 — 2026-10-10 (JST)

Includes the v1 contract preparation below, not a v1.0.0 release. See the [published release notes](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.0) for verified scope and complete changes.

- Added opt-in expected tool-name/count checks with direct Codex evidence, private expected-tool drift comparisons, bounded timeouts, repeated suites preserving all attempts, and offline HTML/CI reporting.
- Stable support remains macOS arm64 non-OAuth core only; Antigravity OAuth current-main acceptance remains open (#168).

### Added

- Prepared the stable v1 public contract for documented CLI/JSON/exit-code/reason-code behavior, schema evolution and migration, interoperability semantics, and security/privacy/cleanup/release guarantees.
- Retained a representative release-candidate real-client regression acceptance covering live Codex `reach/auth/init/tools`, immutable baseline creation, repeat execution, regression comparison, and exact-version compatibility classification.
- Added native packaged-archive smoke coverage for Ubuntu amd64, macOS arm64/amd64, and Windows amd64, while retaining build/checksum/attestation coverage for the wider release matrix.
- Documented and enforced the protected `main` release boundary with required CI checks, pull-request review flow, squash-only merging, and no bypass actors.

### Changed

- Reworked the English/Japanese README entry path around a first-run Quick Start so ordinary users can go directly from install to `clients` to `test`, with OAuth and advanced regression/evidence workflows introduced only when needed.
- Promoted Codex, Cursor, and Antigravity to evidence-reviewed `stable` maturity only for their explicitly documented macOS arm64 non-OAuth core paths. OAuth, unobserved client versions, and unobserved platforms remain outside those stable adapter scopes.
- Kept GitHub Copilot CLI, VS Code, ChatGPT, and Claude web/Desktop as research-only or blocked candidates; v0.11.0 does not graduate them into shipped real-client adapters.
- Revalidated current-main OAuth paths for Codex and Cursor without widening the stable adapter claim. Cursor now accepts the real client's exact `http://localhost:8787/callback` loopback redirect while continuing to reject non-loopback auto-authorization targets.

### Release evidence

- Final v1 exit audit: [`docs/v1-final-exit-audit.md`](docs/v1-final-exit-audit.md).
- Representative real-client regression acceptance tracked by #162: [`docs/v1-real-client-regression-acceptance.md`](docs/v1-real-client-regression-acceptance.md).
- Stable contract set: [`public-contract-v1.md`](docs/public-contract-v1.md), [`schema-evolution-v1.md`](docs/schema-evolution-v1.md), [`semantic-contract-v1.md`](docs/semantic-contract-v1.md), and [`security-contract-v1.md`](docs/security-contract-v1.md).

## v0.10.0 — 2026-08-28

### Added

- Added a bilingual v1 public-contract candidate covering documented CLI/flag behavior, primary JSON compatibility, the `0`/`1`/`2` exit-code classes, and stable-open reason-code semantics.
- Added explicit schema-evolution, migration, baseline/compatibility, and deprecation policy for portable inputs and derived reports, while keeping cross-schema comparison fail-closed without an explicit migration.
- Added semantic contract tests for shipped adapter IDs, maturity/graduation states, the four-stage live PASS invariant, protocol-readiness projection, optional capability evidence, and version-only non-regression behavior.
- Added a security-contract drift gate that protects release provenance, privileged self-hosted real-client boundaries, credential isolation expectations, security scans, fixture gates, artifact attestation, and release smoke checks.

### Changed

- Documented portable artifacts as evidence records rather than authenticated execution attestations by default; stronger provenance must use an explicit trust model/versioned extension.
- Defined the v1 candidate deprecation/removal boundary: incompatible CLI/schema/semantic changes require documented migration/versioning instead of silent repurposing.
- Kept Codex, Cursor, and Antigravity at evidence-reviewed `beta`; v0.10.0 does not infer wider version/platform support or graduate research clients.

## v0.9.0 — 2026-08-28

### Added

- Added `compatibility matrix` for exact observed client-version/runner-platform points derived from retained baseline/result-set evidence, preserving retries and evidence gaps instead of inferring support ranges.
- Added `baseline verify` for strict local-consistency verification of baseline v1 bundles and optional predecessor linkage while explicitly reporting that baseline fingerprints are not authenticated provenance.
- Added `mcp-interop maturity` with evidence-reviewed beta/stable criteria; Codex, Cursor, and Antigravity remain beta with explicit stable blockers.
- Added capability profile v1 plus `capability validate`, separating optional capability `pass`, `fail`, `unknown`, `unsupported`, and `untested` from the existing core `reach/auth/init/tools` contract.
- Added `mcp-interop graduation` and a reusable equal-evidence gate for future real-client adapters; Copilot CLI, VS Code, ChatGPT, and Claude web/Desktop remain research-only.

### Changed

- Hardened compatibility chronology against cross-runner wall-clock skew: client-version staleness follows retained collection order, age-based staleness requires explicit clock trust, and future-dated observations are conservative.
- Clarified that portable `platform.os` / `platform.arch` describe the mcp-interop runner/process, not proof of client executable architecture; recognized Mach-O/ELF/PE metadata is inspected non-invasively and known runner/client mismatches fail closed without changing v0.8 artifact schemas.
- Unified live-test, suite, and compatibility client selection behind the validated shipped-maturity catalog so research candidates cannot ship through a separate allowlist or parser exception.
- Documented exact retained coverage and platform evidence gaps without turning nearby versions or unobserved operating systems into compatibility claims.

## v0.8.0 — 2026-08-28

### Added

- Added immutable suite baseline bundles with explicit acceptance/supersession, deterministic snapshot digests, no-overwrite output reservation, strict real-client/exact-version source requirements, and baseline-specific fail-closed comparison identity checks while preserving suite regression report v1.
- Added compatibility envelope v1 for exact observed client-version/platform/auth/deployment points, with evidence-derived `tested`, `stale`, `known_broken`, `regressed`, and `unknown` states plus exact-query `untested` classification without inferred version ranges.
- Added explicit staleness policy inputs for observation age and later observed client-version changes, while retaining evidence gaps instead of inventing versions for execution errors or incomplete provenance.
- Added `compatibility query` to classify the currently installed exact client version against explicit baseline/result-set evidence without changing the existing `clients --json` contract; machine-readable output omits executable/input paths and bounds retained observation inputs.

## v0.7.0 — 2026-08-28

### Added

- Added suite-level evidence-derived regression reports that retain every retry attempt, preserve stage/reason/client-version changes, mark mixed attempts unstable instead of letting a later PASS erase earlier failure evidence, and provide deterministic CI gating.
- Added trusted suite execution with deterministic target/client expansion, all-endpoint preflight, atomic result-set directories, schema-v2 per-run artifacts, and a secret-safe suite index that preserves non-PASS/missing-client evidence.
- Added strict suite manifest v1 validation for the repeatable regression workflow: manifests contain no endpoint URL values, hosted fixture declarations cannot request OAuth/network targets, and trusted real-client declarations use target-derived environment references plus non-secret deployment IDs.

### Changed

- Hardened the public-repository self-hosted real-client workflow behind manual main-only repository/workflow/SHA guards, a main-only GitHub Environment policy, exact non-credentialed checkout, fixed client choices, and auditable run provenance; remote trusted-suite endpoints remain deliberately disconnected from Actions.

## v0.6.0 — 2026-08-28

### Added

- Added explicit `legacy`, `modern`, and modern-probe-to-legacy `fallback` controlled fixture modes plus a protocol-era-aware real-client release gate that accepts modern readiness only when `tools/list` carries explicit `2026-07-28` evidence.
- Added structured controlled-fixture protocol-version observations and bilingual current-client evidence notes for the protocol-aware core work, while keeping fixture wire evidence separate from deployment-specific adapter evidence.
- Added portable artifact schema v2 protected-path identity via `--deployment-id`, keeping credential-bearing URL paths out of artifacts and ordinary captured result output while preserving schema v1 as the default. v1/v2 cross-schema comparison is rejected explicitly instead of guessing an identity mapping.

### Changed

- Defined public `init` as a backward-compatible projection of MCP protocol readiness rather than a permanent legacy handshake, with non-serialized internal protocol observations that reject fixture-only or unobserved evidence as a source of deployment-specific PASS.
- Hardened OSS supply-chain defaults with CodeQL default setup, full-SHA GitHub Actions pins maintained by Dependabot, and build-provenance attestations for tagged release artifacts.
- Added a bilingual milestone/exit-criteria roadmap through the stable-contract gate, including protocol-era handling, deployment-identity privacy, CI trust boundaries, baseline/compatibility-envelope semantics, and an explicit pre-1.0 stabilization buffer; the README now links to the canonical roadmap instead of duplicating a stale release checklist.
- Clarified portable artifact schema v1: URL paths remain part of deployment identity and therefore must be non-secret; protected-path deployments can use schema v2 with an explicit non-secret deployment ID. Recovery from a non-PASS stage to PASS remains visible in comparison output but is not a regression solely because its failure reason disappears.

### Fixed

- Hardened OAuth/network trust boundaries: guarded metadata redirects cannot downgrade HTTPS to plaintext HTTP, unsafe authorization URLs are rejected before display, loopback redirect handling remains narrowly scoped, and JSON/camelCase/compact credential-field variants are redacted from diagnostics.
- Strengthened real-client isolation and CLI execution boundaries: Codex `CODEX_HOME` replacement is case-insensitive on Windows, unsupported `--client` values are rejected before any adapter runs, and Cursor no longer infers OAuth from unrelated numbers that merely contain `401`.
- Bounded externally influenced memory use across Cursor command/OAuth output capture, Codex queued app-server notifications, client version-command output, Antigravity tool-cache inspection, and portable artifact input decoding.
- Hardened portable/evidence output replacement by encoding before touching the destination, writing through private same-directory temporary files, syncing/closing before rename, tightening existing public-mode outputs to private files, and replacing symlink paths without truncating their targets.
- Corrected regression gating so a failed stage that recovers to PASS does not make `--fail-on-regression` fail solely because the old failure `reason_code` was removed; reason changes on continuing non-PASS states remain regression signals.

## v0.5.1 — 2026-08-15

### Changed

- CI vulnerability scanning and release artifact builds now use patched Go 1.26.6 while cross-platform compatibility remains on the module's Go 1.24 baseline.

### Fixed

- Real Codex/Cursor `DCR_UNSUPPORTED` and `DCR_FAILED` OAuth registration failures now record `reach=pass` because the client itself proved the MCP OAuth registration boundary was reached; generic OAuth failures remain conservative `unknown`.

## v0.5.0 — 2026-08-13

### Added

- Versioned live interoperability result artifact schema v1 with exact client-version/platform/runtime context, evidence provenance, strict four-stage validation, and a secret-safe endpoint identity/fingerprint that excludes query values before hashing.
- `mcp-interop test ... --output result.json` for local-file-first portable result export without changing the existing `test --json` stdout contract.
- `mcp-interop compare old.json new.json` with machine-readable/human-readable client-version, stage, and reason-code diffs plus `--fail-on-regression` CI gating for PASS-to-non-PASS, reason-code changes, and missing baseline evidence.
- Focused quality-phase benchmarks for Runtime Evidence evaluation and secret-redaction paths.

### Changed

- CI and release gates now run deterministic format checks, Ubuntu race tests, pinned `govulncheck`, shell syntax gates, and bounded job concurrency/timeouts where practical; release/security scanning uses pinned Go 1.26.5 while cross-platform compatibility remains on the module's Go 1.24 baseline.
- Real-client shell harnesses replace avoidable post-run sleeps with bounded process-set stability checks before comparing user state and leak gates.

### Fixed

- Antigravity PTY cleanup now uses exact isolated-child ownership plus bounded process-table snapshots, removing unbounded cleanup waits and repeated polling snapshots.
- Bounded `exec.Cmd` wait behavior for client version checks, Cursor MCP commands, and the Codex app-server path after cancellation/timeout.
- Runtime Evidence and OpenAI reference aggregation now fail closed to `WARN` if a future check is added without a recognized status, preventing incomplete diagnostics from being reported as PASS.
- Release archive builds now clean temporary per-target work directories on interrupted or failed exits.

## v0.4.0 — 2026-08-11

### Fixed

- Fixed Codex CLI 0.147.0 compatibility by treating successful real tool discovery as proof that no unresolved authentication gate remains even when app-server returns a previously unknown auth-status value; empty inventories remain conservative `unknown`.
- Aligned the Antigravity OAuth real-client E2E gate with conservative live-result semantics: `reach` / `auth` must pass, `init` / `tools` may remain unknown when client-side cache evidence is absent, and the controlled fixture independently requires authenticated `initialize`, `notifications/initialized`, and `tools/list` observations.
- Removed completed temporary Antigravity OAuth workflows and the superseded authorization-URL capture helper so unrelated pull requests no longer run obsolete OAuth scaffolding.
- Synchronized English/Japanese README, architecture, troubleshooting, and reason-code documentation with the post-v0.3.0 Cursor/Antigravity OAuth implementation while keeping the published v0.3.0 boundary explicit.

### Added

- Secret-free OAuth capability enrichment for real-client `DCR_UNSUPPORTED` / `DCR_FAILED` failures, correlating proven CIMD/DCR server metadata without changing the four-stage interoperability verdict.
- Cursor OAuth completion and authenticated tool discovery through the supported Cursor MCP CLI surface, with isolated state, callback-port conflict classification, DCR + Authorization Code/PKCE fixture coverage, and real-client macOS validation.
- Antigravity OAuth completion on the tested macOS `agy 1.1.11` baseline using isolated temporary HOME/token persistence, secret-safe authorization-code forwarding, and authenticated server-side MCP evidence.
- CI shell-syntax checks for the Cursor and Antigravity OAuth real-client harnesses.

### Changed

- Sharpened the deployment-specific interoperability boundary: a live PASS must come from the same real client under test, while synthetic fixtures remain adapter self-tests/release gates and metadata/runtime diagnostics remain separate evidence layers.
- Hardened tag-triggered releases by requiring the tagged commit to be contained in `main` history and re-running `go vet ./...` plus `go test ./...` against the exact tagged source before publishing artifacts.

## v0.3.0 — 2026-08-10

### Fixed

- OpenAI Reference Pattern tool OAuth aggregation now reports partial evidence as WARN instead of N/A when static tool metadata was not observed.

### Added

- Versioned OpenAI Reference Pattern metadata (`profile_revision`, `observed_date`, `source`) and a documented manual real-ChatGPT secret-free dogfood workflow.
- Controlled loopback OAuth scope fixture with `fixture.read` / `fixture.write`, insufficient-scope tool challenges, and an explicit release gate.
- `mcp-interop evidence validate`, `summary`, and `merge` utilities using the same strict secret-free Runtime Evidence decoder as `diagnose`.
- Conflict-safe evidence merging that emits canonical schema v3 JSON and structural summaries that never echo observed values.
- Runtime Evidence schema v3 with independent `tool_metadata` and `tool_challenge` sections, while preserving v1/v2 input compatibility.
- v2 `tool_auth` normalization to the same evaluation boundaries used by v3, with mixed v2/v3 tool shapes rejected.
- Runtime Evidence coverage counters (`observed`, `passed`, `failed`, `unknown`, `not_applicable`) in JSON and text diagnostics.
- Explicit `not_applicable` runtime-check status, rendered as `N/A`, for observations whose trigger condition did not occur in the captured flow.

### Changed

- Tool-level OAuth diagnostics now evaluate per-tool OAuth `securitySchemes` independently from runtime reauthorization challenges. An explicitly missing OAuth security scheme is a failure even when the current grant already satisfies the tool.
- `mcp/www_authenticate` is `N/A` rather than `WARN` when sanitized evidence explicitly says no reauthorization challenge was expected. OpenAI reference aggregation ignores `N/A` checks when deciding whether all applicable supplied observations passed.

## v0.2.0 — 2026-08-10

### Added

- Structured OAuth `reason_code` values while preserving the existing `reach` / `auth` / `init` / `tools` result contract, including real-client `DCR_UNSUPPORTED` / `DCR_FAILED` and Runtime Evidence v2 reason codes.
- `mcp-interop diagnose <url> --profile chatgpt` OAuth/server preflight for Protected Resource Metadata, authorization-server discovery, CIMD/DCR registration compatibility, token endpoint authentication, PKCE S256, and refresh-token advisory evidence.
- Exact observed ChatGPT CIMD validation for the stable client metadata URL, redirect URI, token endpoint authentication method intersection, and JWKS reachability.
- Secret-free ChatGPT Runtime Evidence v2 with explicit `cimd` / `dcr` / `predefined` registration strategy and separate authorization-request, token-request, resource-request, and tool-auth observations.
- Runtime correlation for OAuth `resource` consistency across authorization/token requests, PKCE verifier presence, token endpoint authentication/errors, and Bearer delivery to the MCP resource server.
- Resource-server verification evidence for token signature, issuer, audience/resource, expiry, and required scopes.
- OpenAI authenticated MCP reference-pattern diagnostics covering registration, PKCE, token auth, Bearer delivery, resource-server verification, and tool-level OAuth signals without treating provider-specific Auth0 setup as a protocol requirement.
- Tool-level OAuth signal diagnostics for `securitySchemes` and `_meta["mcp/www_authenticate"]`, evaluated only when corresponding sanitized Runtime Evidence is explicitly available.
- Conservative handling of multiple advertised authorization servers; issuer-specific token-auth expectations remain unknown until the selected issuer is observable.
- Backward-compatible legacy Runtime Evidence v1 input, normalized internally to the v2 diagnostic model.
- Expanded English and Japanese documentation for ChatGPT diagnostics, reason codes, troubleshooting, architecture, and conformance/interoperability boundaries.

### Current limitations

- ChatGPT real-client automation remains research-only. v0.2.0 provides ChatGPT OAuth/server preflight, observed Runtime Evidence, and OpenAI reference-pattern diagnostics, not a ChatGPT live adapter or a real-client `reach/auth/init/tools` PASS.
- Cursor OAuth completion and authenticated tool discovery are not shipped yet.
- Antigravity OAuth completion remains intentionally disabled until credential isolation from the normal macOS Keychain can be proven safe.
- VS Code remains research-only pending a supported direct lifecycle/tool-discovery automation surface.
- Tool-level OAuth signal checks are only meaningful when those signals were actually observed and supplied as sanitized Runtime Evidence.
- Automatic end-to-end correlation between real-client OAuth failures and profile/runtime capability evidence is not yet complete; the evidence layers remain deliberately separate.

## v0.1.0 — 2026-08-09

First public release of `mcp-interop`.

### Added

- Real-client interoperability testing for Remote MCP servers across Codex CLI, Cursor CLI (beta), and Antigravity CLI on macOS (beta).
- Four-stage `reach` / `auth` / `init` / `tools` result model with conservative `pass` / `fail` / `skip` / `unknown` semantics.
- Codex OAuth flow with isolated file-backed credential storage.
- Isolated temporary client configuration and state with secret redaction.
- Cross-client text summary and machine-readable JSON output.
- Repeatable real-client macOS E2E harness using a localhost MCP fixture and cleanup/isolation gates.
- Three-OS CI plus release-build smoke testing.
- Automated checksummed release archives for macOS, Linux, and Windows on amd64 and arm64.

### Current limitations

- Cursor OAuth completion and authenticated tool discovery are not enabled yet.
- Antigravity OAuth completion is intentionally disabled until credential storage can be proven safely isolated from the macOS Keychain.
- The Antigravity live adapter is currently macOS-only.
- VS Code remains research-only pending a supported direct lifecycle/tool-discovery automation surface.