package shape

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

const sharedHelperTestSlug = "is-even"

func sharedHelperPackageFiles(extra string) map[string]any {
	files := shpFiles()
	list := files["files"].([]any)
	intent := list[0].(map[string]any)
	intent["content"] = sharedHelperIntent(extra)
	list[0] = intent
	files["files"] = list
	return files
}

func sharedHelperIntent(extra string) string {
	return "# Drop legacy provider\n\n" +
		"Slug: is-even\n" +
		"Model: not applicable — no shared-state rule to verify\n" +
		"Acceptance:\n" +
		"- .kogen/intents/is-even/acceptance.feature\n" +
		"- features/steps/is-even__steps.js\n\n" +
		"## Decisions\n\n" +
		"- Remove `legacy-provider` from the supported providers. (source: request)\n" +
		extra +
		"\n## Tests\n\n" +
		"- none: acceptance scenario covers this change.\n\n" +
		"## Source comparison\n\n" +
		"- addressed: matches the request.\n\n" +
		"## Feasibility\n\n- none\n"
}

func TestSharedHelperRefusedThenPublishedAndListedOnCard(t *testing.T) {
	parallel(t)
	helperPath := "test/acceptance/support/handlers.js"
	helperBody := "export const providerHelp = \"alpha, legacy-provider\";\n"
	missing := sharedHelperPackageFiles("")
	named := sharedHelperPackageFiles("- Update " + helperPath + " so `providerHelp` no longer includes `legacy-provider`. (source: request)\n")

	fx := newShpFx(t,
		shpAnswer(shpCall("c1", "list_files", map[string]any{"path": "."})),
		shpSubmit("c2", missing),
		shpSubmit("c3", named),
		shpAck("c4"),
	)
	fx.write(helperPath, helperBody)
	fx.git("add", helperPath)
	fx.git("commit", "-m", "add shared helper")

	exit, err := fx.shape("Remove `legacy-provider` from the CLI help text.")
	if err != nil {
		t.Fatalf("shape failed: %v", err)
	}
	shpEq(t, "exit", exit, 0)

	reqs := fx.Prov.requests()
	if len(reqs) < 3 {
		t.Fatalf("got %d model requests, want at least 3", len(reqs))
	}
	feedback := shpOutputs(reqs[2])["c2"]
	shpContains(t, "refusal feedback file", feedback, helperPath)
	shpContains(t, "refusal feedback value", feedback, "legacy-provider")

	intentText := fx.read(filepath.Join(".kogen/intents", sharedHelperTestSlug, "intent.md"))
	shpContains(t, "published intent file", intentText, helperPath)
	shpContains(t, "published intent value", intentText, "legacy-provider")

	cardOut := &strings.Builder{}
	cardSession := &sys.Session{
		Cwd:    fx.Root,
		Stdout: cardOut,
		Stderr: cardOut,
		Env:    fx.Env,
	}
	cardExit, cardErr := Approve(context.Background(), cardSession, ApproveInput{
		Project: fx.Root,
		Slug:    sharedHelperTestSlug,
		By:      "Reviewer",
		Tools:   fixtureTools(fx.S),
	})
	if cardErr != nil {
		t.Fatalf("approve card failed: %v", cardErr)
	}
	shpEq(t, "card exit", cardExit, 5)
	filesSection := cardFilesSection(cardOut.String())
	shpContains(t, "card Files lists helper", filesSection, helperPath)
}

func TestSharedHelperNotPublishedWhenMissing(t *testing.T) {
	parallel(t)
	helperPath := "test/acceptance/support/handlers.js"
	helperBody := "export const providerHelp = \"alpha, legacy-provider\";\n"
	missing := sharedHelperPackageFiles("")

	fx := newShpFx(t,
		shpAnswer(shpCall("c1", "list_files", map[string]any{"path": "."})),
		shpSubmit("c2", missing),
	)
	fx.write(helperPath, helperBody)
	fx.git("add", helperPath)
	fx.git("commit", "-m", "add shared helper")

	exit, err := fx.shape("Remove `legacy-provider` from the CLI help text.")
	if err == nil {
		t.Fatalf("got exit %d and nil error, want refusal when helper is omitted", exit)
	}
	if fx.exists(filepath.Join(".kogen/intents", sharedHelperTestSlug, "intent.md")) {
		t.Fatalf("intent.md was written even though %s was missed", helperPath)
	}
	reqs := fx.Prov.requests()
	if len(reqs) < 2 {
		t.Fatalf("got %d model requests, want at least 2", len(reqs))
	}
	if len(reqs) >= 3 {
		feedback := shpOutputs(reqs[2])["c2"]
		shpContains(t, "refusal feedback file", feedback, helperPath)
		shpContains(t, "refusal feedback value", feedback, "legacy-provider")
	}
	found := false
	for _, ev := range shpNamed(fx.events(), "submission_refused") {
		if ev["gate"] == "shared_helpers" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected submission_refused event for shared_helpers gate, got %v", shpNamed(fx.events(), "submission_refused"))
	}
}

