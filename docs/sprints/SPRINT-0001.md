# Sprint 0001: Unify Agent Harness CLI configuration

## Pyramid Index

- **L0** — Deliver one `agent` workflow for default coding, enforced planning, and retained sessions across the supported providers.
- **L1** — Qualify direct Codex first. Preserve old sessions on their recorded settings. Forward native run arguments through one escape hatch. Prove provider parity before releasing the new defaults.
- **L2** — See [Architecture](#architecture), [Implementation Plan](#implementation-plan), and [Definition of Done](#definition-of-done).

## Overview

Implement the redesign on `main` in one sprint. Start with a vertical slice through `codex exec`, then apply the same user-facing contract to Codex app-server, Claude Code, Pi, and Antigravity. Keep five CLI provider routes across the four engines. Use [PR #5](https://github.com/tylergannon/agent-harness/pull/5) for its adapter discoveries and test cases.

Fresh sessions default to `run`, with standard coding tools, no Agent Harness sandbox, and no interactive tool approvals. Managed provider and OS policies still apply. `--mode plan` permits inspection and produces a plan with writes prevented. `--harness-args` exposes provider-specific options in run mode. A portable sandbox flag, a portable tool-selection flag, and new public Go configuration APIs are outside the sprint.

## Use Cases

- Launch a normal coding turn by selecting provider and model. The same command shape works across providers.
- Start a plan, resume it from a new process, and explicitly switch the same conversation to run. Switching from run to plan also keeps the conversation.
- Supply native run options as one `--harness-args` string. Later run turns reuse the initial arguments.
- Upgrade `agent`, then continue or close an existing session with its recorded provider and permissions. Previously saved `codex` sessions still use app-server.

## Architecture

### CLI and retained sessions

The common flags are `--mode run|plan` and `--harness-args STRING`. `--mode` applies at start and on resume. A plain resume keeps the last confirmed mode. `--harness-args` is set at session creation. An omitted argument string gives the normal run policy or normal inspection policy. A session with custom native arguments is run-only in this sprint. Passing custom arguments to a fresh plan or asking such a session to switch to plan returns a clear error before the prompt is sent. The caller can start a plan without overrides.

Fresh `--provider codex` uses `codex exec --json` after qualification. `--provider codex-app-server` uses the existing RPC adapter. Write an explicit transport identity for new sessions. Legacy checkpoints select the previous provider implementation and retain their recorded settings for resume and close. For one migration release, accept the existing provider-specific flags as hidden, deprecated inputs on a separate legacy path. Preserve their previous defaults and reject combinations with new controls. Expanding an old session's permissions requires creating a new session under the new contract.

Keep model, effort, workspace, provider identity, and native arguments in the existing retained-session flow. Validate mode transitions before dispatch and record the attempted mode under the session lock. Commit the new mode after confirmed native completion and a durable native checkpoint. An output that fails schema validation can still have a confirmed completed turn. An uncertain turn remains pending until the existing continuation or close rules resolve it. Never submit a replacement prompt to resolve uncertainty.

### Native arguments

Split the supplied string once using shell-style quoting and escapes. Pass accepted tokens to the native subprocess as argv without shell evaluation, substitutions, or expansion. Let that subprocess validate normal native options. Keep the ownership check small and provider-specific. Protect the prompt position, model and working directory selection, native session identity, persistence, execution/remote routing, response framing, and other settings that the wrapper requires for its lifecycle. Cover aliases and supported configuration forms that can override these settings. Give a concrete conflict error before launch. Store the parsed arguments in the restricted session checkpoint. They do not appear in the printed continuation command.

Codex exec and Antigravity can preserve subprocess argv order. Check the Claude SDK's available argument surface. Preserve native arguments where it can represent them and reject forms it cannot represent faithfully. The app-server route translates supported native configuration overrides into thread configuration. Pi maps the native tool-selection vocabulary, including supported `--tools` and `--no-tools`, to its in-process API. Return a provider-specific error for arguments that cannot be forwarded or represented. Add concrete examples to the help and README. [Upstream Pi CLI](https://github.com/earendil-works/pi/blob/fb3484a50bfcbb7e9611e6ec6187725526ba9946/packages/coding-agent/docs/cli.md#L115-L136)

### Plan enforcement

Use built-in inspection capabilities and disable hooks, MCP, delegation, and other exposed side-effect paths during plan turns. Preserve meaningful project inspection, for example direct file reads and search. Where a native read-only sandbox provides inspection commands, prove that both shell and native file mutations are denied. Elsewhere, use an enforced inspection allowlist. Provider histories and Agent Harness checkpoints may write their own runtime state. This contract covers the effective agent capabilities and their writes. General OS or network containment is outside its scope.

Reapply the effective policy on every turn, including when history or a loaded thread restores configuration. Verify what the provider can actually do on a resumed conversation. If the provider cannot establish the plan boundary, reject the transition before dispatch. A plan instruction can guide the response format, while enforcement comes from native policy or an actual tool restriction.

Use PR #5's Pi history restoration work as a starting point. For Antigravity, qualify native per-turn settings against a conversation created with normal coding tools. The existing subprocess wrapper cannot intercept its internal tool dispatch. For app-server, check the thread that remains loaded across client processes. If thread-level configuration stays active when modes change, resolve that before accepting the mode switch. Run restores the agreed coding capabilities after a confirmed transition. [Prototype Pi restoration](https://github.com/tylergannon/agent-harness/blob/484cf3d/pi/executor.go) · [Prototype Antigravity policy](https://github.com/tylergannon/agent-harness/blob/484cf3d/agy/policy.go) · [Codex app-server protocol](https://learn.chatgpt.com/docs/app-server)

## Implementation Plan

1. **Qualify direct Codex through one built-binary workflow.** Starting with the installed Codex 0.174.0 on the planning workstation, exercise fresh JSONL execution and exact-ID resume, schema options on both, process cancellation, and close. Capture representative protocol fixtures. Use documented parent-level sandbox and cwd flags before `resume` and test their actual effect. Check native archival by exact ID using the installed `codex archive` command. Keep the existing RPC path available throughout. [Codex non-interactive guide](https://learn.chatgpt.com/docs/non-interactive-mode#resume-a-non-interactive-session)
2. **Integrate direct transport and prove the first vertical slice.** Put direct subprocess, event handling, cancellation, and native recovery in a private adapter. Reuse the existing retained-session machinery and result validation contracts. Prove fresh run, structured continuation, fresh plan, and both mode transitions on a retained native conversation. Check cancellation and lost responses with deterministic dispatch counts. Verify old Codex records resume and close through RPC. Keep the new default gated until provider qualification is complete.
3. **Finish the common CLI behavior across providers.** Add the two flags, retained transport and mode, and lightweight native argument handling. Implement and prove per-turn restrictions for app-server, Claude, Pi, and Antigravity. Use fixture-driven dispatch tests for Pi and a small authenticated Antigravity feasibility check early in this work. Return rejected transitions before dispatch. Keep existing Go APIs and constructors working without a new factory or mandatory configuration type.
4. **Qualify the release surface.** Run the separate-process matrix for all five routes. Work through recoverable capacity failures and record a genuinely blocked live result distinctly. Update help, README, and the published skill together. Only switch the fresh `codex` route and publish the new defaults after the agreed parity gate. Follow the repository's release process under separate publication authorization.

## Files Summary

| Surface | Likely files |
| --- | --- |
| CLI flags, provider routing, and retained-session state | `cmd/agent/main.go`, `provider.go`, `session.go`, and focused argument parsing |
| Direct Codex subprocess and JSONL | Private adapter package with command, event, and retained-session tests |
| Existing adapters | `codex/`, `claude/`, `pi/`, `agy/`, with targeted changes to native turn settings and saved limits |
| Behavioral evidence | `cmd/agent/live_test.go`, separate-process policy checks, and provider fixtures |
| Public guidance | `README.md`, `agent --help`, `.agents/skills/agent-harness/SKILL.md` |

## Definition of Done

- **First milestone.** On the built CLI, direct Codex starts a coding turn, resumes the same native ID in another process, and returns a schema-validated conversation-only value. It completes both mode transitions with the required inspection and denial evidence. Cancellation ends the owned child, unclear delivery produces no duplicate prompt, and close acts on the exact saved session. A pre-redesign Codex checkpoint resumes and closes through RPC with its original permission settings.
- **Uniform behavior.** Every advertised route completes authenticated fresh run, fresh plan, run → plan → implicit plan → run, fresh plan → run, and close using only the common flags. Compare the native ID and a conversation-only value to distinguish a true continuation from a fresh session. Run mode exercises ordinary coding tools. Plan retrieves an unprompted fixture value and returns a plan.
- **Enforcement evidence.** Test attempted writes against new and existing files inside and outside the test workdir through relevant native tools and shell. Show a native denial for an exposed write path. For a removed capability, show effective inventory or dispatch rejection with a controlled attempted call. Exercise configured hooks, MCP, and delegation where they could otherwise act. A missing file after a model declines the request is inconclusive. Include a run after plan to prove writing still works when intended.
- **Argument and compatibility evidence.** Test quoting, literal metacharacters, malformed strings, protected options and aliases, provider-native mappings, saved arguments on later run turns, and rejection of a plan override before dispatch. Exercise legacy checkpoints and both legacy resume and close. Confirm concurrent requests respect the same session lock. Verify stdout remains answer-only and stderr still provides a usable continuation command.
- **Release evidence.** Record provider version, model, platform, and outcome as passed, failed, inconclusive, or blocked. Fixtures cover error and denial paths deterministically. Authenticated runs establish native policy and continuity. Use the repo's baseline checks (`go test -race ./...`, `go vet ./...`, `go install ./cmd/agent`, and `agent --help`) and make help and docs match the binary. Keep private transcripts, signing inputs, and credentials out of artifacts.

## Risks and Mitigations

| Risk | Handling |
| --- | --- |
| Direct Codex resumes with a broader effective policy or cannot preserve lifecycle behavior | Qualify that exact native invocation before the public name changes. Preserve the RPC route and bring a concrete failure to the release decision. |
| Antigravity keeps its original tool inventory or native rules fail across resume | Establish per-turn enforcement early using the actual resumed conversation. Record the failure and hold the parity claim if enforcement cannot be demonstrated. |
| Pi router capacity blocks a final tool-enabled run | Preserve deterministic fixture results, retry the authenticated check on an available supported model, and record live coverage as blocked until it completes. |
| Advanced run options interfere with Agent Harness lifecycle | Protect the wrapper-owned controls and test argv plus actual start and resume behavior. Custom arguments are confined to run sessions in this sprint. |

## Dependencies

- Current `main`, the existing Agent Harness release and continuation fixtures, and [PR #5](https://github.com/tylergannon/agent-harness/pull/5) as reference.
- Authenticated native providers, a usable Pi route, and disposable workdirs and canaries for qualification.
- [Agent Harness semantic index](../SEMANTIC-INDEX.md) for upstream Pi CLI, tool selection, and session-history prior art. Check the Go port when selecting behavior to implement.

## Open Questions

- If direct Codex cannot archive an exact retained ID through the installed command, which supported native operation can preserve the existing close behavior? Bring the observed result to the release decision if none qualifies.
- If native evidence exposes a true parity blocker, record the failing command, effective policy, and provider version. Revisit release scope with that evidence before advertising a narrower contract.
