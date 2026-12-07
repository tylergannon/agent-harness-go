// Package sessionlock keeps a retained CLI session exclusively owned until
// the turn and any native process holding its lease finish.
package sessionlock

import (
	"context"
	"os"
)

type key struct{}

func WithLease(ctx context.Context, f *os.File) context.Context {
	return context.WithValue(ctx, key{}, f)
}
func lease(ctx context.Context) *os.File {
	f, _ := ctx.Value(key{}).(*os.File)
	return f
}
