package shape

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestControlsCheckBatchesMultipleWrongImplProblems(t *testing.T) {
	const addExact = "Then is-even: add of 2 and 3 is 5"
	const subExact = "Then is-even: sub of 5 and 3 is 2"
	correct := map[string]string{
		"calc.js": controlsCalc("add", "sub"),
	}

	t.Run("patch error on first wrong impl still runs and reports second wrong impl", func(t *testing.T) {
		c := controlsUnitCandidate(t, controlsCalcFeature(addExact), controlsExactDef, correct,
			map[string]any{
				"name":     "add removed",
				"scenario": "Add keeps working",
				"step":     addExact,
				"files": map[string]any{
					"calc.js": map[string]string{"patch": "@@ -1,3 +1,3 @@\n-nonexistent line\n+replacement\n"},
				},
			},
			map[string]any{
				"name":     "sub removed",
				"scenario": "Sub keeps working",
				"step":     subExact,
				"files": map[string]string{
					"calc.js": controlsCalc("add", "sub"),
				},
			},
		)
		f, sh := controlsReal(t, c)
		sh.maxProcs = 1
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h-batch-patch-and-pass")
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		joined := strings.Join(confirmed.wrong, "\n")
		if !strings.Contains(joined, `wrong implementation "add removed": calc.js: the patch does not apply`) {
			t.Fatalf("got wrong lines:\n%s\nwant patch error for add removed", joined)
		}
		if !strings.Contains(joined, `wrong implementation "sub removed" passes scenario "Sub keeps working"`) {
			t.Fatalf("got wrong lines:\n%s\nwant pass refusal for sub removed", joined)
		}
		if strings.Contains(joined, `no wrong implementation in controls.json names a scenario of it`) {
			t.Fatalf("got unexpected unnamed line:\n%s", joined)
		}
		if !strings.HasPrefix(confirmed.wrongHeadline, "Wrong-implementation check: 2 problem(s)") {
			t.Fatalf("got headline %q, want 2 problem(s)", confirmed.wrongHeadline)
		}
		if got := strings.Count(f.Stderr.String(), "wrong-implementation check: run "); got != 3 {
			t.Fatalf("got %d runs, want 3 (progress: %s)", got, f.Stderr.String())
		}
	})

	t.Run("setup error on first wrong impl still runs and reports second wrong impl", func(t *testing.T) {
		c := controlsCandidate{
			feature: controlsCalcFeature(addExact),
			steps:   controlsExactDef,
			correct: correct,
			wrong: []controlsWrong{
				{
					Name:     "add removed",
					Scenario: "Add keeps working",
					Step:     addExact,
					Files: map[string]string{
						"calc.js": controlsCalc("sub"),
					},
				},
				{
					Name:     "sub removed",
					Scenario: "Sub keeps working",
					Step:     subExact,
					Files: map[string]string{
						"calc.js": controlsCalc("add", "sub"),
					},
				},
			},
		}
		f, sh := controlsReal(t, c)
		sh.maxProcs = 1
		sh.cfg.Setup = []string{`grep -q "'add'" calc.js || { echo "setup failed for add removed"; exit 1; }`}
		confirmed, err := sh.wrongImplementationCheck(context.Background(), "h-batch-setup-and-pass")
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		joined := strings.Join(confirmed.wrong, "\n")
		if !strings.Contains(joined, `wrong implementation "add removed" could not be set up`) {
			t.Fatalf("got wrong lines:\n%s\nwant setup error for add removed", joined)
		}
		if !strings.Contains(joined, `wrong implementation "sub removed" passes scenario "Sub keeps working"`) {
			t.Fatalf("got wrong lines:\n%s\nwant pass refusal for sub removed", joined)
		}
		if !strings.HasPrefix(confirmed.wrongHeadline, "Wrong-implementation check: 2 problem(s)") {
			t.Fatalf("got headline %q, want 2 problem(s)", confirmed.wrongHeadline)
		}
		if got := strings.Count(f.Stderr.String(), "wrong-implementation check: run "); got != 3 {
			t.Fatalf("got %d runs, want 3 (progress: %s)", got, f.Stderr.String())
		}
	})

	t.Run("static checks report missing required control, run cap, and invalid check entry together", func(t *testing.T) {
		wrong := []map[string]any{
			{
				"name":     "bad check",
				"check":    "unit",
				"property": "nonexistent property",
				"files":    map[string]string{"calc.js": controlsCalc("sub")},
			},
		}
		for i := 0; i < controlsMaxRuns; i++ {
			wrong = append(wrong, map[string]any{
				"name":     "w" + string(rune('a'+i)),
				"scenario": "Add keeps working",
				"step":     addExact,
				"files":    map[string]string{"calc.js": controlsCalc("sub")},
			})
		}
		c := controlsUnitCandidate(t, controlsCalcFeature(addExact), controlsExactDef, correct, wrong...)
		_, sh := controlsReal(t, c)
		sh.requiredControls = []requiredControl{{names: []string{"missing-control"}}}
		scenarios := mustScenarios(t, c.feature)
		started := 0
		lines, _, _, err := sh.controlsCheck(context.Background(), sh.ready.Intent, scenarios, strings.Split(c.feature, "\n"), sh.ready.Intent.StepFiles(), sh.checkedControlProps(scenarios), 120*time.Second, &started)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		joined := strings.Join(lines, "\n")
		for _, want := range []string{
			`required executable control "missing-control" is missing`,
			`run cap:`,
			`property "nonexistent property" is not a property of the contract review`,
		} {
			if !strings.Contains(joined, want) {
				t.Errorf("got lines:\n%s\nmissing %q", joined, want)
			}
		}
		if started != 0 {
			t.Errorf("got %d runs started, want 0", started)
		}
	})
}

