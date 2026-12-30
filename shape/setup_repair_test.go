package shape

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

const repairTestLine = "This change repairs setup: a download fails."

func TestSetupRepairLinesAreReadAsBuildReadsThem(t *testing.T) {
	for text, want := range map[string]int{
		"Add it.\n\n" + repairTestLine + "\n":        1,
		"   " + repairTestLine + "\r":                1,
		"```\n" + repairTestLine + "\n```":           0,
		"~~~~\n~~~\n" + repairTestLine + "\n~~~~":    0,
		"    " + repairTestLine:                      0,
		"<!--\n" + repairTestLine + "\n-->":          0,
		"- " + repairTestLine:                        0,
		"This change repairs setup: .":               0,
		"This change repairs setup: a download":      0,
		"Note. This change repairs setup: it fails.": 0,
	} {
		if got := len(setupRepairLines(text)); got != want {
			t.Errorf("%q: %d lines, want %d", text, got, want)
		}
	}
	other := "This change repairs setup: something else."
	for _, tc := range []struct {
		intent, request string
		problems        int
	}{
		{repairTestLine, repairTestLine, 0},
		{"", "", 0},
		{repairTestLine, "Add it.", 1},
		{"", repairTestLine, 1},
		{other, repairTestLine, 2},
	} {
		if got := setupRepairProblems(tc.intent, []string{tc.request}); len(got) != tc.problems {
			t.Errorf("intent %q, request %q: %v", tc.intent, tc.request, got)
		}
	}
}

func repairSubmission(line string) map[string]any {
	files := shpFiles()
	if line != "" {
		intent := files["files"].([]any)[0].(map[string]any)
		intent["content"] = strings.Replace(intent["content"].(string), "\n## Decisions", "\n"+line+"\n\n## Decisions", 1)
	}
	return files
}

func breakSetup(f *shpFx, setup string) {
	f.write(project.ConfigPath, "version: 1\ncommands:\n  setup: ['"+setup+"']\n  checks: [{name: unit, run: 'exit 1'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "setup")
}

func TestSetupRepairShapesAndApprovesWithNoScenarioRun(t *testing.T) {
	f := newShpFx(t, shpSubmit("c1", repairSubmission("")), shpSubmit("c2", repairSubmission(repairTestLine)))
	breakSetup(f, "echo download broken; exit 9")
	if exit, err := f.shape("Add is_even.\n\n" + repairTestLine + "\n"); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
	}
	calls := f.Prov.requests()
	for _, want := range []string{"echo download broken; exit 9", "exits 9", repairTestLine} {
		if !strings.Contains(shpBody(calls[0]), want) {
			t.Errorf("the shaper was not told %q", want)
		}
	}
	if !strings.Contains(shpBody(calls[len(calls)-1]), "copy the request's line") {
		t.Error("an Intent without the line was not refused")
	}
	if !strings.Contains(f.read(project.IntentMDPath(shpSlug)), "\n"+repairTestLine+"\n") {
		t.Error("the line is missing from the Intent")
	}
	if !strings.Contains(f.Stdout.String(), noScenarioRan) {
		t.Errorf("stdout:\n%s", f.Stdout)
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	base, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	f.newSession()
	exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
	if exit != 5 || err != nil {
		e, _ := sys.AsError(err)
		t.Fatalf("card: %d %v %q", exit, err, e.Lines)
	}
	for _, line := range []string{noScenarioRan, repairTestLine} {
		if !strings.Contains(f.Stdout.String(), line) {
			t.Errorf("card lacks %q:\n%s", line, f.Stdout)
		}
	}
	f.newSession()
	exit, err = Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, base), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
	if exit != 0 || err != nil {
		t.Fatalf("approve: %d %v", exit, err)
	}
}

