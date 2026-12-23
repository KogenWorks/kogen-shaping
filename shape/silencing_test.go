package shape

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func silencingSetPassingReport(t *testing.T, f *shpFx, feature string) {
	t.Helper()
	scenarios, err := project.ParseGherkin(feature)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.Aux, "report"), []byte(shpMessages(t, scenarios, "PASSED")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.Aux, "exit"), []byte("0"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSilencingLeadingTrailingSpacesAndMalformedIntent(t *testing.T) {
	const perm = "This change silences SampleRule in lib/a.ex: contract fixes order."
	intentWith := func(extra string) string {
		return "# Keep ordering\n\nSlug: is-even\nModel: not applicable — stateless\nAcceptance:\n- .kogen/intents/is-even/acceptance.feature\n- features/steps/is-even__steps.js\n\nKeep ordering.\n\n" + extra + "\n\n## Decisions\n- Keep ordering. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- ordering: unit test (unit)\n\n## Feasibility\n- none\n"
	}

	t.Run("leading and trailing spaces match", func(t *testing.T) {
		f := newShpFx(t, shpSubmit("c1", map[string]any{"files": []any{
			map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intentWith("  " + perm + "  ")},
			map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
			map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
		}}))
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Keep ordering.\n" + perm + "\n")
		if err != nil || exit != 0 {
			t.Fatalf("shape with space-padded permission: exit=%d err=%v", exit, err)
		}
	})

	t.Run("malformed permission line in intent is refused with reason", func(t *testing.T) {
		bad := "This change silences SampleRule in lib/a.ex:"
		f := newShpFx(t, shpSubmit("c1", map[string]any{"files": []any{
			map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intentWith(bad)},
			map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
			map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
		}}))
		exit, _ := f.shape("Keep ordering.")
		if exit == 0 {
			t.Fatal("expected refusal for malformed permission line in intent.md")
		}
		got := shpOutputs(f.Prov.requests()[1])["c1"]
		if !strings.Contains(got, "malformed silencing permission") || !strings.Contains(got, "period") {
			t.Fatalf("refusal = %q, want malformed silencing permission with reason", got)
		}
	})
}

func TestSilencingOneTimeOnlyIntentWithoutScenarios(t *testing.T) {
	const perm = "This change silences SampleRule in lib/a.ex: contract fixes order."
	oneTimeIntent := func(extra string) string {
		return "# Remove old helper\n\nSlug: is-even\nModel: not applicable — pure removal\nAcceptance:\n\nRemove old helper.\n\n" + extra + "\n\n## One-time proofs\n- old helper gone: `true`\n\n## Decisions\n- Remove old helper. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- removal: one-time proof (existing)\n\n## Feasibility\n- none\n"
	}

	f := newShpFx(t, shpSubmit("c1", map[string]any{"files": []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": oneTimeIntent(perm)},
	}}))
	exit, _ := f.shape("Remove old helper.")
	if exit == 0 || f.exists(".kogen/intents/is-even/intent.md") {
		t.Fatalf("expected refusal with nothing published for unpermitted one-time Intent: exit=%d", exit)
	}
	got := shpOutputs(f.Prov.requests()[1])["c1"]
	if !strings.Contains(got, silencingRefusal) {
		t.Fatalf("refusal = %q, want %q", got, silencingRefusal)
	}
}

func TestSilencingApproveWithoutSourceReceiptShowsCard(t *testing.T) {
	const perm = "This change silences SampleRule in lib/a.ex: legacy reason."
	intentMD := "# Keep ordering\n\nSlug: is-even\nModel: not applicable — stateless\nAcceptance:\n- .kogen/intents/is-even/acceptance.feature\n- features/steps/is-even__steps.js\n\nKeep ordering.\n\n" + perm + "\n\n## Decisions\n- Keep ordering. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- ordering: unit test (unit)\n\n## Feasibility\n- none\n"

	f := newShpFx(t)
	f.write(".kogen/intents/is-even/intent.md", intentMD)
	f.write(".kogen/intents/is-even/acceptance.feature", shpFeature)
	f.write("features/steps/is-even__steps.js", shpSteps)
	f.newSession()
	exit, err := Approve(context.Background(), f.S, ApproveInput{
		Project: f.Root,
		Slug:    shpSlug,
		Tools:   fixtureTools(f.S),
	})
	if err != nil || exit != 5 {
		t.Fatalf("Approve card without source receipt: exit=%d err=%v", exit, err)
	}
	card := f.Stdout.String()
	idx := strings.Index(card, "Silenced checks")
	if idx < 0 || !strings.Contains(card[idx:], perm) {
		t.Fatalf("approval card missing Silenced checks with %q:\n%s", perm, card)
	}
	// Exact approval also passes without a source receipt.
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	base, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	f.newSession()
	exit, err = Approve(context.Background(), f.S, ApproveInput{
		Project: f.Root,
		Slug:    shpSlug,
		Hash:    project.Hash(f.Root, base),
		By:      "Tester",
		Tools:   fixtureTools(f.S),
	})
	if err != nil || exit != 0 {
		t.Fatalf("Approve without source receipt: exit=%d err=%v", exit, err)
	}
}

func TestSilencingBlockedReportLintConfigAndExistingPermission(t *testing.T) {
	const cfgPerm = "This change edits the lint configuration .credo.exs: enable strict check."

	t.Run("lint config blocked report accepted without protected-files text", func(t *testing.T) {
		f := newShpFx(t, shpSubmit("b1", map[string]any{"blocked": map[string]any{
			"paths":  []any{".credo.exs"},
			"reason": cfgPerm,
		}}))
		exit, err := f.shape("Change .credo.exs to enable strict mode.")
		if err != nil || exit != 1 {
			t.Fatalf("blocked lint config: exit=%d err=%v", exit, err)
		}
		if f.exists(filepath.Join(".kogen/intents", shpSlug, "intent.md")) {
			t.Fatal("expected no Intent written on blocked report")
		}
		out := f.Stdout.String()
		if !strings.Contains(out, cfgPerm) || strings.Contains(out, "required edits touch protected files") {
			t.Fatalf("stdout = %q, want %q without protected-files text", out, cfgPerm)
		}
	})

	t.Run("blocked report refused when request already grants the permission", func(t *testing.T) {
		f := newShpFx(t,
			shpSubmit("b1", map[string]any{"blocked": map[string]any{
				"paths":  []any{".credo.exs"},
				"reason": cfgPerm,
			}}),
			shpSubmit("c1", map[string]any{"files": []any{
				map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": "# Update credo\n\nSlug: is-even\nModel: not applicable — config\nAcceptance:\n- .kogen/intents/is-even/acceptance.feature\n- features/steps/is-even__steps.js\n\nUpdate credo.\n\n" + cfgPerm + "\n\n## Decisions\n- Update credo. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- credo: unit test (unit)\n\n## Feasibility\n- none\n"},
				map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
				map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
			}}),
		)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Change .credo.exs to enable strict mode.\n" + cfgPerm + "\n")
		if err != nil || exit != 0 {
			t.Fatalf("shape after refused redundant block: exit=%d err=%v", exit, err)
		}
		got := shpOutputs(f.Prov.requests()[1])["b1"]
		if !strings.Contains(got, "blocked path .credo.exs is not protected by the current contract") {
			t.Fatalf("round 1 feedback = %q, want unprotected path refusal", got)
		}
		_ = os.RemoveAll(filepath.Join(f.Root, ".kogen/local/shaping", shpSlug))
	})
}
