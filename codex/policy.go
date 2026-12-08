package codex

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tylergannon/agent-harness"
)

// NewWithPolicy uses the common execution policy on the shared app-server.
func NewWithPolicy(policy harness.ExecutionPolicy) (harness.Adapter, error) {
	policy, err := policy.Resolve()
	if err != nil {
		return nil, err
	}
	if policy.Tools == harness.ToolsNone {
		return nil, fmt.Errorf("%w: the Codex app-server does not expose a tool-free thread", harness.ErrUnsupportedPolicy)
	}
	sandbox := FullAccess
	switch policy.Sandbox {
	case harness.SandboxReadOnly:
		sandbox = ReadOnly
	case harness.SandboxWorkspaceWrite:
		sandbox = WorkspaceWrite
	}
	a := New(sandbox).(*adapter)
	a.execution = &policy
	return a, nil
}

func (a *adapter) turnSandbox() Sandbox {
	if a.execution != nil && a.execution.EffectiveTools() == harness.ToolsReadOnly {
		return ReadOnly
	}
	return a.sandbox
}

func (a *adapter) turnSandboxPolicy(workdir string) map[string]any {
	sandbox := a.turnSandbox()
	policy := sandbox.policy(workdir)
	if a.execution != nil && sandbox == WorkspaceWrite {
		policy["excludeSlashTmp"] = true
		policy["excludeTmpdirEnvVar"] = true
	}
	return policy
}

// Keep the native tool inventory stable across run/plan transitions. The
// daemon can keep the thread loaded between clients, so applying a new config
// only when resuming would leave the old tools usable in plan mode.
func (a *adapter) setCodingConfig(ctx context.Context, conn *connection, params map[string]any) error {
	if a.execution == nil {
		return nil
	}
	config := map[string]any{
		"features.hooks":                        false,
		"features.apps":                         false,
		"features.browser_use":                  false,
		"features.browser_use_external":         false,
		"features.in_app_browser":               false,
		"features.image_generation":             false,
		"features.multi_agent":                  false,
		"features.multi_agent_v2":               false,
		"features.shell_tool":                   true,
		"features.skill_mcp_dependency_install": false,
		"web_search":                            "disabled",
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	data, err := conn.call(ctx, "config/read", map[string]any{"cwd": params["cwd"]})
	if err != nil {
		return fmt.Errorf("codex: read coding configuration: %w", err)
	}
	var effective struct {
		Config struct {
			MCPServers map[string]json.RawMessage `json:"mcp_servers"`
			Plugins    map[string]json.RawMessage `json:"plugins"`
		} `json:"config"`
	}
	if err := json.Unmarshal(data, &effective); err != nil {
		return fmt.Errorf("codex: decode coding configuration: %w", err)
	}
	for server := range effective.Config.MCPServers {
		config["mcp_servers."+server+".enabled"] = false
	}
	for plugin := range effective.Config.Plugins {
		config["plugins."+plugin+".enabled"] = false
	}
	params["config"] = config
	return nil
}

func (a *adapter) setCollaborationMode(params map[string]any, s *session) {
	if a.execution == nil {
		return
	}
	mode := "default"
	if a.execution.Mode == harness.ModePlan {
		mode = "plan"
	}
	settings := map[string]any{"model": s.model, "developer_instructions": nil}
	if s.effort != "" {
		settings["reasoning_effort"] = s.effort
	}
	params["collaborationMode"] = map[string]any{"mode": mode, "settings": settings}
}