func TestSetupRepairLeavesOtherRunsAsBefore(t *testing.T) {
	t.Run("no line stops", func(t *testing.T) {
		f := newShpFx(t)
		breakSetup(f, "exit 9")
		_, err := f.shape("Add is_even.\n\n```\n" + repairTestLine + "\n```\n")
		approveWantError(t, err, "environment", "setup_failed", "", 3)
		if len(f.Prov.requests()) != 0 {
			t.Fatal("a model was asked")
		}
	})
	t.Run("a passing setup runs the scenarios", func(t *testing.T) {
		f := newShpFx(t, shpSubmit("c1", repairSubmission(repairTestLine)), shpAck("c2"))
		if exit, err := f.shape("Add is_even.\n\n" + repairTestLine + "\n"); exit != 0 || err != nil {
			t.Fatalf("shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
		}
		if strings.Contains(f.Stdout.String(), noScenarioRan) || strings.Contains(shpBody(f.Prov.requests()[0]), "Setup fails on the unchanged tree") {
			t.Fatalf("a run was skipped:\n%s", f.Stdout)
		}
	})
}

func TestSetupRepairRevisesWithNoScenarioRun(t *testing.T) {
	intent := strings.Replace(shpScopedIntentMD, "\n## Decisions", "\n"+repairTestLine+"\n\n## Decisions", 1)
	f := newRefFx(t, refOpts{source: true}, refSubmit("add", refIntentPath, intent))
	breakSetup(f.shpFx, "exit 9")
	f.newSession()
	exit, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Tools: fixtureTools(f.S), Slug: shpSlug, Revise: f.hash(),
		Request: "Also repair setup.\n\n" + repairTestLine, Client: f.Client})
	if exit != 0 || err != nil {
		t.Fatalf("revise: %d %v\nstderr:\n%s\n%s", exit, err, f.Stderr, shpBody(f.Prov.requests()[1]))
	}
	if !slices.Contains(setupRepairLines(f.read(refIntentPath)), repairTestLine) {
		t.Fatalf("intent.md:\n%s", f.read(refIntentPath))
	}
}

func TestSetupRepairExcusesOnlyMissingModules(t *testing.T) {
	load := func(detail string) verify.StepItem {
		return verify.StepItem{Check: "load", Target: "a.js", Detail: detail}
	}
	undefined := verify.StepItem{Check: "steps", Target: "a", Detail: "undefined step"}
	named := verify.StepItem{Check: "steps", Target: "Cannot find module x", Detail: "ambiguous step"}
	items := []verify.StepItem{load("Error: Cannot find module 'x'"), load("SyntaxError: bad"), undefined, named}
	excuseMissingModules(items)
	for i, ok := range []bool{true, false, true, false} {
		if items[i].OK != ok {
			t.Errorf("item %d: OK %v, want %v", i, items[i].OK, ok)
		}
	}
	items = []verify.StepItem{load("SyntaxError: bad"), undefined, named}
	excuseMissingModules(items)
	for _, it := range items {
		if it.OK {
			t.Errorf("excused with no missing module: %+v", it)
		}
	}
}

func TestSetupRepairLineIsCheckedWithoutAFeature(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, project.IntentMDPath(shpSlug))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(repairTestLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for request, want := range map[string]int{"Remove it.": 1, repairTestLine: 0} {
		got, err := boundaryProblemsAt(root, shpSlug, request)
		if err != nil || len(got) != want {
			t.Errorf("%q: %v %v", request, got, err)
		}
	}
}

func TestSetupRepairStopsInAPictureProject(t *testing.T) {
	f := newShpFx(t)
	breakSetup(f, "exit 9")
	f.write(screenScript, "#!/bin/sh\n")
	if err := os.Chmod(filepath.Join(f.Root, screenScript), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write(".gitignore", ".kogen/local/\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "screen")
	f.write(".kogen/local/knowledge/cited/home.png", "png")
	_, err := f.shape("Add is_even.\n\n" + repairTestLine + "\n")
	approveWantError(t, err, "environment", "setup_failed", "", 3)
	if len(f.Prov.requests()) != 0 {
		t.Fatal("a model was asked")
	}
}

func TestSetupRepairRevisesAnIntentWithNoSourceReceipt(t *testing.T) {
	line := "\n" + repairTestLine + "\n\n## Decisions"
	intent := strings.Replace(shpScopedIntentMD, "\n## Decisions", line, 1)
	f := newRefFx(t, refOpts{}, refSubmit("word", refIntentPath, strings.Replace(intent, "for even integers", "for every even integer", 1)))
	f.write(refIntentPath, intent)
	breakSetup(f.shpFx, "exit 9")
	f.newSession()
	exit, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Tools: fixtureTools(f.S), Slug: shpSlug, Revise: f.hash(), Request: "Reword it.", Client: f.Client})
	if exit != 0 || err != nil {
		t.Fatalf("revise: %d %v\nstderr:\n%s", exit, err, f.Stderr)
	}
}
