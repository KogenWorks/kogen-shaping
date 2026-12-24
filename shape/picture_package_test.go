package shape

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
)

const (
	pictureIntentPath  = ".kogen/intents/is-even/intent.md"
	pictureFeaturePath = ".kogen/intents/is-even/acceptance.feature"
	pictureShared      = "features/steps/screen_steps.js"
	pictureFeature     = "Feature: Task screen\n  Scenario: The title is shown\n    Given the task screen is open\n    Then the task list shows \"Buy milk\"\n"
	pictureSharedSteps = "const {Given, Then} = require('@cucumber/cucumber');\nGiven('the task screen is open', function () {});\nThen('the task list shows {string}', function (title) {});\n"
	picturePNG         = "\x89PNG\r\n\x1a\nnot decoded by any gate"
)

// pictureFx is a committed screen project: an executable scripts/screen, one cited picture, two
// shared step definitions and acceptance and check commands that log their calls.
type pictureFx struct{ *shpFx }

func newPictureFx(t *testing.T, screenMode os.FileMode, cited bool) pictureFx {
	t.Helper()
	f := newShpFx(t)
	f.writeLineup("version: 1\ncommands:\n  checks: [{name: unit, run: 'sh check.sh'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n",
		"shape: {executor: claude-code, model: claude-opus-5-5, effort: xhigh}\n")
	f.write("check.sh", "echo check >> '"+f.Aux+"/checks'\n")
	f.write("scripts/screen", "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(filepath.Join(f.Root, "scripts/screen"), screenMode); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.Root, "features/steps/calc_steps.js")); err != nil {
		t.Fatal(err)
	}
	f.write(pictureShared, pictureSharedSteps)
	if cited {
		f.write(".kogen/local/knowledge/cited/tasks.png", picturePNG)
	}
	f.git("add", "-A")
	f.git("commit", "-qm", "screen project")
	f.setFeatureReport("report", pictureFeature, "PASSED", 0)
	return pictureFx{f}
}

func pictureIntentText(acceptance, feasibility string) string {
	return "# Show the task screen\n\nSlug: is-even\nModel: not applicable — one static screen\nAcceptance:\n" + acceptance +
		"\nThe task screen shows the title of each task.\n\n" + designPictureDecides + "\n\n" +
		"```" + designReferenceInfo + "\n[{\"file\":\"tasks.png\",\"sha256\":\"" + ContentHash([]byte(picturePNG)) + "\",\"governs\":\"The whole task screen.\",\"capture\":\"tasks.png\"," +
		"\"shows\":[{\"part\":\"Title\",\"now\":\"missing\",\"words\":\"The task screen shows the title of each task.\"}],\"removes\":[]}]\n```\n\n" +
		"## Decisions\n- The task screen shows the title of each task. (source: request)\n\n## Source comparison\n- Addressed: the title of each task.\n\n" +
		"## Tests\n- The task screen shows the title of each task: the scenario (scenario)\n\n## Feasibility\n" + feasibility + "\n"
}

func pictureFiles(feature, feasibility string) map[string]any {
	return pictureProposal(pictureIntentPath, pictureIntentText("- "+pictureFeaturePath+"\n", feasibility), pictureFeaturePath, feature)
}

func pictureProposal(pairs ...string) map[string]any {
	var files []any
	for i := 0; i < len(pairs); i += 2 {
		files = append(files, map[string]any{"path": pairs[i], "content": pairs[i+1]})
	}
	return map[string]any{"files": files}
}

// pictureExec submits files in its first round and ends the session when it is asked again.
func pictureExec(t *testing.T, files map[string]any) *shapeExec {
	stop := func(int, string) (executor.RoundResult, error) {
		return executor.RoundResult{}, errors.New("no further round")
	}
	return &shapeExec{t: t, images: true, rounds: []func(int, string) (executor.RoundResult, error){result(files), stop}}
}

func (f pictureFx) submit(files map[string]any) (*shapeExec, int, error) {
	f.t.Helper()
	x := pictureExec(f.t, files)
	exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
	return x, exit, err
}

// runs are the calls the stand-in commands logged: of the Intent's feature and of the checks.
func (f pictureFx) runs() (feature, checks int) {
	f.t.Helper()
	trace, _ := os.ReadFile(filepath.Join(f.Aux, "feature-path"))
	log, _ := os.ReadFile(filepath.Join(f.Aux, "checks"))
	return strings.Count(string(trace), "is-even/acceptance.feature"), strings.Count(string(log), "check")
}

func (f pictureFx) wantNothingRan(x *shapeExec) {
	f.t.Helper()
	feature, checks := f.runs()
	if feature != 0 || checks != 0 || (x != nil && len(x.contractStarts) != 0) {
		f.t.Fatalf("got %d feature runs and %d check runs, want 0 of each and no contract review\n%s", feature, checks, f.Stderr)
	}
}

