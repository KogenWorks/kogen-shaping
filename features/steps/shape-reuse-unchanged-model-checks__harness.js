'use strict';
module.exports = String.raw`package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

const (
	rucPresentRequest  = "Add calc.is_even(n). Non-integers raise " + "\x60" + "TypeError" + "\x60" + "."
	rucMissingRequest  = "Add calc.is_even(n). Raise " + "\x60" + "ZeroDivisionError" + "\x60" + " for 0."
	rucContractRequest = "Add calc.is_even(n) that returns True for even integers."
)

func rucBaseFiles(controls string) []any {
	files := []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
	}
	if controls != "" {
		files = append(files, map[string]any{"path": ".kogen/intents/is-even/controls.json", "content": controls})
	}
	return files
}

func rucPkg(files ...map[string]any) map[string]any {
	out := make([]any, len(files))
	for i, f := range files {
		out[i] = f
	}
	return map[string]any{"files": out}
}

func rucCleanReviewWithProp() func(int, string) (executor.RoundResult, error) {
	return result(map[string]any{
		"findings":    []any{},
		"environment": []any{},
		"properties": []any{map[string]any{
			"property":   "even numbers return true",
			"kind":       "new",
			"observable": true,
			"request":    rucContractRequest,
			"scenarios":  []any{"Even numbers"},
			"decision":   "",
			"issues":     []any{},
		}},
	})
}

func rucContradictionReview() func(int, string) (executor.RoundResult, error) {
	return result(map[string]any{
		"findings": []any{map[string]any{
			"scenario":    "Even numbers",
			"expectation": map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "quote": "Given is-even: the number 4"},
			"contract":    map[string]any{"path": ".kogen/intents/is-even/intent.md", "quote": "returns True for even integers"},
			"why":         "contradicts the contract",
		}},
		"environment": []any{},
	})
}

func rucConfirmContradiction() func(int, string) (executor.RoundResult, error) {
	return result(map[string]any{
		"verdicts": []any{map[string]any{
			"finding": 1,
			"verdict": "confirmed",
			"why":     "confirmed contradiction",
		}},
	})
}

func rucCleanReviewEmpty() func(int, string) (executor.RoundResult, error) {
	return result(map[string]any{
		"findings":    []any{},
		"environment": []any{},
		"properties":  []any{},
	})
}

func rucRun(t *testing.T, name, request, status string, code int, x *shapeExec) map[string]any {
	f := newShpFx(t)
	f.useExternalShape()
	f.setFeatureReport("report", shpFeature, status, code)
	f.write("big.dat", strings.Repeat("x", 70000))
	f.git("add", "big.dat")
	f.git("commit", "-qm", "large fixture")
	f.newSession()
	exit, err := Shape(context.Background(), f.S, ShapeInput{
		Project:  f.Root,
		Tools:    fixtureTools(f.S),
		Slug:     shpSlug,
		Request:  request,
		Client:   f.Client,
		External: x.external(),
	})
	feedbacks := make([]string, 0)
	for i := 1; i < len(x.inputs); i++ {
		feedbacks = append(feedbacks, x.inputs[i].Feedback)
	}
	var wrongResults []string
	for _, ev := range shpNamed(f.events(), "wrong_implementation_check") {
		if r, ok := ev["result"].(string); ok {
			wrongResults = append(wrongResults, r)
		}
	}
	published := exit == 0 && err == nil && strings.Contains(f.Stdout.String(), "Next: kogen intent approve is-even")
	refused := len(shpNamed(f.events(), "submission_refused"))
	return map[string]any{
		"case":              name,
		"exit":              exit,
		"err":               fmt.Sprint(err),
		"published":         published,
		"rounds":            len(x.inputs),
		"feedbacks":         feedbacks,
		"decision_calls":    x.decisionCalls,
		"literal_calls":     x.literalCalls,
		"contract_calls":    x.contractCalls,
		"wrong_impl_checks": wrongResults,
		"refused":           refused,
		"stderr":            f.Stderr.String(),
	}
}

func TestShapeReuseUnchangedModelChecksAcceptance(t *testing.T) {
	out := os.Getenv("RUC_OUT")
	if out == "" {
		t.Fatal("shape-reuse-unchanged-model-checks: RUC_OUT is empty")
	}
	badControls := string(mustJSON(map[string]any{
		"correct": map[string]any{"files": map[string]any{"calc.js": "// ok\n"}},
		"wrong": []any{map[string]any{
			"name":     "broken",
			"scenario": "Even numbers",
			"step":     "Then is-even: it is even",
			"files":    map[string]any{"calc.js": "// wrong\n"},
		}},
	}))
	unproven := []any{map[string]any{"scenario": "Even numbers", "needs": "big.dat"}, map[string]any{"scenario": "Odd numbers", "needs": "big.dat"}}
	goodControls := string(mustJSON(map[string]any{"deferred": "too large for synthetic fixture", "unproven": unproven}))
	firstDeferred := string(mustJSON(map[string]any{"deferred": "first", "unproven": unproven}))
	secondDeferred := string(mustJSON(map[string]any{"deferred": "second", "unproven": unproven}))
	var mu sync.Mutex
	seen := map[string]any{}
	record := func(name string, obs map[string]any) {
		mu.Lock()
		seen[name] = obs
		mu.Unlock()
	}
	t.Run("cases", func(t *testing.T) {
		t.Run("literal-present", func(t *testing.T) {
			x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
				result(map[string]any{"files": rucBaseFiles("")}),
			}}
			record("literal-present", rucRun(t, "literal-present", rucPresentRequest, "PASSED", 0, x))
		})
		t.Run("literal-missing", func(t *testing.T) {
			fixedIntent := strings.Replace(shpScopedIntentMD,
				"- Non-integers raise TypeError. (source: request)",
				"- Non-integers raise TypeError. (source: request)\n- Raise ZeroDivisionError for 0. (source: request)", 1)
			x := &shapeExec{
				t: t,
				rounds: []func(int, string) (executor.RoundResult, error){
					result(map[string]any{"files": rucBaseFiles("")}),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": fixedIntent})),
				},
				literal: []func(int, string) (executor.RoundResult, error){
					result(map[string]any{"items": []any{map[string]any{
						"literal":       "ZeroDivisionError",
						"source":        "request",
						"source_quote":  "Raise ZeroDivisionError for 0.",
						"package_value": "",
						"why":           "required",
						"status":        "required",
					}}}),
				},
			}
			record("literal-missing", rucRun(t, "literal-missing", rucMissingRequest, "PASSED", 0, x))
		})
		t.Run("contract-reuse-controls", func(t *testing.T) {
			x := &shapeExec{
				t: t,
				rounds: []func(int, string) (executor.RoundResult, error){
					result(map[string]any{"files": rucBaseFiles(badControls)}),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/controls.json", "content": goodControls})),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD})),
				},
				contract: []func(int, string) (executor.RoundResult, error){
					rucCleanReviewWithProp(),
				},
			}
			record("contract-reuse-controls", rucRun(t, "contract-reuse-controls", rucContractRequest, "FAILED", 1, x))
		})
		t.Run("contract-rerun-intent", func(t *testing.T) {
			editedIntent := shpScopedIntentMD + "\nNothing else changes.\n"
			x := &shapeExec{
				t: t,
				rounds: []func(int, string) (executor.RoundResult, error){
					result(map[string]any{"files": rucBaseFiles("")}),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": editedIntent})),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": editedIntent})),
				},
				contract: []func(int, string) (executor.RoundResult, error){
					rucCleanReviewEmpty(),
				},
			}
			record("contract-rerun-intent", rucRun(t, "contract-rerun-intent", rucContractRequest, "FAILED", 1, x))
		})
		t.Run("contract-rerun-feature", func(t *testing.T) {
			x := &shapeExec{
				t: t,
				rounds: []func(int, string) (executor.RoundResult, error){
					result(map[string]any{"files": rucBaseFiles("")}),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature + "\n# edited\n"})),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD})),
				},
				contract: []func(int, string) (executor.RoundResult, error){
					rucCleanReviewEmpty(),
				},
			}
			record("contract-rerun-feature", rucRun(t, "contract-rerun-feature", rucContractRequest, "FAILED", 1, x))
		})
		t.Run("contract-rerun-steps", func(t *testing.T) {
			x := &shapeExec{
				t: t,
				rounds: []func(int, string) (executor.RoundResult, error){
					result(map[string]any{"files": rucBaseFiles("")}),
					result(rucPkg(map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps + "\n// edited\n"})),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD})),
				},
				contract: []func(int, string) (executor.RoundResult, error){
					rucCleanReviewEmpty(),
				},
			}
			record("contract-rerun-steps", rucRun(t, "contract-rerun-steps", rucContractRequest, "FAILED", 1, x))
		})
		t.Run("contract-contradiction", func(t *testing.T) {
			x := &shapeExec{
				t: t,
				rounds: []func(int, string) (executor.RoundResult, error){
					result(map[string]any{"files": rucBaseFiles(firstDeferred)}),
					result(rucPkg(map[string]any{"path": ".kogen/intents/is-even/controls.json", "content": secondDeferred})),
				},
				contract: []func(int, string) (executor.RoundResult, error){
					rucContradictionReview(),
					rucConfirmContradiction(),
					rucCleanReviewEmpty(),
				},
			}
			record("contract-contradiction", rucRun(t, "contract-contradiction", rucContractRequest, "PASSED", 0, x))
		})
	})
	b, err := json.MarshalIndent(seen, "", "  ")
	if err == nil {
		err = os.WriteFile(out, b, 0o644)
	}
	if err != nil {
		t.Fatalf("shape-reuse-unchanged-model-checks: writing observations to %s: %v", out, err)
	}
}
`;
