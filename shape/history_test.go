package shape

import (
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

	cases := []struct {
		name     string
		intent   string
		request  string
		wantSub  string
		wantNone bool
	}{
		{
			name:    "unexpressed deletion refused",
			intent:  "Delete .kogen/intents/old-context/acceptance.feature and features/steps/old-context__steps.js.",
			request: "Remove obsolete old-context coverage.",
			wantSub: "This change retires .kogen/intents/old-context/acceptance.feature.",
		},
		{
			name:     "authorized whole deletion accepted",
			intent:   "This change retires .kogen/intents/old-context/intent.md.\nThis change retires .kogen/intents/old-context/acceptance.feature.\nThis change retires features/steps/old-context__steps.js.\n",
			request:  "Retire .kogen/intents/old-context/intent.md, .kogen/intents/old-context/acceptance.feature, and features/steps/old-context__steps.js.",
			wantNone: true,
		},
		{
			name:    "mixed coverage retirement refused when preserving",
			intent:  "This change retires .kogen/intents/mixed-canon/acceptance.feature.",
			request: "Remove Merge while preserving unrelated valid coverage in historical acceptance files.",
			wantSub: ".kogen/intents/mixed-canon/acceptance.feature",
		},
		{
			name:    "forbidden edit refused",
			intent:  "Edit features/steps/setup-merge__steps.js to remove Merge.",
			request: "Remove Merge from Setup.",
			wantSub: "features/steps/setup-merge__steps.js",
		},
		{
			name:     "evidence citation ignored",
			intent:   "## Decisions\n- Leave it alone. (evidence: features/steps/setup-merge__steps.js) (source: request)\n",
			request:  "Add a normal feature.",
			wantNone: true,
		},
		{
			name:     "ordinary prose unaffected",
			intent:   "Add calc.is_even(n) returning true for even integers.",
			request:  "Add calc.is_even(n).",
			wantNone: true,
		},
		{
			name:    "retirement refused on unrelated request",
			intent:  "This change retires .kogen/intents/old-context/acceptance.feature.\n",
			request: "Add calc.is_even(n).",
			wantSub: "does not explicitly authorize removing historical coverage",
		},
		{
			name:    "mixed step file retirement refused even when named",
			intent:  "This change retires features/steps/mixed-canon__steps.js.\n",
			request: "Remove Merge and retire features/steps/mixed-canon__steps.js while preserving unrelated valid coverage.",
			wantSub: "cannot retire mixed historical file",
		},
		{
			name:    "partial remove from historical file refused as forbidden edit",
			intent:  "Remove Merge from features/steps/setup-merge__steps.js without modifying other files.",
			request: "Remove Merge from Setup.",
			wantSub: "protected historical files cannot be edited",
		},
		{
			name:     "negated edit in prose ignored",
			intent:   "Do not edit or delete features/steps/setup-merge__steps.js.",
			request:  "Add calc.is_even(n).",
			wantNone: true,
		},
		{
			name:     "negated delete in prose ignored",
			intent:   "Never delete .kogen/intents/old-context/acceptance.feature.",
			request:  "Add calc.is_even(n).",
			wantNone: true,
		},
		{
			name:     "out of scope negation ignored",
			intent:   "Out of scope: deleting .kogen/intents/old-context/intent.md.",
			request:  "Add calc.is_even(n).",
			wantNone: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := protectedHistoryProblems(root, "cur", tc.intent, tc.request)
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
			if !strings.Contains(joined, tc.wantSub) {
				t.Fatalf("got %q, want substring %q", joined, tc.wantSub)
			}
		})
	}
}
