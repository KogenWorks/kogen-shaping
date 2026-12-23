package shape

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeHistoryFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestProtectedHistoricalFiles(t *testing.T) {
	t.Run("single intent repo has no historical files", func(t *testing.T) {
		root := t.TempDir()
		writeHistoryFile(t, root, ".kogen/intents/cur/intent.md", "# Cur\n\nSlug: cur\nModel: not applicable — test\nAcceptance:\n- .kogen/intents/cur/acceptance.feature\n")
		got, err := protectedHistoricalFiles(root, "cur")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("got %v, want empty", got)
		}
	})

	t.Run("discovers other intent files and acceptance step files", func(t *testing.T) {
		root := t.TempDir()
		writeHistoryFile(t, root, ".kogen/intents/cur/intent.md", "# Cur\n\nSlug: cur\nModel: not applicable — test\nAcceptance:\n- .kogen/intents/cur/acceptance.feature\n")
		writeHistoryFile(t, root, ".kogen/intents/old/intent.md", "# Old\n\nSlug: old\nModel: not applicable — test\nAcceptance:\n- .kogen/intents/old/acceptance.feature\n- features/steps/old__steps.js\n\nOld.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Old: test (scenario)\n\n## Feasibility\n- none\n")
		writeHistoryFile(t, root, ".kogen/intents/old/acceptance.feature", "Feature: Old\n  Scenario: One\n    Then old: runs\n")
		writeHistoryFile(t, root, "features/steps/old__steps.js", "// old steps\n")

		got, err := protectedHistoricalFiles(root, "cur")
		if err != nil {
			t.Fatal(err)
		}
		want := []string{
			".kogen/intents/old/acceptance.feature",
			".kogen/intents/old/intent.md",
			"features/steps/old__steps.js",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})
}

