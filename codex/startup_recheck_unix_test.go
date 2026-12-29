//go:build !windows

package codex

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStartupRecheckProcess(t *testing.T) {
	if os.Getenv("GIMBAL_TEST_RECHECK_CHILD") != "1" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := startDaemonLocked(ctx, os.Getenv("GIMBAL_TEST_STARTUP_SOCKET")); err != nil {
		t.Fatal(err)
	}
}

// A fake CLI records starts while real child processes race through the production lock and recheck.
func TestStartupRechecksUnderProcessLock(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AXOLOTL_CALLER", "claude")
	t.Setenv("AXOLOTL_SESSION", "unrelated-session")
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "synthetic-claude-session")
	t.Setenv("CODEX_THREAD_ID", "synthetic-codex-thread")
	t.Setenv("ANTIGRAVITY_AGENT", "1")
	script := `#!/bin/sh
test -z "${AXOLOTL_CALLER+x}${AXOLOTL_SESSION+x}${CLAUDECODE+x}${CLAUDE_CODE_SESSION_ID+x}${CODEX_THREAD_ID+x}${ANTIGRAVITY_AGENT+x}" || exit 1
if [ "$3" = version ]; then
  if [ ! -f "$TEST_STATE/ready" ]; then
    printf 'Error: failed to connect to %s\n\nCaused by:\n    No such file or directory (os error 2)\n' "$GIMBAL_TEST_STARTUP_SOCKET" >&2
    exit 1
  fi
  printf '{"status":"running","socketPath":"%s"}\n' "$GIMBAL_TEST_STARTUP_SOCKET"
elif [ "$3" = start ]; then
  printf 'start\n' >> "$TEST_STATE/starts"
  sleep 0.3
  touch "$TEST_STATE/ready"
else
  exit 1
fi
`
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	var children []*exec.Cmd
	for range 2 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestStartupRecheckProcess$")
		cmd.Env = append(os.Environ(), "GIMBAL_TEST_RECHECK_CHILD=1", "GIMBAL_TEST_STARTUP_SOCKET="+filepath.Join(dir, "daemon.sock"), "TEST_STATE="+dir, "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		children = append(children, cmd)
	}
	for _, cmd := range children {
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	starts, err := os.ReadFile(filepath.Join(dir, "starts"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(starts), "start\n"); got != 1 {
		t.Fatalf("daemon starts = %d, want 1", got)
	}
}
