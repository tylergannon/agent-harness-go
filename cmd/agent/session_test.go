package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A controlled agy subprocess exercises the CLI with its real adapter and
// native wire protocol, without requiring network access or credentials.
func TestRetainedTurnLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fixture executable")
	}
	bin := t.TempDir()
	fixture := `#!/bin/sh
set -eu
conversation=
prompt=
while [ "$#" -gt 0 ]; do
 case "$1" in
 --conversation) conversation=$2; shift;;
 -p) prompt=$2; shift;;
 esac
 shift
done
if [ "$prompt" = first ]; then test -z "$conversation"; else test "$conversation" = native-42; fi
printf '%s\n' '{"event":"init","conversation_id":"native-42"}'
if [ "$prompt" = wait ]; then
 touch "$READY_FILE"
 exec sleep 60
fi
printf '%s\n' '{"event":"result","result":{"conversation_id":"native-42","status":"SUCCESS","response":"hello","structured_output":{"fact":"hello"}}}'
`
	if err := os.WriteFile(filepath.Join(bin, "agy"), []byte(fixture), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	root := t.TempDir()
	work := t.TempDir()
	t.Setenv("AGENT_STATE_DIR", root)
	ready := filepath.Join(t.TempDir(), "ready")
	t.Setenv("READY_FILE", ready)
	call := func(ctx context.Context, args ...string) (string, string, error) {
		var out, diag bytes.Buffer
		err := command(ctx, append([]string{"run-prompt"}, args...), &out, &diag)
		return out.String(), diag.String(), err
	}
	ctx := t.Context()
	first, diag, err := call(ctx, "--provider", "agy", "--model", "gemini-4-carbon-low", "--workdir", work, "--agy-sandbox", "first")
	if err != nil || first != "hello\n" {
		t.Fatalf("first %q: %v %s", first, err, diag)
	}
	id := strings.TrimPrefix(strings.Split(diag, "\n")[0], "Session: ")
	if !sessionID.MatchString(id) || !strings.Contains(diag, "--state-dir "+quoteArg(root)) {
		t.Fatal(diag)
	}
	sessionFile := filepath.Join(root, "sessions", id, "session.json")
	var saved session
	raw, err := os.ReadFile(sessionFile)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Model != "gemini-4-carbon-low" || saved.Provider != "agy" || !saved.Policy.AgySandbox || saved.PendingRun != "" {
		t.Fatalf("%+v", saved)
	}
	t.Setenv("AGENT_STATE_DIR", t.TempDir())
	for _, flags := range [][]string{{"--model", "other"}, {"--workdir", bin}, {"--effort", "high"}, {"--agy-sandbox=false"}, {"--provider", "pi"}} {
		args := append([]string{"--state-dir", root, "--resume", id}, flags...)
		if _, _, err = call(ctx, append(args, "second")...); err == nil {
			t.Fatal(flags)
		}
	}
	schema := `{"type":"object","properties":{"fact":{"const":"hello"}},"required":["fact"]}`
	out, _, err := call(ctx, "--state-dir", root, "--resume", id, "--output-schema", schema, "second")
	if err != nil || strings.TrimSpace(out) != `{"fact":"hello"}` {
		t.Fatalf("structured %q: %v", out, err)
	}
	out, _, err = call(ctx, "--state-dir", root, "--resume", id, "--output-schema", `{"type":"integer"}`, "bad")
	if err == nil || out != "" {
		t.Fatalf("invalid answer %q: %v", out, err)
	}
	active, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, _, e := call(active, "--state-dir", root, "--resume", id, "wait"); done <- e }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, e := os.Stat(ready); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fixture did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, args := range [][]string{{"--close", id}, {"--resume", id, "busy"}} {
		_, _, e := call(ctx, append([]string{"--state-dir", root}, args...)...)
		if e == nil || !strings.Contains(e.Error(), "active operation") {
			t.Fatalf("busy: %v", e)
		}
	}
	cancel()
	select {
	case err = <-done:
		if err == nil {
			t.Fatal("cancel succeeded")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel did not stop turn")
	}
	for range 2 {
		out, _, err = call(ctx, "--state-dir", root, "--close", id)
		if err != nil || out != "" {
			t.Fatalf("close: %v", err)
		}
	}
	out, _, err = call(ctx, "--state-dir", root, "--resume", id, "again")
	if err == nil || !strings.Contains(err.Error(), "closed") || out != "" {
		t.Fatal(err)
	}
}

func TestStateRootAndInvalidFlags(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AGENT_STATE_DIR", "")
	id := newID("session_")
	var diag, out bytes.Buffer
	err := command(t.Context(), []string{"run-prompt", "--close", id}, &out, &diag)
	if err == nil || !strings.Contains(err.Error(), filepath.Join(home, ".agent", "sessions", id)) {
		t.Fatalf("default root: %v", err)
	}
	for _, args := range [][]string{{"--resume", "../escape", "x"}, {"--close", id, "oops"}, {"--resume", "", "x"}, {"--provider", "pi", "--model", "x", "--effort", "low", "x"}, {"--provider", "codex", "--model", "x", "--pi-tools", "none", "x"}, {"--provider", "codex", "--model", "x", "--output-schema", "[]", "x"}, {"--provider", "agy", "--model", "gemini-4-neon-xhigh", "--effort", "low", "x"}} {
		if err := command(t.Context(), append([]string{"run-prompt"}, args...), &out, &diag); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".agent")); !os.IsNotExist(err) {
		t.Fatalf("invalid flags created state: %v", err)
	}
}
