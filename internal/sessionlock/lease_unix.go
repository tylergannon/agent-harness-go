//go:build !windows

package sessionlock

import (
	"context"
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
)

func Acquire(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, errors.New("session has an active operation; wait for it to finish")
		}
		return nil, err
	}
	return f, nil
}
func Release(f *os.File) {
	_ = unix.Flock(int(f.Fd()), unix.LOCK_UN)
	_ = f.Close()
}
func Inherit(ctx context.Context, cmd *exec.Cmd) (func(), error) {
	if f := lease(ctx); f != nil {
		cmd.ExtraFiles = append(cmd.ExtraFiles, f)
	}
	return func() {}, nil
}