func TestControlsJudgeAllSkipping(t *testing.T) {
	scenarios, feature := controlsParseFixture(t)
	props := []controlsProp{
		{report: propertyReport{property: "add", kind: "kept", request: "add"}, scenarios: []int{0}},
		{report: propertyReport{property: "mul", kind: "new", request: "mul"}, scenarios: []int{1, 2}},
	}
	cf := &controlsFile{wrong: []controlsImpl{
		{name: "w1", scenario: "Add keeps working", step: "Then is-even: add of 2 and 3 is 5"},
		{name: "w2", scenario: "Mul <a> times <b>", step: "Then is-even: mul of <a> and <b> is <c>"},
	}}
	step := "/tmp/c/features/steps/is-even__steps.js"
	stepFiles := []string{"features/steps/is-even__steps.js"}
	correct := controlsRunResult{cases: map[int]*controlsCase{2: passedCase(3, 4), 9: passedCase(6), 10: passedCase(6)}, complete: true, roots: []string{"/tmp/c"}}
	incomplete := controlsRunResult{complete: false}
	w2Pass := controlsRunResult{cases: map[int]*controlsCase{9: passedCase(6), 10: passedCase(6)}, complete: true, roots: []string{"/tmp/c"}}

	tests := []struct {
		name     string
		skip     []bool
		wantLen  int
		wantText []string
		banText  []string
	}{
		{
			name:     "skipped w1 suppresses duplicate incomplete and unnamed lines while reporting w2",
			skip:     []bool{true, false},
			wantLen:  1,
			wantText: []string{`wrong implementation "w2" passes scenario`},
			banText:  []string{`w1`, `no wrong implementation in controls.json`},
		},
		{
			name:     "unskipped w1 reports both w1 incomplete and w2 pass",
			skip:     nil,
			wantLen:  2,
			wantText: []string{`wrong implementation "w1": its run did not report every scenario`, `wrong implementation "w2" passes scenario`},
		},
		{
			name:    "both skipped emits no duplicate property lines",
			skip:    []bool{true, true},
			wantLen: 0,
		},
		{
			name:     "skipped w1 with w2 failure still satisfies nothing and reports w2",
			skip:     []bool{true, false},
			wantLen:  1,
			wantText: []string{`mul (new) | request: mul`},
			banText:  []string{step},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lines := controlsJudgeAllSkipping(props, cf, scenarios, feature, []controlsRunResult{correct, incomplete, w2Pass}, stepFiles, tc.skip)
			if len(lines) != tc.wantLen {
				t.Fatalf("got %d lines (%v), want %d", len(lines), lines, tc.wantLen)
			}
			joined := strings.Join(lines, "\n")
			for _, w := range tc.wantText {
				if !strings.Contains(joined, w) {
					t.Errorf("got %q, want substring %q", joined, w)
				}
			}
			for _, b := range tc.banText {
				if strings.Contains(joined, b) {
					t.Errorf("got %q, did not want substring %q", joined, b)
				}
			}
		})
	}
}
