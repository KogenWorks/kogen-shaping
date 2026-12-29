package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-verification/verify"
)

func TestControlsCompileCheckSelection(t *testing.T) {
	cases := []struct {
		name   string
		cfg    *project.Config
		wantOK bool
		want   string
	}{
		{
			name:   "nil config",
			cfg:    nil,
			wantOK: false,
		},
		{
			name:   "no compile or build check",
			cfg:    &project.Config{Checks: []project.Check{{Name: "test", Run: "go test ./..."}}},
			wantOK: false,
		},
		{
			name:   "compile check",
			cfg:    &project.Config{Checks: []project.Check{{Name: "compile", Run: "go build ./..."}}},
			wantOK: true,
			want:   "compile",
		},
		{
			name:   "build check",
			cfg:    &project.Config{Checks: []project.Check{{Name: "build", Run: "swift build"}}},
			wantOK: true,
			want:   "build",
		},
		{
			name:   "compile preferred over build",
			cfg:    &project.Config{Checks: []project.Check{{Name: "build", Run: "make build"}, {Name: "compile", Run: "go build ./..."}}},
			wantOK: true,
			want:   "compile",
		},
		{
			name:   "empty compile command ignored",
			cfg:    &project.Config{Checks: []project.Check{{Name: "compile", Run: "   "}, {Name: "build", Run: "mix compile"}}},
			wantOK: true,
			want:   "build",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := controlsCompileCheck(tc.cfg)
			if ok != tc.wantOK {
				t.Fatalf("got ok=%v, want %v", ok, tc.wantOK)
			}
			if ok && got.Name != tc.want {
				t.Fatalf("got name=%q, want %q", got.Name, tc.want)
			}
		})
	}
}

