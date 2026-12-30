package shape

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

func draftFilesForRound(n int) map[string]any {
	return preFiles(
		preFile(".kogen/intents/is-even/intent.md", "# Draft round "+string(rune('0'+n))+"\n\nSlug: is-even\n"),
		preFile("features/steps/is-even__steps.js", shpSteps),
	)
}

func stopAfterRound3Exec(t *testing.T) *shapeExec {
	t.Helper()
	return &shapeExec{t: t, cap: 0, rounds: []func(int, string) (executor.RoundResult, error){
		result(draftFilesForRound(1)),
		result(draftFilesForRound(2)),
		result(draftFilesForRound(3)),
		func(int, string) (executor.RoundResult, error) {
			return executor.RoundResult{}, context.Canceled
		},
	}}
}

func TestExternalShapeResumesAfterStopSameBase(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	const req = "Add calc.is_even(n). Non-integers raise TypeError."
	answers := []map[string]any{
		{
			"questions": []any{
				map[string]any{
					"question": "What should happen for negative integers?",
					"options": []any{
						map[string]any{"label": "Handle them normally", "recommended": true},
						map[string]any{"label": "Raise ValueError"},
					},
				},
			},
			"answers": map[string]any{"1": "a"},
		},
	}
	f.useExternalShape()
	f.setReport("FAILED", 1)
	_, err := f.shapeWith(stopAfterRound3Exec(t), req)
	if err == nil {
		t.Fatal("got nil error, want stop error")
	}
	cpPath := filepath.Join(f.Root, ".kogen/local/shaping/is-even", roundCheckpointFile)
	raw, err := os.ReadFile(cpPath)
	if err != nil {
		t.Fatalf("read checkpoint: %v", err)
	}
	var cp roundCheckpoint
	if err := json.Unmarshal(raw, &cp); err != nil {
		t.Fatalf("unmarshal checkpoint: %v", err)
	}
	if cp.Round != 3 {
		t.Fatalf("got saved round %d, want 3", cp.Round)
	}
	savedFeedback := cp.Feedback
	if savedFeedback == "" {
		t.Fatal("got empty saved feedback, want round 3 feedback")
	}
	cp.Answers = answers
	updated, err := json.Marshal(cp)
	if err != nil {
		t.Fatalf("marshal checkpoint: %v", err)
	}
	if err := os.WriteFile(cpPath, updated, 0o600); err != nil {
		t.Fatalf("write checkpoint: %v", err)
	}

	patch := preFiles(
		preFile(".kogen/intents/is-even/intent.md", shpScopedIntentMD),
		preFile(".kogen/intents/is-even/acceptance.feature", shpFeature),
	)
	second := &shapeExec{t: t, cap: 0, rounds: []func(int, string) (executor.RoundResult, error){
		result(patch),
		result(patch),
	}}
	f.Stderr.Reset()
	exit, err := f.shapeWith(second, req)
	if err != nil || exit != 0 {
		t.Fatalf("got exit %d err %v, want exit 0 nil\nstderr: %s", exit, err, f.Stderr.String())
	}
	stderr := f.Stderr.String()
	shpContains(t, "stderr", stderr, "kogen: resuming from round 4 (after saved round 3)")
	shpContains(t, "stderr", stderr, "kogen: shaping (external round 4,")
	shpContains(t, "round 4 input", second.inputs[0].Feedback, savedFeedback)
	shpContains(t, "brief", second.starts[0].Brief.Stable, "Resuming from round 4 (after saved round 3)")
	shpContains(t, "brief", second.starts[0].Brief.Stable, "What should happen for negative integers?")
	shpContains(t, "brief", second.starts[0].Brief.Stable, "answer: 1: a")
	events := shpNamed(f.events(), "round_resumed")
	if len(events) != 1 {
		t.Fatalf("got %d round_resumed events, want 1", len(events))
	}
	if got, _ := events[0]["base_moved"].(bool); got {
		t.Fatalf("got base_moved=%v, want false", got)
	}
	if f.exists(".kogen/local/shaping/is-even/" + roundCheckpointFile) {
		t.Fatal("got round-checkpoint.json after ready outcome, want removed")
	}
}

