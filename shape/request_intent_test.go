package shape

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-review/review"
)

func shapedRequest(lead string) string {
	return lead + "\n\n## Problem\n\nThe helper is missing.\n\n## Need\n\nAdd it.\n\n## Acceptance\n\n- `calc.is_even(4)` returns true for four.\n"
}

var unshapedRequests = []string{
	"Add an is-even helper.",
	"fix the login bug",
	"Make the dashboard faster.",
	"The export button does nothing when I click it.",
	"Users report that the CSV export drops the last row. It happens every time.",
	"It would be nice to have dark mode.",
	"Can we add a search box to the list page?",
	"Please clean up the settings screen, it is confusing.",
	"Login fails after the password reset.\n\nSteps: reset the password, sign in, see the error.\n\nExpected: the dashboard.",
	"Add pagination to the items list, 50 per page, with next and previous links.",
	"We want invoices in PDF.\n\n- with the logo\n- with the tax line\n- emailed to the customer",
	"Rename `calc.add` to `calc.sum`.",
	"## Problem\n\nThe report is wrong.",
	"## Problem\n\nThe report is wrong.\n\n## Need\n\nMake it right.",
	"## Acceptance\n\n1. `is_even(4)` returns true.",
	"Add a helper.\n\n## Acceptance\n\n1. Even. Outcome: `is_even(4)` returns true.",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\nIt feels fast.",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n",
	"## Problem\n\n## Need\n\n## Acceptance\n\n- `true` passes.",
	"## Problem\n\nSlow.\n\n## Acceptance\n\n- `make check` passes.",
	"## Need\n\nFast.\n\n## Acceptance\n\n- `make check` passes.",
	"**Problem** slow. **Need** fast. **Acceptance** `make check` passes.",
	"Problem: slow.\nNeed: fast.\nAcceptance: `make check` passes.",
	"Use this template:\n\n```markdown\n## Problem\n\nwhat is wrong\n\n## Need\n\nwhat you want\n\n## Acceptance\n\n- `a command`\n```",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance criteria\n\n- it is fast",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\n- It feels fast.",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\nMake `login` work.",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\n- Make `login` work.",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\nMake the ` login page work well.",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\n```\n```",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\n~~~\n\n~~~",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\n---",
	"## Problem\n\n---\n\n## Need\n\n***\n\n## Acceptance\n\n- The command `true` passes here.",
	"## Problem\n\n### Detail\n\n## Need\n\n___\n\n## Acceptance\n\n- The command `true` passes here.",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\n### The page is fast enough",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\n- - - - - -",
	"## Problem\n\nSlow.\n\n## Need\n\nFast.\n\n## Acceptance\n\nThe whole page should feel much faster.",
	"Problem:\nSlow.\n\nNeed:\nFast.\n\nAcceptance:\n- It feels fast.",
	"**Problem**\n\n**Need**\n\n**Acceptance**\n\n- The command `true` passes here.",
	"    ## Problem\n\nSlow.\n\n    ## Need\n\nFast.\n\n    ## Acceptance\n\n- The command `true` passes here.",
}

func TestUnshapedRequestsAreNotShaped(t *testing.T) {
	for _, request := range unshapedRequests {
		if isShapedRequest(request) {
			t.Errorf("classed shaped: %q", request)
		}
	}
}

func TestShapedRequestsAreShaped(t *testing.T) {
	for _, request := range []string{
		shapedRequest("Add an is-even helper."),
		"# even-helper\n\n## Problem\n\nNone.\n\n## Need\n\nA helper.\n\n## Acceptance\n\n1. Calling it with four returns true.\n",
		"## Problem\r\n\r\nNone.\r\n\r\n## Need\r\n\r\nA helper.\r\n\r\n## Acceptance\r\n\r\nRun:\r\n\r\n```sh\r\n# from the root\r\nmake check\r\n```\r\n",
		"## Problem\n\nNone.\n\n## Need\n\n### Detail\n\nA helper.\n\n## Acceptance\n\n### Command\n\n`make check` passes from the root.\n\n## Unproven\n\n- none\n",
		"   ## Problem ##\n\nNone.\n\n##\tNeed:\n\nA helper.\n\n  # Acceptance: #\n\n~~~sh\nmake check\n~~~\n",
		"## Problem\n\nNone.\n\n## Need\n\nA helper.\n\n## Acceptance\n\nA test builds the program and reads\nwhat `make check` prints.\n",
		"Problem:\nNone.\n\nNeed:\nA helper.\n\nAcceptance:\n- Calling it with four returns true.\n",
		"**Problem**\nNone.\n\n**Need:**\nA helper.\n\n**Acceptance**:\n- Calling it with four returns true.\n",
		"Problem\n\nNone.\n\nNeed\n\nA helper.\n\nAcceptance\n\n- Calling it with four returns true.\n",
		"## Problem\n\nNone.\n\n## Need\n\nA helper.\n\n## Acceptance\n\n+ Calling it with four\n  returns true.\n",
	} {
		if !isShapedRequest(request) {
			t.Errorf("classed unshaped: %q", request)
		}
	}
}

