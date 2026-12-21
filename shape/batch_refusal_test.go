package shape

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KogenAI/kogen-verification/verify"
)

func refusalGates(f *shpFx) [][]string {
	var rounds [][]string
	last := -1
	for _, e := range shpNamed(f.events(), "submission_refused") {
		at := int(e["attempt"].(float64))
		if at != last {
			rounds = append(rounds, nil)
			last = at
		}
		rounds[len(rounds)-1] = append(rounds[len(rounds)-1], e["gate"].(string))
	}
	return rounds
}

// A decision record refusal on a files submission stops before any model check or contract review.
func TestDecisionRecordRefusalIsReportedWithTheLaterGates(t *testing.T) {
	parallel(t)
	args := shpFiles()
	args["decisions"] = []any{map[string]any{"decision": "A"}}
	f := newShpFx(t, shpSubmit("c1", args), shpSubmit("c2", args), shpSubmit("c3", args))
	decision, literal := orderDecisionRefusal(), orderLiteralRefusal()
	f.Prov.route = func(req map[string]any) *shpStep {
		switch {
		case decisionRequest(req):
			return &decision
		case literalRequest(req):
			return &literal
		}
		return nil
	}
	if _, err := f.shape(orderCodeRequest); err == nil {
		t.Fatal("a refused package was published")
	}
	rounds := refusalGates(f)
	if len(rounds) == 0 || strings.Join(rounds[0], ",") != "decision_record" {
		t.Fatalf("first round refused by %v, want [[decision_record]]", rounds)
	}
	fed := shpOutputs(f.Prov.requests()[1])["c1"]
	if !strings.Contains(fed, "sourced decision 1 (\"A\"): no evidence and no uncertainty") {
		t.Fatalf("feedback lacks decision_record refusal:\n%s", fed)
	}
	for _, unwanted := range []string{"Decision check: ", "Literal check: "} {
		if strings.Contains(fed, unwanted) {
			t.Fatalf("feedback unexpectedly contains %q:\n%s", unwanted, fed)
		}
	}
	if got := len(f.Prov.decisionRequests()) + len(f.Prov.literalRequests()) + len(f.Prov.contractRequests()); got != 0 {
		t.Fatalf("model checks ran %d time(s) after decision_record refusal", got)
	}
	names := strings.Join(eventNames(f.events()), ",")
	if strings.Contains(names, "contract_review") {
		t.Fatal("contract_review ran on a refused submission")
	}
}

// A draft that passes rule checks but fails cheap gates and readiness gets both refusals in one
// round, each with its own text, the readiness one last; the submission counts once and no contract
// review runs.
func TestCheapGateAndReadinessRefusalsAreReportedTogether(t *testing.T) {
	parallel(t)
	args := shpFiles()
	f := newShpFx(t, shpSubmit("c1", args), shpSubmit("c2", args), shpSubmit("c3", args))
	decision, literal := orderDecisionRefusal(), orderLiteralRefusal()
	f.Prov.route = func(req map[string]any) *shpStep {
		switch {
		case decisionRequest(req):
			return &decision
		case literalRequest(req):
			return &literal
		}
		return nil
	}
	f.setReport("UNDEFINED", 1)
	if _, err := f.shape(orderCodeRequest); err == nil {
		t.Fatal("a refused package was published")
	}
	rounds := refusalGates(f)
	if len(rounds) == 0 || strings.Join(rounds[0], ",") != "decision_check,literal_check,readiness" {
		t.Fatalf("first round refused by %v, want first round [decision_check literal_check readiness]", rounds)
	}
	refused := shpNamed(f.events(), "submission_refused")
	shpEq(t, "first refusal counts once", refused[0]["total"], any(float64(1)))
	var readiness []any
	for _, e := range refused {
		if e["gate"] == "readiness" {
			readiness, _ = e["problems"].([]any)
			break
		}
	}
	lines := make([]string, len(readiness))
	for i, l := range readiness {
		lines[i], _ = l.(string)
	}
	fed := shpOutputs(f.Prov.requests()[1])["c1"]
	if len(lines) == 0 || !strings.HasSuffix(fed, "not ready:\n"+strings.Join(lines, "\n")) {
		t.Fatalf("feedback does not end with the readiness refusal %q:\n%s", lines, fed)
	}
	for _, want := range []string{"Decision check: ", "Literal check: "} {
		if !strings.Contains(fed, want) {
			t.Fatalf("feedback lacks %q:\n%s", want, fed)
		}
	}
	if strings.Contains(strings.Join(eventNames(f.events()), ","), "contract_review") {
		t.Fatal("contract_review ran on a refused submission")
	}
}