func TestExternalShapeResumesAfterStopWithMovedBase(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	const req = "Add calc.is_even(n). Non-integers raise TypeError."
	f.useExternalShape()
	f.setReport("FAILED", 1)
	if _, err := f.shapeWith(stopAfterRound3Exec(t), req); err == nil {
		t.Fatal("got nil error, want stop error")
	}
	oldHead := f.head()
	f.write("moved.txt", "base moved\n")
	f.git("add", "moved.txt")
	f.git("commit", "-m", "move base")
	newHead := f.head()
	if oldHead == newHead {
		t.Fatal("got unchanged HEAD after commit")
	}

	patch := preFiles(
		preFile(".kogen/intents/is-even/intent.md", shpScopedIntentMD),
		preFile(".kogen/intents/is-even/acceptance.feature", shpFeature),
	)
	second := &shapeExec{t: t, cap: 0, rounds: []func(int, string) (executor.RoundResult, error){
		result(patch),
		result(patch),
	}}
	f.Stderr.Reset()
	exit, err := f.shapeWith(second, req)
	if err != nil || exit != 0 {
		t.Fatalf("got exit %d err %v, want exit 0 nil\nstderr: %s", exit, err, f.Stderr.String())
	}
	stderr := f.Stderr.String()
	shpContains(t, "stderr", stderr, "kogen: resuming from round 4 (after saved round 3); base commit moved")
	shpContains(t, "stderr", stderr, "kogen: shaping (external round 4,")
	shpContains(t, "round 4 input", second.inputs[0].Feedback, "The base commit moved from "+shortCommit(oldHead)+" to "+shortCommit(newHead))
	shpContains(t, "brief", second.starts[0].Brief.Stable, "The base commit moved from "+shortCommit(oldHead)+" to "+shortCommit(newHead))
	events := shpNamed(f.events(), "round_resumed")
	if len(events) != 1 {
		t.Fatalf("got %d round_resumed events, want 1", len(events))
	}
	if got, _ := events[0]["base_moved"].(bool); !got {
		t.Fatalf("got base_moved=%v, want true", got)
	}
	shpContains(t, "stderr", stderr, "kogen: checking readiness")
	shpContains(t, "stderr", stderr, "kogen: static check unit passed")
	if f.exists(".kogen/local/shaping/is-even/" + roundCheckpointFile) {
		t.Fatal("got round-checkpoint.json after ready outcome, want removed")
	}
}

func TestExternalShapeStartsRound1ForDifferentRequest(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.useExternalShape()
	f.setReport("FAILED", 1)
	if _, err := f.shapeWith(stopAfterRound3Exec(t), "Add calc.is_even(n). Non-integers raise TypeError."); err == nil {
		t.Fatal("got nil error, want stop error")
	}

	second := &shapeExec{t: t, cap: 0, rounds: []func(int, string) (executor.RoundResult, error){
		result(shpFiles()),
	}}
	f.Stderr.Reset()
	exit, err := f.shapeWith(second, "Add calc.is_odd(n). Non-integers raise TypeError.")
	if err != nil || exit != 0 {
		t.Fatalf("got exit %d err %v, want exit 0 nil\nstderr: %s", exit, err, f.Stderr.String())
	}
	stderr := f.Stderr.String()
	shpContains(t, "stderr", stderr, "kogen: starting from round 1: saved round 3 belongs to a different request")
	shpContains(t, "stderr", stderr, "kogen: shaping (external round 1,")
	if strings.Contains(second.starts[0].Brief.Stable, "Resuming from round 4") {
		t.Fatal("got resume brief for different request, want fresh start")
	}
	if len(shpNamed(f.events(), "round_resumed")) != 0 {
		t.Fatalf("got %d round_resumed events, want 0", len(shpNamed(f.events(), "round_resumed")))
	}
}