func TestUnshapedRequestIsShapedByModel(t *testing.T) {
	for _, value := range []string{"", "0", "1", "yes"} {
		t.Run("old variable="+value, func(t *testing.T) {
			f := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
			f.Env = append(f.Env, "KOGEN_SHAPE_REQUEST_INTENT="+value)
			f.newSession()
			if exit, err := f.shape("Add an is-even helper."); exit != 0 || err != nil {
				t.Fatalf("shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
			}
			if len(f.Prov.requests()) == 0 || isRequestIntentFile(f.Root, shpSlug) {
				t.Fatal("an unshaped request was not shaped by the model")
			}
			if !strings.Contains(f.Stderr.String(), "shaping with model") {
				t.Fatalf("stderr does not say the model shapes:\n%s", f.Stderr)
			}
		})
	}
}

func TestRequestIntentIsTheRequest(t *testing.T) {
	f := newShpFx(t)
	if exit, err := f.shape(shapedRequest("Add an is-even helper.\n\n## Request\n\nKeep add unchanged.")); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	text := f.read(project.IntentMDPath(shpSlug))
	if !review.IsRequestIntent(text) {
		t.Fatalf("review.IsRequestIntent rejected written Intent:\n%s", text)
	}
	for _, want := range []string{"# Add an is-even helper\n", "Slug: " + shpSlug + "\n", "\nAcceptance:\n", "\n## Feasibility\n\n- none\n", "\n## Source comparison\n", "\n## Request\n\nAdd an is-even helper.\n\n### Request\n\nKeep add unchanged.\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("intent is missing %q:\n%s", want, text)
		}
	}
	if f.exists(project.FeaturePath(shpSlug)) || f.runs() != 0 || len(f.Prov.requests()) != 0 {
		t.Fatal("a request Intent has no scenarios, runs none and calls no model")
	}
}

func TestRequestIntentKeepsAnotherOrTrackedIntentAndRetiresStaleApproval(t *testing.T) {
	t.Run("keeps model Intent", func(t *testing.T) {
		f := newShpFx(t)
		const other = "# Kept\n\nSlug: " + shpSlug + "\n"
		f.write(project.IntentMDPath(shpSlug), other)
		exit, err := f.shape(shapedRequest("Add an is-even helper."))
		if e := approveWantError(t, err, "intent", "exists", "", 5); exit != e.Exit {
			t.Fatalf("exit %d", exit)
		}
		if got := f.read(project.IntentMDPath(shpSlug)); got != other {
			t.Fatalf("intent was replaced:\n%s", got)
		}
	})
	t.Run("keeps tracked request Intent", func(t *testing.T) {
		f := newShpFx(t)
		if exit, err := f.shape(shapedRequest("Original request.")); exit != 0 || err != nil {
			t.Fatalf("initial shape: %d %v", exit, err)
		}
		before := f.read(project.IntentMDPath(shpSlug))
		f.git("add", project.IntentMDPath(shpSlug))
		f.git("commit", "-qm", "land request intent")
		f.newSession()
		exit, err := f.shape(shapedRequest("Replacement request."))
		if e := approveWantError(t, err, "intent", "exists", "", 5); exit != e.Exit {
			t.Fatalf("tracked overwrite: exit %d, err %v", exit, err)
		}
		if got := f.read(project.IntentMDPath(shpSlug)); got != before {
			t.Fatalf("tracked request Intent was overwritten:\n%s", got)
		}
	})
	t.Run("replaces untracked request Intent and retires stale approval", func(t *testing.T) {
		f := newShpFx(t)
		if exit, err := f.shape(shapedRequest("First version.")); exit != 0 || err != nil {
			t.Fatalf("first shape: %d %v", exit, err)
		}
		cfg, err := project.LoadConfig(f.Root)
		if err != nil {
			t.Fatal(err)
		}
		baseline, err := project.Baseline(f.Root, shpSlug, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, baseline), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)}); exit != 0 || err != nil {
			t.Fatalf("approve: %d %v", exit, err)
		}
		if !f.exists(".kogen/local/approvals/" + shpSlug + ".json") {
			t.Fatal("approval file missing after approve")
		}
		f.newSession()
		if exit, err := f.shape(shapedRequest("Second version.")); exit != 0 || err != nil {
			t.Fatalf("second shape: %d %v", exit, err)
		}
		if f.exists(".kogen/local/approvals/" + shpSlug + ".json") {
			t.Fatal("stale approval was kept after fresh request Intent")
		}
		if !strings.Contains(f.read(project.IntentMDPath(shpSlug)), "Second version.") {
			t.Fatal("untracked request Intent was not replaced")
		}
	})
}

func TestRequestIntentReviseAppendsCorrectionAndChecksHash(t *testing.T) {
	f := newShpFx(t)
	if exit, err := f.shape(shapedRequest("Add an is-even helper.")); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	before := f.read(project.IntentMDPath(shpSlug))
	wrongHash := strings.Repeat("0", 64)
	if project.Hash(f.Root, baseline) == wrongHash {
		wrongHash = strings.Repeat("1", 64)
	}
	exit, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Slug: shpSlug, Revise: wrongHash, Request: "Accept negative numbers."})
	if exit == 0 || err == nil {
		t.Fatalf("wrong revise hash was accepted: exit %d, err %v", exit, err)
	}
	if got := f.read(project.IntentMDPath(shpSlug)); got != before {
		t.Fatalf("wrong revise hash changed intent.md:\n%s", got)
	}

	exit, err = Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Slug: shpSlug, Revise: project.Hash(f.Root, baseline), Request: "Accept negative numbers.\n\n## Edge cases\n\nInclude zero."})
	if exit != 0 || err != nil {
		t.Fatalf("revise: %d %v", exit, err)
	}
	if got, want := f.read(project.IntentMDPath(shpSlug)), before+"\n### Correction\n\nAccept negative numbers.\n\n### Edge cases\n\nInclude zero.\n"; got != want {
		t.Fatalf("revised intent:\n%s", got)
	}
	receipt := f.read(".kogen/local/provenance/" + shpSlug + "/current.json")
	for _, want := range []string{"Add an is-even helper.", "Accept negative numbers."} {
		if !strings.Contains(receipt, want) {
			t.Errorf("source receipt lost %q:\n%s", want, receipt)
		}
	}
	if baseline, err = project.Baseline(f.Root, shpSlug, cfg); err != nil {
		t.Fatal(err)
	}
	exit, err = Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, baseline), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
	if exit != 0 || err != nil {
		t.Fatalf("approve: %d %v\n%s", exit, err, f.Stdout)
	}
}

