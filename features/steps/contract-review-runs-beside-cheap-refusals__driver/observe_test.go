//go:build ignore

package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-verification/verify"
)

func crbcrWithControls(base map[string]any, controls string) map[string]any {
	files := append([]any{}, base["files"].([]any)...)
	files = append(files, map[string]any{
		"path":    ".kogen/intents/is-even/controls.json",
		"content": controls,
	})
	return map[string]any{"files": files}
}

func crbcrCollect(events []map[string]any, firstFeedback, stderr string) map[string]any {
	round1End := len(events)
	for i, e := range events {
		if e["event"] == "submission_refused" {
			if at, ok := e["attempt"].(float64); ok && int(at) == 1 {
				round1End = i + 1
			}
		}
	}
	round1Reviews := 0
	round1Wrong := 0
	totalReviews := 0
	totalWrong := 0
	var round1Totals []int
	var round1Gates []string
	for i, e := range events {
		name, _ := e["event"].(string)
		switch name {
		case "contract_review":
			totalReviews++
			if i < round1End {
				round1Reviews++
			}
		case "wrong_implementation_check":
			totalWrong++
			if i < round1End {
				round1Wrong++
			}
		case "submission_refused":
			if at, ok := e["attempt"].(float64); ok && int(at) == 1 {
				if tot, ok := e["total"].(float64); ok {
					round1Totals = append(round1Totals, int(tot))
				}
				if g, ok := e["gate"].(string); ok {
					round1Gates = append(round1Gates, g)
				}
			}
		}
	}
	return map[string]any{
		"first_feedback":           firstFeedback,
		"stderr":                   stderr,
		"round1_contract_reviews":  round1Reviews,
		"round1_wrong_impl_checks": round1Wrong,
		"total_contract_reviews":   totalReviews,
		"total_wrong_impl_checks":  totalWrong,
		"round1_refusal_totals":    round1Totals,
		"round1_refusal_gates":     round1Gates,
	}
}

func TestContractReviewRunsBesideCheapRefusalsObservation(t *testing.T) {
	out := os.Getenv("CRBCR_OUT")
	if out == "" {
		t.Skip("observation driver")
	}
	mode := os.Getenv("CRBCR_MODE")
	var result map[string]any

	switch mode {
	case "literal-contract":
		pkg := crbcrWithControls(shpFiles(), `{"correct":{"files":{"app.txt":"still-red\n"}},"wrong":[]}`)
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
		_, _ = f.shape(orderCodeRequest)
		fed := ""
		if reqs := f.Prov.requests(); len(reqs) > 1 {
			fed = shpOutputs(reqs[1])["c1"]
		}
		result = crbcrCollect(f.events(), fed, f.Stderr.String())

	case "static-wrong-impl":
		bad1 := shpFiles()
		bad1["files"].([]any)[2].(map[string]any)["content"] = shpSteps + "\n// BAD\n"
		round1 := crbcrWithControls(bad1, `{"correct":{"files":{"app.txt":"still-red\n"}},"wrong":[]}`)
		bad2 := shpFiles()
		bad2["files"].([]any)[2].(map[string]any)["content"] = shpSteps + "\n// BAD\n"
		round2 := crbcrWithControls(bad2, `{"correct":{"files":{"app.txt":"green\n"}},"wrong":[]}`)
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
		_, _ = f.shape("Add calc.is_even(n). Non-integers raise TypeError.")
		fed := ""
		if reqs := f.Prov.requests(); len(reqs) > 1 {
			fed = shpOutputs(reqs[1])["c1"]
		}
		result = crbcrCollect(f.events(), fed, f.Stderr.String())

	case "literal-readiness":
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
		_, _ = f.shape(orderCodeRequest)
		fed := ""
		if reqs := f.Prov.requests(); len(reqs) > 1 {
			fed = shpOutputs(reqs[1])["c1"]
		}
		result = crbcrCollect(f.events(), fed, f.Stderr.String())

	case "literal-rule":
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
		fed, _, err := sh.checkSubmission(context.Background(), files)
		if err != nil {
			t.Fatal(err)
		}
		result = crbcrCollect(f.events(), fed, f.Stderr.String())

	default:
		t.Fatalf("unknown mode %q", mode)
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