func TestExternalShapeStartsRound1ForDamagedSavedRound(t *testing.T) {
	parallel(t)
	cases := []struct {
		name   string
		damage func(t *testing.T, root string)
		want   string
	}{
		{
			name: "corrupt checkpoint json",
			damage: func(t *testing.T, root string) {
				t.Helper()
				p := filepath.Join(root, ".kogen/local/shaping/is-even", roundCheckpointFile)
				if err := os.WriteFile(p, []byte("{not json"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			want: "damaged",
		},
		{
			name: "missing saved file",
			damage: func(t *testing.T, root string) {
				t.Helper()
				p := filepath.Join(root, ".kogen/local/shaping/is-even/shape-rounds/3/features/steps/is-even__steps.js")
				if err := os.Remove(p); err != nil {
					t.Fatal(err)
				}
			},
			want: "missing or damaged",
		},
		{
			name: "modified saved file",
			damage: func(t *testing.T, root string) {
				t.Helper()
				p := filepath.Join(root, ".kogen/local/shaping/is-even/shape-rounds/3/features/steps/is-even__steps.js")
				if err := os.WriteFile(p, []byte("tampered"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: "damaged",
		},
		{
			name: "invalid round number",
			damage: func(t *testing.T, root string) {
				t.Helper()
				p := filepath.Join(root, ".kogen/local/shaping/is-even", roundCheckpointFile)
				raw, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				var cp roundCheckpoint
				if err := json.Unmarshal(raw, &cp); err != nil {
					t.Fatal(err)
				}
				cp.Round = 0
				updated, err := json.Marshal(cp)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, updated, 0o600); err != nil {
					t.Fatal(err)
				}
			},
			want: "incomplete or damaged",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t)
			const req = "Add calc.is_even(n). Non-integers raise TypeError."
			f.useExternalShape()
			f.setReport("FAILED", 1)
			if _, err := f.shapeWith(stopAfterRound3Exec(t), req); err == nil {
				t.Fatal("got nil error, want stop error")
			}
			tc.damage(t, f.Root)

			second := &shapeExec{t: t, cap: 0, rounds: []func(int, string) (executor.RoundResult, error){
				result(shpFiles()),
			}}
			f.Stderr.Reset()
			exit, err := f.shapeWith(second, req)
			if err != nil || exit != 0 {
				t.Fatalf("got exit %d err %v, want exit 0 nil\nstderr: %s", exit, err, f.Stderr.String())
			}
			stderr := f.Stderr.String()
			shpContains(t, "stderr", stderr, "kogen: starting from round 1:")
			shpContains(t, "stderr", stderr, tc.want)
			shpContains(t, "stderr", stderr, "kogen: shaping (external round 1,")
			if len(shpNamed(f.events(), "round_resumed")) != 0 {
				t.Fatalf("got %d round_resumed events, want 0", len(shpNamed(f.events(), "round_resumed")))
			}
		})
	}
}

func TestExternalShapeClearsRoundCheckpointOnRoundLimit(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.useExternalShape()
	f.unwrittenReport()
	const req = "Add calc.is_even(n). Non-integers raise TypeError."
	first := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		result(shpFiles()),
		result(shpFiles()),
		result(shpFiles()),
	}}
	_, err := f.shapeWith(first, req)
	shpWantError(t, err, "candidate", "executor_round_limit", "the executor used its 3 rounds without a verified, reviewed candidate; the candidate is left in place", 1)
	if !f.exists(".kogen/local/shaping/is-even/candidate.json") {
		t.Fatal("got no candidate.json, want left candidate record")
	}
	if f.exists(".kogen/local/shaping/is-even/" + roundCheckpointFile) {
		t.Fatal("got round-checkpoint.json after round limit, want removed")
	}
}