func TestReviseModelIntentRoutesToModelWithoutScreen(t *testing.T) {
	f := newRefFx(t, refOpts{approved: false, source: true}, refSubmit("same", refFeaturePath, shpFeature))
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	if err := recordShapePass(f.Root, shpSlug, cfg, nil); err != nil {
		t.Fatal(err)
	}
	exit, err := Shape(context.Background(), f.S, ShapeInput{
		Project: f.Root, Slug: shpSlug, Revise: f.hash0, Request: "Keep the existing scenarios.",
		Tools: fixtureTools(f.S), Client: f.Client,
	})
	if exit != 0 || err != nil {
		t.Fatalf("revise model Intent: %d %v", exit, err)
	}
	if len(f.Prov.requests()) == 0 {
		t.Fatal("model Intent revision bypassed the model")
	}
	if strings.Contains(f.read(project.IntentMDPath(shpSlug)), "### Correction") {
		t.Fatal("model Intent revision appended ### Correction")
	}
	baseline, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	exit, err = Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, baseline), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
	if exit != 0 || err != nil {
		t.Fatalf("approve after model revise: %d %v", exit, err)
	}
}

func TestFreshRequestIntentClearsStaleShapingRecords(t *testing.T) {
	f := newShpFx(t)
	f.write(".kogen/local/shaping/"+shpSlug+"/not-ready.json", `{"gate":"contract_review","problems":["old"]}`)
	f.write(".kogen/local/shaping/"+shpSlug+"/passed.json", `{"sha256":"deadbeef"}`)
	f.write(".kogen/local/shaping/"+shpSlug+"/state.json", `{"slug":"`+shpSlug+`"}`)
	if err := os.Chmod(filepath.Join(f.Root, ".kogen/local/shaping", shpSlug, "state.json"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.write(".kogen/local/shaping/"+shpSlug+"/questions.json", `[{"question":"old?"}]`)
	if exit, err := f.shape(shapedRequest("Add a helper.")); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	if f.exists(".kogen/local/shaping/" + shpSlug) {
		t.Fatal("stale shaping directory was not removed")
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, baseline), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
	if exit != 0 || err != nil {
		t.Fatalf("approve after stale shaping dir: %d %v", exit, err)
	}
}

func TestReviseRequestIntentKeepsExistingApproval(t *testing.T) {
	f := newShpFx(t)
	if exit, err := f.shape(shapedRequest("Add a helper.")); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	sha := project.Hash(f.Root, baseline)
	if exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: sha, By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)}); exit != 0 || err != nil {
		t.Fatalf("approve: %d %v", exit, err)
	}
	approvalBefore := f.read(".kogen/local/approvals/" + shpSlug + ".json")
	if exit, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Slug: shpSlug, Revise: sha, Request: "Handle zero too."}); exit != 0 || err != nil {
		t.Fatalf("revise: %d %v", exit, err)
	}
	if !f.exists(".kogen/local/approvals/" + shpSlug + ".json") {
		t.Fatal("revise deleted existing approval")
	}
	if got := f.read(".kogen/local/approvals/" + shpSlug + ".json"); got != approvalBefore {
		t.Fatalf("approval changed during revise:\ngot:  %s\nwant: %s", got, approvalBefore)
	}
}

func TestDemoteHeadingsPreservesFencedCodeAndDemotesIndentedHeadings(t *testing.T) {
	f := newShpFx(t)
	req := strings.Join([]string{
		"Add a parser helper.",
		"",
		"```sh",
		"# keep shell comment",
		"## keep double hash comment",
		"echo ok",
		"```",
		"",
		"~~~yaml",
		"# keep yaml comment",
		"key: value",
		"~~~",
		"",
		"  ## Decisions",
		"- Plain note without source tag",
		"",
		" ## One-time proofs",
		"- Not a proof command",
		"",
		"```markdown",
		"## Decisions",
		"- Quoted decision without source tag",
		"## One-time proofs",
		"- Quoted invalid proof",
		"```",
	}, "\n")
	if exit, err := f.shape(shapedRequest(req)); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	text := f.read(project.IntentMDPath(shpSlug))
	for _, want := range []string{"\n# keep shell comment\n", "\n## keep double hash comment\n", "\n# keep yaml comment\n", "\n  ### Decisions\n", "\n ### One-time proofs\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("intent missing %q:\n%s", want, text)
		}
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, baseline), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)}); exit != 0 || err != nil {
		t.Fatalf("approve: %d %v", exit, err)
	}
}

