# mcp-interop

[![CI](https://github.com/git-ksk/mcp-interop/actions/workflows/ci.yml/badge.svg)](https://github.com/git-ksk/mcp-interop/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/git-ksk/mcp-interop)](https://github.com/git-ksk/mcp-interop/releases/latest)
[![License](https://img.shields.io/github/license/git-ksk/mcp-interop)](LICENSE)

[English](README.md) | [日本語](README.ja.md)

**Catch Remote MCP connection regressions before your users do.**

A local CLI that tests your server through real Codex, Cursor, and Antigravity clients. Find which connection stage fails, then compare results before and after a deployment or client update.

[Quick start](#quick-start) · [Supported clients](#supported-clients) · [Regression reports](#turn-a-check-into-a-regression-workflow) · [Download](https://github.com/git-ksk/mcp-interop/releases/latest)

```console
mcp-interop test https://example.com/mcp --client codex,cursor,antigravity
```

Illustrative output excerpt (synthetic failure scenario, not a compatibility claim):

```text
SUMMARY
CLIENT           REACH    AUTH     INIT     TOOLS  VERSION
Codex CLI        PASS     PASS     PASS     PASS   <version>
Cursor CLI       UNKNOWN  UNKNOWN  UNKNOWN  FAIL   <version>
Antigravity CLI  PASS     PASS     PASS     PASS   <version>
```

Cursor failed to list tools. The earlier stages remain UNKNOWN because the client did not provide enough evidence to confirm them.

| Diagnose connections | Catch regressions | Repeat and report |
| --- | --- | --- |
| Reach, auth, init, and tools evidence | Detect lost PASS evidence after changes | Retain every attempt; export offline HTML and CI Markdown |

Core tests send no model prompts and invoke no server tools. No hosted account required.

## Quick start

Start on **Apple Silicon macOS, non-OAuth**, the verified stable core scope. Have at least one supported CLI (`codex`, `cursor-agent`, or `agy`) on your `PATH`. Prebuilt binaries do not require Go.

### 1. Install

**No Go?** [Download a prebuilt binary](https://github.com/git-ksk/mcp-interop/releases/latest) for your OS and architecture, verify it against `checksums.txt`, and put the executable on your `PATH`.

**Install from Go (1.24+, use a patched toolchain):**

```console
go install github.com/git-ksk/mcp-interop/cmd/mcp-interop@latest
```

If the shell cannot find a Go-installed binary, add `$(go env GOPATH)/bin` to your `PATH` (or your custom `GOBIN`).

**Published release: [v0.11.2](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.2).** `main` contains preparation for v1.0.0 and newer fixes; v1.0.0 has not been published. `@latest` installs the published module, not the current checkout. See the [changelog](CHANGELOG.md) for release history.

### 2. Check your clients

```console
mcp-interop version
mcp-interop clients
```

### 3. Test your endpoint

Replace the example URL with your Remote MCP endpoint and select an installed client. Use a non-secret URL for this example; for credential-bearing paths, see [protected-path artifacts](docs/usage.md#portable-regression-artifacts).

```console
mcp-interop test https://example.com/mcp --client codex
```

A complete core success has **PASS in all four stages** and exits `0`:

| Stage | What the real client proves |
| --- | --- |
| `reach` | Live interaction with the endpoint |
| `auth` | Required authentication completed, or discovery succeeded without it |
| `init` | Protocol readiness to continue the MCP exchange |
| `tools` | Discovery of the server's tools |

**Since v0.11.0:** verify expected tool names with `--expect-tool ping` or an exact inventory count with `--expect-tool-count 3`. Unlike core discovery PASS, these assertions require direct inventory evidence. Currently Codex provides it; other adapters return `unknown`. [Details →](docs/usage.md)

`FAIL`, `SKIP`, or `UNKNOWN` makes a live test exit non-zero. `UNKNOWN` means the available evidence cannot prove the result; it is useful diagnostic information. [Troubleshooting →](docs/troubleshooting.md)

For an OAuth-protected server, start the interactive flow explicitly:

```console
mcp-interop test https://example.com/mcp --client cursor --oauth
```

OAuth is opt-in and outside the stable non-OAuth scope. [OAuth details →](docs/usage.md#oauth)

## Supported clients

The current `main` maturity review uses the same criteria for all three adapters:

| Client | How it observes the real client | Stable scope |
| --- | --- | --- |
| Codex CLI | `codex app-server` MCP status and tool inventory | macOS arm64, non-OAuth core path |
| Cursor CLI | MCP management commands, including `mcp list-tools` | macOS arm64, non-OAuth core path |
| Antigravity CLI | Isolated PTY and client-generated tool cache | macOS arm64, non-OAuth core path |

Stable describes the reviewed adapter scope. It does not guarantee every client version or every deployment. See [exact observed coverage](docs/observed-coverage.md) and the [maturity criteria](docs/adapter-maturity.md). Binary availability for an OS does not establish live-client coverage on that OS.

VS Code, GitHub Copilot CLI, ChatGPT, and Claude web/Desktop remain research-only. ChatGPT has a separate metadata-based `diagnose --profile chatgpt` command; its preflight result is not a real ChatGPT live PASS. [Research and graduation status →](docs/adapter-graduation-gate.md)

## Turn a check into a regression workflow

Save a run before a change, repeat it afterward, then compare:

```console
mcp-interop test https://example.com/mcp --client codex --output before.json
# Deploy your server change or update the client, then run again.
mcp-interop test https://example.com/mcp --client codex --output after.json
mcp-interop compare before.json after.json --fail-on-regression
```

The comparison catches lost PASS evidence, including transitions to `FAIL`, `UNKNOWN`, or `SKIP`. For endpoints with credentials in their path, use [`--deployment-id` and protected-path artifacts](docs/usage.md#portable-regression-artifacts).

When you need more than a single run, [suites and immutable baselines](docs/usage.md#repeatable-multi-client-suites) let you declare targets, run multiple clients, and retain retry history. v0.11.0 also provides `suite repeat` to execute 2–5 attempts with a separate stability report, and opt-in `report suite` for local offline HTML/CI Markdown. A passing retry does not erase an earlier failure.

### Report preview

![Actual offline HTML report rendered from synthetic data: reach, auth, and init become unknown and tools fails on attempt one; recovery on attempt two still leaves an unstable result](docs/assets/readme-regression-report.png)

Actual report renderer, synthetic data. The second attempt recovers, but the first failure remains visible. This is not measured compatibility evidence. [Generate reports](docs/offline-suite-report.md) · [Reproduce the screenshot](docs/assets/README.md).

## How it fits with other MCP tools

| Tool | Use it to |
| --- | --- |
| [MCP Inspector](https://github.com/modelcontextprotocol/inspector) | Inspect and debug a server directly |
| [MCP Conformance](https://github.com/modelcontextprotocol/conformance) | Check implementation conformance to the specification |
| **mcp-interop** | Test installed client products and compare connection evidence over time |

These tools complement each other. [More on the distinction](docs/conformance-vs-interop.md).

## What makes the result useful

- **Direct client evidence.** The core test observes the installed client without sending model prompts or invoking server tools.
- **Isolated runs.** Adapters use temporary configuration and auth state, with bounded cleanup of owned processes and files.
- **Honest uncertainty.** Metadata checks, server-side observations, and incomplete client evidence do not become live PASS by inference.
- **Portable results.** Save versioned artifacts for comparison; secret-bearing values are rejected or redacted according to the [security contract](docs/security-contract-v1.md).

This tests connection and discovery. Tool correctness, model tool selection, and a server's overall security need their own tests.

## Go further

| You want to… | Read |
| --- | --- |
| Run more commands, OAuth, or preflight diagnostics | [Usage guide](docs/usage.md) |
| Understand an unexpected result | [Troubleshooting](docs/troubleshooting.md) · [Reason codes](docs/reason-codes.md) |
| Review client versions and evidence | [Observed coverage](docs/observed-coverage.md) · [Adapter maturity](docs/adapter-maturity.md) |
| Integrate repeatable checks into CI | [Suite manifests](docs/suite-manifest-v1.md) · [Self-hosted CI](docs/self-hosted-ci-security.md) |
| Understand or extend the implementation | [Architecture](docs/architecture.md) · [Project direction](docs/project-direction.md) |
| Find schemas, contracts, and research | [Documentation index](docs/README.md) |

## Help make MCP work across clients

A reproducible connection report, a clearer example, or an English/Japanese documentation fix is a useful contribution. You do not need to build a new adapter to help.

[Report an interoperability issue](https://github.com/git-ksk/mcp-interop/issues/new/choose) with the client version, OS, command, and sanitized stage results. For code changes, start with the [contributing guide](CONTRIBUTING.md); for questions, see [support](SUPPORT.md). Read the [roadmap](docs/roadmap.md) to see where the project is heading.

Report vulnerabilities privately through the [security policy](SECURITY.md). Participation follows the [code of conduct](CODE_OF_CONDUCT.md).

## License

[Apache License 2.0](LICENSE).
