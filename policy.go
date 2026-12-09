package harness

import (
	"errors"
	"fmt"
)

// ExecutionPolicy controls agent capabilities. The zero value permits normal
// coding tools, runs without a harness sandbox, and requires no approval.
// Plan mode narrows the selected tools to inspection for the duration of a turn.
type ExecutionPolicy struct {
	Mode    Mode
	Sandbox Sandbox
	Tools   Tools
}

type Mode string

const (
	ModeRun  Mode = "run"
	ModePlan Mode = "plan"
)

type Sandbox string

const (
	SandboxNone           Sandbox = "none"
	SandboxReadOnly       Sandbox = "read-only"
	SandboxWorkspaceWrite Sandbox = "workspace-write"
)

type Tools string

const (
	ToolsDefault  Tools = "default"
	ToolsReadOnly Tools = "read-only"
	ToolsNone     Tools = "none"
)

// ErrUnsupportedPolicy means the adapter cannot enforce the requested policy.
var ErrUnsupportedPolicy = errors.New("unsupported execution policy")

// Resolve fills defaults and validates the provider-independent values.
func (p ExecutionPolicy) Resolve() (ExecutionPolicy, error) {
	switch p.Mode {
	case "":
		p.Mode = ModeRun
	case ModeRun, ModePlan:
	default:
		return p, fmt.Errorf("invalid mode %q (expected run or plan)", p.Mode)
	}
	switch p.Sandbox {
	case "":
		p.Sandbox = SandboxNone
	case SandboxNone, SandboxReadOnly, SandboxWorkspaceWrite:
	default:
		return p, fmt.Errorf("invalid sandbox %q (expected none, read-only, or workspace-write)", p.Sandbox)
	}
	switch p.Tools {
	case "":
		p.Tools = ToolsDefault
	case ToolsDefault, ToolsReadOnly, ToolsNone:
	default:
		return p, fmt.Errorf("invalid tools %q (expected default, read-only, or none)", p.Tools)
	}
	return p, nil
}

// EffectiveTools applies the plan-mode ceiling to the requested tool set.
func (p ExecutionPolicy) EffectiveTools() Tools {
	if p.Mode == ModePlan && p.Tools != ToolsNone {
		return ToolsReadOnly
	}
	return p.Tools
}

// Limits is the portion of the policy held fixed across session continuations.
func (p ExecutionPolicy) Limits() ExecutionPolicy {
	p.Mode = ""
	return p
}

// SameLimits checks whether two native checkpoints use the same base policy.
// A nil policy denotes a session created using a provider's original settings.
func SameLimits(saved, current *ExecutionPolicy) bool {
	if saved == nil || current == nil {
		return saved == current
	}
	return saved.Limits() == current.Limits()
}
