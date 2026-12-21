package shape

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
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