func TestScreenScriptUsesModelShapeAndApproveSurvivesClearedCitedDir(t *testing.T) {
	t.Run("executable screen script without cited pictures runs model Shape", func(t *testing.T) {
		f := newPictureFx(t, 0o755, false)
		f.setFeatureReport("report", pictureFeature, "FAILED", 1)
		x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
		_, _ = f.shapeWith(x, shapedRequest("The task screen shows the title of each task."))
		if len(x.starts) == 0 {
			t.Fatalf("screen project without cited dir bypassed model Shape\n%s", f.Stderr)
		}
		if isRequestIntentFile(f.Root, shpSlug) {
			t.Fatal("screen project wrote a request Intent")
		}
	})
}

func TestRequestTitleJoinerSlugAndWhitespaceRequest(t *testing.T) {
	longFirst := "Implement the very long feature description that definitely exceeds fifty characters in total length."
	for _, tc := range []struct {
		name    string
		slug    string
		request string
	}{
		{name: "long first line", slug: "from-the", request: shapedRequest(longFirst)},
		{name: "bare slug", slug: "without", request: shapedRequest("without")},
		{name: "colon in title", slug: "colon-case", request: shapedRequest("Fix: handle colon")},
		{name: "backtick in title", slug: "tick-case", request: shapedRequest("Fix `calc` helper")},
		{name: "lowercase start", slug: "lower-case", request: shapedRequest("add a helper")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if title, ok := requestTitle(tc.request); ok || title != "" {
				t.Fatalf("requestTitle(%q) = (%q, %v), want (\"\", false)", tc.request, title, ok)
			}
			f := newShpFx(t,
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("What imperative title describes this change?", "Add a helper", "Update the helper")}}),
				shpUI(1),
			)
			exit, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Slug: tc.slug, Request: tc.request})
			if exit != 5 || err != nil {
				t.Fatalf("shape %s: %d %v\nstderr:\n%s", tc.slug, exit, err, f.Stderr)
			}
			if len(f.Prov.requests()) == 0 || f.exists(project.IntentMDPath(tc.slug)) {
				t.Fatalf("request %s was not routed to model to supply an imperative title", tc.slug)
			}
			if !strings.Contains(f.Stderr.String(), "no valid imperative title; shaping with model") {
				t.Fatalf("stderr missing title fallthrough notice:\n%s", f.Stderr)
			}
		})
	}
	f := newShpFx(t)
	exit, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Slug: "blank-req", Request: "  \n\t  "})
	if e := approveWantError(t, err, "request", "empty", "", 2); exit != e.Exit {
		t.Fatalf("whitespace request: exit %d, err %v", exit, err)
	}
	if f.exists(project.IntentMDPath("blank-req")) {
		t.Fatal("whitespace request wrote intent.md")
	}
}

func TestApprovedRequestIntentRecordsValidPackageFacts(t *testing.T) {
	f := newShpFx(t)
	if exit, err := f.shape(shapedRequest("Add a helper.")); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	checkFacts := func(stage string) {
		t.Helper()
		if !f.exists(".kogen/local/packages/" + shpSlug + ".json") {
			t.Fatalf("%s did not write package facts", stage)
		}
		var doc map[string]any
		if err := json.Unmarshal([]byte(f.read(".kogen/local/packages/"+shpSlug+".json")), &doc); err != nil {
			t.Fatalf("%s package facts: %v", stage, err)
		}
		if doc["package_state"] != "valid" {
			t.Fatalf("%s package_state = %v, want valid", stage, doc["package_state"])
		}
	}
	checkFacts("shape")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, baseline), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)}); exit != 0 || err != nil {
		t.Fatalf("approve: %d %v", exit, err)
	}
	checkFacts("approve")
}