func (f pictureFx) wantNoScenarioResult() {
	f.t.Helper()
	var record struct{ Scenarios []any }
	if err := json.Unmarshal([]byte(f.read(".kogen/local/readiness/is-even.json")), &record); err != nil {
		f.t.Fatal(err)
	}
	if record.Scenarios == nil || len(record.Scenarios) != 0 {
		f.t.Fatalf("got recorded scenarios %v, want an empty list", record.Scenarios)
	}
}

func TestPicturePackageIsShapedRevisedAndApprovedWithoutARun(t *testing.T) {
	f := newPictureFx(t, 0o755, true)
	x, exit, err := f.submit(pictureFiles(pictureFeature, "- none"))
	if exit != 0 || err != nil {
		t.Fatalf("shape: got exit %d %v, want accepted\n%s", exit, err, f.Stderr)
	}
	f.wantNothingRan(x)
	f.wantNoScenarioResult()
	shpContains(t, "shape output", f.Stdout.String(), noScenarioRan)
	if f.exists(".kogen/intents/is-even/controls.json") {
		t.Fatal("got a controls.json, want none")
	}

	revised := strings.Replace(pictureFeature, "Buy milk", "Buy bread", 1)
	x = pictureExec(t, pictureProposal(pictureFeaturePath, revised))
	if exit, err := f.refine(x, f.packageHash()); exit != 0 || err != nil {
		t.Fatalf("revision: got exit %d %v, want accepted\n%s", exit, err, f.Stderr)
	}
	f.wantNothingRan(x)
	f.wantNoScenarioResult()
	shpEq(t, "revised feature", f.read(pictureFeaturePath), revised)

	hash := f.packageHash()
	for _, call := range []struct {
		hash string
		exit int
	}{{"", 5}, {hash, 0}} {
		if exit, err := f.approveAs(call.hash); exit != call.exit {
			t.Fatalf("approve %q: got exit %d %v, want %d", call.hash, exit, err, call.exit)
		}
		if call.hash == "" {
			shpContains(t, "card", f.Stdout.String(), "Acceptance\n  "+noScenarioRan+"\n")
		}
		f.wantNothingRan(nil)
		f.wantNoScenarioResult()
	}
}

// refine revises the ready package of the fixture through an external shaper.
func (f pictureFx) refine(x *shapeExec, hash string) (int, error) {
	f.t.Helper()
	return (&refFx{shpFx: f.shpFx}).refineWith(x, hash)
}

func TestPicturePackageRefusalNamesEveryProblemAtOnce(t *testing.T) {
	ambiguous := pictureSharedSteps + "Then(/^the task list shows \"Done\"$/, function () {});\n"
	bad := "Feature: Task screen\n  Scenario: The title is shown\n    Given the task screen is open\n    Then the task list shows \"Done\"\n    And the task counter shows 3\n"
	evidence := `- evidence: {"id":"route","kind":"capability","inputs":["app.txt"],"observers":[],"checks":[{"name":"support","command":"true","exit":0,"output":""}]}`
	for _, tc := range []struct {
		name, steps, feature, feasibility string
		want                              []string
	}{
		{"unmatched, ambiguous and unloadable", ambiguous, bad, "- none", []string{
			`ambiguous step: Then the task list shows "Done" matches 2 definitions`,
			"undefined step: And the task counter shows 3",
			"load features/steps/broken.js: ",
		}},
		{"declared evidence", pictureSharedSteps, pictureFeature, evidence, []string{"declares Feasibility evidence"}},
		{"no step file at all", "", pictureFeature, "- none", []string{
			"undefined step: Given the task screen is open",
			`undefined step: Then the task list shows "Buy milk"`,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newPictureFx(t, 0o755, true)
			if tc.steps != "" {
				f.write(pictureShared, tc.steps)
			} else if err := os.Remove(filepath.Join(f.Root, pictureShared)); err != nil {
				t.Fatal(err)
			}
			if tc.steps == ambiguous {
				f.write("features/steps/broken.js", "throw new Error('boom');\n")
			}
			f.git("add", "-A")
			f.git("commit", "-qm", "steps", "--allow-empty")
			x, exit, _ := f.submit(pictureFiles(tc.feature, tc.feasibility))
			if exit == 0 || len(x.inputs) < 2 {
				t.Fatalf("got exit %d, want a refusal\n%s", exit, f.Stderr)
			}
			for _, want := range tc.want {
				shpContains(t, "the one answer", x.inputs[1].Feedback, want)
			}
			f.wantNothingRan(x)
		})
	}
}

