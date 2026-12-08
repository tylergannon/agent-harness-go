package agy

import (
	"context"
	"errors"

	"github.com/tylergannon/agent-harness"
	"github.com/tylergannon/agent-harness/internal/checkpoint"
)

type savedSession struct {
	Execution                                  *harness.ExecutionPolicy `json:",omitempty"`
	Permissions                                *Permissions             `json:",omitempty"`
	ID, Model, Effort, Workdir, ConversationID string
}

// SaveSession retains Antigravity's native conversation identity.
func (a *adapter) SaveSession(_ context.Context, id, path string) error {
	s, err := a.session(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return checkpoint.Write(path, savedSession{a.config.execution, &a.config.permissions, id, s.model, s.effort, s.workdir, s.conversationID})
}

// LoadSession rebuilds local routing without replaying a native prompt.
func (a *adapter) LoadSession(_ context.Context, path string, closing bool) (string, error) {
	var saved savedSession
	if err := checkpoint.Read(path, &saved); err != nil {
		return "", err
	}
	if !closing && (!harness.SameLimits(saved.Execution, a.config.execution) || (saved.Permissions != nil && *saved.Permissions != a.config.permissions)) {
		return "", errors.New("agy: session permissions differ from saved checkpoint")
	}
	a.mu.Lock()
	a.sessions[saved.ID] = &session{model: saved.Model, effort: saved.Effort, workdir: saved.Workdir, conversationID: saved.ConversationID}
	a.mu.Unlock()
	return saved.ID, nil
}
func (a *adapter) DetachSession(ctx context.Context, id string) error { return a.Close(ctx, id) }
