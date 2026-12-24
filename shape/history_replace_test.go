package shape

import (
	"encoding/base64"
	"os"
	"path/filepath"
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

func oldCalcPatch(from, to string) string {
	return "--- a/" + oldCalcSteps + "\n" +
		"+++ b/" + oldCalcSteps + "\n" +
		"@@ -1,3 +1,3 @@\n" +
		" const { Then } = require('@cucumber/cucumber');\n" +
		" Then('old-calc: add', function () {});\n" +
		"-" + from + "\n" +
		"+" + to + "\n"
}

func TestShapePatchReplacementMatchesWholeContentAndLeavesCheckoutUntouched(t *testing.T) {
	parallel(t)
	const oldLine = "Then('old-calc: merge', function () {});"
	const newLine = "Then('old-calc: join', function () {});"
	const wholeNew = "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', function () {});\n" + newLine + "\n"

	whole := isEvenWith("Update " + oldCalcSteps + ".")
	whole["files"] = append(whole["files"].([]any), map[string]any{"path": oldCalcSteps, "content": wholeNew})
	fw := newShpFx(t, shpSubmit("c1", whole), shpAck("c2"))
	fw.withOldCalc()
	if exit, err := fw.shape("Rename merge to join."); err != nil || exit != 0 {
		t.Fatalf("whole: exit %d, err %v\n%s", exit, err, fw.Stderr)
	}
	wantRows := fw.read(".kogen/intents/is-even/protected-changes.json")

	patched := isEvenWith("Update " + oldCalcSteps + ".")
	patched["files"] = append(patched["files"].([]any), map[string]any{"path": oldCalcSteps, "patch": oldCalcPatch(oldLine, newLine)})
	fp := newShpFx(t, shpSubmit("c1", patched), shpAck("c2"))
	fp.withOldCalc()
	before := fp.read(oldCalcSteps)
	if exit, err := fp.shape("Rename merge to join."); err != nil || exit != 0 {
		t.Fatalf("patch: exit %d, err %v\n%s", exit, err, fp.Stderr)
	}
	shpEq(t, "protected-changes.json", fp.read(".kogen/intents/is-even/protected-changes.json"), wantRows)
	shpEq(t, "checkout file", fp.read(oldCalcSteps), before)
}

func TestShapePatchRefusalRetainsOtherFilesAndAllowsCorrectedPatchRetry(t *testing.T) {
	parallel(t)
	const oldLine = "Then('old-calc: merge', function () {});"
	const newLine = "Then('old-calc: join', function () {});"
	cases := []struct {
		name  string
		patch string
	}{
		{
			name:  "bad context",
			patch: "--- a/" + oldCalcSteps + "\n+++ b/" + oldCalcSteps + "\n@@ -1,3 +1,3 @@\n // wrong\n-// missing\n+// join\n // footer\n",
		},
		{
			name:  "no change",
			patch: "--- a/" + oldCalcSteps + "\n+++ b/" + oldCalcSteps + "\n@@ -1,3 +1,3 @@\n const { Then } = require('@cucumber/cucumber');\n Then('old-calc: add', function () {});\n " + oldLine + "\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			first := isEvenWith("Update " + oldCalcSteps + ".")
			first["files"] = append(first["files"].([]any), map[string]any{"path": oldCalcSteps, "patch": tc.patch})
			retry := map[string]any{"files": []any{map[string]any{"path": oldCalcSteps, "patch": oldCalcPatch(oldLine, newLine)}}}
			f := newShpFx(t, shpSubmit("c1", first), shpSubmit("c2", retry), shpAck("c3"))
			f.withOldCalc()
			if exit, err := f.shape("Rename merge to join."); err != nil || exit != 0 {
				t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
			}
			if !anyContains(f.allToolOutputs(), oldCalcSteps+":") {
				t.Fatalf("expected refusal naming %s, got %q", oldCalcSteps, f.allToolOutputs())
			}
			if !f.exists(".kogen/intents/is-even/protected-changes.json") {
				t.Fatal("expected protected-changes.json after retry")
			}
		})
	}
}

func TestShapeProposeFilesAcceptsPatchAndRejectsFromProbeWithPatch(t *testing.T) {
	parallel(t)
	const oldLine = "Then('old-calc: merge', function () {});"
	const newLine = "Then('old-calc: join', function () {});"

	f := newShpFx(t,
		pfInspectAnd(pfPropose("p1", map[string]any{"path": oldCalcSteps, "patch": oldCalcPatch(oldLine, newLine)})),
		shpSubmit("c1", isEvenWith("Update "+oldCalcSteps+".")),
		shpAck("c2"))
	f.withOldCalc()
	if exit, err := f.shape("Rename merge to join."); err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	if !f.exists(".kogen/intents/is-even/protected-changes.json") {
		t.Fatal("expected protected-changes.json from propose_files patch")
	}

	sh := &shaping{probeOutputs: map[string]capturedProbeOutput{"probe-output-1": {}}}
	_, msg := sh.expandProbeOutputs([]any{map[string]any{"path": oldCalcSteps, "patch": oldCalcPatch(oldLine, newLine), "from_probe": "probe-output-1"}})
	if !strings.Contains(msg, "patch") || !strings.Contains(msg, "from_probe") {
		t.Fatalf("got %q, want refusal naming patch and from_probe", msg)
	}
}

