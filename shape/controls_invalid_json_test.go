package shape

import (
	"context"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
)

func TestControlsInvalidJSONLineAndColumn(t *testing.T) {
	parallel(t)
	scenarios, err := project.ParseGherkin(shpFeature)
	if err != nil {
		t.Fatal(err)
	}
	feature := strings.Split(shpFeature, "\n")
	rules := controlsRules{steps: "features/steps"}

	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{
			name: "eof on line 1",
			raw:  []byte("{"),
			want: "- controls.json: it is not valid JSON (line 1, column 1): unexpected end of JSON input",
		},
		{
			name: "trailing comma on line 2",
			raw:  []byte("{\n  \"correct\": {},\n}"),
			want: "- controls.json: it is not valid JSON (line 3, column 1): invalid character '}' looking for beginning of object key string",
		},
		{
			name: "bad token on line 3 column 9",
			raw:  []byte("{\n  \"a\": 1,\n  \"b\": nope\n}"),
			want: "- controls.json: it is not valid JSON (line 3, column 9): invalid character 'o' in literal null (expecting 'u')",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cf, got := parseControls(tc.raw, scenarios, feature, rules)
			if cf != nil {
				t.Fatalf("got controls %+v, want nil", cf)
			}
			if len(got) != 1 || got[0] != tc.want {
				t.Fatalf("got %q, want %q", strings.Join(got, "\n"), tc.want)
			}
		})
	}
}

func TestSubmitInvalidControlsJSONDoesNotAdvanceRound(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	sh := f.shaping()
	controlsPath := ".kogen/intents/is-even/controls.json"
	bad := "{\n  \"correct\": {},\n}"

	text, out, err := sh.submit(context.Background(), preFiles(
		preFile(preIntentPath, shpScopedIntentMD),
		preFile(preFeaturePath, shpFeature),
		preFile(preStepPath, shpSteps),
		preFile(controlsPath, bad),
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	shpEq(t, "outcome", out.kind, outControlsInvalidJSON)
	shpEq(t, "submissions", sh.submissions, 0)
	shpEq(t, "retry consecutive", sh.retry.consecutive, 0)
	shpEq(t, "retry total", sh.retry.total, 0)
	shpEq(t, "refused events", len(shpNamed(f.events(), "submission_refused")), 0)
	shpContains(t, "names file", text, "controls.json")
	shpContains(t, "line and column", text, "(line 3, column 1)")
	shpEq(t, "retained intent", sh.proposed[preIntentPath], shpScopedIntentMD)

	_, out2, err := sh.submit(context.Background(), preFiles(
		preFile(controlsPath, `{"correct":{"files":{}},"wrong":[]}`),
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	shpEq(t, "structurally invalid outcome", out2.kind, outInvalid)
	shpEq(t, "submissions after structural invalid", sh.submissions, 1)
	if len(shpNamed(f.events(), "submission_refused")) == 0 {
		t.Fatalf("got 0 submission_refused events after structural invalid controls.json, want at least 1")
	}
	foundContract := false
	for _, ev := range shpNamed(f.events(), "submission_refused") {
		if ev["gate"] == contractGate {
			foundContract = true
		}
	}
	if !foundContract {
		t.Fatalf("got refused gates %v, want %q included", shpRefused(f), contractGate)
	}
}

func TestExternalShapeInvalidControlsJSONDoesNotConsumeRound(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.useExternalShape()
	controlsPath := ".kogen/intents/is-even/controls.json"
	bad1 := "{\n  \"correct\": {},\n}"
	bad2 := "{\n  \"correct\": {\n    \"files\": {},\n  }\n}"
	bad3 := "{\n  \"a\": 1,\n  \"b\": nope\n}"
	bad4 := "{"
	bad5 := "{\"x\":\n}"
	good := `{"correct":{"files":{"calc.js":"module.exports = {};\n"}},"wrong":[]}`
	firstPkg := preFiles(
		preFile(preIntentPath, shpScopedIntentMD),
		preFile(preFeaturePath, shpFeature),
		preFile(preStepPath, shpSteps),
		preFile(controlsPath, bad1),
	)
	x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		result(firstPkg),
		result(preFiles(preFile(controlsPath, bad2))),
		result(preFiles(preFile(controlsPath, bad3))),
		result(preFiles(preFile(controlsPath, bad4))),
		result(preFiles(preFile(controlsPath, bad5))),
		result(preFiles(preFile(controlsPath, good))),
	}}
	f.setReport("PASSED", 0)
	exit, err := f.shapeWith(x, "Add calc.is_even(n).")
	if err != nil || exit != 0 {
		t.Fatalf("exit %d: %v", exit, err)
	}
	shpEq(t, "rounds", len(x.inputs), 6)
	shpContains(t, "feedback names controls.json", x.inputs[1].Feedback, "controls.json")
	shpContains(t, "feedback has line and column", x.inputs[1].Feedback, "(line 3, column 1)")
	shpEq(t, "refused events", len(shpRefused(f)), 0)
}
