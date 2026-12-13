package intentscore

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestScore(t *testing.T) {
	tests := []struct {
		name, extra, step string
		rules             []string
	}{
		{"file ordering", "## Forbidden\n- `go vet ./...`\n## Assumptions\n- Bad. Two.\n## Follow-ups\nbad line\n## Other\nPlease report duration.\n", "Then works", []string{"assumption", "follow-up", "forbidden-check", "timing", "unobservable-step", "vague-word"}},
		{"valid", "", "Then output is 0", nil},
		{"scope", "## Scope\n- networking\n## Out of scope\n- networking\n", "Then output is 0", []string{"scope-overlap"}},
		{"path", "## Scope\n- src/missing.go\n", "Then output is 0", []string{"scope-path"}},
		{"followup non-list", "## Follow-ups\nsomeone should look\n", "Then output is 0", []string{"follow-up"}},
		{"outside checkout", "See `../outside.go`.\n", "Then output is 0", []string{"missing-path"}},
		{"not a path extension", "See `file.go.bak`.\n", "Then output is 0", nil},
		{"followup", "## Follow-ups\n- someone should look\n", "Then output is 0", []string{"follow-up"}},
		{"assumption", "## Assumptions\n- One. Two.\n", "Then output is 0", []string{"assumption"}},
		{"one sentence no punctuation", "## Assumptions\n- One sentence\n", "Then output is 0", []string{"assumption"}},
		{"sentence question", "## Assumptions\n- One sentence?\n", "Then output is 0", nil},
		{"followup valid", "## Follow-ups\n- repo-2: later\n", "Then output is 0", nil},
		{"created path", "## To create\n- `src/new.go`\n## Other\nSee `src/new.go`.\n", "Then output is 0", nil},
		{"existing path", "See `README.md`.\n", "Then output is 0", nil},
		{"forbidden name", "## Forbidden\n- `vet`\n", "Then output is 0", []string{"forbidden-check"}},
		{"continuation", "", "Then output is 0\n    And it works\n    But it ends", []string{"unobservable-step", "vague-word", "unobservable-step"}},
		{"sentence valid", "## Assumptions\n- One sentence!\n", "Then output is 0", nil},
		{"step", "", "Then done", []string{"unobservable-step"}},
		{"vague", "", "Then output is good 0", []string{"vague-word"}},
		{"timing", "Please report duration.\n", "Then output is 0", []string{"timing"}},
		{"negation", "Do not report duration.\n", "Then output is 0", nil},
		{"missing", "See `src/missing.go`.\n", "Then output is 0", []string{"missing-path"}},
		{"forbidden", "## Forbidden\n- `go vet ./...`\n", "Then output is 0", []string{"forbidden-check"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, ".kogen", "intents", "demo")
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{filepath.Join(root, "README.md"): "present", filepath.Join(root, ".kogen", "project.yaml"): "version: 1\ncommands:\n  checks:\n    - name: vet\n      run: 'go vet ./...'\n", filepath.Join(dir, "intent.md"): "## Requirements\n- R1: Print output.\n" + tt.extra, filepath.Join(dir, "acceptance.feature"): "Feature: Demo\n  @R1\n  Scenario: Test\n    " + tt.step + "\n"}
			for p, s := range files {
				if err := os.WriteFile(p, []byte(s), 0644); err != nil {
					t.Fatal(err)
				}
			}
			misses, err := Score(root, "demo", "", "")
			if err != nil {
				t.Fatal(err)
			}
			var rules []string
			for _, m := range misses {
				rules = append(rules, m.Rule)
			}
			if strings.Join(rules, ",") != strings.Join(tt.rules, ",") {
				t.Fatalf("got %+v, want %v", misses, tt.rules)
			}
		})
	}
}

func TestScoreLiteralScope(t *testing.T) {
	tests := []struct {
		name, intent string
		want         []Miss
	}{
		{"whole", "## Requirements\n- R1: Keep the UI.\n## Out of scope\n- ui\n", []Miss{{"out-of-scope-requirement", `requirement "R1" mentions "ui"`}}},
		{"inside words", "## Requirements\n- R1: Require a build_ui and éui.\n## Out of scope\n- ui\n", []Miss{}},
		{"literal", "## Requirements\n- R1: Use C++.\n## Out of scope\n- c++\n", []Miss{{"out-of-scope-requirement", `requirement "R1" mentions "c++"`}}},
		{"literal longer", "## Requirements\n- R1: Use abc++.\n## Out of scope\n- c++\n", []Miss{}},
		{"normalized", "## Requirements\n- R1: Use the   new API.\n## Out of scope\n- New   API: public routes\n", []Miss{{"out-of-scope-requirement", `requirement "R1" mentions "new api"`}}},
		{"ordering", "## Requirements\n- R1: Keep the UI and API.\n- R2: Use the API.\n## Scope\n- router.ex\n## Out of scope\n- ui\n- api\n", []Miss{{"out-of-scope-requirement", `requirement "R1" mentions "ui"`}, {"out-of-scope-requirement", `requirement "R1" mentions "api"`}, {"out-of-scope-requirement", `requirement "R2" mentions "api"`}, {"scope-path", `scope item "router.ex" names a path`}}},
		{"extensions", "## Requirements\n- R1: Print output.\n## Scope\n- router.ex\n- runner.exs\n- rank.rs\n- install.sh\n- context.py\n- client.ts\n- app.TS\n- example.extended\n- docs.example\n## Out of scope\n- router.ex\n", []Miss{{"scope-path", `scope item "router.ex" names a path`}, {"scope-path", `scope item "runner.exs" names a path`}, {"scope-path", `scope item "rank.rs" names a path`}, {"scope-path", `scope item "install.sh" names a path`}, {"scope-path", `scope item "context.py" names a path`}, {"scope-path", `scope item "client.ts" names a path`}, {"scope-path", `scope item "app.TS" names a path`}, {"scope-path", `scope item "router.ex" names a path`}, {"scope-overlap", `area "router.ex" is both in and out of scope`}}},
		{"extension continuation", "## Requirements\n- R1: Print output.\n## Scope\n- example.exé\n- example.ex١\n", []Miss{}},
		{"empty area", "## Requirements\n- R1: Print output.\n## Out of scope\n- : qualifier\n", []Miss{}},
		{"unicode digit boundary", "## Requirements\n- R1: Use ١ui and ui٢.\n## Out of scope\n- ui\n", []Miss{}},
		{"backtick", "## Requirements\n- R1: Print output.\n## Other\nSee `missing.go` and `router.ex`.\n", []Miss{{"missing-path", `path "missing.go" does not exist`}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			dir := filepath.Join(root, ".kogen", "intents", "demo")
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{filepath.Join(root, ".kogen", "project.yaml"): "version: 1\ncommands:\n  checks:\n    - name: vet\n      run: 'go vet ./...'\n", filepath.Join(dir, "intent.md"): tc.intent, filepath.Join(dir, "acceptance.feature"): "Feature: Demo\n  @R1 @R2\n  Scenario: Test\n    Then output is 0\n"}
			for p, s := range files {
				if err := os.WriteFile(p, []byte(s), 0644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := Score(root, "demo", "", "")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("misses: %+v; expected: %+v", got, tc.want)
			}
		})
	}
}
