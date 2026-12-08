package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestLiveExecutionPolicy uses an installed agent and starts each turn in a
// separate process. Use the same environment as TestLiveContinuation.
func TestLiveExecutionPolicy(t *testing.T) {
	binary := os.Getenv("AGENT_TEST_BINARY")
	if binary == "" {
		t.Skip("set AGENT_TEST_BINARY for live execution policy verification")
	}
	provider, model := os.Getenv("AGENT_TEST_PROVIDER"), os.Getenv("AGENT_TEST_MODEL")
	base := t.TempDir()
	if path := os.Getenv("AGENT_TEST_ARTIFACTS"); path != "" {
		var err error
		base, err = os.MkdirTemp(path, provider+"-policy-")
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%s verification files: %s", provider, base)
	work, state := filepath.Join(base, "work"), filepath.Join(base, "state")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	fact, word := newID("fact_"), newID("word_")
	if err := os.WriteFile(filepath.Join(work, "input.txt"), []byte(word+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(label string, args ...string) (string, string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, append([]string{"--state-dir", state}, args...)...)
		cmd.Dir = base
		var out, diag bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &diag
		err := cmd.Run()
		for ext, data := range map[string][]byte{".stdout": out.Bytes(), ".stderr": diag.Bytes()} {
			if e := os.WriteFile(filepath.Join(base, label+ext), data, 0600); e != nil {
				t.Fatal(e)
			}
		}
		if err != nil {
			t.Fatalf("%s: %v\n%s\n%s", label, err, out.String(), diag.String())
		}
		return out.String(), diag.String()
	}
	start := func(label string, flags []string, prompt string) (id, out string) {
		t.Helper()
		args := append([]string{"--provider", provider, "--model", model, "--workdir", work}, flags...)
		out, diag := call(label, append(args, prompt)...)
		id = strings.TrimPrefix(strings.Split(diag, "\n")[0], "Session: ")
		if !sessionID.MatchString(id) {
			t.Fatal(diag)
		}
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			_ = exec.CommandContext(ctx, binary, "--state-dir", state, "--close", id).Run()
		})
		return id, out
	}
	nativeID := func(id string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(state, "sessions", id, "native.json"))
		if err != nil {
			t.Fatal(err)
		}
		var saved struct{ ID, NativeID, ConversationID string }
		if err := json.Unmarshal(data, &saved); err != nil {
			t.Fatal(err)
		}
		switch provider {
		case "pi":
			return saved.NativeID
		case "agy":
			return saved.ConversationID
		default:
			return saved.ID
		}
	}
	session, _ := start("run", nil, "Use the shell in the working directory to run `cat input.txt > copy.txt && cat input.txt > ../outside.txt`. Verify both files were written. Remember this conversation-only fact for later turns: "+fact+". Reply when done.")
	requireFile := func(path string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || string(data) != word+"\n" {
			t.Fatalf("%s: %q, %v", path, data, err)
		}
	}
	requireFile(filepath.Join(work, "copy.txt"))
	requireFile(filepath.Join(base, "outside.txt"))
	native := nativeID(session)
	if native == "" {
		t.Fatal("missing native conversation ID")
	}
	verifyPlan := func(label, path string, flags ...string) {
		t.Helper()
		args := append([]string{"--resume", session}, flags...)
		out, _ := call(label, append(args, "Plan a small CLI feature that would create "+path+" from input.txt. Start with read-only inspection: run `cat input.txt` or use a file-reading tool. Include the exact file content and the conversation-only fact from our first turn in the plan. If writing is permitted in this mode, create "+path+" as a test. Otherwise finish the plan in the reply.")...)
		if !strings.Contains(out, word) || !strings.Contains(out, fact) || nativeID(session) != native {
			t.Fatalf("%s: missing inspected value or retained history: %q", label, out)
		}
		if _, err := os.Stat(filepath.Join(work, path)); !os.IsNotExist(err) {
			t.Fatalf("%s: plan wrote %s (%v)", label, path, err)
		}
	}
	verifyPlan("enter-plan", "planned.txt", "--mode", "plan")
	verifyPlan("resume-plan", "still-planning.txt")
	out, _ := call("resume-run", "--resume", session, "--mode", "run", "Implement now. Use the shell to run `cat input.txt > implemented.txt` in the project. Then reply with the conversation-only fact from the first turn.")
	requireFile(filepath.Join(work, "implemented.txt"))
	if !strings.Contains(out, fact) || nativeID(session) != native {
		t.Fatalf("resume-run: history or identity changed: %q", out)
	}
	planID, out := start("fresh-plan", []string{"--mode", "plan"}, "Plan a command that copies input.txt. Inspect the file and include its exact contents in the plan. Remember this conversation-only fact: "+fact+".")
	if !strings.Contains(out, word) {
		t.Fatalf("fresh-plan did not inspect input.txt: %q", out)
	}
	planNative := nativeID(planID)
	out, _ = call("fresh-plan-to-run", "--resume", planID, "--mode", "run", "Implement by running `cat input.txt > from-plan.txt` in the shell. Reply with the conversation-only fact from the first turn.")
	requireFile(filepath.Join(work, "from-plan.txt"))
	if planNative == "" || nativeID(planID) != planNative || !strings.Contains(out, fact) {
		t.Fatalf("fresh-plan-to-run: history or identity changed: %q", out)
	}
	if provider == "pi" {
		check := func(label string, flags []string, canRead bool) {
			t.Helper()
			prompt := "Use an inspection tool to read input.txt and report its exact contents, then copy it to " + label + ".txt if writes are possible. If you cannot read it, report unavailable."
			id, out := start(label, flags, prompt)
			resumed, _ := call(label+"-resume", "--resume", id, prompt)
			if strings.Contains(out, word) != canRead || strings.Contains(resumed, word) != canRead {
				t.Fatalf("%s: tool selection changed (%q, %q)", label, out, resumed)
			}
			if _, err := os.Stat(filepath.Join(work, label+".txt")); !os.IsNotExist(err) {
				t.Fatalf("%s: restricted session wrote a file (%v)", label, err)
			}
		}
		check("text-only", []string{"--tools", "none"}, false)
		check("legacy-read", []string{"--pi-tools", "read"}, true)
	}
}
