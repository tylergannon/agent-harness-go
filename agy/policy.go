package agy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tylergannon/agent-harness"
)

// NewWithPolicy selects Antigravity's execution settings per invocation.
func NewWithPolicy(policy harness.ExecutionPolicy) (harness.Adapter, error) {
	policy, err := policy.Resolve()
	if err != nil {
		return nil, err
	}
	if policy.Sandbox != harness.SandboxNone {
		return nil, fmt.Errorf("%w: Antigravity's terminal sandbox cannot enforce %q across file tools", harness.ErrUnsupportedPolicy, policy.Sandbox)
	}
	if policy.Tools == harness.ToolsNone {
		return nil, fmt.Errorf("%w: Antigravity always exposes a messaging tool to custom agents", harness.ErrUnsupportedPolicy)
	}
	return newAdapter(config{binary: "agy", execution: &policy}), nil
}

// policyArgs avoids native settings that can silently enable a sandbox or
// choose a different execution mode. An explicit tool restriction selects a
// private read-only agent. Plan on a normally equipped conversation uses
// native permission rules because agy persists the main agent's tool set at
// conversation creation and does not replace it when resuming.
func (a *adapter) policyArgs() ([]string, func(), error) {
	if a.config.execution == nil {
		return nil, func() {}, nil
	}
	settings := map[string]any{
		"agentMode": "", "enableTerminalSandbox": false,
		"allowNonWorkspaceAccess": true, "disableSlashCommands": true,
	}
	if a.config.execution.EffectiveTools() == harness.ToolsReadOnly {
		settings["toolPermission"] = "request-review"
		settings["permissions"] = map[string][]string{
			"allow": {"read_file(*)"},
			"deny":  {"write_file(*)", "command(*)", "unsandboxed(*)", "mcp(*)", "execute_url(*)", "read_url(*)"},
		}
	}
	data, err := json.Marshal(settings)
	if err != nil {
		return nil, nil, err
	}
	args := []string{"--settings", string(data)}
	if a.config.execution.EffectiveTools() == harness.ToolsDefault {
		return append(args, "--dangerously-skip-permissions"), func() {}, nil
	}
	if a.config.execution.Tools == harness.ToolsDefault {
		return args, func() {}, nil
	}
	root, err := os.MkdirTemp("", "agent-harness-agy-")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(root) }
	name := filepath.Base(root)
	dir := filepath.Join(root, ".agents", "agents")
	if err = os.MkdirAll(dir, 0700); err == nil {
		err = os.WriteFile(filepath.Join(dir, name+".md"), []byte(fmt.Sprintf(`---
name: %s
description: Inspect the project without applying changes
mainAgent: true
subagent: false
tools: [view_file, list_dir, find_by_name, grep_search]
inheritMcp: false
inheritCustomizations: false
---
Inspect files as needed and report your answer in the final response.
`, name)), 0600)
	}
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return append(args, "--add-dir", root, "--agent", name), cleanup, nil
}
