package shape

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeConfirmCheck(t *testing.T, f *shpFx, name, script string) string {
	t.Helper()
	scriptPath := filepath.Join(f.Aux, name+".sh")
	if err := os.WriteFile(scriptPath, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n    - name: "+name+"\n      run: 'sh "+scriptPath+"'\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "configure check "+name)
	return scriptPath
}

func readRunLog(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Fields(string(b))
}

func shpFilesWithStepSuffix(suffix string) map[string]any {
	files := shpFiles()
	list := files["files"].([]any)
	out := make([]any, len(list))
	for i, item := range list {
		m := item.(map[string]any)
		copyMap := map[string]any{}
		for k, v := range m {
			copyMap[k] = v
		}
		if strings.HasSuffix(m["path"].(string), ".js") {
			copyMap["content"] = m["content"].(string) + suffix
		}
		out[i] = copyMap
	}
	return map[string]any{"files": out}
}

func isPublished(f *shpFx) bool {
	return f.exists(".kogen/local/readiness/"+shpSlug+".json") && f.exists(".kogen/local/provenance/"+shpSlug+"/current.json")
}

func TestStaticCheckConfirmsUnlocatedFailureAndPassesOnSecondRun(t *testing.T) {
	parallel(t)
	f := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
	logPath := filepath.Join(f.Aux, "runs.log")
	countPath := filepath.Join(f.Aux, "pkg-count")
	writeConfirmCheck(t, f, "flaky", `if [ ! -f features/steps/is-even__steps.js ]; then
  echo base >> `+logPath+`
  exit 0
fi
echo pkg >> `+logPath+`
n=0
if [ -f `+countPath+` ]; then n=$(cat `+countPath+`); fi
n=$((n+1))
echo "$n" > `+countPath+`
if [ "$n" -eq 1 ]; then
  echo "transient failure without path"
  exit 1
fi
exit 0`)

	exit, err := f.shape("Add calc.is_even(n).")
	if err != nil || exit != 0 {
		t.Fatalf("shape exit=%d err=%v stderr=%s", exit, err, f.Stderr.String())
	}
	if !isPublished(f) {
		t.Fatal("expected package to be published")
	}
	shpContains(t, "progress", f.Stderr.String(), "kogen: static check flaky failed once (exit 1) and passed on a second run of the same files: not refused")
	if got, want := readRunLog(logPath), []string{"pkg", "base", "pkg"}; !slices.Equal(got, want) {
		t.Fatalf("runs got %v, want %v", got, want)
	}
	b, err := os.ReadFile(staticRecordPath(f.Root, shpSlug))
	if err != nil {
		t.Fatal(err)
	}
	var rec staticRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Outcome != staticChecked || len(rec.Checks) != 1 {
		t.Fatalf("record = %+v", rec)
	}
	c := rec.Checks[0]
	if c.Status != staticPassed || !c.Retried || c.FirstExit == nil || *c.FirstExit != 1 || c.Exit == nil || *c.Exit != 0 {
		t.Fatalf("check = %+v", c)
	}
}

func TestStaticCheckRefusesWhenSecondRunAlsoFails(t *testing.T) {
	parallel(t)
	f := newShpFx(t, shpSubmit("c1", shpFiles()), shpStep{status: 400, code: "invalid_request_error"})
	logPath := filepath.Join(f.Aux, "runs.log")
	countPath := filepath.Join(f.Aux, "pkg-count")
	writeConfirmCheck(t, f, "flaky", `if [ ! -f features/steps/is-even__steps.js ]; then
  echo base >> `+logPath+`
  exit 0
fi
echo pkg >> `+logPath+`
n=0
if [ -f `+countPath+` ]; then n=$(cat `+countPath+`); fi
n=$((n+1))
echo "$n" > `+countPath+`
if [ "$n" -eq 1 ]; then
  echo "first-run-only-output"
  exit 1
fi
echo "second-run-unique-output"
exit 2`)

	_, _ = f.shape("Add calc.is_even(n).")
	if isPublished(f) || f.exists(".kogen/local/provenance/"+shpSlug+"/current.json") {
		t.Fatal("expected nothing to be published")
	}
	if got, want := readRunLog(logPath), []string{"pkg", "base", "pkg"}; !slices.Equal(got, want) {
		t.Fatalf("runs got %v, want %v", got, want)
	}
	refusals := shpNamed(f.events(), "submission_refused")
	found := false
	for _, e := range refusals {
		if e["gate"] == staticGate {
			found = true
			raw, _ := json.Marshal(e["problems"])
			shpContains(t, "refusal problems", string(raw), "flaky")
			shpContains(t, "refusal problems", string(raw), "second-run-unique-output")
			if strings.Contains(string(raw), "first-run-only-output") {
				t.Fatalf("refusal carried first-run output: %s", raw)
			}
		}
	}
	if !found {
		t.Fatalf("expected static_checks refusal event, got %v", refusals)
	}
	var allReqs strings.Builder
	for _, req := range f.Prov.requests() {
		raw, _ := json.Marshal(req)
		allReqs.Write(raw)
	}
	shpContains(t, "provider feedback", allReqs.String(), "flaky")
	shpContains(t, "provider feedback", allReqs.String(), "second-run-unique-output")
}

