package shape

import (
	"bufio"
	"context"
	"encoding/json"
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

func TestSilencingCorrectControlLintConfigAndCommentSplit(t *testing.T) {
	const (
		cfgPerm    = "This change edits the lint configuration .credo.exs: enable strict check."
		credoLine  = "# credo:disable-for-next-line Credo.Check.Readability.ModuleDoc"
		credoPatch = "--- a/.credo.exs\n+++ b/.credo.exs\n@@ -1 +1 @@\n-%{configs: [%{name: \"default\", strict: true}]}\n+%{configs: [%{name: \"default\", strict: false}]}\n"
	)

	seedRepo := func(f *shpFx) {
		f.write(".credo.exs", "%{configs: [%{name: \"default\", strict: true}]}\n")
		f.write("lib/a.ex", "defmodule A do\n  def run, do: :ok\nend\n")
		f.git("add", "-A")
		f.git("commit", "-qm", "seed credo and elixir module")
	}

	intentMD := func(extra string) string {
		body := "Update module behavior."
		if extra != "" {
			body += "\n\n" + extra
		}
		return "# Update module behavior\n\nSlug: is-even\nModel: not applicable — stateless\nAcceptance:\n- .kogen/intents/is-even/acceptance.feature\n- features/steps/is-even__steps.js\n\n" + body + "\n\n## Decisions\n- Update module behavior. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- behavior: unit test (unit)\n\n## Feasibility\n- none\n"
	}

	controlsJSON := func(t *testing.T, correctFiles map[string]any, wrong []any) string {
		t.Helper()
		if wrong == nil {
			wrong = []any{}
		}
		b, err := json.Marshal(map[string]any{
			"correct": map[string]any{"files": correctFiles},
			"wrong":   wrong,
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(b) + "\n"
	}

	pkg := func(intent, controls string) map[string]any {
		return map[string]any{"files": []any{
			map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intent},
			map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
			map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
			map[string]any{"path": ".kogen/intents/is-even/controls.json", "content": controls},
		}}
	}

	refusalGates := func(root string) []string {
		p := filepath.Join(root, ".kogen/local/shaping", shpSlug, "events.ndjson")
		file, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer file.Close()
		var gates []string
		sc := bufio.NewScanner(file)
		for sc.Scan() {
			var ev map[string]any
			if json.Unmarshal(sc.Bytes(), &ev) == nil && ev["event"] == "submission_refused" {
				if g, ok := ev["gate"].(string); ok {
					gates = append(gates, g)
				}
			}
		}
		return gates
	}

	t.Run("unpermitted lint-config patch stops with silencing_permission_required and nothing published", func(t *testing.T) {
		controls := controlsJSON(t, map[string]any{
			".credo.exs": map[string]any{"patch": credoPatch},
		}, nil)
		f := newShpFx(t, shpSubmit("c1", pkg(intentMD(""), controls)))
		seedRepo(f)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Update strict check.")
		if err != nil || exit != 1 {
			t.Fatalf("unpermitted lint-config patch: got exit=%d err=%v, want exit=1 err=nil", exit, err)
		}
		if f.exists(".kogen/intents/is-even/intent.md") {
			t.Fatal("expected nothing published when blocked for lint-config permission")
		}
		out := f.Stdout.String()
		for _, want := range []string{
			"shape/silencing_permission_required",
			".credo.exs",
			"This change edits the lint configuration .credo.exs:",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("permitted lint-config edit publishes", func(t *testing.T) {
		controls := controlsJSON(t, map[string]any{
			".credo.exs": map[string]any{"patch": credoPatch},
		}, nil)
		f := newShpFx(t, shpSubmit("c1", pkg(intentMD(cfgPerm), controls)))
		seedRepo(f)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Update strict check.\n" + cfgPerm + "\n")
		if err != nil || exit != 0 {
			t.Fatalf("permitted lint-config edit: got exit=%d err=%v, want exit=0 err=nil", exit, err)
		}
		if !f.exists(".kogen/intents/is-even/intent.md") {
			t.Fatal("expected Intent to be published")
		}
	})

	t.Run("stray comment silence refuses round 1 at gate silencing and publishes round 2", func(t *testing.T) {
		badControls := controlsJSON(t, map[string]any{
			"lib/a.ex": "defmodule A do\n  " + credoLine + "\n  def run, do: :ok\nend\n",
		}, nil)
		cleanControls := controlsJSON(t, map[string]any{
			"lib/a.ex": "defmodule A do\n  def run, do: :ok\nend\n",
		}, nil)
		f := newShpFx(t,
			shpSubmit("c1", pkg(intentMD(""), badControls)),
			shpSubmit("c2", pkg(intentMD(""), cleanControls)),
		)
		seedRepo(f)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Update module behavior.")
		if err != nil || exit != 0 {
			t.Fatalf("stray comment recovery: got exit=%d err=%v, want exit=0 err=nil", exit, err)
		}
		if !f.exists(".kogen/intents/is-even/intent.md") {
			t.Fatal("expected Intent to be published on round 2")
		}
		gates := refusalGates(f.Root)
		if len(gates) == 0 || gates[0] != "silencing" {
			t.Fatalf("round 1 gates = %v, want first gate silencing", gates)
		}
		got := shpOutputs(f.Prov.requests()[1])["c1"]
		if !strings.Contains(got, "controls.json correct implementation:") || !strings.Contains(got, "lib/a.ex") {
			t.Fatalf("round 1 feedback = %q, want controls.json correct implementation: and lib/a.ex", got)
		}
	})

	t.Run("request-permitted lint-config edit missing from intent.md refuses round 1 normally instead of aborting", func(t *testing.T) {
		controls := controlsJSON(t, map[string]any{
			".credo.exs": map[string]any{"patch": credoPatch},
		}, nil)
		f := newShpFx(t,
			shpSubmit("c1", pkg(intentMD(""), controls)),
			shpSubmit("c2", pkg(intentMD(cfgPerm), controls)),
		)
		seedRepo(f)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Update strict check.\n" + cfgPerm + "\n")
		if err != nil || exit != 0 {
			t.Fatalf("missing permission in intent.md: got exit=%d err=%v, want exit=0 err=nil", exit, err)
		}
		if !f.exists(".kogen/intents/is-even/intent.md") {
			t.Fatal("expected Intent to be published on round 2")
		}
		gates := refusalGates(f.Root)
		if len(gates) == 0 || gates[0] != "silencing" {
			t.Fatalf("round 1 gates = %v, want first gate silencing", gates)
		}
		got := shpOutputs(f.Prov.requests()[1])["c1"]
		if !strings.Contains(got, cfgPerm) {
			t.Fatalf("round 1 feedback = %q, want %q", got, cfgPerm)
		}
	})

	t.Run("silences in wrong implementations are not compared", func(t *testing.T) {
		controls := controlsJSON(t,
			map[string]any{
				"lib/a.ex": "defmodule A do\n  def run, do: :ok\nend\n",
			},
			[]any{
				map[string]any{
					"name":     "wrong with silences",
					"scenario": "Even numbers",
					"step":     "Then is-even: it is even",
					"files": map[string]any{
						".credo.exs": map[string]any{"patch": credoPatch},
						"lib/a.ex":   "defmodule A do\n  " + credoLine + "\n  def run, do: :error\nend\n",
					},
				},
			},
		)
		f := newShpFx(t, shpSubmit("c1", pkg(intentMD(""), controls)))
		seedRepo(f)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Update module behavior.")
		if err != nil || exit != 0 {
			t.Fatalf("wrong implementations ignored: got exit=%d err=%v, want exit=0 err=nil", exit, err)
		}
		if !f.exists(".kogen/intents/is-even/intent.md") {
			t.Fatal("expected Intent to be published")
		}
	})

	t.Run("check_package reports silencing comments and unpermitted lint-config edits in controls.correct", func(t *testing.T) {
		controls := controlsJSON(t, map[string]any{
			".credo.exs": map[string]any{"patch": credoPatch},
			"lib/a.ex":   "defmodule A do\n  " + credoLine + "\n  def run, do: :ok\nend\n",
		}, nil)
		f := newShpFx(t,
			shpAnswer(shpCall("p1", ProposeFilesTool, pkg(intentMD(""), controls))),
			shpAnswer(shpCall("cp1", CheckPackageTool, map[string]any{})),
		)
		seedRepo(f)
		silencingSetPassingReport(t, f, shpFeature)
		f.shape("Update module behavior.")
		reqs := f.Prov.requests()
		if len(reqs) < 3 {
			t.Fatalf("check_package: got %d requests, want at least 3", len(reqs))
		}
		lint := shpOutputs(reqs[2])["cp1"]
		for _, want := range []string{"[silencing]", "controls.json correct implementation:", "lib/a.ex", ".credo.exs"} {
			if !strings.Contains(lint, want) {
				t.Errorf("check_package output missing %q:\n%s", want, lint)
			}
		}
	})
}

func TestCommentPermissionsInShapeAndApprove(t *testing.T) {
	const commentPerm = "This change adds comments in lib/a.ex: the request asks for a @doc."
	intentWith := func(extra string) string {
		body := "Add a @doc to parse/1 in lib/a.ex."
		if extra != "" {
			body += "\n\n" + extra
		}
		return "# Document parse in lib/a.ex\n\nSlug: is-even\nModel: not applicable — stateless\nAcceptance:\n- .kogen/intents/is-even/acceptance.feature\n- features/steps/is-even__steps.js\n\n" + body + "\n\n## Decisions\n- Add a @doc to parse/1 in lib/a.ex. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- parse doc: unit test (unit)\n\n## Feasibility\n- none\n"
	}

	t.Run("shape may emit comment permission for prose request and card lists Permitted comments", func(t *testing.T) {
		f := newShpFx(t, shpSubmit("c1", map[string]any{"files": []any{
			map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intentWith(commentPerm)},
			map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
			map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
		}}))
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Add a @doc to parse/1 in lib/a.ex.")
		if err != nil || exit != 0 {
			t.Fatalf("shape with comment permission: exit=%d err=%v", exit, err)
		}
		f.newSession()
		exit, err = Approve(context.Background(), f.S, ApproveInput{
			Project: f.Root,
			Slug:    shpSlug,
			Tools:   fixtureTools(f.S),
		})
		if err != nil || exit != 5 {
			t.Fatalf("Approve card: exit=%d err=%v", exit, err)
		}
		card := f.Stdout.String()
		if !strings.Contains(card, "Permitted comments\n  - "+commentPerm) {
			t.Fatalf("approval card missing Permitted comments:\n%s", card)
		}
		if strings.Contains(card, "Silenced checks") {
			t.Fatalf("approval card must not list comment permission under Silenced checks:\n%s", card)
		}
	})

	t.Run("comment permission does not permit a silencing comment in the same file", func(t *testing.T) {
		files := func(steps string) map[string]any {
			return map[string]any{"files": []any{
				map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intentWith("This change adds comments in features/steps/is-even__steps.js: docs.")},
				map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
				map[string]any{"path": "features/steps/is-even__steps.js", "content": steps},
			}}
		}
		f := newShpFx(t,
			shpSubmit("c1", files("// eslint-disable-next-line no-undef\n"+shpSteps)),
			shpSubmit("c2", files(shpSteps)),
		)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Add a @doc to parse/1 in lib/a.ex.")
		if err != nil || exit != 0 {
			t.Fatalf("shape: exit=%d err=%v", exit, err)
		}
		got := shpOutputs(f.Prov.requests()[1])["c1"]
		if !strings.Contains(got, "added eslint silence for rule no-undef") {
			t.Fatalf("round 1 feedback = %q, want the silence refused", got)
		}
	})

	t.Run("request comment permission missing from intent.md is refused until carried", func(t *testing.T) {
		f := newShpFx(t,
			shpSubmit("c1", map[string]any{"files": []any{
				map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intentWith("")},
				map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
				map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
			}}),
			shpSubmit("c2", map[string]any{"files": []any{
				map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intentWith(commentPerm)},
				map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
				map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
			}}),
		)
		silencingSetPassingReport(t, f, shpFeature)
		exit, err := f.shape("Add a @doc to parse/1 in lib/a.ex.\n" + commentPerm + "\n")
		if err != nil || exit != 0 {
			t.Fatalf("shape carrying request comment permission: exit=%d err=%v", exit, err)
		}
		got := shpOutputs(f.Prov.requests()[1])["c1"]
		if !strings.Contains(got, "Permission line from the request is missing from intent.md: "+commentPerm) {
			t.Fatalf("round 1 feedback = %q, want missing request permission", got)
		}
	})

	t.Run("malformed comment permission in request is refused on request-intent and model paths", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			request string
			want    string
		}{
			{"wildcard path", "Add docs.\nThis change adds comments in lib/*.ex: all.\n", "exact repository-relative file path"},
			{"missing in", "Add docs.\nThis change adds comments lib/a.ex: docs.\n", "This change adds comments in PATH: REASON."},
		} {
			t.Run(tc.name, func(t *testing.T) {
				f := newShpFx(t)
				optInRequestIntent(f, "1")
				exit, err := f.shape(tc.request)
				e := approveWantError(t, err, "request", "needs_rewrite", "", 1)
				if exit != e.Exit {
					t.Fatalf("request-intent shape: exit=%d err=%v", exit, err)
				}
				rendered := e.Render()
				if !strings.Contains(rendered, "malformed comment permission") || !strings.Contains(rendered, tc.want) {
					t.Fatalf("rendered = %q, want malformed comment permission and %q", rendered, tc.want)
				}
			})
		}
	})

	t.Run("malformed comment permission in request-intent intent.md is refused at approve", func(t *testing.T) {
		f := newShpFx(t)
		optInRequestIntent(f, "1")
		exit, err := f.shape("Add a @doc to parse/1 in lib/a.ex.\n" + commentPerm + "\n")
		if exit != 0 || err != nil {
			t.Fatalf("request-intent shape: exit=%d err=%v", exit, err)
		}
		p := filepath.Join(f.Root, ".kogen/intents/is-even/intent.md")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		bad := strings.Replace(string(b), commentPerm, "This change adds comments in lib/*.ex: all.", 1)
		if err := os.WriteFile(p, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		f.newSession()
		exit, err = Approve(context.Background(), f.S, ApproveInput{
			Project: f.Root,
			Slug:    shpSlug,
			Tools:   fixtureTools(f.S),
		})
		e := approveWantError(t, err, "intent", "silencing", "", 1)
		if exit != e.Exit || !strings.Contains(e.Render(), "malformed comment permission") {
			t.Fatalf("Approve malformed request-intent: exit=%d err=%v rendered=%q", exit, err, e.Render())
		}
	})

	t.Run("valid comment permission in request-intent shows on approval card", func(t *testing.T) {
		f := newShpFx(t)
		optInRequestIntent(f, "1")
		exit, err := f.shape("Add a @doc to parse/1 in lib/a.ex.\n" + commentPerm + "\n")
		if exit != 0 || err != nil {
			t.Fatalf("request-intent shape: exit=%d err=%v", exit, err)
		}
		f.newSession()
		exit, err = Approve(context.Background(), f.S, ApproveInput{
			Project: f.Root,
			Slug:    shpSlug,
			Tools:   fixtureTools(f.S),
		})
		if exit != 5 || err != nil {
			t.Fatalf("Approve card: exit=%d err=%v", exit, err)
		}
		card := f.Stdout.String()
		if !strings.Contains(card, "Permitted comments\n  - "+commentPerm) {
			t.Fatalf("approval card missing Permitted comments:\n%s", card)
		}
	})
}
