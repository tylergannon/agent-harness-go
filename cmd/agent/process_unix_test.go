//go:build unix

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestForegroundDeathCancelsNativeProcessBeforeClose(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "agent")
	if log, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, log)
	}
	fixture := `#!/bin/sh
echo '{"event":"init","conversation_id":"orphan-test"}'
echo $$ > "$NATIVE_PID"
exec sleep 60
`
	if err := os.WriteFile(filepath.Join(root, "agy"), []byte(fixture), 0700); err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(root, "pid")
	t.Setenv("NATIVE_PID", pidFile)
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	state := filepath.Join(root, "retained")
	t.Setenv("AGENT_STATE_DIR", state)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "run-prompt", "--provider", "agy", "--model", "fixture", "wait")
	var diag bytes.Buffer
	cmd.Stderr = &diag
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	var nativePID int
	for nativePID == 0 {
		raw, _ := os.ReadFile(pidFile)
		nativePID, _ = strconv.Atoi(strings.TrimSpace(string(raw)))
		if ctx.Err() != nil {
			t.Fatal("native process did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if err := syscall.Kill(nativePID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("native process %d survived foreground SIGKILL: %v", nativePID, err)
	}
	id := strings.TrimPrefix(strings.Split(diag.String(), "\n")[0], "Session: ")
	if !sessionID.MatchString(id) {
		t.Fatal(diag.String())
	}
	if !strings.Contains(diag.String(), "start a new session") {
		t.Fatalf("missing interrupted first-turn instruction: %s", &diag)
	}
	if log, err := exec.CommandContext(ctx, bin, "run-prompt", "--close", id).CombinedOutput(); err != nil {
		t.Fatalf("close: %v %s", err, log)
	}
}
