package shape

import (
	"strings"
	"testing"
)

const (
	gardenSlug     = "add-garden-map"
	gardenDir      = ".kogen/intents/" + gardenSlug + "/"
	gardenControls = gardenDir + "controls.json"
	gardenIntent   = gardenDir + "intent.md"
	gardenReason   = "the pictures cannot be written as text"
)

const gardenProtectedNext = "Next: revise the request so it needs no edit to the files listed above, or review and commit those files outside Build, then shape again; preserve checks and actual check configuration. There is no protected-edit override.\n"

// gardenDraft is a submission that passes the early gates and is refused only later, for its
// empty-object controls.json, so that the draft stays on disk.
func gardenDraft() map[string]any {
	step := "features/steps/" + gardenSlug + "__steps.js"
	feature := "Feature: Garden map\n  Scenario: The map page shows the plants\n    Given add-garden-map: ten plant pictures\n    Then add-garden-map: the map page shows ten pictures\n"
	steps := "const { Given, Then } = require('@cucumber/cucumber');\nGiven('add-garden-map: ten plant pictures', function () {});\nThen('add-garden-map: the map page shows ten pictures', function () {});\n"
	intent := "# Add a garden map\n\nSlug: " + gardenSlug + "\nModel: not applicable — a static page without state\nAcceptance:\n- " + gardenDir + "acceptance.feature\n- " + step + "\n\nA map page shows ten plant pictures.\n\n## Decisions\n- The map page shows ten plant pictures. (source: request)\n\n## Source comparison\n- The request asks for a map page with ten plant pictures; the feature covers it.\n\n## Tests\n- The map page shows ten pictures: add a page test (scenario)\n\n## Feasibility\n- none\n"
	return map[string]any{"files": []any{
		map[string]any{"path": gardenIntent, "content": intent},
		map[string]any{"path": gardenDir + "acceptance.feature", "content": feature},
		map[string]any{"path": step, "content": steps},
		map[string]any{"path": gardenControls, "content": "{}\n"},
	}}
}

func gardenBlock(id string, paths ...string) shpStep {
	list := make([]any, len(paths))
	for i, p := range paths {
		list[i] = p
	}
	return shpSubmit(id, map[string]any{"blocked": map[string]any{"paths": list, "reason": gardenReason}})
}

// shapeGarden runs Shape on the made-up Intent add-garden-map with the given `protect` pattern
// (none when empty) and returns its stdout; a blocked report exits 1 without an error.
func shapeGarden(t *testing.T, protect string, steps ...shpStep) (*shpFx, string) {
	t.Helper()
	f := newShpFx(t, steps...)
	f.write("settings/check.cfg", "strict=true\n")
	if protect != "" {
		f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\nprotect: ['"+protect+"']\n")
	}
	f.git("add", "-A")
	f.git("commit", "-qm", "garden project")
	exit, err := f.shapeAs(gardenSlug, "Add a garden map page with ten plant pictures.")
	if err != nil || exit != 1 {
		t.Fatalf("got exit %d, error %v; want exit 1 without an error\n%s", exit, err, f.Stdout.String())
	}
	if !f.exists(gardenControls) {
		t.Fatalf("got no %s; want the earlier submission's draft on disk", gardenControls)
	}
	return f, f.Stdout.String()
}

func TestShapeBlockedOnOwnControlsNamesControlsLimit(t *testing.T) {
	parallel(t)
	want := "shape/controls_limit: one implementation of controls.json holds at most 8 files and 65,536 content and patch bytes, text only.\n" +
		gardenReason + "\n" +
		"Next: split the request into smaller ones, or commit large or binary inputs to the repository first, then shape again.\n"
	for _, tc := range []struct {
		name  string
		paths []string
	}{
		{"controls alone", []string{gardenControls}},
		{"beside the own intent", []string{gardenIntent, gardenControls}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, got := shapeGarden(t, "", shpSubmit("draft", gardenDraft()), gardenBlock("report", tc.paths...))
			shpEq(t, "stdout", got, want)
		})
	}
	t.Run("refused as unprotected before it is written", func(t *testing.T) {
		f, got := shapeGarden(t, "", gardenBlock("early", gardenControls), shpSubmit("draft", gardenDraft()), gardenBlock("report", gardenControls))
		shpEq(t, "stdout", got, want)
		refusal := "blocked path " + gardenControls + " is not protected by the current contract"
		if outputs := f.allToolOutputs(); !anyContains(outputs, refusal) {
			t.Fatalf("got tool outputs %q; want one containing %q", outputs, refusal)
		}
	})
}

func TestShapeBlockedWithProtectedFileOmitsOwnControls(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, protect, named string
		paths                []string
	}{
		{"configured protection", "settings/*.cfg", "settings/check.cfg", []string{"settings/check.cfg"}},
		{"beside own controls", "settings/*.cfg", "settings/check.cfg", []string{gardenControls, "settings/check.cfg"}},
		{"configured protection of the controls file", gardenControls, gardenControls, []string{gardenIntent, gardenControls}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, got := shapeGarden(t, tc.protect, shpSubmit("draft", gardenDraft()), gardenBlock("report", tc.paths...))
			shpEq(t, "stdout", got, "shape/protected_conflict: required edits touch protected files: "+tc.named+"\n"+gardenReason+"\n"+gardenProtectedNext)
			if strings.Contains(got, "shape/controls_limit") {
				t.Fatalf("got shape/controls_limit; want none\n%s", got)
			}
		})
	}
}