func TestRequestIntentFallsThroughToModelForProtectedPaths(t *testing.T) {
	cases := []struct {
		name                     string
		request                  string
		removeModels             bool
		protect                  string
		stepsDir                 string
		historical               bool
		removeHistoricalFromDisk bool
		wantPath                 string
	}{
		{name: "project yaml with non-edit verb", request: "Wire the living spec into `.kogen/project.yaml`.", wantPath: ".kogen/project.yaml"},
		{name: "project yaml without backticks", request: "Wire the living spec into .kogen/project.yaml.", wantPath: ".kogen/project.yaml"},
		{name: "dot slash project yaml", request: "./.kogen/project.yaml should gain a race check.", wantPath: ".kogen/project.yaml"},
		{name: "leading slash project yaml", request: "The file at /.kogen/project.yaml should gain a race check.", wantPath: ".kogen/project.yaml"},
		{name: "italic project yaml", request: "The unit entry in _.kogen/project.yaml_ should run with race.", wantPath: ".kogen/project.yaml"},
		{name: "bold project yaml", request: "**.kogen/project.yaml** should gain a race check.", wantPath: ".kogen/project.yaml"},
		{name: "period after bold project yaml", request: "Add a race check to **.kogen/project.yaml**.", wantPath: ".kogen/project.yaml"},
		{name: "period after italic project yaml", request: "Add a race check to _.kogen/project.yaml_.", wantPath: ".kogen/project.yaml"},
		{name: "period after bold literal", request: "Fix the year in **LICENSE**.", protect: "protect: [LICENSE]\n", wantPath: "LICENSE"},
		{name: "period after bold sum", request: "Refresh the hashes in **go.sum**.", protect: "protect: ['*.sum']\n", wantPath: "go.sum"},
		{name: "period after bold absent models yaml", request: "Cheaper reviewer, set in **.kogen/models.yaml**.", removeModels: true, wantPath: ".kogen/models.yaml"},
		{name: "question after bold question glob", request: "Add a currency field to **api/v1/schema.json**?", protect: "protect: ['api/v?/schema.json']\n", wantPath: "api/v1/schema.json"},
		{name: "bold phrase opening with a dot file", request: "**.env must gain a key.**", protect: "protect: [.env]\n", wantPath: ".env"},
		{name: "bold underscore file", request: "Put defaults in **_config.yml**.", protect: "protect: [_config.yml]\n", wantPath: "_config.yml"},
		{name: "period inside bold", request: "Add a race check to **.kogen/project.yaml.**", wantPath: ".kogen/project.yaml"},
		{name: "period inside italic", request: "Add a race check to _.kogen/project.yaml._", wantPath: ".kogen/project.yaml"},
		{name: "nested bold italic period", request: "Add a race check to **_.kogen/project.yaml_.**", wantPath: ".kogen/project.yaml"},
		{name: "nested italic bold period", request: "Add a race check to _**.kogen/project.yaml**._", wantPath: ".kogen/project.yaml"},
		{name: "bold phrase end period", request: "**Add a race check to .kogen/project.yaml**.", wantPath: ".kogen/project.yaml"},
		{name: "triple emphasis question", request: "Fix ***LICENSE***?", protect: "protect: [LICENSE]\n", wantPath: "LICENSE"},
		{name: "bold star glob period", request: "Update ***.sum**.", protect: "protect: ['*.sum']\n", wantPath: "*.sum"},
		{name: "italic star glob period", request: "Update _*.sum_.", protect: "protect: ['*.sum']\n", wantPath: "*.sum"},
		{name: "directory prefix project yaml", request: "fixture/.kogen/project.yaml should gain a race check.", wantPath: ".kogen/project.yaml"},
		{name: "bare project yaml", request: "The unit entry of project.yaml should run with race.", wantPath: ".kogen/project.yaml"},
		{name: "bare models yaml", request: "Change the review model in models.yaml.", wantPath: ".kogen/models.yaml"},
		{name: "absent models yaml", request: "Change the review model in `.kogen/models.yaml`.", removeModels: true, wantPath: ".kogen/models.yaml"},
		{name: "local models yaml", request: "Point `.kogen/local/models.yaml` at the new model.", wantPath: ".kogen/local/models.yaml"},
		{name: "local checks yaml", request: "Add a check in `.kogen/local/checks.yaml`.", wantPath: ".kogen/local/checks.yaml"},
		{name: "glob over settings folder", request: "The timeout in .kogen/*.yaml should double.", wantPath: ".kogen/*.yaml"},
		{name: "bold glob over settings folder", request: "Double the timeout in **.kogen/*.yaml**.", wantPath: ".kogen/*.yaml"},
		{name: "protect list file with non-edit verb", request: "Wire the helper into `calc.js`.", protect: "protect: [calc.js]\n", wantPath: "calc.js"},
		{name: "protect glob new file at sentence end", request: "Put defaults in config/new.yaml.", protect: "protect: ['config/**']\n", wantPath: "config/new.yaml"},
		{name: "protect folder entry for new file", request: "Put a copy in vendor/new.txt.", protect: "protect: ['vendor/']\n", wantPath: "vendor/new.txt"},
		{name: "protect question mark glob", request: "Put defaults in config/v2.yaml.", protect: "protect: ['config/v?.yaml']\n", wantPath: "config/v2.yaml"},
		{name: "historical listed step file", request: "Adjust `features/steps/old-work__steps.js` for the new hash.", historical: true, wantPath: "features/steps/old-work__steps.js"},
		{name: "historical intent folder", request: "The wording under .kogen/intents/old-work/ should say twelve.", historical: true, wantPath: ".kogen/intents/old-work/"},
		{name: "historical unlisted driver", request: "The program in features/steps/old-work__driver/main.go should print 12.", historical: true, wantPath: "features/steps/old-work__driver/main.go"},
		{name: "historical underscore helper", request: "features/steps/old_work_helper.js should give 12.", historical: true, wantPath: "features/steps/old_work_helper.js"},
		{name: "custom steps dir historical driver", request: "custom/steps/old-work__driver/main.go should print 12.", stepsDir: "custom/steps", historical: true, wantPath: "custom/steps/old-work__driver/main.go"},
		{name: "committed historical slug absent on disk", request: "features/steps/old-work__driver/main.go should print 12.", historical: true, removeHistoricalFromDisk: true, wantPath: "features/steps/old-work__driver/main.go"},
		{name: "at-mentioned project yaml", request: "Raise the timeout in @.kogen/project.yaml.", wantPath: ".kogen/project.yaml"},
		{name: "at-mentioned bold models yaml", request: "Switch the reviewer in **@.kogen/models.yaml**?", removeModels: true, wantPath: ".kogen/models.yaml"},
		{name: "at-mentioned spec file", request: "Update @spec/prose/02-shaping.md today.", protect: "protect: ['spec/**']\n", wantPath: "spec/prose/02-shaping.md"},
		{name: "at-mentioned historical step file", request: "Adjust @features/steps/old-work__steps.js.", historical: true, wantPath: "features/steps/old-work__steps.js"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t,
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("How should this change apply?", "update it", "leave it")}}),
				shpUI(1),
			)
			changed := false
			stepsDir := tc.stepsDir
			if stepsDir == "" {
				stepsDir = "features/steps"
			}
			if tc.protect != "" || tc.stepsDir != "" {
				f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: sh accept.sh, steps_dir: "+stepsDir+"}\n"+tc.protect)
				changed = true
			}
			if tc.removeModels {
				if err := os.Remove(filepath.Join(f.Root, ".kogen/models.yaml")); err != nil {
					t.Fatal(err)
				}
				changed = true
			}
			if tc.historical {
				f.write(".kogen/intents/old-work/intent.md", "# Old work\n\nSlug: old-work\nModel: not applicable — old\nAcceptance:\n- .kogen/intents/old-work/acceptance.feature\n- "+stepsDir+"/old-work__steps.js\n")
				f.write(".kogen/intents/old-work/acceptance.feature", "Feature: old\n")
				f.write(stepsDir+"/old-work__steps.js", "module.exports = {}\n")
				f.write(stepsDir+"/old-work__driver/main.go", "package main\nfunc main() {}\n")
				f.write(stepsDir+"/old_work_helper.js", "module.exports = 11\n")
				changed = true
			}
			if changed {
				f.git("add", "-A")
				f.git("commit", "-qm", "setup case")
			}
			if tc.removeHistoricalFromDisk {
				if err := os.RemoveAll(filepath.Join(f.Root, ".kogen/intents/old-work")); err != nil {
					t.Fatal(err)
				}
			}
			if exit, err := f.shape(shapedRequest(tc.request)); exit != 5 || err != nil {
				t.Fatalf("shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
			}
			if len(f.Prov.requests()) == 0 {
				t.Fatalf("protected request %q bypassed the model", tc.request)
			}
			if f.exists(project.IntentMDPath(shpSlug)) {
				t.Fatalf("protected request %q wrote intent.md", tc.request)
			}
			if !strings.Contains(f.Stderr.String(), tc.wantPath) || !strings.Contains(f.Stderr.String(), "shaping with model") {
				t.Fatalf("stderr missing fallthrough notice for %q:\n%s", tc.wantPath, f.Stderr)
			}
		})
	}
}

