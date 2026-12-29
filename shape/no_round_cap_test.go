package shape

import (
	"fmt"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

func invalidPathRound(path string) func(int, string) (executor.RoundResult, error) {
	return result(map[string]any{"files": []any{map[string]any{"path": path, "content": "x"}}})
}

func TestExternalShapeContinuesPastSixChangingRounds(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.useExternalShape()
	var rounds []func(int, string) (executor.RoundResult, error)
	for i := 1; i <= 7; i++ {
		rounds = append(rounds, invalidPathRound(fmt.Sprintf("bad-%d.js", i)))
	}
	rounds = append(rounds, result(shpFiles()), result(shpFiles()))
	x := &shapeExec{t: t, rounds: rounds}
	exit, err := f.shapeWith(x, "Add calc.is_even(n). Non-integers raise TypeError.")
	if err != nil || exit != 0 {
		t.Fatalf("got exit %d err %v, want exit 0 nil\nstderr: %s", exit, err, f.Stderr)
	}
	if len(x.inputs) != 9 {
		t.Fatalf("got %d rounds, want 9", len(x.inputs))
	}
	if x.starts[0].MaxRounds != 0 {
		t.Fatalf("got MaxRounds %d, want 0", x.starts[0].MaxRounds)
	}
}

func TestExternalRefineContinuesPastSixChangingRounds(t *testing.T) {
	parallel(t)
	f := newRefFx(t, refOpts{approved: true, external: true})
	var rounds []func(int, string) (executor.RoundResult, error)
	for i := 1; i <= 7; i++ {
		rounds = append(rounds, invalidPathRound(fmt.Sprintf("bad-%d.js", i)))
	}
	good := strings.Replace(f.read(refIntentPath), "## Decisions", "## Decisions\n- Keep integer validation. (source: request)", 1)
	rounds = append(rounds, result(map[string]any{"files": []any{map[string]any{"path": refIntentPath, "content": good}}}))
	x := &shapeExec{t: t, rounds: rounds}
	exit, err := f.refineWith(x, f.hash0)
	if err != nil || exit != 0 {
		t.Fatalf("got exit %d err %v, want exit 0 nil\nstderr: %s", exit, err, f.Stderr)
	}
	if len(x.inputs) != 8 {
		t.Fatalf("got %d rounds, want 8\nstderr: %s", len(x.inputs), f.Stderr)
	}
	if x.starts[0].MaxRounds != 0 {
		t.Fatalf("got MaxRounds %d, want 0", x.starts[0].MaxRounds)
	}
}

func TestExternalShapeStopsWhenSameFindingReturnsThirdTime(t *testing.T) {
	parallel(t)
	cases := []struct {
		name   string
		paths  []string
		rounds int
	}{
		{
			name:   "consecutive",
			paths:  []string{"same.js", "same.js", "same.js", "other.js"},
			rounds: 3,
		},
		{
			name:   "non-consecutive",
			paths:  []string{"same.js", "other-1.js", "same.js", "other-2.js", "same.js", "other-3.js"},
			rounds: 5,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			f := newShpFx(t)
			f.useExternalShape()
			var rounds []func(int, string) (executor.RoundResult, error)
			for _, p := range tc.paths {
				rounds = append(rounds, invalidPathRound(p))
			}
			x := &shapeExec{t: t, rounds: rounds}
			_, err := f.shapeWith(x, "Add calc.is_even(n).")
			wantMsg := fmt.Sprintf("the executor used its %d rounds without a verified, reviewed candidate; the candidate is left in place", tc.rounds)
			shpWantError(t, err, "candidate", "executor_round_limit", wantMsg, 1)
			if len(x.inputs) != tc.rounds {
				t.Fatalf("got %d rounds, want %d", len(x.inputs), tc.rounds)
			}
		})
	}
}

func TestExternalRefineStopsWhenSameFindingReturnsThirdTime(t *testing.T) {
	parallel(t)
	f := newRefFx(t, refOpts{approved: true, external: true})
	before := f.pkg()
	bad := "bad.js"
	other1 := "other-1.js"
	other2 := "other-2.js"
	x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		invalidPathRound(bad),
		invalidPathRound(other1),
		invalidPathRound(bad),
		invalidPathRound(other2),
		invalidPathRound(bad),
		invalidPathRound("other-3.js"),
	}}
	exit, err := f.refineWith(x, f.hash0)
	if exit == 0 || err == nil {
		t.Fatalf("got exit %d err %v, want candidate/executor_round_limit", exit, err)
	}
	shpWantError(t, err, "candidate", "executor_round_limit", "the executor used its 5 rounds without a verified, reviewed candidate; the candidate is left in place", 1)
	if len(x.inputs) != 5 {
		t.Fatalf("got %d rounds, want 5", len(x.inputs))
	}
	refEqual(t, "package", f.pkg(), before)
}

func TestExternalShapeContinuesFromLeftCandidate(t *testing.T) {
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

	f.setReport("FAILED", 1)
	patch := map[string]any{"files": []any{map[string]any{
		"path":    ".kogen/intents/is-even/acceptance.feature",
		"content": shpFeature,
	}}}
	second := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		result(patch),
		result(patch),
	}}
	exit, err := f.shapeWith(second, req)
	if err != nil || exit != 0 {
		t.Fatalf("got exit %d err %v, want exit 0 nil\nstderr: %s", exit, err, f.Stderr)
	}
	shpContains(t, "brief", second.starts[0].Brief.Stable, "Continuing from a candidate left in place by an earlier attempt for this same request.")
	shpContains(t, "brief", second.starts[0].Brief.Stable, ".kogen/intents/is-even/intent.md")
	shpContains(t, "brief", second.starts[0].Brief.Stable, "features/steps/is-even__steps.js")
	if len(shpNamed(f.events(), "candidate_continued")) != 1 {
		t.Fatalf("got %d candidate_continued events, want 1", len(shpNamed(f.events(), "candidate_continued")))
	}
	if f.exists(".kogen/local/shaping/is-even/candidate.json") {
		t.Fatal("got candidate.json after successful shape, want removed")
	}
}

func TestExternalShapeDoesNotContinueLeftCandidateForDifferentRequest(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.useExternalShape()
	f.unwrittenReport()
	first := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		result(shpFiles()),
		result(shpFiles()),
		result(shpFiles()),
	}}
	_, err := f.shapeWith(first, "Add calc.is_even(n). Non-integers raise TypeError.")
	shpWantError(t, err, "candidate", "executor_round_limit", "the executor used its 3 rounds without a verified, reviewed candidate; the candidate is left in place", 1)

	second := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		result(shpFiles()),
		result(shpFiles()),
	}}
	_, err = f.shapeWith(second, "Add calc.is_odd(n). Non-integers raise TypeError.")
	if err == nil {
		t.Fatal("got nil error, want refusal for different request")
	}
	if len(shpNamed(f.events(), "candidate_continued")) != 0 {
		t.Fatalf("got %d candidate_continued events, want 0", len(shpNamed(f.events(), "candidate_continued")))
	}
	if len(second.starts) > 0 && strings.Contains(second.starts[0].Brief.Stable, "Continuing from a candidate left in place") {
		t.Fatal("got continuation brief for different request, want fresh start")
	}
}
