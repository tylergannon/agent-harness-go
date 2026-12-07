package sessionlock

import (
	"context"
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"syscall"
)

func Acquire(path string) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	// Deny sharing. The reservation lasts through the last inherited handle,
	// including if the process that originally opened it is terminated.
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return nil, errors.New("session has an active operation; wait for it to finish")
	}
	if err != nil {
		return nil, &os.PathError{Op: "open session lock", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}
func Release(f *os.File) { _ = f.Close() }
func Inherit(ctx context.Context, cmd *exec.Cmd) (func(), error) {
	f := lease(ctx)
	if f == nil {
		return func() {}, nil
	}
	p := windows.CurrentProcess()
	var h windows.Handle
	if err := windows.DuplicateHandle(p, windows.Handle(f.Fd()), p, &h, 0, true, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return nil, err
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.AdditionalInheritedHandles = append(cmd.SysProcAttr.AdditionalInheritedHandles, syscall.Handle(h))
	return func() { _ = windows.CloseHandle(h) }, nil
}
