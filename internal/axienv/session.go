// Package axienv scopes Axolotl identity to one native provider session.
package axienv

import (
	"context"
	"slices"
)

type sessionKey struct{}

func WithSession(ctx context.Context, session string) context.Context {
	return context.WithValue(ctx, sessionKey{}, session)
}

func Session(ctx context.Context) string {
	session, _ := ctx.Value(sessionKey{}).(string)
	return session
}

// Append overlays the identity on a subprocess environment without changing
// the caller's slice or the process environment.
func Append(ctx context.Context, env []string, caller string) []string {
	if session := Session(ctx); session != "" {
		return slices.Concat(env, []string{"AXOLOTL_CALLER=" + caller, "AXOLOTL_SESSION=" + session})
	}
	return env
}
