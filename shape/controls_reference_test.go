package shape

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestControlsReferenceLines(t *testing.T) {
	scenarios, feature := controlsParseFixture(t)
	passed := scenarios[0].Line
	failing := controlsFailed(scenarios[1].Line, "AssertionError", "first\nsecond\nthird", "")
	run := func(complete bool, cases map[int]*controlsCase) controlsRunResult {
		return controlsRunResult{complete: complete, cases: cases}
	}
	if lines := controlsReferenceLines(scenarios[:1], feature, run(true, map[int]*controlsCase{passed: passedCase(passed + 1)})); len(lines) != 0 {
		t.Errorf("a passing reference gave %v", lines)
	}
	got := controlsReferenceLines(scenarios[:2], feature, run(true, map[int]*controlsCase{
		passed:            passedCase(passed + 1),
		scenarios[1].Line: failing,
	}))
	if len(got) != 1 || !strings.Contains(got[0], `scenario "Mul 2 times 3" fails at`) || !strings.Contains(got[0], "\n    | first\n    | second\n    | third") {
		t.Errorf("failing scenario lines = %q", got)
	}
	got = controlsReferenceLines(scenarios[:1], feature, run(true, nil))
	if len(got) != 1 || !strings.Contains(got[0], `scenario "Add keeps working" fails at "a hook"`) {
		t.Errorf("unreported scenario lines = %q", got)
	}
	got = controlsReferenceLines(scenarios[:1], feature, run(false, nil))
	if len(got) != 1 || !strings.Contains(got[0], "did not report every scenario") {
		t.Errorf("incomplete run lines = %q", got)
	}
}

