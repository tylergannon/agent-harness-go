package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	context.AfterFunc(ctx, stop) // Restore default handling so a second signal can force exit.
	if err := command(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "agent:", err)
		os.Exit(1)
	}
}

func command(ctx context.Context, args []string, out, diag io.Writer) error {
	if len(args) == 0 || args[0] != "run-prompt" {
		fmt.Fprintln(diag, "Usage: agent run-prompt [flags] PROMPT | --resume SESSION PROMPT | --close SESSION")
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			return nil
		}
		return errors.New("expected run-prompt")
	}
	var opt options
	f := flag.NewFlagSet("agent run-prompt", flag.ContinueOnError)
	f.SetOutput(diag)
	f.Usage = func() {
		fmt.Fprintln(diag, "Usage: agent run-prompt --provider PROVIDER --model MODEL [flags] PROMPT")
		fmt.Fprintln(diag, "       agent run-prompt [--state-dir DIR] --resume SESSION [flags] PROMPT")
		fmt.Fprintln(diag, "       agent run-prompt [--state-dir DIR] --close SESSION")
		f.PrintDefaults()
	}
	f.StringVar(&opt.root, "state-dir", "", "retained state root (default AGENT_STATE_DIR, then ~/.agent)")
	f.StringVar(&opt.resume, "resume", "", "resume a retained session")
	f.StringVar(&opt.closeID, "close", "", "release an idle session, retaining its history")
	f.StringVar(&opt.workdir, "workdir", ".", "agent working directory")
	f.StringVar(&opt.provider, "provider", "", "native provider: codex, claude, pi, agy")
	f.StringVar(&opt.model, "model", "", "native model ID (required for new sessions)")
	f.StringVar(&opt.effort, "effort", "", "provider reasoning effort")
	f.DurationVar(&opt.timeout, "timeout", 20*time.Minute, "operation timeout")
	f.StringVar(&opt.schema, "output-schema", "", "JSON Schema for the answer")
	f.StringVar(&opt.policy.CodexSandbox, "codex-sandbox", "read-only", "read-only, workspace-write or danger-full-access")
	f.StringVar(&opt.policy.ClaudeMode, "claude-permission", "default", "native Claude permission mode")
	f.BoolVar(&opt.policy.ClaudeTextOnly, "claude-text-only", false, "disable Claude's tools")
	f.StringVar(&opt.policy.PiTools, "pi-tools", "none", "none, default or comma-separated tool names")
	f.StringVar(&opt.policy.AgyMode, "agy-mode", "", "native mode: plan, auto or accept-edits")
	f.BoolVar(&opt.policy.AgySandbox, "agy-sandbox", false, "enable Antigravity sandbox")
	f.BoolVar(&opt.policy.AgySkip, "agy-skip-tool-approval", false, "skip Antigravity tool approval")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	opt.set = map[string]bool{}
	f.Visit(func(v *flag.Flag) { opt.set[v.Name] = true })
	for _, n := range []string{"state-dir", "resume", "close", "provider", "model", "workdir"} {
		if opt.set[n] && strings.TrimSpace(f.Lookup(n).Value.String()) == "" {
			return fmt.Errorf("--%s requires a value", n)
		}
	}
	if opt.closeID != "" {
		for n := range opt.set {
			if n != "close" && n != "state-dir" && n != "timeout" {
				return fmt.Errorf("--close cannot be combined with --%s", n)
			}
		}
		if f.NArg() != 0 {
			return errors.New("--close takes no prompt")
		}
	} else {
		if f.NArg() != 1 || strings.TrimSpace(f.Arg(0)) == "" {
			return errors.New("run-prompt requires one nonblank PROMPT argument")
		}
		if opt.set["output-schema"] {
			document, err := jsonschema.UnmarshalJSON(strings.NewReader(opt.schema))
			if err != nil {
				return fmt.Errorf("--output-schema: %w", err)
			}
			c := jsonschema.NewCompiler()
			const url = "urn:agent:output-schema"
			if err = c.AddResource(url, document); err == nil {
				_, err = c.Compile(url)
			}
			if err != nil {
				return fmt.Errorf("--output-schema: %w", err)
			}
		}
	}
	if opt.timeout <= 0 {
		return errors.New("--timeout must be positive")
	}
	root := opt.root
	if root == "" {
		root = os.Getenv("AGENT_STATE_DIR")
	}
	opt.customRoot = root != ""
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		root = filepath.Join(home, ".agent")
	}
	var err error
	opt.root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, opt.timeout)
	defer cancel()
	return operate(ctx, opt, f.Arg(0), out, diag)
}

type options struct {
	root, resume, closeID, workdir, provider, model, effort, schema string
	timeout                                                         time.Duration
	policy                                                          permissions
	set                                                             map[string]bool
	customRoot                                                      bool
}