func TestStaticCheckNoExtraRunForPassBaseFailOrLocated(t *testing.T) {
	parallel(t)
	cases := []struct {
		name        string
		script      string
		wantRuns    []string
		wantPublish bool
		wantRefused bool
	}{
		{
			name:        "pass",
			script:      `echo pkg >> LOG; exit 0`,
			wantRuns:    []string{"pkg"},
			wantPublish: true,
		},
		{
			name: "base_fail",
			script: `if [ ! -f features/steps/is-even__steps.js ]; then
  echo base >> LOG
  exit 1
fi
echo pkg >> LOG
echo "unlocated preexisting"
exit 1`,
			wantRuns:    []string{"pkg", "base"},
			wantPublish: true,
		},
		{
			name: "located",
			script: `if [ ! -f features/steps/is-even__steps.js ]; then
  echo base >> LOG
  exit 0
fi
echo pkg >> LOG
echo "features/steps/is-even__steps.js:1:1: bad"
exit 1`,
			wantRuns:    []string{"pkg", "base"},
			wantPublish: false,
			wantRefused: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			secondStep := shpAck("c2")
			if tc.wantRefused {
				secondStep = shpStep{status: 400, code: "invalid_request_error"}
			}
			f := newShpFx(t, shpSubmit("c1", shpFiles()), secondStep)
			logPath := filepath.Join(f.Aux, "runs.log")
			writeConfirmCheck(t, f, "chk", strings.ReplaceAll(tc.script, "LOG", logPath))
			exit, err := f.shape("Add calc.is_even(n).")
			if tc.wantPublish && (err != nil || exit != 0) {
				t.Fatalf("shape exit=%d err=%v stderr=%s", exit, err, f.Stderr.String())
			}
			if got := isPublished(f); got != tc.wantPublish {
				t.Fatalf("published got %v, want %v", got, tc.wantPublish)
			}
			if got := readRunLog(logPath); !slices.Equal(got, tc.wantRuns) {
				t.Fatalf("runs got %v, want %v", got, tc.wantRuns)
			}
			refused := false
			for _, e := range shpNamed(f.events(), "submission_refused") {
				if e["gate"] == staticGate {
					refused = true
				}
			}
			if refused != tc.wantRefused {
				t.Fatalf("static refused got %v, want %v", refused, tc.wantRefused)
			}
		})
	}
}

func TestStaticCheckSecondRunRestoresSubmittedBytes(t *testing.T) {
	parallel(t)
	f := newShpFx(t, shpSubmit("c1", shpFilesWithStepSuffix("\n// BAD_TOKEN\n")), shpStep{status: 400, code: "invalid_request_error"})
	logPath := filepath.Join(f.Aux, "runs.log")
	writeConfirmCheck(t, f, "mutating", `if [ ! -f features/steps/is-even__steps.js ]; then
  echo base >> `+logPath+`
  exit 0
fi
if grep -q BAD_TOKEN features/steps/is-even__steps.js; then
  echo pkg-saw-bad >> `+logPath+`
  grep -v BAD_TOKEN features/steps/is-even__steps.js > features/steps/is-even__steps.js.tmp
  mv features/steps/is-even__steps.js.tmp features/steps/is-even__steps.js
  echo "no path here"
  exit 1
fi
echo pkg-saw-clean >> `+logPath+`
exit 0`)

	_, _ = f.shape("Add calc.is_even(n).")
	if isPublished(f) || f.exists(".kogen/local/provenance/"+shpSlug+"/current.json") {
		t.Fatal("expected nothing to be published")
	}
	if got, want := readRunLog(logPath), []string{"pkg-saw-bad", "base", "pkg-saw-bad"}; !slices.Equal(got, want) {
		t.Fatalf("runs got %v, want %v", got, want)
	}
	refused := false
	for _, e := range shpNamed(f.events(), "submission_refused") {
		if e["gate"] == staticGate {
			refused = true
		}
	}
	if !refused {
		t.Fatalf("expected static_checks refusal event, got %v", shpNamed(f.events(), "submission_refused"))
	}
}