func TestRequestIntentIgnoresProtectedPathsLeftAlone(t *testing.T) {
	const config = "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: sh accept.sh, steps_dir: acc/steps}\nprotect: [calc.js, go.sum, 'vendor/']\n"
	fixture := func(t *testing.T) *shpFx {
		f := newShpFx(t)
		f.write(".kogen/project.yaml", config)
		f.write(".kogen/intents/old-work/acceptance.feature", "Feature: old\n")
		f.write("acc/steps/old-work__steps.js", "\n")
		f.git("add", "-A")
		f.git("commit", "-qm", "protect")
		return f
	}
	sections := func(problem, need string) string {
		return "Add a helper.\n\n## Problem\n\n" + problem + "\n\n## Need\n\n" + need + "\n\n## Acceptance\n\n- `is_even(4)` returns true for four.\n"
	}
	t.Run("no model", func(t *testing.T) {
		for name, request := range map[string]string{
			"evidence marker":     sections("Pinned (evidence: .kogen/intents/old-work/acceptance.feature; calc.js:3).", "Add a helper."),
			"do not touch a list": sections("No helper.", "Add it. Do not touch calc.js, `go.sum` or vendor/lib.txt."),
			"two sentences":       sections("No helper.", "Do not change calc.js. Never edit go.sum."),
			"list item":           sections("No helper.", "Add it.\n\n- Must not modify calc.js and go.sum."),
			"unchanged line":      sections("No helper.", "Add it.\n\nUnchanged: calc.js, go.sum."),
		} {
			t.Run(name, func(t *testing.T) {
				f := fixture(t)
				if exit, err := f.shape(request); exit != 0 || err != nil {
					t.Fatalf("shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
				}
				if len(f.Prov.requests()) != 0 || !isRequestIntentFile(f.Root, shpSlug) {
					t.Fatalf("a path left alone triggered model Shape; stderr:\n%s", f.Stderr)
				}
			})
		}
	})
	f := fixture(t)
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	matched := func(request string) []string {
		got, err := matchedProtectedPaths(nil, f.Root, shpSlug, cfg, request)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	real := "Do not touch cli/go.mod, cli/go.sum, cli/loop-pin.json or cli/third_party/kogen-loop."
	if got := editableText(real); strings.Contains(got, "cli/") {
		t.Errorf("%q: kept %q", real, got)
	}
	const config2 = ".kogen/project.yaml"
	for _, tc := range []struct{ request, want string }{
		{"This change retires .kogen/intents/old-work/acceptance.feature.", ".kogen/intents/old-work/acceptance.feature"},
		{"Edit acc/steps/old-work__steps.js.", "acc/steps/old-work__steps.js"},
		{"The bug is in calc.js.", "calc.js"},
		{"Do not touch calc.js. And go.sum.", "go.sum"},
		{"Do not change behaviour. And calc.js.", "calc.js"},
		{"Do not touch a/b? Or calc.js.", "calc.js"},
		{"Do not touch **calc.js**. And **go.sum**.", "go.sum"},
		{"Without touching go.sum, calc.js\nshould return 0.", "calc.js"},
		{"Do not touch go.sum and calc.js\nshould return 0.", "calc.js"},
		{"Do not touch go.sum or vendor/a.test.js\nshould pass.", "vendor/a.test.js"},
		{"If it fails we\ndo not edit calc.js.", "calc.js"},
		{"Do the following only if asked:\nNever edit calc.js.", "calc.js"},
		{"Unchanged: every file except " + config2 + ".", config2},
		{"Unchanged: go.sum, apart from calc.js.", "calc.js"},
		{"Unchanged: go.sum, but edit calc.js.", "calc.js"},
		{"Unchanged: go.sum, and edit calc.js.", "calc.js"},
		{"Unchanged: go.sum — update calc.js instead.", "calc.js"},
		{"Unchanged: go.sum: update calc.js.", "calc.js"},
		{"Unchanged: go.sum. Register it in calc.js.", "calc.js"},
		{"Unchanged: go.sum,\nThis change retires calc.js.", "calc.js"},
		{"Cannot add the check without changing " + config2 + ".", config2},
		{"It fails without editing calc.js.", "calc.js"},
		{"Do not ship without modifying " + config2 + ".", config2},
		{"Never merge without changing calc.js.", "calc.js"},
		{"If we do not edit " + config2 + ", the race check never runs.", config2},
		{"Do not touch " + config2 + " except to add the race check.", config2},
		{"Do not edit calc.js unless needed.", "calc.js"},
		{"Do not touch calc.js", "calc.js"},
		{"    Do not touch calc.js.", "calc.js"},
		{"```\nDo not touch calc.js.\n```", "calc.js"},
		{"See (evidence: go.sum) and edit calc.js.", "calc.js"},
	} {
		if got := matched(tc.request); !slices.Contains(got, tc.want) {
			t.Errorf("%q: matched %v, want %s", tc.request, got, tc.want)
		}
	}
}

func TestRequestIntentIgnoresNonMatchingPathSubstrings(t *testing.T) {
	f := newShpFx(t)
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\nprotect: [calc.js, 'vendor/']\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "protect")
	req := "Handle non-matching substrings.\n\nHandle **a**, *in*, **web/page.txt**, **edit web/page.txt**., `mycalc.js`, `calc.js.bak`, `my_calc.js`, `project.yaml.example`, `not_project.yaml`, `vendor`, `.kogen/intents/unknown/intent.md`, `features/steps/unrelated_helper.js`, user@example.invalid, @alice and `@deprecated` without failing."
	if exit, err := f.shape(shapedRequest(req)); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
	}
	if len(f.Prov.requests()) != 0 || !isRequestIntentFile(f.Root, shpSlug) {
		t.Fatalf("non-matching substrings triggered model Shape; stderr:\n%s", f.Stderr)
	}
}

