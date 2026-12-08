---
name: agent-harness
description: Use the agent-harness CLI to run a prompt with Codex, Claude Code, Pi, or Google Antigravity, resume or close a retained native session, or request a schema-validated answer.
---

# Run a provider session

Check `agent --version` and `agent --help`. If the binary is missing, use
the [installation instructions](../../../README.md#install).
Use the provider and model the user requested. Pass a native model ID.
For Antigravity, check `agy models` and pass the full ID, including any
effort suffix. Codex, Claude Code, and Antigravity use their authenticated
native CLIs. Pi reads `DIFFUSION_API_KEY`.

```sh
agent --provider codex --model gpt-6-luna --workdir /path/to/project --mode plan 'Plan a change to the entry point.'
agent --resume SESSION_ID --mode run \
  --output-schema '{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"],"additionalProperties":false}' \
  'Apply the plan and summarize the result.'
agent --close SESSION_ID
```

Put flags before the single quoted prompt. Start in the intended worktree
and use the default run mode for coding. Pass `--mode plan` to inspect and
plan with writes prevented. The last confirmed mode carries over on resume. Pass
`--mode` on a resume to switch modes in the same native session.

Use `codex` for direct execution or `codex-app-server` for the shared
daemon. Common `codex-app-server` and `agy` sessions keep hooks, MCP, and
delegation disabled across mode changes. Use `--harness-args` on a new
`codex` or `agy` run. Saved arguments carry over and that session can only
run. Legacy sessions retain their saved permissions.

Read the answer from stdout and the session ID, run paths, and continuation
command from stderr. Keep the printed continuation command when another turn
is expected. It uses the retained workspace, provider, model, effort, and
permissions. The state root is `--state-dir`, then `AGENT_STATE_DIR`, then
`~/.agent`. Use the same root when resuming or closing.

Close the session after the last turn if it no longer needs to be resumed.
Close leaves run records on disk. When interruption makes a turn's status
uncertain, inspect the reported run and checkpoint before deciding whether
to resume. Treat state files as private because they contain prompts,
answers, and provider events.
