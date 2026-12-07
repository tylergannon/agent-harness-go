//go:build !windows

package sessionlock

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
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

// ProtectChildren is used only in the single-session CLI worker. Native
// launchers (including the Claude SDK) pass this open file description
// through exec. F_DUPFD allocates a descriptor without FD_CLOEXEC and
// keeps it out of the launcher's stdio range.
func ProtectChildren(lock *os.File) (func(), error) {
	fd, err := unix.FcntlInt(lock.Fd(), unix.F_DUPFD, 16)
	if err != nil {
		return nil, err
	}
	return func() { _ = unix.Close(fd) }, nil
}