func TestReferenceRunWithoutCheckedProperties(t *testing.T) {
	exact := "Then is-even: add of 2 and 3 is 5"
	correct := map[string]string{"calc.js": controlsCalc("add", "sub")}
	base := controlsCandidate{feature: controlsCalcFeature(exact), steps: controlsExactDef, correct: correct, wrong: controlsWrongs(exact, controlsCalc("sub"))}
	t.Run("a passing reference is the only run", func(t *testing.T) {
		f, sh := controlsReal(t, base)
		sh.reviewProps = nil
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h1")
		if err != nil || !confirmed.empty() {
			t.Fatalf("confirmed = %+v, err %v", confirmed, err)
		}
		events := shpNamed(f.events(), "wrong_implementation_check")
		if len(events) != 1 || events[0]["result"] != "clean" || events[0]["runs"] != float64(1) {
			t.Fatalf("events = %v", events)
		}
		if strings.Count(f.Stderr.String(), "wrong-implementation check: run ") != 1 {
			t.Errorf("progress:\n%s", f.Stderr.String())
		}
	})
	t.Run("a reference that fails a scenario is refused with the step and its error", func(t *testing.T) {
		c := base
		c.correct = map[string]string{"calc.js": controlsCalc("sub")}
		f, sh := controlsReal(t, c)
		sh.reviewProps = nil
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h2")
		if err != nil || len(confirmed.wrong) != 1 {
			t.Fatalf("confirmed = %+v, err %v", confirmed, err)
		}
		for _, want := range []string{"no pass is reachable", `scenario "Add keeps working" fails at "Then is-even: add of 2 and 3 is 5"`, "Expected values to be strictly equal"} {
			if !strings.Contains(confirmed.wrong[0], want) {
				t.Errorf("line %q lacks %q", confirmed.wrong[0], want)
			}
		}
		if len(confirmed.reference) == 0 || !strings.HasPrefix(confirmed.reference[0], "Reference failure: the acceptance command") {
			t.Errorf("reference = %v", confirmed.reference)
		}
		events := shpNamed(f.events(), "wrong_implementation_check")
		if len(events) != 1 || events[0]["result"] != "refused" || events[0]["runs"] != float64(1) {
			t.Fatalf("events = %v", events)
		}
	})
	t.Run("wrong implementations are not judged or run", func(t *testing.T) {
		c := base
		c.wrong = []controlsWrong{{"add removed", "Add keeps working", "Then is-even: not a step", map[string]string{"calc.js": controlsCalc("sub")}}}
		f, sh := controlsReal(t, c)
		sh.reviewProps = nil
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h5")
		if err != nil || !confirmed.empty() {
			t.Fatalf("confirmed = %+v, err %v", confirmed, err)
		}
		if events := shpNamed(f.events(), "wrong_implementation_check"); len(events) != 1 || events[0]["runs"] != float64(1) {
			t.Fatalf("events = %v", events)
		}
	})
	t.Run("a reference cut off by the time cap proves nothing and is not refused", func(t *testing.T) {
		c := base
		c.correct = map[string]string{"calc.js": controlsCalc("sub")}
		f, sh := controlsReal(t, c)
		sh.reviewProps = nil
		controlsFakeClock(t, f, sh, 400)
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h6")
		if err != nil || !confirmed.empty() {
			t.Fatalf("confirmed = %+v, err %v", confirmed, err)
		}
	})
	t.Run("a fully unproven deferral without correct is not run", func(t *testing.T) {
		c := base
		c.base = map[string]string{"big.dat": strings.Repeat("x", controlsMaxBytes+1)}
		c.raw = `{"deferred":"too large","unproven":[{"scenario":"Add keeps working","needs":"big.dat"},{"scenario":"Sub keeps working","needs":"big.dat"}]}`
		f, sh := controlsReal(t, c)
		sh.reviewProps = nil
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h3")
		if err != nil || !confirmed.empty() || strings.Contains(f.Stderr.String(), "wrong-implementation check: run") {
			t.Fatalf("confirmed = %+v, err %v, progress %s", confirmed, err, f.Stderr.String())
		}
	})
	t.Run("deferred controls refuse a failing scenario not listed in unproven", func(t *testing.T) {
		c := base
		c.base = map[string]string{"big.dat": strings.Repeat("x", controlsMaxBytes+1)}
		raw, _ := json.Marshal(map[string]any{
			"deferred": "partial deferral",
			"correct":  map[string]any{"files": map[string]any{"calc.js": controlsCalc("add")}},
			"unproven": []any{},
		})
		c.raw = string(raw)
		_, sh := controlsReal(t, c)
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h7")
		if err != nil || len(confirmed.wrong) != 1 || !strings.Contains(confirmed.wrong[0], `scenario "Sub keeps working" fails at "Then is-even: sub of 5 and 3 is 2"`) {
			t.Fatalf("confirmed = %+v, err %v", confirmed, err)
		}
	})
	t.Run("deferred controls refuse an unproven scenario that passes in the reference run", func(t *testing.T) {
		c := base
		c.base = map[string]string{"big.dat": strings.Repeat("x", controlsMaxBytes+1)}
		raw, _ := json.Marshal(map[string]any{
			"deferred": "partial deferral",
			"correct":  map[string]any{"files": map[string]any{"calc.js": controlsCalc("add", "sub")}},
			"unproven": []any{map[string]any{"scenario": "Sub keeps working", "needs": "big.dat"}},
		})
		c.raw = string(raw)
		_, sh := controlsReal(t, c)
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h8")
		if err != nil || len(confirmed.wrong) != 1 || !strings.Contains(confirmed.wrong[0], `unproven scenario "Sub keeps working" passed`) || !strings.Contains(confirmed.wrong[0], `remove it from "unproven"`) {
			t.Fatalf("confirmed = %+v, err %v", confirmed, err)
		}
	})
	t.Run("a scenario outside the checked properties must pass too", func(t *testing.T) {
		c := base
		c.correct = map[string]string{"calc.js": controlsCalc("add")}
		_, sh := controlsReal(t, c)
		sh.reviewProps = sh.reviewProps[:1]
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h4")
		if err != nil || len(confirmed.wrong) != 1 || !strings.Contains(confirmed.wrong[0], `scenario "Sub keeps working" fails at "Then is-even: sub of 5 and 3 is 2"`) {
			t.Fatalf("confirmed = %+v, err %v", confirmed, err)
		}
	})
}
