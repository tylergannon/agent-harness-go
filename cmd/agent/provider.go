package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	harness "github.com/tylergannon/agent-harness"
	"github.com/tylergannon/agent-harness/agy"
	"github.com/tylergannon/agent-harness/claude"
	"github.com/tylergannon/agent-harness/codex"
	"github.com/tylergannon/agent-harness/internal/codexexec"
	pitools "github.com/tylergannon/agent-harness/internal/pi/session"
	"github.com/tylergannon/agent-harness/pi"
	claudeagent "github.com/tylergannon/claude-agent-sdk-go"
)

type retainedAdapter interface {
	harness.Adapter
	SaveSession(context.Context, string, string) error
	LoadSession(context.Context, string, bool) (string, error)
	DetachSession(context.Context, string) error
}

type permissions struct {
	CodexSandbox, ClaudeMode, PiTools, AgyMode string
	ClaudeTextOnly, AgySandbox, AgySkip        bool
}

func (s session) adapter(dir, mode string) (retainedAdapter, error) {
	p := s.Policy
	var a harness.Adapter
	transport := s.Transport
	if transport == "" {
		transport = s.Provider
	}
	if mode != "" && transport != "codex-exec" {
		return nil, fmt.Errorf("common execution mode is pending qualification for %s", s.Provider)
	}
	switch transport {
	case "codex-exec":
		return codexexec.New(mode == modePlan, s.HarnessArgs), nil
	case "codex", "codex-app-server":
		modes := map[string]codex.Sandbox{"read-only": codex.ReadOnly, "workspace-write": codex.WorkspaceWrite, "danger-full-access": codex.FullAccess}
		mode, ok := modes[p.CodexSandbox]
		if !ok {
			return nil, fmt.Errorf("unknown Codex sandbox %q", p.CodexSandbox)
		}
		a = codex.New(mode)
	case "claude":
		if !slices.Contains([]string{"default", "acceptEdits", "plan", "bypassPermissions", "dontAsk", "auto"}, p.ClaudeMode) {
			return nil, fmt.Errorf("unknown Claude permission mode %q", p.ClaudeMode)
		}
		var opts []claude.Option
		if p.ClaudeTextOnly {
			opts = append(opts, claude.TextOnly())
		}
		a = claude.New(claudeagent.PermissionMode(p.ClaudeMode), opts...)
	case "pi":
		if s.Effort != "" {
			return nil, errors.New("Pi does not support --effort")
		}
		var names []string
		switch p.PiTools {
		case "default":
		case "none":
			names = []string{}
		default:
			names = strings.Split(p.PiTools, ",")
			for _, name := range names {
				if !pitools.AllToolNames[pitools.ToolName(name)] {
					return nil, fmt.Errorf("unknown Pi tool %q", name)
				}
			}
		}
		a = pi.New(pi.Config{Tools: names, SessionDir: dir})
	case "agy":
		// Fully qualified Antigravity IDs select their own effort.
		if i := strings.LastIndex(s.Model, "-"); s.Effort != "" && i >= 0 {
			suffix := s.Model[i+1:]
			if slices.Contains([]string{"low", "medium", "high", "xhigh", "max"}, suffix) && suffix != s.Effort {
				return nil, fmt.Errorf("--effort %s conflicts with model %s", s.Effort, s.Model)
			}
		}
		if !slices.Contains([]string{"", "plan", "auto", "accept-edits"}, p.AgyMode) {
			return nil, fmt.Errorf("unknown Antigravity mode %q", p.AgyMode)
		}
		a = agy.New(agy.Permissions{Mode: p.AgyMode, Sandbox: p.AgySandbox, SkipToolApproval: p.AgySkip})
	default:
		return nil, fmt.Errorf("choose --provider codex, claude, pi or agy (got %q)", s.Provider)
	}
	return a.(retainedAdapter), nil
}
