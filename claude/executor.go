package claude

import (
	"context"
	"errors"

	claudeagent "github.com/tylergannon/claude-agent-sdk-go"

	"github.com/tylergannon/agent-harness/internal/checkpoint"
)

type savedSession struct {
	Mode                               *claudeagent.PermissionMode `json:",omitempty"`
	ID, Model, Effort, Workdir, Parent string
	Fresh                              bool
}

// SaveSession persists native continuation information for the agent executor.
func (a *adapter) SaveSession(_ context.Context, id, path string) error {
	s, err := a.session(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return checkpoint.Write(path, savedSession{&a.permissionMode, id, s.model, s.effort, s.workdir, s.parent, s.fresh})
}

// LoadSession rebuilds adapter routing without starting or replaying a turn.
func (a *adapter) LoadSession(_ context.Context, path string, closing bool) (string, error) {
	var saved savedSession
	if err := checkpoint.Read(path, &saved); err != nil {
		return "", err
	}
	if !closing && saved.Mode != nil && (*saved.Mode != a.permissionMode) {
		return "", errors.New("claude: session permissions differ from saved checkpoint")
	}
	a.mu.Lock()
	a.sessions[saved.ID] = &session{model: saved.Model, effort: saved.Effort, workdir: saved.Workdir, parent: saved.Parent, fresh: saved.Fresh}
	a.mu.Unlock()
	return saved.ID, nil
}
func (a *adapter) DetachSession(ctx context.Context, id string) error { return a.Close(ctx, id) }