// Fixing some of the refused rule gates each round is progress: the shaping goes on to a fourth
// submission and is accepted, although the first refusing gate is the same every round and no
// model check runs while rule checks fail.
func TestFixingSomeGatesEachRoundIsNotStoppedEarly(t *testing.T) {
	parallel(t)
	withControls := func(base map[string]any, badEvidence bool) map[string]any {
		files := append([]any{}, base["files"].([]any)...)
		if badEvidence {
			intent := strings.Replace(shpScopedIntentMD,
				"- Non-integers raise TypeError. (source: request)",
				"- Non-integers raise TypeError. (evidence: no/such/file.go) (source: request)", 1)
			files[0] = map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intent}
		}
		files = append(files, map[string]any{
			"path":    ".kogen/intents/is-even/controls.json",
			"content": `{"correct":{"files":{"calc.js":"// ok\n"}}}`,
		})
		return map[string]any{"files": files, "decisions": []any{map[string]any{"decision": "A"}}}
	}
	round1 := withControls(shpFiles(), true)
	round2 := withControls(shpFiles(), false)
	clean := shpFiles()
	cleanFiles := append([]any{}, clean["files"].([]any)...)
	cleanFiles = append(cleanFiles, map[string]any{
		"path":    ".kogen/intents/is-even/controls.json",
		"content": `{"deferred":"no executable property in fixture","unproven":[{"scenario":"Even numbers","needs":"big.dat"},{"scenario":"Odd numbers","needs":"big.dat"}]}`,
	})
	clean["files"] = cleanFiles
	round3 := map[string]any{"files": cleanFiles, "decisions": []any{map[string]any{"decision": "A"}}}
	f := newShpFx(t, shpSubmit("c1", round1), shpSubmit("c2", round2), shpSubmit("c3", round3), shpSubmit("c4", clean), shpAck("ack"))
	f.write("big.dat", strings.Repeat("x", controlsMaxBytes+1))
	f.git("add", "big.dat")
	f.git("commit", "-qm", "large tracked file")
	var decisions, literals atomic.Int32
	informal := orderLiteralInformal()
	f.Prov.route = func(req map[string]any) *shpStep {
		switch {
		case decisionRequest(req):
			decisions.Add(1)
		case literalRequest(req):
			literals.Add(1)
			return &informal
		}
		return nil
	}
	exit, err := f.shape(orderCodeRequest)
	if err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	want := fmt.Sprint([][]string{{"decision_record", "decision_evidence", "contract_review"}, {"decision_record", "contract_review"}, {"decision_record"}})
	if got := fmt.Sprint(refusalGates(f)); got != want {
		t.Fatalf("refusals %s, want %s", got, want)
	}
	if gotD, gotL := decisions.Load(), literals.Load(); gotD != 1 || gotL != 1 {
		t.Fatalf("model check calls: decision=%d literal=%d, want 1 each (only for round 4)", gotD, gotL)
	}
}

// The same refusal repeated without fixing anything still ends the shaping.
func TestUnfixedCombinedRefusalStillEndsTheShaping(t *testing.T) {
	parallel(t)
	b := retryBudget{limit: 3}
	set := []gateProblems{{"a", []string{"1", "2"}}, {"b", []string{"3"}}}
	if b.refuseSet(set) || b.refuseSet(set) || !b.refuseSet(set) {
		t.Fatalf("budget %+v", b)
	}
}

func TestRetryBudgetProgressIsComparedByProblems(t *testing.T) {
	parallel(t)
	b := retryBudget{limit: 3}
	rounds := [][]gateProblems{
		{{"a", []string{"1", "2"}}, {"b", []string{"3"}}, {"c", []string{"4"}}},
		{{"a", []string{"1", "2"}}, {"b", []string{"3"}}},
		{{"a", []string{"1"}}, {"b", []string{"3"}}},
		{{"a", []string{"1"}}},
	}
	for i, r := range rounds {
		if b.refuseSet(r) {
			t.Fatalf("round %d stopped the shaping: %+v", i+1, b)
		}
		if b.consecutive != 1 && i > 0 {
			t.Fatalf("round %d consecutive %d", i+1, b.consecutive)
		}
	}
	if b.total != 4 {
		t.Fatalf("total %d", b.total)
	}
	// A single gate keeps today's rule: the same gate repeats whatever its problems say.
	s := retryBudget{limit: 3}
	s.refuse("a")
	s.refuse("a")
	if !s.refuse("a") {
		t.Fatalf("budget %+v", s)
	}
}

