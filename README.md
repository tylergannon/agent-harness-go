# agent-harness

Run Codex, Claude Code, Pi, or Google Antigravity from Go. Each provider implements
`harness.Adapter` and owns its native session, cancellation, events, and result
validation. Install and authenticate the corresponding CLI for Codex, Claude, or
Antigravity. Pi runs in process and uses a Diffusion Router API key.

```go
import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "time"

    harness "github.com/tylergannon/agent-harness"
    "github.com/tylergannon/agent-harness/codex"
)

func ask(ctx context.Context, model, directory, prompt string) (text string, err error) {
    agent := codex.New(codex.ReadOnly)
    session, err := agent.CreateSession(ctx, model, "", directory)
    if err != nil { return "", err }
    defer func() {
        cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
        defer cancel()
        err = errors.Join(err, agent.Close(cleanup, session))
    }()
    result, err := agent.RunTurn(ctx, session, prompt, nil, func(e harness.Event) error {
        fmt.Println(e.Type)
        return nil
    })
    if err != nil { return "", err }
    err = json.Unmarshal(result.Output, &text)
    return text, err
}
```

Pass a JSON Schema in place of `nil` to get a validated JSON value. Use
`errors.Is(err, harness.ErrInvalidOutput)` to distinguish an invalid answer.
Cancel the turn context to interrupt work. A successful steer reports whether
it reached the active turn. Fork creates an independent conversation on providers
that support it.

| Provider | Execution permissions and lifecycle |
| --- | --- |
| `codex` | Choose `ReadOnly`, `WorkspaceWrite`, or `FullAccess`. Starts or reuses the shared daemon and reconciles interrupted connections with native history. Closing a session archives its thread. |
| `claude` | Pass a native Claude permission mode, such as `"default"` or `"acceptEdits"`. The optional `TextOnly()` disables tools. Continues a native conversation across turns and supports forking. |
| `pi` | Set `pi.Config.Tools` to a tool allowlist. An empty slice disables tools and nil selects Pi's defaults. The shell tool runs with the process's filesystem access. Forks and restores retain tool restrictions. Configure `DIFFUSION_API_KEY` or provide `Config.APIKey`. |
| `agy` | Set `agy.Permissions.Mode`, `Sandbox`, and `SkipToolApproval` independently. Resumes the native conversation and steers by interrupting and continuing. The headless CLI does not support forking. |

The [Pi provenance note](third_party/pi/README.md) records the upstream commits used for the original Go port.

## Standalone CLI

Build with `go build -o agent ./cmd/agent` and place the binary on your PATH.
Start with an explicit provider and its native model ID. The directory defaults
to the current working directory.

```sh
agent run-prompt --provider codex --model gpt-6-luna --workdir ./project \
  --state-dir "$HOME/agent-state" 'Explain the entry point.'
agent run-prompt --state-dir "$HOME/agent-state" --resume SESSION_ID \
  --output-schema '{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"],"additionalProperties":false}' \
  'Summarize your previous answer.'
agent run-prompt --state-dir "$HOME/agent-state" --close SESSION_ID
```

The final text or validated JSON goes to stdout. Stderr includes the session
ID, the paths for inspecting the session and run, and a continuation command
you can paste into another POSIX shell or Windows PowerShell. Replace its final prompt with your next turn.
Each invocation restores the native conversation, workspace, exact model,
effort and permissions. Set `--timeout` to bound the operation (default 20
minutes). Interrupting the process requests cancellation of the native turn. The turn
owner holds the session lock through cleanup and also cancels work if the
foreground CLI disappears.

State directory precedence is **`--state-dir`, then `AGENT_STATE_DIR`, then
`~/.agent`**. A custom root is expanded to an absolute path in the printed
continuation command. The CLI keeps checkpoints and settings under
`sessions/<id>/`, and prompts, outcomes and streamed events under
`runs/<id>/`. These records can contain private workspace data. Native
providers can also keep their own history. Closing releases the native session
and retains the CLI records, including the native Pi history under its session directory. Concurrent turns and closes on a busy session
are rejected. The CLI protects local native processes through owner exit and checks Codex’s
native thread status before archiving a retained session. On Unix, after an
unconfirmed turn, a surviving native child holding the printed lock file
keeps the session busy until it exits. A successfully completed turn may
intentionally leave a background service running.
After an abrupt exit during a turn, inspect its records before
closing it. If the turn owner died before recording its outcome or native handle, close
seals the CLI session and reports that native release is unconfirmed. Go callers continue to supply their own checkpoint paths.

| Provider | Initial selection and permissions |
| --- | --- |
| `codex` | `--model` takes a Codex model ID. `--codex-sandbox` defaults to `read-only` and also accepts `workspace-write` and `danger-full-access`. |
| `claude` | Use a Claude model ID. `--claude-permission` selects the native permission mode (default `default`). `--claude-text-only` disables tools. |
| `pi` | Use a Diffusion Router model ID, e.g. `diffusion/deepseek-4.1-flash`, and set `DIFFUSION_API_KEY`. `--pi-tools` accepts `none` (CLI default), `default` for Pi's normal tools, or a list such as `read,grep`. Pi has no separate effort setting. |
| `agy` | Use an ID reported by `agy models`. `--agy-mode`, `--agy-sandbox` and `--agy-skip-tool-approval` select independent native controls. Omitted flags use Antigravity’s configured policies. |

Set `--effort` when the provider accepts a separate reasoning level. When an
Antigravity model ID already includes the level, pass that exact ID by itself.