func TestRequestIntentRefusesAnswersContradictionsAndContinuesPendingQuestions(t *testing.T) {
	for _, request := range []string{"1: a\n2: keep the old name\n", "all: recommended\n"} {
		f := newShpFx(t)
		exit, err := f.shape(request)
		if e := approveWantError(t, err, "request", "answers_file", "", 2); exit != e.Exit {
			t.Fatalf("%q: exit %d, err %v", request, exit, err)
		}
		if f.exists(project.IntentMDPath(shpSlug)) || len(f.Prov.requests()) != 0 {
			t.Fatalf("%q wrote intent.md or called a model", request)
		}
	}
	t.Run("contradiction refused as request/needs_rewrite", func(t *testing.T) {
		f := newShpFx(t)
		req := "Add a helper.\n\n## Problem\n\nNone.\n\n## Need\n\nA helper.\n\n## Acceptance\n1. First case. Outcome: is_even(4) returns true.\n2. Second case. Outcome: is_even(4) returns true.\n"
		exit, err := f.shape(req)
		if e := approveWantError(t, err, "request", "needs_rewrite", "", 1); exit != e.Exit {
			t.Fatalf("contradiction: exit %d, err %v", exit, err)
		}
		if f.exists(project.IntentMDPath(shpSlug)) || len(f.Prov.requests()) != 0 {
			t.Fatal("contradictory request wrote intent.md or called a model")
		}
	})
	t.Run("unreadable checkpoint is refused and kept", func(t *testing.T) {
		for name, tc := range map[string]struct {
			state string
			mode  os.FileMode
		}{
			"unsafe mode": {state: `{"rounds":[{}]}`, mode: 0o644},
			"cut off":     {state: `{"rounds":[{}]`, mode: 0o600},
			"proven":      {state: `{"rounds":[{}]`, mode: 0o600},
		} {
			t.Run(name, func(t *testing.T) {
				f := newShpFx(t)
				rel := ".kogen/local/shaping/" + shpSlug + "/state.json"
				f.write(rel, tc.state)
				if err := os.Chmod(filepath.Join(f.Root, rel), tc.mode); err != nil {
					t.Fatal(err)
				}
				exit, err := f.shape(shapedRequest("Add an is-even helper."))
				if strings.HasPrefix(name, "proven") {
					exit, err = f.shape("```kogen-commit\nlab/change " + strings.Repeat("a", 40) + "\n```")
				}
				if exit == 0 || err == nil {
					t.Fatalf("got exit %d, err %v; want the checkpoint refused", exit, err)
				}
				if !f.exists(rel) || f.read(rel) != tc.state || f.exists(project.IntentMDPath(shpSlug)) {
					t.Fatal("the checkpoint was changed or a request Intent was written")
				}
			})
		}
	})
	t.Run("live pending questions fall through to model", func(t *testing.T) {
		f := newShpFx(t,
			shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("How should non-integers behave?", "raise TypeError", "return false")}}), shpUI(1),
			shpSubmit("c1", shpFilesWithDecisions("- Non-integers raise TypeError. (source: answer 1)")), shpAck("c2"),
		)
		if exit, err := f.shape("Wire this into .kogen/project.yaml and add is-even."); exit != 5 || err != nil {
			t.Fatalf("first shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
		}
		f.newSession()
		if exit, err := f.shape("1: a\n"); exit != 0 || err != nil {
			t.Fatalf("answer shape: %d %v\nstderr:\n%s", exit, err, f.Stderr)
		}
		if isRequestIntentFile(f.Root, shpSlug) {
			t.Fatal("answering pending questions wrote a request Intent")
		}
	})
}

