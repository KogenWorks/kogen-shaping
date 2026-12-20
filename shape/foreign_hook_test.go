package shape

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-verification/verify"
)

func TestForeignHookFailuresReportCases(t *testing.T) {
	dir := t.TempDir()
	writeReport := func(t *testing.T, name string, msgs []auditObj) string {
		t.Helper()
		p := filepath.Join(dir, name+".ndjson")
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		for _, m := range msgs {
			b, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write(append(b, '\n')); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}

	for _, tc := range []struct {
		name       string
		msgs       []auditObj
		acceptance []string
		wantErr    bool
		wantSub    []string
		wantAbsent []string
	}{
		{
			name: "before-step-hook-id",
			msgs: []auditObj{
				{"hook": auditObj{"id": "h1", "type": "BEFORE_TEST_STEP", "sourceReference": auditObj{"uri": "features/steps/old_steps.js", "location": auditObj{"line": 12}}}},
				{"testCase": auditObj{"id": "tc1", "testSteps": []any{auditObj{"id": "ts1", "hookId": "h1"}}}},
				{"testStepFinished": auditObj{"testStepId": "ts1", "testStepResult": auditObj{"status": "FAILED", "message": "beforestep failed\nsecond line"}}},
			},
			acceptance: []string{"features/steps/is-even__steps.js"},
			wantErr:    true,
			wantSub:    []string{"step file collision:", "features/steps/old_steps.js:12: beforestep failed"},
			wantAbsent: []string{"second line"},
		},
		{
			name: "after-step-hook-id",
			msgs: []auditObj{
				{"hook": auditObj{"id": "h1", "type": "AFTER_TEST_STEP", "sourceReference": auditObj{"uri": "features/steps/old_steps.js", "location": auditObj{"line": 15}}}},
				{"testCase": auditObj{"id": "tc1", "testSteps": []any{auditObj{"id": "ts1", "hookId": "h1"}}}},
				{"testStepFinished": auditObj{"testStepId": "ts1", "testStepResult": auditObj{"status": "FAILED", "exception": auditObj{"type": "Error", "message": "afterstep failed\nstack frame"}}}},
			},
			acceptance: []string{"features/steps/is-even__steps.js"},
			wantErr:    true,
			wantSub:    []string{"step file collision:", "features/steps/old_steps.js:15: afterstep failed"},
			wantAbsent: []string{"stack frame"},
		},
		{
			name: "after-all-run-hook",
			msgs: []auditObj{
				{"hook": auditObj{"id": "h1", "type": "AFTER_TEST_RUN", "sourceReference": auditObj{"uri": "features/steps/old_steps.js", "location": auditObj{"line": 7}}}},
				{"testRunHookStarted": auditObj{"id": "s1", "hookId": "h1"}},
				{"testRunHookFinished": auditObj{"testRunHookStartedId": "s1", "result": auditObj{"status": "FAILED", "exception": auditObj{"type": "Error", "message": "afterall failed\nstack"}}}},
			},
			acceptance: []string{"features/steps/is-even__steps.js"},
			wantErr:    true,
			wantSub:    []string{"step file collision:", "features/steps/old_steps.js:7: afterall failed"},
			wantAbsent: []string{"stack"},
		},
		{
			name: "missing-source-uri-not-foreign",
			msgs: []auditObj{
				{"hook": auditObj{"id": "h1", "type": "AFTER_TEST_CASE"}},
				{"testCase": auditObj{"id": "tc1", "testSteps": []any{auditObj{"id": "ts1", "hookId": "h1"}}}},
				{"testStepFinished": auditObj{"testStepId": "ts1", "testStepResult": auditObj{"status": "FAILED", "exception": auditObj{"message": "no uri"}}}},
			},
			acceptance: []string{"features/steps/is-even__steps.js"},
			wantErr:    false,
		},
		{
			name: "empty-source-uri-not-foreign",
			msgs: []auditObj{
				{"hook": auditObj{"id": "h1", "type": "AFTER_TEST_CASE", "sourceReference": auditObj{"uri": ""}}},
				{"testCase": auditObj{"id": "tc1", "testSteps": []any{auditObj{"id": "ts1", "hookId": "h1"}}}},
				{"testStepFinished": auditObj{"testStepId": "ts1", "testStepResult": auditObj{"status": "FAILED", "exception": auditObj{"message": "empty uri"}}}},
			},
			acceptance: []string{"features/steps/is-even__steps.js"},
			wantErr:    false,
		},
		{
			name: "exception-type-fallback",
			msgs: []auditObj{
				{"hook": auditObj{"id": "h1", "type": "AFTER_TEST_CASE", "sourceReference": auditObj{"uri": "features/steps/old_steps.js", "location": auditObj{"line": 4}}}},
				{"testCase": auditObj{"id": "tc1", "testSteps": []any{auditObj{"id": "ts1", "hookId": "h1"}}}},
				{"testStepFinished": auditObj{"testStepId": "ts1", "testStepResult": auditObj{"status": "FAILED", "exception": auditObj{"type": "TypeError"}}}},
			},
			acceptance: []string{"features/steps/is-even__steps.js"},
			wantErr:    true,
			wantSub:    []string{"features/steps/old_steps.js:4: TypeError"},
		},
		{
			name: "zero-line-omits-colon-zero",
			msgs: []auditObj{
				{"hook": auditObj{"id": "h1", "type": "AFTER_TEST_CASE", "sourceReference": auditObj{"uri": "features/steps/old_steps.js"}}},
				{"testCase": auditObj{"id": "tc1", "testSteps": []any{auditObj{"id": "ts1", "hookId": "h1"}}}},
				{"testStepFinished": auditObj{"testStepId": "ts1", "testStepResult": auditObj{"status": "FAILED", "exception": auditObj{"message": "line zero boom"}}}},
			},
			acceptance: []string{"features/steps/is-even__steps.js"},
			wantErr:    true,
			wantSub:    []string{"- features/steps/old_steps.js: line zero boom"},
			wantAbsent: []string{":0"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rep := writeReport(t, tc.name, tc.msgs)
			err := foreignHookFailures(rep, dir, tc.acceptance)
			if tc.wantErr != (err != nil) {
				t.Fatalf("foreignHookFailures() err = %v, wantErr = %v", err, tc.wantErr)
			}
			if err == nil {
				return
			}
			gate, _, txt, ok := readinessRefusal(err)
			if !ok || gate != "step_file_collision" {
				t.Fatalf("readinessRefusal() gate = %q ok = %v, want step_file_collision true", gate, ok)
			}
			for _, sub := range tc.wantSub {
				if !strings.Contains(txt, sub) {
					t.Errorf("refusal text %q missing %q", txt, sub)
				}
			}
			for _, absent := range tc.wantAbsent {
				if strings.Contains(txt, absent) {
					t.Errorf("refusal text %q unexpectedly contains %q", txt, absent)
				}
			}
		})
	}
}

func TestForeignHookReadinessIntegration(t *testing.T) {
	const cucumberRun = `'NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require ''features/steps/*.js'' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"'`
	const calcJS = "module.exports = { add(a, b) { return a + b; } };\n"
	const afterOld = `const { After, Then } = require('@cucumber/cucumber');
After(function () {
  if (this.repos) {
    const object = this.repos;
    for (const r of object) {}
  }
});
Then('old: result is ready', function () {
  const calc = require('../../calc');
  if (typeof calc.isEven !== 'function') throw new Error('old reused step missing feature');
});
`
	const beforeOld = `const { Before } = require('@cucumber/cucumber');
Before(function () {
  throw new Error('before hook collided\nsecond line');
});
`
	const beforeAllOld = `const fs = require('node:fs');
const { BeforeAll } = require('@cucumber/cucumber');
BeforeAll(function () {
  if (fs.existsSync('features/steps/is-even__steps.js')) {
    throw new Error('beforeall hook collided\nsecond line');
  }
});
`
	const afterAllOld = `const { AfterAll } = require('@cucumber/cucumber');
AfterAll(function () {
  throw new Error('afterall hook collided\nsecond line');
});
`
	const collidingSteps = `const { Given, Then } = require('@cucumber/cucumber');
const calc = require('../../calc');
Given('is-even: the number {int}', function (n) { this.n = n; this.repos = { a: 1 }; });
Then('is-even: it is even', function () { if (!calc.isEven(this.n)) throw new Error('expected even'); });
Then('is-even: it is not even', function () { if (calc.isEven(this.n)) throw new Error('expected odd'); });
`
	const renamedSteps = `const { Given, Then } = require('@cucumber/cucumber');
const calc = require('../../calc');
Given('is-even: the number {int}', function (n) { this.n = n; this.isEvenRepos = { a: 1 }; });
Then('is-even: it is even', function () { if (!calc.isEven(this.n)) throw new Error('expected even'); });
Then('is-even: it is not even', function () { if (calc.isEven(this.n)) throw new Error('expected odd'); });
`
	const ownHookSteps = `const { Given, Then, After } = require('@cucumber/cucumber');
const calc = require('../../calc');
Given('is-even: the number {int}', function (n) { this.n = n; });
Then('is-even: it is even', function () { if (!calc.isEven(this.n)) throw new Error('expected even'); });
Then('is-even: it is not even', function () { if (calc.isEven(this.n)) throw new Error('expected odd'); });
After(function () { throw new Error('own cleanup failed'); });
`
	const extraHookSteps = `const { After } = require('@cucumber/cucumber');
After(function () { throw new Error('listed cleanup failed'); });
`
	listedIntentMD := strings.Replace(shpScopedIntentMD,
		"- features/steps/is-even__steps.js\n",
		"- features/steps/is-even__steps.js\n- features/steps/is-even__extra.js\n", 1)
	const reusedFeature = "Feature: Is even\n  Scenario: Even numbers\n    Given is-even: the number 4\n    Then old: result is ready\n  Scenario: Odd numbers\n    Given is-even: the number 3\n    Then old: result is ready\n"

	for _, tc := range []struct {
		name        string
		old         string
		intent      string
		feature     string
		files       map[string]string
		wantRefusal bool
		wantLoc     string
		wantMsg     string
		wantFailed  int
		wantPassed  int
	}{
		{
			name:        "after-collision-dedup-and-gate-order",
			old:         afterOld,
			intent:      shpScopedIntentMD,
			feature:     shpFeature,
			files:       map[string]string{"features/steps/is-even__steps.js": collidingSteps},
			wantRefusal: true,
			wantLoc:     "features/steps/old_steps.js:2",
			wantMsg:     "object is not iterable",
		},
		{
			name:       "after-collision-renamed-key-accepted",
			old:        afterOld,
			intent:     shpScopedIntentMD,
			feature:    shpFeature,
			files:      map[string]string{"features/steps/is-even__steps.js": renamedSteps},
			wantFailed: 2,
			wantPassed: 0,
		},
		{
			name:        "before-hook",
			old:         beforeOld,
			intent:      shpScopedIntentMD,
			feature:     shpFeature,
			files:       map[string]string{"features/steps/is-even__steps.js": renamedSteps},
			wantRefusal: true,
			wantLoc:     "features/steps/old_steps.js:2",
			wantMsg:     "before hook collided",
		},
		{
			name:        "before-all",
			old:         beforeAllOld,
			intent:      shpScopedIntentMD,
			feature:     shpFeature,
			files:       map[string]string{"features/steps/is-even__steps.js": renamedSteps},
			wantRefusal: true,
			wantLoc:     "features/steps/old_steps.js:3",
			wantMsg:     "beforeall hook collided",
		},
		{
			name:        "after-all",
			old:         afterAllOld,
			intent:      shpScopedIntentMD,
			feature:     shpFeature,
			files:       map[string]string{"features/steps/is-even__steps.js": renamedSteps},
			wantRefusal: true,
			wantLoc:     "features/steps/old_steps.js:2",
			wantMsg:     "afterall hook collided",
		},
		{
			name:       "own-hook-allowed",
			old:        afterOld,
			intent:     shpScopedIntentMD,
			feature:    shpFeature,
			files:      map[string]string{"features/steps/is-even__steps.js": ownHookSteps},
			wantFailed: 2,
			wantPassed: 0,
		},
		{
			name:    "listed-hook-allowed",
			old:     afterOld,
			intent:  listedIntentMD,
			feature: shpFeature,
			files: map[string]string{
				"features/steps/is-even__steps.js": renamedSteps,
				"features/steps/is-even__extra.js": extraHookSteps,
			},
			wantFailed: 2,
			wantPassed: 0,
		},
		{
			name:       "reused-older-step-stays-red",
			old:        afterOld,
			intent:     shpScopedIntentMD,
			feature:    reusedFeature,
			files:      map[string]string{"features/steps/is-even__steps.js": renamedSteps},
			wantFailed: 2,
			wantPassed: 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			f := newShpFxRun(t, cucumberRun)
			f.write("calc.js", calcJS)
			f.write("features/steps/calc_steps.js", "const { Given } = require('@cucumber/cucumber');\nGiven('a calculator', function () {});\n")
			f.write("features/steps/old_steps.js", tc.old)
			f.git("add", "-A")
			f.git("commit", "-qm", "real cucumber fixture")
			f.write(".kogen/intents/is-even/intent.md", tc.intent)
			f.write(".kogen/intents/is-even/acceptance.feature", tc.feature)
			for p, c := range tc.files {
				f.write(p, c)
			}
			sh := f.shaping()
			sh.rd = &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: sh.cfg, Tools: fixtureTools(f.S), Evidence: sh.ev, BoundShapeAcceptance: true}
			baseGateCalls := 0
			sh.rd.Gate = func(ready *verify.Ready) error {
				baseGateCalls++
				return nil
			}
			cert, err := sh.certify(context.Background(), nil, sh.rd, nil)
			if tc.wantRefusal {
				var foreign *foreignHookError
				if !errors.As(err, &foreign) {
					t.Fatalf("certify() err = %T (%v), want *foreignHookError", err, err)
				}
				gate, _, txt, ok := readinessRefusal(err)
				if !ok || gate != "step_file_collision" {
					t.Fatalf("readinessRefusal() gate = %q ok = %v, want step_file_collision true", gate, ok)
				}
				if !strings.HasPrefix(txt, "step file collision:") {
					t.Errorf("refusal text %q does not start with %q", txt, "step file collision:")
				}
				if got := strings.Count(txt, tc.wantLoc); got != 1 {
					t.Errorf("refusal text count of %q = %d, want 1 in %q", tc.wantLoc, got, txt)
				}
				if !strings.Contains(txt, tc.wantMsg) {
					t.Errorf("refusal text %q missing %q", txt, tc.wantMsg)
				}
				if baseGateCalls != 0 {
					t.Errorf("baseGateCalls = %d, want 0 when foreign hook failed", baseGateCalls)
				}
				return
			}
			if err != nil {
				t.Fatalf("certify() unexpected err = %v", err)
			}
			var failed, passed int
			for _, sc := range cert.ready.Scenarios {
				switch sc.Status {
				case "failed":
					failed++
				case "passed":
					passed++
				}
			}
			if failed != tc.wantFailed || passed != tc.wantPassed {
				t.Fatalf("scenarios failed=%d passed=%d, want failed=%d passed=%d", failed, passed, tc.wantFailed, tc.wantPassed)
			}
		})
	}
}