func TestStandaloneRetirementPaths(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "standalone sentences",
			text: "Intro.\nThis change retires .kogen/intents/old/acceptance.feature.\n  This change retires features/steps/old__steps.js.\n",
			want: []string{".kogen/intents/old/acceptance.feature", "features/steps/old__steps.js"},
		},
		{
			name: "non-standalone mention ignored",
			text: "Please note: This change retires .kogen/intents/old/acceptance.feature.\nDelete .kogen/intents/old/intent.md.\n",
			want: nil,
		},
		{
			name: "indented four spaces or a character outside Build's path alphabet ignored",
			text: "    This change retires a/b.js.\nThis change retires a/b c.js.\nThis change retires ./a/b.js.\n",
			want: nil,
		},
		{
			name: "deduplicates repeated path",
			text: "This change retires a/b.js.\nThis change retires a/b.js.\n",
			want: []string{"a/b.js"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := standaloneRetirementPaths(tc.text)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestProtectedHistoryProblems(t *testing.T) {
	root := t.TempDir()
	writeHistoryFile(t, root, ".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n")
	writeHistoryFile(t, root, ".kogen/intents/old-context/intent.md",
		"# Old\n\nSlug: old-context\nModel: not applicable — test\nAcceptance:\n- .kogen/intents/old-context/acceptance.feature\n- features/steps/old-context__steps.js\n\nOld.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Old: test (scenario)\n\n## Feasibility\n- none\n")
	writeHistoryFile(t, root, ".kogen/intents/old-context/acceptance.feature",
		"Feature: Old\n  Scenario: One\n    Then old-context: runs\n")
	writeHistoryFile(t, root, "features/steps/old-context__steps.js", "// old\n")

	writeHistoryFile(t, root, ".kogen/intents/mixed-canon/intent.md",
		"# Mixed\n\nSlug: mixed-canon\nModel: not applicable — test\nAcceptance:\n- .kogen/intents/mixed-canon/acceptance.feature\n- features/steps/mixed-canon__steps.js\n\nMixed.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Mixed: test (scenario)\n\n## Feasibility\n- none\n")
	writeHistoryFile(t, root, ".kogen/intents/mixed-canon/acceptance.feature",
		"Feature: Mixed\n  Scenario: Obsolete Merge\n    Then mixed: merge\n  Scenario: Retained Status\n    Then mixed: status\n")
	writeHistoryFile(t, root, "features/steps/mixed-canon__steps.js", "// mixed\n")

	writeHistoryFile(t, root, ".kogen/intents/setup-merge/intent.md",
		"# Setup\n\nSlug: setup-merge\nModel: not applicable — test\nAcceptance:\n- features/steps/setup-merge__steps.js\n\nSetup.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Setup: test (scenario)\n\n## Feasibility\n- none\n")
	writeHistoryFile(t, root, "features/steps/setup-merge__steps.js", "// setup\n")

	writeHistoryFile(t, root, ".kogen/intents/find-things/intent.md",
		"# Find things\n\nSlug: find-things\nModel: not applicable — test\nAcceptance:\n- .kogen/intents/find-things/acceptance.feature\n- features/steps/find-things__steps.js\n\nFind homeSearchBtn and onlyInIntentMD.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Find: test (scenario)\n\n## Feasibility\n- none\n")
	writeHistoryFile(t, root, ".kogen/intents/find-things/acceptance.feature",
		"@tagOnlyId\n"+
			"Feature: Find things titleOnlyId\n"+
			"  Feature description featureDescOnlyId.\n"+
			"  # commentOnlyId\n"+
			"  Background: bgTitleOnlyId\n"+
			"    Background description bgDescOnlyId.\n"+
			"    Given find-things: background ready\n"+
			"  Rule: ruleTitleOnlyId\n"+
			"    Rule description ruleDescOnlyId.\n"+
			"    Scenario: Open search scenarioTitleOnlyId\n"+
			"      Scenario description scenarioDescOnlyId.\n"+
			"      # scenarioCommentOnlyId\n"+
			"      Then find-things: \"homeSearchBtn\" is shown\n"+
			"      And find-things: statuses are shown\n"+
			"        | status |\n"+
			"        | tableRowId |\n"+
			"      And find-things: body is shown\n"+
			"        \"\"\"\n"+
			"        docStringId\n"+
			"        \"\"\"\n"+
			"    Scenario Outline: Outline search\n"+
			"      Then find-things: \"<item>\" is shown\n"+
			"      Examples: examplesTitleOnlyId\n"+
			"        Examples description examplesDescOnlyId.\n"+
			"        | item |\n"+
			"        | examplesRowId |\n")
	writeHistoryFile(t, root, ".kogen/intents/find-things/controls.json",
		`{"correct":{"files":{"home.txt":"onlyInControls\n"}}}`)
	writeHistoryFile(t, root, "features/steps/find-things__steps.js",
		"// references stepSearchBtn\n"+
			"// longer longerSearchBtnLarge\n"+
			"// unicode caféSearchBtn\n"+
			"return fail(\"Search text field not found\")\n"+
			"app.fields[\"Double Quoted\"].tap()\n"+
			"app.fields['Single Quoted'].tap()\n"+
			"app.fields[`Backquote Quoted`].tap()\n"+
			"app.fields[/Slash Quoted/].tap()\n"+
			"app.fields['Mismatched Quote\"].tap()\n"+
			"return fail(\"nonSpaceInMsg field not found\")\n")

	removalIntent := func(id, extra string) string {
		return extra + "```kogen-design-reference\n" +
			`[{"file":"a.png","sha256":"0","governs":"g","capture":"a.png","shows":[],"removes":[{"part":"Search","words":"w","identifiers":["` + id + `"]}]}]` +
			"\n```\n"
	}

	replacement := func(path, after string) map[string][]byte {
		before, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		rows := []replacementRow{{path, base64.StdEncoding.EncodeToString(before), base64.StdEncoding.EncodeToString([]byte(after))}}
		b, err := json.Marshal(rows)
		if err != nil {
			t.Fatal(err)
		}
		return map[string][]byte{protectedChangesPath("cur"): b}
	}

	cases := []struct {
		name     string
		intent   string
		overlay  map[string][]byte
		wantSub  string
		wantSubs []string
		wantNone bool
	}{
		{
			name:    "undeclared deletion is a problem",
			intent:  "Delete .kogen/intents/old-context/acceptance.feature and features/steps/old-context__steps.js.",
			wantSub: "This change retires .kogen/intents/old-context/acceptance.feature.",
		},
		{
			name:    "undeclared edit is a problem",
			intent:  "Edit features/steps/setup-merge__steps.js to remove Merge.",
			wantSub: "submit its complete new content as a file at that path",
		},
		{
			name:   "undeclared unchanged mention is refused with no-change option and existing ways out",
			intent: "features/steps/setup-merge__steps.js stays as it is.",
			wantSubs: []string{
				"features/steps/setup-merge__steps.js belongs to an earlier Intent and is named without a declaration",
				"to change it, submit its complete new content as a file at that path",
				`to delete it whole, add the standalone sentence "This change retires features/steps/setup-merge__steps.js."`,
				"if the text only cites it, name the Intent instead of the file",
				"if it needs no change, leave its path out of the Intent text, also out of sentences that say it stays as it is",
			},
		},
		{
			name:     "omitting unchanged earlier file path is not refused",
			intent:   "Move the other step files to the shared helper.",
			wantNone: true,
		},
		{
			name:     "whole retirement accepted",
			intent:   "This change retires .kogen/intents/old-context/intent.md.\nThis change retires .kogen/intents/old-context/acceptance.feature.\nThis change retires features/steps/old-context__steps.js.\n",
			wantNone: true,
		},
		{
			name:     "retirement of a multi-scenario file accepted",
			intent:   "This change retires .kogen/intents/mixed-canon/acceptance.feature.\nThis change retires features/steps/mixed-canon__steps.js.\n",
			wantNone: true,
		},
		{
			name:     "declared replacement accepted",
			intent:   "Edit features/steps/setup-merge__steps.js to remove Merge.",
			overlay:  replacement("features/steps/setup-merge__steps.js", "// setup without merge\n"),
			wantNone: true,
		},
		{
			name:    "replaced and retired is a problem",
			intent:  "This change retires features/steps/setup-merge__steps.js.\n",
			overlay: replacement("features/steps/setup-merge__steps.js", "// setup without merge\n"),
			wantSub: "both replaced in",
		},
		{
			name:    "retiring a file of an Intent with a replaced file is a problem",
			intent:  "This change retires .kogen/intents/old-context/acceptance.feature.\n",
			overlay: replacement("features/steps/old-context__steps.js", "// old without obsolete\n"),
			wantSub: "replace this file's content instead of retiring it",
		},
		{
			name:     "retiring a file of another Intent than the replaced one is accepted",
			intent:   "This change retires .kogen/intents/old-context/acceptance.feature.\n",
			overlay:  replacement("features/steps/setup-merge__steps.js", "// setup without merge\n"),
			wantNone: true,
		},
		{
			name:    "replacement against changed bytes is a problem",
			intent:  "Add a normal feature.",
			overlay: map[string][]byte{protectedChangesPath("cur"): []byte(`[{"path":"features/steps/setup-merge__steps.js","before":"eA==","after":"eQ=="}]`)},
			wantSub: "before bytes do not match the original file",
		},
		{
			name:     "evidence citation ignored",
			intent:   "## Decisions\n- Leave it alone. (evidence: features/steps/setup-merge__steps.js) (source: request)\n",
			wantNone: true,
		},
		{
			name:     "citation in the tests section ignored",
			intent:   "## Tests\n- Still passes: features/steps/setup-merge__steps.js (existing)\n",
			wantNone: true,
		},
		{
			name:     "longer path is not the earlier file",
			intent:   "Write features/steps/setup-merge__steps.json.",
			wantNone: true,
		},
		{
			name:     "ordinary prose unaffected",
			intent:   "Add calc.is_even(n) returning true for even integers.",
			wantNone: true,
		},
		{
			name:   "removed identifier in undeclared earlier acceptance feature is refused",
			intent: removalIntent("homeSearchBtn", ""),
			wantSubs: []string{
				`.kogen/intents/find-things/acceptance.feature names the removed screen part "homeSearchBtn" at line 13 in scenario "Open search scenarioTitleOnlyId"`,
				"submit its complete new content as a file at that path in protected-changes.json",
				`add the standalone sentence "This change retires .kogen/intents/find-things/acceptance.feature."`,
				"list it as an accepted difference instead of a removal",
			},
		},
		{
			name:   "removed identifier in undeclared earlier step file is refused",
			intent: removalIntent("stepSearchBtn", ""),
			wantSubs: []string{
				`features/steps/find-things__steps.js names the removed screen part "stepSearchBtn" at line 1,`,
				"submit its complete new content as a file at that path in protected-changes.json",
				`add the standalone sentence "This change retires features/steps/find-things__steps.js."`,
				"list it as an accepted difference instead of a removal",
			},
		},
		{
			name:     "removed identifier in replaced earlier acceptance feature passes even when kept",
			intent:   removalIntent("homeSearchBtn", ""),
			overlay:  replacement(".kogen/intents/find-things/acceptance.feature", "Feature: Find things\n  Scenario: Open search\n    Then find-things: \"homeSearchBtn\" is absent\n"),
			wantNone: true,
		},
		{
			name:     "removed identifier in retired earlier acceptance feature passes",
			intent:   removalIntent("homeSearchBtn", "This change retires .kogen/intents/find-things/acceptance.feature.\n"),
			wantNone: true,
		},
		{
			name:     "longer identifier does not match removed identifier",
			intent:   removalIntent("longerSearchBtn", ""),
			wantNone: true,
		},
		{
			name:     "unicode letter before identifier does not match removed identifier",
			intent:   removalIntent("SearchBtn", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in earlier controls.json is ignored",
			intent:   removalIntent("onlyInControls", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in earlier intent.md is ignored",
			intent:   removalIntent("onlyInIntentMD", ""),
			wantNone: true,
		},
		{
			name: "empty removes array triggers no earlier file refusal",
			intent: "```kogen-design-reference\n" +
				`[{"file":"a.png","sha256":"0","governs":"g","capture":"a.png","shows":[],"removes":[]}]` +
				"\n```\n",
			wantNone: true,
		},
		{
			name:     "removed identifier only in feature title is ignored",
			intent:   removalIntent("titleOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in feature description is ignored",
			intent:   removalIntent("featureDescOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in feature tag is ignored",
			intent:   removalIntent("tagOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in feature comment is ignored",
			intent:   removalIntent("commentOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in background header or description is ignored",
			intent:   removalIntent("bgTitleOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in background description is ignored",
			intent:   removalIntent("bgDescOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in rule header or description is ignored",
			intent:   removalIntent("ruleTitleOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in rule description is ignored",
			intent:   removalIntent("ruleDescOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in scenario name is ignored",
			intent:   removalIntent("scenarioTitleOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in scenario description is ignored",
			intent:   removalIntent("scenarioDescOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in scenario comment is ignored",
			intent:   removalIntent("scenarioCommentOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in examples header is ignored",
			intent:   removalIntent("examplesTitleOnlyId", ""),
			wantNone: true,
		},
		{
			name:     "removed identifier only in examples description is ignored",
			intent:   removalIntent("examplesDescOnlyId", ""),
			wantNone: true,
		},
		{
			name:    "removed identifier in step data table row is refused with scenario name",
			intent:  removalIntent("tableRowId", ""),
			wantSub: `.kogen/intents/find-things/acceptance.feature names the removed screen part "tableRowId" at line 16 in scenario "Open search scenarioTitleOnlyId"`,
		},
		{
			name:    "removed identifier in step doc string is refused with scenario name",
			intent:  removalIntent("docStringId", ""),
			wantSub: `.kogen/intents/find-things/acceptance.feature names the removed screen part "docStringId" at line 19 in scenario "Open search scenarioTitleOnlyId"`,
		},
		{
			name:    "removed identifier in examples table row is refused with scenario name",
			intent:  removalIntent("examplesRowId", ""),
			wantSub: `.kogen/intents/find-things/acceptance.feature names the removed screen part "examplesRowId" at line 26 in scenario "Outline search"`,
		},
		{
			name:     "whitespace identifier inside longer text in step file is ignored",
			intent:   removalIntent("Search text", ""),
			wantNone: true,
		},
		{
			name:     "whitespace identifier with mismatched quotes in step file is ignored",
			intent:   removalIntent("Mismatched Quote", ""),
			wantNone: true,
		},
		{
			name:    "whitespace identifier alone in double quotes in step file is refused",
			intent:  removalIntent("Double Quoted", ""),
			wantSub: `features/steps/find-things__steps.js names the removed screen part "Double Quoted" at line 5,`,
		},
		{
			name:    "whitespace identifier alone in single quotes in step file is refused",
			intent:  removalIntent("Single Quoted", ""),
			wantSub: `features/steps/find-things__steps.js names the removed screen part "Single Quoted" at line 6,`,
		},
		{
			name:    "whitespace identifier alone in backquotes in step file is refused",
			intent:  removalIntent("Backquote Quoted", ""),
			wantSub: `features/steps/find-things__steps.js names the removed screen part "Backquote Quoted" at line 7,`,
		},
		{
			name:    "whitespace identifier alone in slashes in step file is refused",
			intent:  removalIntent("Slash Quoted", ""),
			wantSub: `features/steps/find-things__steps.js names the removed screen part "Slash Quoted" at line 8,`,
		},
		{
			name:    "non-whitespace identifier inside longer text in step file is refused",
			intent:  removalIntent("nonSpaceInMsg", ""),
			wantSub: `features/steps/find-things__steps.js names the removed screen part "nonSpaceInMsg" at line 10,`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := protectedHistoryProblems(root, "cur", tc.intent, tc.overlay)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantNone {
				if len(got) != 0 {
					t.Fatalf("got %v, want none", got)
				}
				return
			}
			joined := strings.Join(got, "\n")
			if tc.wantSub != "" && !strings.Contains(joined, tc.wantSub) {
				t.Fatalf("got %q, want substring %q", joined, tc.wantSub)
			}
			for _, sub := range tc.wantSubs {
				if !strings.Contains(joined, sub) {
					t.Fatalf("got %q, want substring %q", joined, sub)
				}
			}
		})
	}
}
