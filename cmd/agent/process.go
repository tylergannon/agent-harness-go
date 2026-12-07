package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// The foreground process owns the only writer of this pipe. Its exit (even
// SIGKILL) wakes the process holding the session lock, which cancels the
// native turn and saves its checkpoint before releasing that lock.
func foreground(ctx context.Context, args []string) error {
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return err
	}
	defer writer.Close()
	cmd := exec.Command(binary, append([]string{"_run-prompt"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = reader, os.Stdout, os.Stderr
	err = cmd.Start()
	_ = reader.Close()
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = writer.Close() })
	defer stop()
	err = cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		// The turn process already printed the diagnostic.
		return exit
	}
	return err
}

func runProcess(ctx context.Context) error {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "run-prompt":
			return foreground(ctx, args[1:])
		case "_run-prompt":
			turnCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			go func() {
				_, _ = io.Copy(io.Discard, os.Stdin)
				cancel()
			}()
			return command(turnCtx, append([]string{"run-prompt"}, args[1:]...), os.Stdout, os.Stderr)
		}
	}
	return command(ctx, args, os.Stdout, os.Stderr)
}

func reportError(err error) {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		fmt.Fprintln(os.Stderr, "agent:", err)
	}
}