func batchWithControls(base map[string]any, controls string) map[string]any {
	files := append([]any{}, base["files"].([]any)...)
	files = append(files, map[string]any{
		"path":    ".kogen/intents/is-even/controls.json",
		"content": controls,
	})
	return map[string]any{"files": files}
}

func TestLiteralRefusalWithCleanReadinessRunsContractReview(t *testing.T) {
	parallel(t)
	pkg := batchWithControls(shpFiles(), `{"correct":{"files":{"app.txt":"still-red\n"}},"wrong":[]}`)
	f := newShpFx(t, shpSubmit("c1", pkg), shpSubmit("c2", pkg), shpSubmit("c3", pkg))
	literal := orderLiteralRefusal()
	f.Prov.route = func(req map[string]any) *shpStep {
		if literalRequest(req) {
			return &literal
		}
		return nil
	}
	f.Prov.contract = []shpStep{
		ccReview("r1", ccContradiction()),
		ccConfirm("v1", ccVerdict(1, "confirmed", "contradicts")),
		ccReview("r2", ccContradiction()),
		ccConfirm("v2", ccVerdict(1, "confirmed", "contradicts")),
	}
	if _, err := f.shape(orderCodeRequest); err == nil {
		t.Fatal("a refused package was published")
	}
	reqs := f.Prov.requests()
	if len(reqs) < 2 {
		t.Fatalf("got %d shaper requests, want at least 2", len(reqs))
	}
	fed := shpOutputs(reqs[1])["c1"]
	li, ci := strings.Index(fed, "Literal check: "), strings.Index(fed, "Contract check: ")
	if li < 0 || ci < 0 || li >= ci {
		t.Fatalf("got feedback without Literal check before Contract check:\n%s", fed)
	}
	rounds := refusalGates(f)
	if len(rounds) == 0 || strings.Join(rounds[0], ",") != "literal_check,contract_review" {
		t.Fatalf("got round 1 gates %v, want [literal_check contract_review]", rounds)
	}
	events := f.events()
	refused := shpNamed(events, "submission_refused")
	if len(refused) < 2 {
		t.Fatalf("got %d submission_refused events, want at least 2", len(refused))
	}
	shpEq(t, "round 1 shared total", refused[0]["total"], refused[1]["total"])
	shpEq(t, "total contract_review events", len(shpNamed(events, "contract_review")), 1)
	shpEq(t, "total wrong_implementation_check events", len(shpNamed(events, "wrong_implementation_check")), 0)
}

