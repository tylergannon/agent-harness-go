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
agent --provider codex --model gpt-6-luna --workdir /path/to/project 'Explain the entry point.'
agent --provider pi --model diffusion/deepseek-4.1-flash --mode plan 'Plan the change.'
agent --resume SESSION_ID --mode run 'Implement the plan.'
agent --resume SESSION_ID --output-schema '{"type":"string"}' 'Summarize the previous answer.'
agent --close SESSION_ID
```

Put flags before the single quoted prompt and start in the intended worktree.
New sessions default to run mode with normal coding tools, no harness sandbox,
and no interactive tool approvals. Use `--mode plan` to inspect and produce
a plan. Use `--tools read-only` for inspection tools or `--tools none` for a
text-only or structured response on Claude Code and Pi. Codex supports
`--sandbox read-only` and `--sandbox workspace-write` for local containment.

Read the answer from stdout and the session ID, run paths, and continuation
command from stderr. Keep the printed continuation command when another turn
is expected. It uses the retained workspace, provider, model, effort, mode,
sandbox, and tools. Switch mode with `--resume SESSION_ID --mode run` to
implement a plan in the same conversation. The state root is `--state-dir`,
then `AGENT_STATE_DIR`, then `~/.agent`. Use the same root to resume or close.

Close the session after the last turn if it no longer needs to be resumed.
Close leaves run records on disk. When interruption makes a turn's status
uncertain, inspect the reported run and checkpoint before deciding whether
to resume. Treat state files as private because they contain prompts,
answers, and provider events.
