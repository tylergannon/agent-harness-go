// Package providers constructs the native adapters with a common policy.
package providers

import (
	"fmt"

	"github.com/tylergannon/agent-harness"
	"github.com/tylergannon/agent-harness/agy"
	"github.com/tylergannon/agent-harness/claude"
	"github.com/tylergannon/agent-harness/codex"
	"github.com/tylergannon/agent-harness/pi"
)

// Options applies the execution policy to every session on the adapter.
type Options struct {
	Execution harness.ExecutionPolicy
	// SessionDir is a caller-owned directory for retained native files.
	SessionDir string
}

// New constructs an adapter without starting a native session.
func New(provider string, options Options) (harness.Adapter, error) {
	switch provider {
	case "codex":
		return codex.NewWithPolicy(options.Execution)
	case "claude":
		return claude.NewWithPolicy(options.Execution)
	case "pi":
		return pi.NewWithPolicy(options.Execution, pi.Config{SessionDir: options.SessionDir})
	case "agy":
		return agy.NewWithPolicy(options.Execution)
	default:
		return nil, fmt.Errorf("choose --provider codex, claude, pi or agy (got %q)", provider)
	}
}