func TestStaticRefusalWithCleanReadinessRunsWrongImplementationAndCachesReview(t *testing.T) {
	parallel(t)
	bad1 := shpFiles()
	bad1["files"].([]any)[2].(map[string]any)["content"] = shpSteps + "\n// BAD\n"
	round1 := batchWithControls(bad1, `{"correct":{"files":{"app.txt":"still-red\n"}},"wrong":[]}`)
	bad2 := shpFiles()
	bad2["files"].([]any)[2].(map[string]any)["content"] = shpSteps + "\n// BAD\n"
	round2 := batchWithControls(bad2, `{"correct":{"files":{"app.txt":"green\n"}},"wrong":[]}`)
	f := newShpFx(t, shpSubmit("c1", round1), shpSubmit("c2", round2), shpSubmit("c3", round2), shpSubmit("c4", round2))
	f.setFeatureReport("pass-report", shpFeature, "PASSED", 0)
	f.setFeatureReport("report", shpFeature, "FAILED", 1)
	script := fmt.Sprintf(`#!/bin/sh
case "$KOGEN_ACCEPTANCE_FEATURES" in */check.feature) : > "$KOGEN_ACCEPTANCE_REPORT"; exit 0;; esac
if grep -q '^green$' app.txt; then
  cp '%[1]s/pass-report' "$KOGEN_ACCEPTANCE_REPORT"
  exit 0
fi
cp '%[1]s/report' "$KOGEN_ACCEPTANCE_REPORT"
exit 1
`, f.Aux)
	f.write("accept.sh", script)
	if err := os.Chmod(filepath.Join(f.Root, "accept.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n    - name: unit\n      run: 'true'\n    - name: steps\n      run: '! grep -q BAD features/steps/is-even__steps.js'\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "static and accept fixture")
	if _, err := f.shape("Add calc.is_even(n). Non-integers raise TypeError."); err == nil {
		t.Fatal("a refused package was published")
	}
	reqs := f.Prov.requests()
	if len(reqs) < 2 {
		t.Fatalf("got %d shaper requests, want at least 2", len(reqs))
	}
	fed := shpOutputs(reqs[1])["c1"]
	si, wi := strings.Index(fed, "Static checks: "), strings.Index(fed, "Wrong-implementation check: ")
	if si < 0 || wi < 0 || si >= wi {
		t.Fatalf("got feedback without Static checks before Wrong-implementation check:\n%s", fed)
	}
	events := f.events()
	shpEq(t, "total contract_review events", len(shpNamed(events, "contract_review")), 1)
	if got := len(shpNamed(events, "wrong_implementation_check")); got < 2 {
		t.Fatalf("got %d wrong_implementation_check events, want at least 2", got)
	}
	if !strings.Contains(f.Stderr.String(), "kogen: contract review reused: review input unchanged") {
		t.Fatalf("stderr lacked cached contract review reuse:\n%s", f.Stderr.String())
	}
}

func TestContractReviewDoesNotRunOnReadinessOrHeldRuleRefusal(t *testing.T) {
	parallel(t)
	t.Run("readiness refusal", func(t *testing.T) {
		parallel(t)
		pkg := shpFiles()
		f := newShpFx(t, shpSubmit("c1", pkg), shpSubmit("c2", pkg), shpSubmit("c3", pkg))
		literal := orderLiteralRefusal()
		f.Prov.route = func(req map[string]any) *shpStep {
			if literalRequest(req) {
				return &literal
			}
			return nil
		}
		f.Prov.contract = []shpStep{
			ccReview("r1", ccContradiction()),
			ccConfirm("v1", ccVerdict(1, "confirmed", "contradicts")),
		}
		f.setReport("UNDEFINED", 1)
		if _, err := f.shape(orderCodeRequest); err == nil {
			t.Fatal("a refused package was published")
		}
		events := f.events()
		shpEq(t, "contract_review events", len(shpNamed(events, "contract_review")), 0)
		shpEq(t, "wrong_implementation_check events", len(shpNamed(events, "wrong_implementation_check")), 0)
		fed := shpOutputs(f.Prov.requests()[1])["c1"]
		if !strings.Contains(fed, "Literal check: ") || !strings.Contains(fed, "not ready:") {
			t.Fatalf("got feedback lacking Literal check and not ready:\n%s", fed)
		}
	})

	t.Run("held rule refusal", func(t *testing.T) {
		parallel(t)
		f := newShpFx(t)
		literal := orderLiteralRefusal()
		f.Prov.route = func(req map[string]any) *shpStep {
			if literalRequest(req) {
				return &literal
			}
			return nil
		}
		f.Prov.contract = []shpStep{
			ccReview("r1", ccContradiction()),
			ccConfirm("v1", ccVerdict(1, "confirmed", "contradicts")),
		}
		sh := f.shaping()
		sh.request = orderCodeRequest
		sh.role = sh.cfg.Models["shape"]
		sh.started = time.Now()
		sh.submissions = 1
		sh.contractSessions = map[string]int{}
		sh.contractChecked = map[string]bool{}
		sh.contractRefused = map[string]contractConfirmed{}
		sh.rd = &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: sh.cfg, Tools: fixtureTools(f.S), Evidence: sh.ev}
		var files []string
		for _, file := range shpFiles()["files"].([]any) {
			m := file.(map[string]any)
			p, content := m["path"].(string), m["content"].(string)
			if strings.HasSuffix(p, "/intent.md") {
				content = strings.Replace(content,
					"- Non-integers raise TypeError. (source: request)",
					"- Non-integers raise TypeError. (evidence: no/such/file.go) (source: request)", 1)
			}
			sh.proposed[p] = content
			files = append(files, p)
		}
		if _, _, err := sh.checkSubmission(context.Background(), files); err != nil {
			t.Fatal(err)
		}
		if sh.ready != nil || sh.lastFresh {
			t.Fatalf("got ready=%v lastFresh=%v after refused submission, want nil and false", sh.ready, sh.lastFresh)
		}
		events := f.events()
		shpEq(t, "contract_review events", len(shpNamed(events, "contract_review")), 0)
		shpEq(t, "wrong_implementation_check events", len(shpNamed(events, "wrong_implementation_check")), 0)
	})
}
