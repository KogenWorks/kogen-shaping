package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
)

func TestAntigravityExecutor(t *testing.T) {
	// Describe may invoke agy --version. No installed model client is needed.
	t.Setenv("PATH", t.TempDir())
	x, err := externalExecutor(project.Role{Executor: project.ExecutorAntigravity})
	if err != nil {
		t.Fatal(err)
	}
	desc := x.Describe()
	if desc.Name != executor.Antigravity {
		t.Fatalf("selected %q", desc.Name)
	}
	if err := desc.ValidateRole(executor.RoleShape); err != nil {
		t.Fatal(err)
	}
	if _, err := externalExecutor(project.Role{Executor: "unknown"}); err == nil {
		t.Fatal("unknown executor fell back")
	}
}

func TestExternalBudgetCountsEachRoundOnce(t *testing.T) {
	// The two helpers have different sessions but the same round number.
	const events = `{"event":"provider_call","role":"shape"}
{"event":"executor_round_started","session_id":"claude","round":1}
{"event":"executor_round","executor":"claude-code","session_id":"claude","round":1}
{"event":"executor_round_started","executor":"claude-code","session_id":"claude-helper","round":1}
{"event":"executor_round","executor":"claude-code","session_id":"claude-helper","round":1}
{"event":"executor_round","executor":"antigravity","session":"executor-shape","round":1}
{"event":"executor_round","executor":"antigravity","session":"executor-decision-1","round":1}
{"event":"executor_round","executor":"antigravity","session":"executor-literal-1","round":1}
{"event":"executor_round_failed","executor":"antigravity","session_id":"review"}
{"event":"executor_round","executor":"antigravity","session":"executor-contract-review-1","round":1,"ending":"failed"}
{"event":"executor_round","executor":"antigravity","session":"executor-shape","round":2}
`
	path := filepath.Join(t.TempDir(), "events.ndjson")
	if err := os.WriteFile(path, []byte(events), 0600); err != nil {
		t.Fatal(err)
	}
	if got := parseEvents(path).calls; got != 8 {
		t.Fatalf("got %d, want 1 native + 2 Claude + 5 Antigravity calls", got)
	}
}
