package shape

import (
	"encoding/base64"
	"strings"
	"testing"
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

func replacementOf(path, content string) map[string]any {
	return map[string]any{"files": []any{map[string]any{"path": path, "content": content}}}
}

// An edit of an earlier Intent's file that the prose requires but nothing declares goes back to
// the shaper; declaring it with the new content ends ready, the earlier file is not written, and
// the card shows the exact replacement.
func TestShapeDeclaredEditOfAnEarlierIntentFileEndsReadyAndIsOnTheCard(t *testing.T) {
	parallel(t)
	newSteps := "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', function () {});\n"
	f := newShpFx(t,
		shpSubmit("c1", isEvenWith("The merge step in "+oldCalcSteps+" no longer holds.")),
		shpSubmit("c2", replacementOf(oldCalcSteps, newSteps)),
		shpAck("c3"))
	f.withOldCalc()
	before := f.read(oldCalcSteps)
	exit, err := f.shape("Remove merge from the calculator.")
	if err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	if !anyContains(f.allToolOutputs(), oldCalcSteps+" belongs to an earlier Intent and is named without a declaration") {
		t.Fatalf("the undeclared edit was not returned to the shaper: %q", f.allToolOutputs())
	}
	if !anyContains(f.allToolOutputs(), "if it needs no change, leave its path out of the Intent text, also out of sentences that say it stays as it is") {
		t.Fatalf("the undeclared edit refusal did not name the no-change option: %q", f.allToolOutputs())
	}
	shpEq(t, "earlier file", f.read(oldCalcSteps), before)
	rows := f.read(".kogen/intents/is-even/protected-changes.json")
	for _, want := range []string{`"path": "` + oldCalcSteps + `"`, base64.StdEncoding.EncodeToString([]byte(before)), base64.StdEncoding.EncodeToString([]byte(newSteps))} {
		shpContains(t, "protected-changes.json", rows, want)
	}
	if exit, err := f.approveAs(""); err != nil || exit != 5 {
		t.Fatalf("card: %d %v\n%s", exit, err, f.Stdout)
	}
	card := f.Stdout.String()
	for _, want := range []string{"Protected replacements\n  - " + oldCalcSteps + "\n", "      - Then('old-calc: merge', function () {});\n", "      + Then('old-calc: add', function () {});\n"} {
		shpContains(t, "card", card, want)
	}
	if exit, err := f.approveAs(f.packageHash()); err != nil || exit != 0 {
		t.Fatalf("approval: %d %v\n%s", exit, err, f.Stdout)
	}
	if f.approvalField("protected_diff_sha256") == "" {
		t.Fatal("the approval does not bind the replacement")
	}
}

// A whole retirement of every file of a multi-scenario earlier Intent is accepted by its
// sentences alone: the request names no path and says nothing about preserving coverage.
func TestShapeRetiresAnEarlierMultiScenarioIntentByItsSentences(t *testing.T) {
	parallel(t)
	prose := "This change retires " + oldCalcFeature + ".\nThis change retires " + oldCalcSteps + ".\nThis change retires " + oldCalcIntent + "."
	f := newShpFx(t, shpSubmit("c1", isEvenWith(prose)), shpAck("c2"))
	f.withOldCalc()
	exit, err := f.shape("Remove the calculator merge and keep unrelated valid coverage.")
	if err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	if f.exists(".kogen/intents/is-even/protected-changes.json") {
		t.Fatal("a retirement writes no replacement")
	}
	if exit, err := f.approveAs(""); err != nil || exit != 5 {
		t.Fatalf("card: %d %v\n%s", exit, err, f.Stdout)
	}
	shpContains(t, "card", f.Stdout.String(), "Retired earlier Intent files\n  - "+oldCalcFeature+"\n  - "+oldCalcSteps+"\n  - "+oldCalcIntent+"\n")
}

// A deletion of an earlier Intent's file that the prose requires but no sentence declares goes
// back to the shaper with the sentence to write; a blocked report for an earlier file is turned
// back with the two ways to declare it.
func TestShapeReturnsAnUndeclaredDeletionAndABlockedEarlierFile(t *testing.T) {
	parallel(t)
	f := newShpFx(t,
		shpSubmit("c1", isEvenWith("Build deletes "+oldCalcFeature+".")),
		shpSubmit("c2", map[string]any{"blocked": map[string]any{"paths": []any{oldCalcSteps}, "reason": "the merge steps go"}}),
		shpSubmit("c3", isEvenWith("This change retires "+oldCalcFeature+".")),
		shpAck("c4"))
	f.withOldCalc()
	exit, err := f.shape("Remove merge.")
	if err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	outputs := f.allToolOutputs()
	if !anyContains(outputs, `add the standalone sentence "This change retires `+oldCalcFeature+`."`) {
		t.Fatalf("the undeclared deletion was not returned: %q", outputs)
	}
	if !anyContains(outputs, "blocked path "+oldCalcSteps+" belongs to an earlier Intent and is not a reason to block") {
		t.Fatalf("the blocked report was not turned back: %q", outputs)
	}
}

// A replacement whose content is the file as it is, is returned as a problem.
func TestShapeReturnsAReplacementThatChangesNothing(t *testing.T) {
	parallel(t)
	f := newShpFx(t, shpSubmit("c1", replacementOf(oldCalcSteps, "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', function () {});\nThen('old-calc: merge', function () {});\n")), shpSubmit("c2", shpFiles()), shpAck("c3"))
	f.withOldCalc()
	if exit, err := f.shape("Add calc.is_even(n)."); err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	if !anyContains(f.allToolOutputs(), oldCalcSteps+": the submitted content equals the file as it is") {
		t.Fatalf("%q", f.allToolOutputs())
	}
}
