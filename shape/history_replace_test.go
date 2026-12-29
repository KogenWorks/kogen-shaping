package shape

import (
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

const (
	oldCalcFeature = ".kogen/intents/old-calc/acceptance.feature"
	oldCalcIntent  = ".kogen/intents/old-calc/intent.md"
	oldCalcSteps   = "features/steps/old-calc__steps.js"
)

func (f *shpFx) withOldCalc() {
	f.t.Helper()
	f.write(oldCalcIntent, "# Old\n\nSlug: old-calc\nModel: not applicable — test\nAcceptance:\n- "+oldCalcFeature+"\n- "+oldCalcSteps+"\n\nOld.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Old: test (scenario)\n\n## Feasibility\n- none\n")
	f.write(oldCalcFeature, "Feature: Old\n  Scenario: Add\n    Then old-calc: add\n  Scenario: Merge\n    Then old-calc: merge\n")
	f.write(oldCalcSteps, "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', function () {});\nThen('old-calc: merge', function () {});\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "earlier Intent")
}

func isEvenWith(prose string) map[string]any {
	files := shpFiles()
	text := strings.Replace(shpScopedIntentMD, "calc.is_even(n) returns True for even integers.\n", "calc.is_even(n) returns True for even integers.\n\n"+prose+"\n", 1)
	files["files"].([]any)[0] = map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": text}
	return files
}

func TestRetiredProtectedChangesAndPatchAreRefused(t *testing.T) {
	f := newShpFx(t)
	f.withOldCalc()
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	sh := &shaping{
		root:     f.Root,
		slug:     "is-even",
		cfg:      cfg,
		proposed: map[string]string{},
	}
	_, problems, err := sh.validateParts(map[string]any{
		"files": []any{
			map[string]any{"path": ".kogen/intents/is-even/protected-changes.json", "content": "[]"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), "retired") {
		t.Fatalf("protected-changes.json: got %v, want retired refusal", problems)
	}
	_, problems, err = sh.validateParts(map[string]any{
		"files": []any{
			map[string]any{"path": oldCalcSteps, "patch": "--- a/" + oldCalcSteps + "\n+++ b/" + oldCalcSteps + "\n"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), "patch is not accepted") {
		t.Fatalf("patch: got %v, want patch refusal", problems)
	}
}