func TestReviseRequestIntentRefusesProtectedFile(t *testing.T) {
	f := newShpFx(t)
	f.write(".kogen/intents/old-work/intent.md", "# Old work\n\nSlug: old-work\nModel: not applicable — old\nAcceptance:\n- .kogen/intents/old-work/acceptance.feature\n")
	f.write(".kogen/intents/old-work/acceptance.feature", "Feature: old\n")
	f.write("features/steps/old-work__driver/main.go", "package main\nfunc main() {}\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "earlier intent")
	if exit, err := f.shape(shapedRequest("Add an is-even helper.")); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	before := f.read(project.IntentMDPath(shpSlug))
	for _, req := range []string{
		"Wire the check into `.kogen/project.yaml`.",
		"Also lengthen the unit timeout in **.kogen/project.yaml**.",
		"Also lengthen the unit timeout in _.kogen/project.yaml_.",
		"Also check **_.kogen/project.yaml_.**",
		"Also check _**.kogen/project.yaml**._",
		"Also double the timeout in **.kogen/*.yaml**.",
		"Also features/steps/old-work__driver/main.go should print 12.",
		"Also **features/steps/old-work__driver/main.go**?",
		"Also lengthen the unit timeout in @.kogen/project.yaml.",
		"Also **@features/steps/old-work__driver/main.go**?",
	} {
		exit, err := Shape(context.Background(), f.S, ShapeInput{
			Project: f.Root, Slug: shpSlug, Revise: project.Hash(f.Root, baseline), Request: req,
		})
		if e := approveWantError(t, err, "request", "protected_file", "", 1); exit != e.Exit {
			t.Fatalf("revise %q: exit %d, err %v", req, exit, err)
		}
		if got := f.read(project.IntentMDPath(shpSlug)); got != before {
			t.Fatalf("revise %q modified intent.md:\n%s", req, got)
		}
	}
}

func TestModelIntentKeepsOneTimeProofsAndHistoryCheck(t *testing.T) {
	t.Run("one-time proofs", func(t *testing.T) {
		const fenced = "# t\n\nModel: not applicable — no model\nAcceptance:\n\n## Decisions\n\n```\n## One-time proofs\n- quoted: `true`\n```\n"
		if _, present, _ := parseOneTimeProofs(fenced); !present {
			t.Error("the one-time proofs of a model Intent are read differently")
		}
		if _, present, _ := parseOneTimeProofs("# t\n\nModel: not applicable — the request is the whole contract\nAcceptance:\n\n## Request\n\n```\n## One-time proofs\n- quoted: `true`\n```\n"); present {
			t.Error("a request Intent has one-time proofs")
		}
	})
	t.Run("approve still checks model Intent historical files", func(t *testing.T) {
		f := newShpFx(t)
		f.write(".kogen/intents/old-work/intent.md", "# Old work\n\nSlug: old-work\nModel: not applicable — old\nAcceptance:\n- .kogen/intents/old-work/acceptance.feature\n- features/steps/old-work__steps.js\n")
		f.write(".kogen/intents/old-work/acceptance.feature", "Feature: old\n")
		f.write("features/steps/old-work__steps.js", "module.exports = {}\n")
		f.git("add", "-A")
		f.git("commit", "-qm", "earlier intent")
		f.write(project.IntentMDPath(shpSlug), "# Update old\n\nSlug: "+shpSlug+"\nModel: not applicable — pure edit\nAcceptance:\n- .kogen/intents/"+shpSlug+"/acceptance.feature\n\nChange features/steps/old-work__steps.js directly.\n\n## Decisions\n- Edit it. (source: request)\n\n## Feasibility\n- none\n")
		f.write(project.FeaturePath(shpSlug), "Feature: update\n\n  Scenario: check\n    Then "+shpSlug+": ok\n")
		exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
		if e := approveWantError(t, err, "intent", "protected_edits", "", 1); exit != e.Exit || !strings.Contains(e.Detail, "features/steps/old-work__steps.js") {
			t.Fatalf("model Intent undeclared historical file: exit %d, err %v", exit, err)
		}
	})
}

func TestARequestNamingAProvenCommitNeedsNoModel(t *testing.T) {
	f := newShpFx(t)
	block := "```kogen-commit\nlab/change " + strings.Repeat("a", 40) + "\n```"
	if exit, err := f.shape("Apply the proven change\n\nTarget: `.kogen/project.yaml`.\n\n" + block); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v\n%s", exit, err, f.Stderr)
	}
	text := f.read(project.IntentMDPath(shpSlug))
	if !review.IsRequestIntent(text) || !strings.Contains(text, "\n"+block+"\n") || len(f.Prov.requests()) != 0 {
		t.Fatalf("a model shaped it or the block changed:\n%s", text)
	}
}

func TestAQuotedKogenCommitBlockNamesNoCommit(t *testing.T) {
	block := "```kogen-commit\nlab/change " + strings.Repeat("a", 40) + "\n```\n"
	for _, fence := range []string{"````", "~~~"} {
		if namesProvenCommit(fence + "text\n" + block + fence + "\n") {
			t.Fatal("a quoted block counted: " + fence)
		}
		if !namesProvenCommit(fence + "text\nx\n" + fence + "\n\n" + block) {
			t.Fatal("a block after a fence did not count: " + fence)
		}
	}
}