func controlsCompileFixture(t *testing.T, compileScript string, rawControls string) (*shpFx, *shaping, string, string) {
	t.Helper()
	f := newShpFx(t)
	f.write("calc.js", controlsCalc("add", "sub"))
	f.write("features/steps/calc_steps.js", "// existing steps\n")
	traceFile := filepath.Join(f.Aux, "accept-trace")
	compileFile := filepath.Join(f.Aux, "compile-trace")
	f.write("accept.sh", "#!/bin/sh\necho accept >> '"+traceFile+"'\nexit 0\n")
	f.write("compile.sh", "#!/bin/sh\necho compile >> '"+compileFile+"'\n"+compileScript+"\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "compile fixture")
	f.write(project.IntentMDPath(shpSlug), controlsIntentText)
	f.write(project.FeaturePath(shpSlug), controlsCalcFeature("Then is-even: add of 2 and 3 is 5"))
	f.write("features/steps/is-even__steps.js", controlsStepsHeader+controlsExactDef)
	f.write(project.IntentDir(shpSlug)+"/controls.json", rawControls)
	intent, _, err := project.CheckIntent(f.Root, shpSlug, nil)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := f.Repo.Tree(f.Repo.Head(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sh := f.shaping()
	sh.cfg.Checks = []project.Check{{Name: "compile", Run: "sh compile.sh"}}
	sh.cfg.Acceptance = &project.Acceptance{Run: "sh accept.sh", StepsDir: "features/steps"}
	sh.rd = &verify.Readiness{}
	sh.ready = &verify.Ready{Intent: intent, CandidateTree: tree}
	sh.request = "Keep add and sub answering as they do now."
	sh.reviewProps = []propertyReport{
		{property: "add keeps working", request: "add", kind: "kept", observable: true, scenarios: []string{"Add keeps working"}},
		{property: "sub keeps working", request: "sub", kind: "kept", observable: true, scenarios: []string{"Sub keeps working"}},
	}
	return f, sh, traceFile, compileFile
}

func TestControlsCompileFirstFailsFast(t *testing.T) {
	exact := "Then is-even: add of 2 and 3 is 5"
	rawBytes, err := json.Marshal(map[string]any{
		"correct": map[string]any{"files": map[string]string{"calc.js": controlsCalc("add", "sub")}},
		"wrong":   controlsWrongs(exact, controlsCalc("sub")),
	})
	if err != nil {
		t.Fatal(err)
	}
	f, sh, traceFile, compileFile := controlsCompileFixture(t, "echo 'syntax error in calc.js' >&2\nexit 2", string(rawBytes))
	confirmed, err := sh.wrongImplementationCheck(context.Background(), "h-compile-fail")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !confirmed.compileFailed {
		t.Fatalf("got compileFailed=false, want true")
	}
	if len(confirmed.wrong) != 1 {
		t.Fatalf("got %d problem lines (%v), want 1", len(confirmed.wrong), confirmed.wrong)
	}
	gotLine := confirmed.wrong[0]
	for _, want := range []string{"failed to compile", `check "compile"`, "status 2", "syntax error in calc.js"} {
		if !strings.Contains(gotLine, want) {
			t.Errorf("got %q, want substring %q", gotLine, want)
		}
	}
	if _, err := os.Stat(compileFile); err != nil {
		t.Fatalf("got no compile trace (%v), want compile to run first", err)
	}
	if b, err := os.ReadFile(traceFile); err == nil {
		t.Fatalf("got acceptance trace %q, want acceptance not to run", string(b))
	}
	events := shpNamed(f.events(), "wrong_implementation_check")
	if len(events) != 1 || events[0]["result"] != "refused" || events[0]["runs"] != float64(1) {
		t.Fatalf("got events=%v, want 1 refused event with runs=1", events)
	}
}

func TestControlsCompileFirstDeferredFailsFast(t *testing.T) {
	rawBytes, err := json.Marshal(map[string]any{
		"deferred": "too large for full wrong controls",
		"correct":  map[string]any{"files": map[string]string{"calc.js": controlsCalc("add", "sub")}},
		"unproven": []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, sh, traceFile, compileFile := controlsCompileFixture(t, "echo 'cannot assign string to int'\nexit 1", string(rawBytes))
	confirmed, err := sh.wrongImplementationCheck(context.Background(), "h-compile-deferred")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !confirmed.compileFailed {
		t.Fatalf("got compileFailed=false, want true")
	}
	if len(confirmed.wrong) != 1 || !strings.Contains(confirmed.wrong[0], "cannot assign string to int") {
		t.Fatalf("got %v, want compile error line", confirmed.wrong)
	}
	if _, err := os.Stat(compileFile); err != nil {
		t.Fatalf("got no compile trace (%v), want compile to run first", err)
	}
	if b, err := os.ReadFile(traceFile); err == nil {
		t.Fatalf("got acceptance trace %q, want acceptance not to run", string(b))
	}
}

func TestControlsCompileFirstPassesAndProceeds(t *testing.T) {
	exact := "Then is-even: add of 2 and 3 is 5"
	correct := map[string]string{"calc.js": controlsCalc("add", "sub")}
	c := controlsCandidate{feature: controlsCalcFeature(exact), steps: controlsExactDef, correct: correct, wrong: controlsWrongs(exact, controlsCalc("sub"))}
	f, sh := controlsReal(t, c)
	compileFile := filepath.Join(f.Aux, "compile-pass")
	sh.cfg.Checks = []project.Check{{Name: "build", Run: "echo compiled >> '" + compileFile + "'"}}
	confirmed, err := sh.wrongImplementationCheck(context.Background(), "h-compile-pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if confirmed.compileFailed {
		t.Fatalf("got compileFailed=true, want false")
	}
	if b, err := os.ReadFile(compileFile); err != nil || strings.Count(string(b), "compiled") != 1 {
		t.Fatalf("got compile trace %q (err=%v), want 1 compile run", string(b), err)
	}
	trace, err := os.ReadFile(filepath.Join(f.Aux, "trace"))
	if err != nil || strings.Count(string(trace), "run") == 0 {
		t.Fatalf("got acceptance trace %q (err=%v), want acceptance to run after passing compile", string(trace), err)
	}
}

func TestControlsCompileFailureDoesNotConsumeRound(t *testing.T) {
	f := newShpFx(t)
	sh := f.shaping()
	sh.roundGates = newRoundGateTracker()
	lines := []string{`- controls.json: the correct implementation failed to compile: check "compile" ("go build ./...") exited with status 1 (boom); fix the correct implementation so that it compiles`}
	for i := range submissionRetryLimit + 1 {
		sh.submissions = i + 1
		sh.refusedWithPath(controlsCompileGate, lines, "")
		if sh.retryStopped {
			t.Fatalf("attempt %d: got retryStopped=true, want false", i+1)
		}
		if sh.retry.consecutive != 0 || sh.retry.total != 0 {
			t.Fatalf("attempt %d: got retry=(consecutive:%d total:%d), want (0,0)", i+1, sh.retry.consecutive, sh.retry.total)
		}
	}
	gates := sh.roundGates.build(outcome{kind: outInvalid, problems: lines})
	found := false
	for _, g := range gates {
		if g["name"] == controlsCompileGate && g["result"] == "refused" {
			found = true
		}
		if g["name"] == "contract_review" {
			t.Fatalf("got contract_review in gates %v, want replaced by %s", gates, controlsCompileGate)
		}
	}
	if !found {
		t.Fatalf("got gates=%v, want %s refused", gates, controlsCompileGate)
	}
}

func TestControlsCompileCachedRefusalDoesNotConsumeRound(t *testing.T) {
	f := newShpFx(t)
	sh := f.shaping()
	sh.roundGates = newRoundGateTracker()
	sh.contractRefused = map[string]contractConfirmed{
		"h-cached": {
			wrong:         []string{`- controls.json: the correct implementation failed to compile: check "compile" ("go build ./...") exited with status 1`},
			wrongHeadline: "Wrong-implementation check",
			compileFailed: true,
		},
	}
	_, out, ok := sh.contractRefusal("h-cached")
	if !ok || out.kind != outInvalid {
		t.Fatalf("got ok=%v out=%+v, want cached invalid refusal", ok, out)
	}
	if sh.retry.consecutive != 0 || sh.retry.total != 0 || sh.retryStopped {
		t.Fatalf("got retry=(consecutive:%d total:%d stopped:%v), want (0,0,false)", sh.retry.consecutive, sh.retry.total, sh.retryStopped)
	}
	if sh.lastGate != controlsCompileGate {
		t.Fatalf("got lastGate=%q, want %q", sh.lastGate, controlsCompileGate)
	}
}

func TestControlsCompileFailureDoesNotConsumeExternalRound(t *testing.T) {
	f := newShpFx(t)
	f.write("calc.js", "red\n")
	f.write("compile.sh", "#!/bin/sh\ngrep -qE 'red|ok' calc.js\n")
	f.write("features/steps/calc_steps.js", "// existing steps\n")
	f.writeLineup("version: 1\ncommands:\n  checks: [{name: compile, run: 'sh compile.sh'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n", "shape: {executor: claude-code, model: claude-opus-5-5, effort: xhigh}\n")
	f.setReport("PASSED", 0)
	if err := os.Rename(filepath.Join(f.Aux, "report"), filepath.Join(f.Aux, "pass-report")); err != nil {
		t.Fatal(err)
	}
	f.setReport("FAILED", 1)
	f.write("accept.sh", fmt.Sprintf(`#!/bin/sh
case "$KOGEN_ACCEPTANCE_FEATURES" in */check.feature) : > "$KOGEN_ACCEPTANCE_REPORT"; exit 0;; esac
if grep -q 'ok' calc.js; then
  cp '%[1]s/pass-report' "$KOGEN_ACCEPTANCE_REPORT"
  exit 0
fi
cp '%[1]s/report' "$KOGEN_ACCEPTANCE_REPORT"
exit 1
`, f.Aux))
	f.git("add", "-A")
	f.git("commit", "-qm", "external compile fixture")
	badControls, err := json.Marshal(map[string]any{
		"deferred": "large",
		"correct":  map[string]any{"files": map[string]string{"calc.js": "fail\n"}},
		"unproven": []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	goodControls, err := json.Marshal(map[string]any{
		"deferred": "large",
		"correct":  map[string]any{"files": map[string]string{"calc.js": "ok\n"}},
		"unproven": []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	filesWith := func(controls string) map[string]any {
		return map[string]any{"files": []any{
			map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD},
			map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
			map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
			map[string]any{"path": ".kogen/intents/is-even/controls.json", "content": controls},
		}}
	}
	x := &shapeExec{
		t:   t,
		cap: 1,
		rounds: []func(int, string) (executor.RoundResult, error){
			result(filesWith(string(badControls))),
			result(filesWith(string(goodControls))),
			result(filesWith(string(goodControls))),
		},
	}
	if _, err := f.shapeWith(x, "Add calc.is_even(n). Non-integers raise TypeError."); err != nil {
		t.Fatalf("shapeWith failed: %v", err)
	}
	if len(x.inputs) < 2 {
		t.Fatalf("got %d rounds, want at least 2 (compile failure must not exhaust cap=1)", len(x.inputs))
	}
	shpContains(t, "round 2 feedback", x.inputs[1].Feedback, "failed to compile")
}
