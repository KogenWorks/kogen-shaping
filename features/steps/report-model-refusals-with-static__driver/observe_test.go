//go:build ignore

package shape

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-verification/verify"
)

func TestReportModelRefusalsWithStaticObservation(t *testing.T) {
	mode := os.Getenv("RMRWS_MODE")
	f := newShpFx(t)
	checkCmd := "! grep -q BAD features/steps/is-even__steps.js"
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n    - name: steps\n      run: '"+checkCmd+"'\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "static check")
	sh := f.shaping()
	sh.request, sh.role, sh.started, sh.submissions = orderCodeRequest, sh.cfg.Models["shape"], time.Now(), 1
	sh.rd = &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: sh.cfg, Tools: fixtureTools(f.S), Evidence: sh.ev}

	featureWithExamples := `Feature: Is even
  Scenario Outline: Even numbers
    Given is-even: the input <n>
    Then is-even: the result is <even>
    Examples:
      | n | even |
      | 3 | true |
`
	stepsWithExamples := `const {Given, Then} = require('@cucumber/cucumber');
Given('is-even: the input {int}', function () {});
Then('is-even: the result is true', function () {});
// BAD
`
	for _, file := range shpFiles()["files"].([]any) {
		m := file.(map[string]any)
		p := m["path"].(string)
		text := m["content"].(string)
		if mode == "all" && strings.HasSuffix(p, ".feature") {
			text = featureWithExamples
		}
		if strings.HasSuffix(p, ".js") {
			switch mode {
			case "selfcheck":
				text = "const { = require('@cucumber/cucumber');\n"
			case "all":
				text = stepsWithExamples
			default:
				text += "\n// BAD\n"
			}
		}
		f.write(p, text)
	}

	decisionPass := shpAnswer(shpCall("decision-check", SubmitDecisionCheckTool, map[string]any{"items": []any{map[string]any{
		"statement": "- Non-integers raise TypeError. (source: request)", "request_quotes": []any{"Non-integers raise TypeError."},
		"verdict": "follows", "intent_value": "", "request_value": "", "difference": "", "why": "ok"}}}))
	decisionRefuse := orderDecisionRefusal()
	literalRefuse := orderLiteralRefusal()
	literalPass := orderLiteralInformal()
	exampleRefuse := shpAnswer(shpCall("example-check", exampleTool, map[string]any{"items": []any{map[string]any{
		"scenario": "Even numbers", "expected": "true", "derived": "false", "verdict": "contradicts", "why": "3 is odd"}}}))

	exampleCalls := 0
	f.Prov.route = func(req map[string]any) *shpStep {
		if decisionRequest(req) {
			switch mode {
			case "literal", "static-only":
				return &decisionPass
			default:
				return &decisionRefuse
			}
		}
		if literalRequest(req) {
			switch mode {
			case "decision", "static-only":
				return &literalPass
			default:
				return &literalRefuse
			}
		}
		if slices.Contains(shpToolNames(req), exampleTool) {
			exampleCalls++
			return &exampleRefuse
		}
		return nil
	}

	sh.startBatch()
	if err := sh.postSubmitChecks(context.Background(), shpScopedIntentMD, "", "rmrws-package"); err != nil {
		t.Fatal(err)
	}
	text, _, _ := sh.settleHeld(sh.collectBatch())

	var gates, semantic []string
	var totals []any
	for _, e := range f.events() {
		name := e["event"].(string)
		if name == "submission_refused" {
			gates = append(gates, e["gate"].(string))
			totals = append(totals, e["total"])
		}
		if name == "static_checks" || name == "decision_check" || name == "literal_check" || name == "example_check" {
			semantic = append(semantic, name)
		}
	}
	report := map[string]any{
		"mode":               mode,
		"feedback":           text,
		"gates":              gates,
		"events":             semantic,
		"totals":             totals,
		"decision_calls":     len(f.Prov.decisionRequests()),
		"literal_calls":      len(f.Prov.literalRequests()),
		"example_calls":      exampleCalls,
		"pending_marks":      len(sh.pendingMarks),
		"notes":              len(sh.notes),
		"refused_statements": len(sh.refusedStatements),
	}
	b, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(os.Getenv("RMRWS_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