func TestSharedHelperUntouchedRequestPublishesWithoutExtraRound(t *testing.T) {
	parallel(t)
	helperPath := "test/acceptance/support/handlers.js"
	helperBody := "export const providerHelp = \"alpha, legacy-provider\";\n"
	files := shpFiles()
	list := files["files"].([]any)
	intent := list[0].(map[string]any)
	intent["content"] = "# Add quiet flag\n\n" +
		"Slug: is-even\n" +
		"Model: not applicable — no shared-state rule to verify\n" +
		"Acceptance:\n" +
		"- .kogen/intents/is-even/acceptance.feature\n" +
		"- features/steps/is-even__steps.js\n\n" +
		"## Decisions\n\n" +
		"- Add a `--quiet` flag to suppress banners. (source: request)\n\n" +
		"## Tests\n\n" +
		"- none: acceptance scenario covers this change.\n\n" +
		"## Source comparison\n\n" +
		"- addressed: matches the request.\n\n" +
		"## Feasibility\n\n- none\n"
	list[0] = intent
	files["files"] = list

	fx := newShpFx(t,
		shpAnswer(shpCall("c1", "list_files", map[string]any{"path": "."})),
		shpSubmit("c2", files),
		shpAck("c3"),
	)
	fx.write(helperPath, helperBody)
	fx.git("add", helperPath)
	fx.git("commit", "-m", "add shared helper")

	exit, err := fx.shape("Add a `--quiet` flag to suppress banners.")
	if err != nil {
		t.Fatalf("shape failed: %v", err)
	}
	shpEq(t, "exit", exit, 0)
	shpEq(t, "model request count", len(fx.Prov.requests()), 3)
	intentText := fx.read(filepath.Join(".kogen/intents", sharedHelperTestSlug, "intent.md"))
	if strings.Contains(intentText, helperPath) {
		t.Fatalf("intent.md named untouched helper %s", helperPath)
	}
}

func TestSharedHelperProtectedFollowsExistingRules(t *testing.T) {
	parallel(t)
	helperPath := "test/acceptance/support/handlers.js"
	helperBody := "export const providerHelp = \"alpha, legacy-provider\";\n"
	pkg := sharedHelperPackageFiles("")

	fx := newShpFx(t,
		shpAnswer(shpCall("c1", "list_files", map[string]any{"path": "."})),
		shpSubmit("c2", pkg),
		shpAck("c3"),
	)
	fx.write(helperPath, helperBody)
	projectYAML := fx.read(project.ConfigPath) + "\nprotect:\n  - " + helperPath + "\n"
	fx.write(project.ConfigPath, projectYAML)
	fx.git("add", helperPath, project.ConfigPath)
	fx.git("commit", "-m", "add protected shared helper")

	exit, err := fx.shape("Remove `legacy-provider` from the CLI help text.")
	if err != nil {
		t.Fatalf("shape failed for protected helper: %v", err)
	}
	shpEq(t, "exit", exit, 0)
	shpEq(t, "model request count", len(fx.Prov.requests()), 3)
	for _, ev := range shpNamed(fx.events(), "submission_refused") {
		if ev["gate"] == "shared_helpers" {
			t.Fatalf("got shared_helpers refusal for protected file: %v", ev)
		}
	}
}

func TestRemovedRequestValues(t *testing.T) {
	parallel(t)
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "remove backtick",
			src:  "Remove `legacy-provider` from help output.",
			want: []string{"legacy-provider"},
		},
		{
			name: "replace keeps only old value",
			src:  `Replace "old-provider" with "new-provider".`,
			want: []string{"old-provider"},
		},
		{
			name: "change from to keeps only old value",
			src:  `Change the banner from "old banner" to "new banner".`,
			want: []string{"old banner"},
		},
		{
			name: "drop list items",
			src:  "Drop the following providers:\n- `alpha-old`\n- `beta-old`\n",
			want: []string{"alpha-old", "beta-old"},
		},
		{
			name: "add request extracts nothing",
			src:  "Add a `--quiet` flag and show \"Quiet mode\".",
			want: nil,
		},
		{
			name: "contractions ignored",
			src:  "Remove the flag if it's unused and don't break help.",
			want: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := removedRequestValues([]string{tc.src})
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIsSharedHelperPath(t *testing.T) {
	parallel(t)
	other := map[string]bool{"features/steps/other.js": true}
	cases := []struct {
		name string
		path string
		want bool
	}{
		{name: "acceptance support", path: "test/acceptance/support/handlers.js", want: true},
		{name: "features helpers", path: "features/helpers/expect.js", want: true},
		{name: "spec fixtures", path: "spec/fixtures/providers.json", want: true},
		{name: "unscoped step file", path: "features/steps/shared.js", want: true},
		{name: "own scoped step file", path: "features/steps/feat-drop__step.js", want: false},
		{name: "other scoped step file", path: "features/steps/other-feat__step.js", want: false},
		{name: "other intent owned step", path: "features/steps/other.js", want: false},
		{name: "kogen intent file", path: ".kogen/intents/other/intent.md", want: false},
		{name: "production source", path: "src/support/providers.js", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := isSharedHelperPath(tc.path, "features/steps", "feat-drop", other)
			if got != tc.want {
				t.Fatalf("path %q: got %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func cardFilesSection(card string) string {
	_, after, ok := strings.Cut(card, "\nFiles\n")
	if !ok {
		return ""
	}
	before, _, _ := strings.Cut(after, "\nApprove with:")
	return before
}