func TestPackageMissingOnePictureFactIsCheckedAsToday(t *testing.T) {
	const ownSteps = "features/steps/is-even__steps.js"
	own := "Feature: Task screen\n  Scenario: The title is shown\n    Given is-even: the screen is open\n    Then is-even: the list shows the title\n"
	for _, tc := range []struct {
		name  string
		mode  os.FileMode
		cited bool
		files map[string]any
	}{
		{"a step file", 0o755, true, pictureProposal(
			pictureIntentPath, pictureIntentText("- "+pictureFeaturePath+"\n- "+ownSteps+"\n", "- none"), pictureFeaturePath, own,
			ownSteps, "const {Given, Then} = require('@cucumber/cucumber');\nGiven('is-even: the screen is open', function () {});\nThen('is-even: the list shows the title', function () {});\n")},
		{"a script that is not executable", 0o644, true, pictureFiles(pictureFeature, "- none")},
		{"no cited picture", 0o755, false, pictureFiles(pictureFeature, "- none")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newPictureFx(t, tc.mode, tc.cited)
			if tc.name == "a step file" {
				f.setFeatureReport("report", own, "FAILED", 1)
			} else {
				f.setFeatureReport("report", pictureFeature, "FAILED", 1)
			}
			x, _, _ := f.submit(tc.files)
			if feature, checks := f.runs(); feature == 0 || checks == 0 || len(x.contractStarts) == 0 {
				t.Fatalf("got %d feature runs, %d check runs and %d contract reviews, want each at least 1\n%s", feature, checks, len(x.contractStarts), f.Stderr)
			}
		})
	}
}

func TestPicturePackageFactsCountEveryChangeUnderTheStepsFolder(t *testing.T) {
	f := newPictureFx(t, 0o755, true)
	intent := pictureIntentText("- "+pictureFeaturePath+"\n", "- none")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, intent     string
		proposed, delete []string
		want             bool
	}{
		{"nothing under the steps folder", intent, nil, nil, true},
		{"a proposed file", intent, []string{"features/steps/is-even__driver/main.go"}, nil, false},
		{"a removed file", intent, nil, []string{pictureShared}, false},
		{"a retired file", intent + "\nThis change retires " + pictureShared + ".\n", nil, nil, false},
		{"an Acceptance entry", pictureIntentText("- "+pictureFeaturePath+"\n- features/steps/is-even__steps.js\n", "- none"), nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overlay := map[string]string{pictureIntentPath: tc.intent, pictureFeaturePath: pictureFeature}
			for _, p := range tc.proposed {
				overlay[p] = "x"
			}
			got, err := picturePackage(f.Root, f.Root, shpSlug, cfg, overlayOf(overlay), tc.delete)
			if err != nil || got != tc.want {
				t.Fatalf("got %v %v, want %v", got, err, tc.want)
			}
		})
	}
	// An earlier Intent's files can only be changed through a protected replacement.
	const oldFeature = ".kogen/intents/old/acceptance.feature"
	f.write(".kogen/intents/old/intent.md", "# Old\n\nSlug: old\nAcceptance:\n- "+oldFeature+"\n- "+pictureShared+"\n")
	f.write(oldFeature, pictureFeature)
	f.git("add", "-A")
	f.git("commit", "-qm", "earlier Intent")
	for _, tc := range []struct {
		name, replaced, before string
		want                   bool
	}{
		{"a replacement outside the steps folder", oldFeature, pictureFeature, true},
		{"a replacement under the steps folder", pictureShared, pictureSharedSteps, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			encode := base64.StdEncoding.EncodeToString
			rows, err := json.Marshal([]replacementRow{{Path: tc.replaced, Before: encode([]byte(tc.before)), After: encode([]byte(tc.before + "\n"))}})
			if err != nil {
				t.Fatal(err)
			}
			overlay := overlayOf(map[string]string{pictureIntentPath: intent, protectedChangesPath(shpSlug): string(rows)})
			if _, err := protectedDiff(f.Root, shpSlug, overlay); err != nil {
				t.Fatalf("setup: got %v, want an accepted replacement", err)
			}
			got, err := picturePackage(f.Root, f.Root, shpSlug, cfg, overlay, nil)
			if err != nil || got != tc.want {
				t.Fatalf("got %v %v, want %v", got, err, tc.want)
			}
		})
	}
}

func TestPictureTaskTextListsTheSharedSentences(t *testing.T) {
	f := newPictureFx(t, 0o755, true)
	f.write(".kogen/intents/print-greeting/intent.md", "# Print greeting\n")
	f.write("features/steps/greeting_steps.js", "const {Then} = require('@cucumber/cucumber');\nThen('print-greeting: the program prints {string}', function () {});\n")
	f.write("features/steps/old-list__steps.js", "const {Then} = require('@cucumber/cucumber');\nThen('old-list: the list is empty', function () {});\nThen('note: the list is sorted', function () {});\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "earlier sentences")
	x, _, _ := f.submit(pictureFiles(pictureFeature, "- none"))
	if len(x.starts) == 0 {
		t.Fatalf("no session started\n%s", f.Stderr)
	}
	task := x.starts[0].Brief.Stable + x.starts[0].Brief.Dynamic
	_, listed, found := strings.Cut(task, "The project's step sentences:\n")
	if !found {
		t.Fatal("the task text has no step sentence section")
	}
	listed, _, _ = strings.Cut(listed, "\n\n")
	shpEq(t, "listed sentences", listed, "- note: the list is sorted\n- the task screen is open\n- the task list shows {string}")
}
