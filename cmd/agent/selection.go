package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/tylergannon/agent-harness/modelcatalog"
)

type explanation struct {
	Provider     string `json:"provider"`
	Transport    string `json:"transport"`
	Model        string `json:"model"`
	Effort       string `json:"effort"`
	Source       string `json:"source"`
	EffortSource string `json:"effortSource,omitempty"`
	Role         string `json:"role,omitempty"`
	Caller       string `json:"caller,omitempty"`
	Mode         string `json:"mode,omitempty"`
}

func detectCaller(getenv func(string) string) string {
	switch caller := getenv("AGENT_CALLER"); caller {
	case "claude", "codex", "agy", "pi", "shell":
		return caller
	}
	claude := getenv("CLAUDECODE") != "" || getenv("CLAUDE_CODE_SESSION_ID") != ""
	codex := getenv("CODEX_THREAD_ID") != ""
	switch {
	case claude && codex:
		return "conflicting-markers"
	case claude:
		return "claude"
	case codex:
		return "codex"
	default:
		return "shell"
	}
}

func freshSelection(o options) (session, explanation, error) {
	cfg, err := readUserConfig()
	if err != nil {
		return session{}, explanation{}, err
	}
	return resolveSelection(o, cfg, detectCaller(os.Getenv))
}

func resolveSelection(o options, cfg userConfig, caller string) (session, explanation, error) {
	var s session
	e := explanation{Role: o.role, Caller: caller}
	provider, name := o.provider, o.model
	if o.provider != "" && !validProvider(provider) {
		return s, e, fmt.Errorf("choose --provider codex, codex-app-server, claude, pi or agy (got %q)", provider)
	}
	var role roleConfig
	if o.role != "" {
		var ok bool
		role, ok = cfg.Roles[o.role]
		if !ok {
			return s, e, configSettingError("roles", o.role)
		}
	}
	switch {
	case name != "":
		e.Source = "--model"
	case role.Model != "":
		name, e.Source = role.Model, fmt.Sprintf("roles[%q].model", o.role)
	case provider != "":
		name, e.Source = cfg.Providers[provider], fmt.Sprintf("providers[%q]", provider)
		if name == "" {
			return s, e, configSettingError("providers", provider)
		}
	case cfg.Callers[caller] != "":
		name, e.Source = cfg.Callers[caller], fmt.Sprintf("callers[%q]", caller)
	case cfg.Default != "":
		name, e.Source = cfg.Default, "default"
	default:
		return s, e, errors.New("no configured default model; run agent --create-config and set default, or pass --model")
	}

	m, err := modelcatalog.Resolve(name, provider, cfg.Aliases)
	if err != nil {
		return s, e, selectionError(e.Source, err)
	}
	e.Effort = o.effort
	if o.set["effort"] {
		e.EffortSource = "--effort"
	} else if role.Effort != "" {
		e.Effort, e.EffortSource = role.Effort, fmt.Sprintf("roles[%q].effort", o.role)
	}
	s = session{Provider: m.Provider, Model: m.ID, Effort: e.Effort, Policy: o.policy}
	if err := s.configureFresh(o); err != nil {
		return s, e, err
	}
	if err := s.validateEffort(); err != nil {
		return s, e, selectionError(e.EffortSource, err)
	}
	e.Provider, e.Transport, e.Model, e.Mode = s.Provider, s.Transport, s.Model, s.Mode
	return s, e, nil
}

func selectionError(field string, err error) error {
	if field == "" || strings.HasPrefix(field, "--") {
		return err
	}
	path, _ := configPath()
	return fmt.Errorf("%s: %s: %w", path, field, err)
}

func configSettingError(field, key string) error {
	path, _ := configPath()
	return fmt.Errorf("%s: missing %s[%q]; run agent --create-config if the file is missing, or set the entry", path, field, key)
}