func TestShapePatchHardValidationRetainsNothing(t *testing.T) {
	parallel(t)
	const oldLine = "Then('old-calc: merge', function () {});"
	const newLine = "Then('old-calc: join', function () {});"
	cases := []struct {
		name string
		item map[string]any
		want string
	}{
		{
			name: "non-earlier file",
			item: map[string]any{"path": pfIntentPath, "patch": oldCalcPatch(oldLine, newLine)},
			want: pfIntentPath,
		},
		{
			name: "content and patch",
			item: map[string]any{"path": oldCalcSteps, "content": "x", "patch": oldCalcPatch(oldLine, newLine)},
			want: oldCalcSteps,
		},
		{
			name: "oversize patch result",
			item: map[string]any{
				"path":  oldCalcSteps,
				"patch": "--- a/" + oldCalcSteps + "\n+++ b/" + oldCalcSteps + "\n@@ -1,3 +1,4 @@\n const { Then } = require('@cucumber/cucumber');\n Then('old-calc: add', function () {});\n " + oldLine + "\n+// " + strings.Repeat("x", 66000) + "\n",
			},
			want: oldCalcSteps + ": a replacement of an earlier Intent's file may hold at most 65536 bytes",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			files := shpFiles()
			if tc.item["path"] == pfIntentPath {
				files["files"].([]any)[0] = tc.item
			} else {
				files["files"] = append(files["files"].([]any), tc.item)
			}
			f := newShpFx(t, shpSubmit("c1", files), shpSubmit("c2", map[string]any{"questions": []any{shpQuestion("Stop?")}}), shpUI(1))
			f.withOldCalc()
			if _, err := f.shape("Rename merge to join."); err != nil {
				t.Fatal(err)
			}
			if !anyContains(f.allToolOutputs(), tc.want) {
				t.Fatalf("expected %q in %q", tc.want, f.allToolOutputs())
			}
			if got := f.custody(pfFeaturePath); got != "" {
				t.Fatalf("expected no retained feature, got %q", got)
			}
		})
	}
}

func TestShapePatchRejectsSymlinkReplacementAndRetainsNothing(t *testing.T) {
	parallel(t)
	secretPath := filepath.Join(t.TempDir(), "secret.txt")
	const secret = "TOP-SECRET-VALUE"
	if err := os.WriteFile(secretPath, []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}
	symlinkPatch := "diff --git a/" + oldCalcSteps + " b/" + oldCalcSteps + "\n" +
		"deleted file mode 100644\n" +
		"--- a/" + oldCalcSteps + "\n" +
		"+++ /dev/null\n" +
		"@@ -1,3 +0,0 @@\n" +
		"-const { Then } = require('@cucumber/cucumber');\n" +
		"-Then('old-calc: add', function () {});\n" +
		"-Then('old-calc: merge', function () {});\n" +
		"diff --git a/" + oldCalcSteps + " b/" + oldCalcSteps + "\n" +
		"new file mode 120000\n" +
		"--- /dev/null\n" +
		"+++ b/" + oldCalcSteps + "\n" +
		"@@ -0,0 +1 @@\n" +
		"+" + secretPath + "\n" +
		"\\ No newline at end of file\n"
	files := shpFiles()
	files["files"] = append(files["files"].([]any), map[string]any{"path": oldCalcSteps, "patch": symlinkPatch})
	f := newShpFx(t, shpSubmit("c1", files), shpSubmit("c2", map[string]any{"questions": []any{shpQuestion("Stop?")}}), shpUI(1))
	f.withOldCalc()
	if _, err := f.shape("Rename merge to join."); err != nil {
		t.Fatal(err)
	}
	if !anyContains(f.allToolOutputs(), oldCalcSteps+": patch must leave a regular file in place") {
		t.Fatalf("expected symlink refusal, got %q", f.allToolOutputs())
	}
	if anyContains(f.allToolOutputs(), secret) {
		t.Fatalf("symlink target leaked into tool output: %q", f.allToolOutputs())
	}
	if got := f.custody(pfFeaturePath); got != "" {
		t.Fatalf("expected no retained feature, got %q", got)
	}
}

// The original content of a file withdraws the replacement an earlier call kept, with the copy
// that call wrote into the checkout; a check_package call only views the withdrawal.
func TestShapeWithdrawsAKeptReplacement(t *testing.T) {
	parallel(t)
	const newSteps = "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', function () {});\n"
	const original = "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', function () {});\nThen('old-calc: merge', function () {});\n"
	const sidecar = ".kogen/intents/is-even/protected-changes.json"

	first := isEvenWith("Update the calculator.")
	first["files"] = append(first["files"].([]any), pfFile(oldCalcSteps, newSteps))
	f := newShpFx(t,
		shpSubmit("c1", first),
		cpCheck("k1", map[string]any{"files": []any{pfFile(sidecar, "[]")}}),
		shpSubmit("c2", replacementOf(oldCalcSteps, original)),
		shpAck("c3"))
	f.withOldCalc()
	written := map[string]bool{}
	f.Prov.route = func(req map[string]any) *shpStep {
		for id := range shpOutputs(req) {
			if _, seen := written[id]; !seen {
				written[id] = f.exists(sidecar)
			}
		}
		return nil
	}
	if exit, err := f.shape("Add calc.is_even(n)."); err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	if !written["c1"] || !written["k1"] {
		t.Fatalf("got replacement file after the first submit %t and after check_package %t, want both", written["c1"], written["k1"])
	}
	if f.exists(sidecar) || f.custody(sidecar) != "" {
		t.Fatalf("got a replacement file after the withdrawal, want none: %q", f.allToolOutputs())
	}
	shpEq(t, "earlier file", f.read(oldCalcSteps), original)
}
