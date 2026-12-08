# Agent Harness

Agent Harness runs Codex, Claude Code, Pi, and Google Antigravity from your
shell or a Go program. Start a session in a project directory, resume its
native conversation from another process, and get text or a schema-validated
JSON answer. The Go API also streams provider events as they arrive.

## Install

On Apple silicon, install the signed and notarized binary with Homebrew.

```sh
brew install --cask tylergannon/agent-harness/agent-harness
```

The [GitHub releases](https://github.com/tylergannon/agent-harness/releases)
provide `agent` for Linux (amd64 and arm64) and macOS (arm64), with SHA-256
checksums. Extract the archive for your platform and put `agent` on your
`PATH`.

With Go 1.27.2 or newer, install from the module or from a local checkout.

```sh
go install github.com/tylergannon/agent-harness/cmd/agent@latest
# In this checkout
go install ./cmd/agent
```

Go installs to `GOBIN`, or to `$(go env GOPATH)/bin` when `GOBIN` is unset.
Run `agent --version` and `agent --help` to check the installation.

## Run a prompt

Install and authenticate the native CLI for Codex, Claude Code, or Antigravity.
Pi runs in process and reads `DIFFUSION_API_KEY`. Choose a native model ID
available to your account. The working directory defaults to the directory
where you start the session.

```sh
agent --provider codex --model gpt-6-luna --workdir ./project \
  --state-dir "$HOME/agent-state" 'Explain the entry point.'
agent --state-dir "$HOME/agent-state" --resume SESSION_ID \
  --output-schema '{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"],"additionalProperties":false}' \
  'Summarize your previous answer.'
agent --state-dir "$HOME/agent-state" --close SESSION_ID
```

Put flags before the quoted prompt. Use `--` before a prompt that starts with a dash.
The final text or validated JSON goes to stdout. Stderr includes the session
ID, the session and run paths, and a continuation command for POSIX shells or
PowerShell. Paste that command with your next prompt to resume.
Each invocation restores the native conversation, workspace, exact model,
effort and execution policy. Set `--timeout` to bound the operation (default 20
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
After an abrupt exit, inspect the run records before closing the session. If
the turn owner died before checkpointing its outcome or native handle, close
seals the local record and reports that native release is unconfirmed.

### Execution policy

New sessions default to `--mode run --sandbox none --tools default`. They use
normal coding tools to read, edit, and run commands with the launching user's
access and without interactive tool approvals. Managed provider policies and
host permissions still apply.

| Flag | Values | Behavior |
| --- | --- | --- |
| `--mode` | `run`, `plan` | Run performs the requested work. Plan inspects the project and reports a plan with implementation tools restricted. |
| `--sandbox` | `none`, `read-only`, `workspace-write` | Sets the filesystem sandbox for a new session. Codex supports all three. The other adapters currently support `none`. |
| `--tools` | `default`, `read-only`, `none` | Use normal coding tools, inspection tools, or a text or structured response without tools. `none` is currently supported by Claude Code and Pi. |

Unsupported policy values return an error. A resume carries over the session's
mode, sandbox, and tools. Pass `--mode` on resume to change the mode on the
same native conversation. Plan mode further limits the saved tool selection.
Sessions recorded by earlier versions retain their native settings. The
previous provider-specific flags still work and are deprecated.

```sh
agent --provider pi --model diffusion/deepseek-4.1-flash --mode plan 'Plan the change.'
agent --resume SESSION_ID 'Refine the plan.'
agent --resume SESSION_ID --mode run 'Implement the plan.'
```

Set `--effort` when the provider accepts a separate reasoning level. When an
Antigravity model ID already includes the level, pass that exact ID by itself.
Use `agy models` for Antigravity IDs and a Diffusion Router ID for Pi. Pi uses
the model's reasoning defaults.

## Use the Go library

```sh
go get github.com/tylergannon/agent-harness
```

Each provider implements `harness.Adapter` and owns its native session,
cancellation, events, and result validation. Use `providers.New` for the
same `harness.ExecutionPolicy` as the CLI. `providers.Options{}` selects the
open defaults. Go callers choose their session checkpoint locations. The
module works independently of Gimbal.

```go
import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "time"

    "github.com/tylergannon/agent-harness"
    "github.com/tylergannon/agent-harness/providers"
)

func ask(ctx context.Context, provider, model, directory, prompt string) (text string, err error) {
    agent, err := providers.New(provider, providers.Options{
        Execution: harness.ExecutionPolicy{Mode: harness.ModePlan},
    })
    if err != nil { return "", err }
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

The original native constructors remain available to their Go callers.

| Provider | Native constructor and lifecycle |
| --- | --- |
| `codex` | Choose `ReadOnly`, `WorkspaceWrite`, or `FullAccess`. Starts or reuses the shared daemon and reconciles interrupted connections with native history. Closing a session archives its thread. |
| `claude` | Pass a native Claude permission mode, such as `"default"` or `"acceptEdits"`. The optional `TextOnly()` disables tools. Continues a native conversation across turns and supports forking. |
| `pi` | Set `pi.Config.Tools` to a tool allowlist. An empty slice disables tools and nil selects Pi's defaults. The shell tool runs with the process's filesystem access. Forks and restores retain tool restrictions. Configure `DIFFUSION_API_KEY` or provide `Config.APIKey`. |
| `agy` | Set `agy.Permissions.Mode`, `Sandbox`, and `SkipToolApproval` independently. Resumes the native conversation and steers by interrupting and continuing. The headless CLI does not support forking. |

The [Pi provenance note](third_party/pi/README.md) records the upstream commits used for the original Go port.

## Contribute

See [AGENTS.md](AGENTS.md) for the repository map, verification commands, and
release process. The [Agent Harness skill](.agents/skills/agent-harness/SKILL.md)
shows coding agents how to run and continue sessions.
