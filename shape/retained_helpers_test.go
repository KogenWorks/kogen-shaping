package shape

import (
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func rhIntent(base string, helpers ...string) string {
	var extra strings.Builder
	for _, h := range helpers {
		extra.WriteString("\n- ")
		extra.WriteString(h)
	}
	return strings.Replace(base, "- features/steps/is-even__steps.js", "- features/steps/is-even__steps.js"+extra.String(), 1)
}

func rhPackage(intentMD string, extra ...map[string]any) map[string]any {
	pkg := shpFiles()
	list := pkg["files"].([]any)
	for _, raw := range list {
		m := raw.(map[string]any)
		if m["path"] == pfIntentPath {
			m["content"] = intentMD
		}
	}
	for _, e := range extra {
		list = append(list, e)
	}
	pkg["files"] = list
	return pkg
}

func TestRetainedProblemsScopedHelpers(t *testing.T) {
	parallel(t)
	cfg := &project.Config{Acceptance: &project.Acceptance{StepsDir: "features/steps"}}
	customCfg := &project.Config{Acceptance: &project.Acceptance{StepsDir: "test/steps"}}
	intentWith := func(paths ...string) *project.Intent {
		return &project.Intent{Acceptance: paths}
	}
	cases := []struct {
		name          string
		cfg           *project.Config
		declaredSteps []string
		intent        *project.Intent
		files         []string
		wantMissing   []string
		wantExcluded  []string
	}{
		{
			name:        "undeclared top-level helper",
			cfg:         cfg,
			intent:      intentWith(".kogen/intents/is-even/acceptance.feature", "features/steps/is-even__steps.js"),
			files:       []string{"features/steps/is-even__steps.js", "features/steps/is-even__driver/main.go"},
			wantMissing: []string{"features/steps/is-even__driver/main.go"},
		},
		{
			name:          "dropped nested non-js helper",
			cfg:           cfg,
			declaredSteps: []string{"features/steps/is-even__steps.js", "features/steps/is-even__driver/nested/fixture.json"},
			intent:        intentWith(".kogen/intents/is-even/acceptance.feature", "features/steps/is-even__steps.js"),
			files:         []string{"features/steps/is-even__steps.js", "features/steps/is-even__driver/nested/fixture.json"},
			wantMissing:   []string{"features/steps/is-even__driver/nested/fixture.json"},
		},
		{
			name:        "multiple undeclared helpers",
			cfg:         cfg,
			intent:      intentWith(".kogen/intents/is-even/acceptance.feature"),
			files:       []string{"features/steps/is-even__steps.js", "features/steps/is-even__driver/sub/data.txt"},
			wantMissing: []string{"features/steps/is-even__steps.js", "features/steps/is-even__driver/sub/data.txt"},
		},
		{
			name:         "declared helper and outside files pass",
			cfg:          cfg,
			intent:       intentWith(".kogen/intents/is-even/acceptance.feature", "features/steps/is-even__steps.js", "features/steps/is-even__driver/main.go"),
			files:        []string{".kogen/intents/is-even/fixtures/sample.json", "features/steps/is-even__steps.js", "features/steps/is-even__driver/main.go", "features/steps/other-slug__driver/main.go"},
			wantExcluded: []string{"features/steps/is-even__driver/main.go", "fixtures/sample.json", "other-slug__driver"},
		},
		{
			name:         "custom steps_dir scopes check",
			cfg:          customCfg,
			intent:       intentWith(".kogen/intents/is-even/acceptance.feature"),
			files:        []string{"test/steps/is-even__driver/a.go", "test/steps/other__driver/b.go", "features/steps/is-even__driver/c.go"},
			wantMissing:  []string{"test/steps/is-even__driver/a.go"},
			wantExcluded: []string{"other__driver", "features/steps/is-even__driver/c.go"},
		},
		{
			name:          "declaredSteps js outside scoped dir still flagged",
			cfg:           cfg,
			declaredSteps: []string{"features/steps/shared.js"},
			intent:        intentWith(".kogen/intents/is-even/acceptance.feature"),
			files:         []string{"features/steps/shared.js"},
			wantMissing:   []string{"features/steps/shared.js"},
		},
		{
			name:        "model file still flagged when omitted",
			cfg:         cfg,
			intent:      intentWith(".kogen/intents/is-even/acceptance.feature"),
			files:       []string{project.ModelPath("is-even")},
			wantMissing: []string{project.ModelPath("is-even")},
		},
		{
			name:   "nil config does not panic",
			cfg:    nil,
			intent: intentWith(".kogen/intents/is-even/acceptance.feature"),
			files:  []string{"features/steps/is-even__driver/main.go"},
		},
		{
			name:   "nil acceptance config does not panic",
			cfg:    &project.Config{},
			intent: intentWith(".kogen/intents/is-even/acceptance.feature"),
			files:  []string{"features/steps/is-even__driver/main.go"},
		},
		{
			name:   "empty files list passes",
			cfg:    cfg,
			intent: intentWith(".kogen/intents/is-even/acceptance.feature"),
			files:  nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			sh := &shaping{slug: "is-even", cfg: tc.cfg, declaredSteps: tc.declaredSteps}
			got := sh.retainedProblems(tc.intent, tc.files)
			if len(tc.wantMissing) == 0 {
				if len(got) != 0 {
					t.Fatalf("got %v, want empty", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("got %v, want single problem naming %v", got, tc.wantMissing)
			}
			for _, w := range tc.wantMissing {
				if !strings.Contains(got[0], w) {
					t.Errorf("got %q, want substring %q", got[0], w)
				}
			}
			for _, bad := range tc.wantExcluded {
				if strings.Contains(got[0], bad) {
					t.Errorf("got %q, want no %q", got[0], bad)
				}
			}
		})
	}
}

func TestCheckPackageRetainedHelpers(t *testing.T) {
	parallel(t)
	base := shpScopedIntentMD + "\n## Proof size\nRequired by test.\n"
	cases := []struct {
		name      string
		intentMD  string
		extra     []map[string]any
		wantText  string
		wantClean bool
	}{
		{
			name:     "initially undeclared scoped helper",
			intentMD: base,
			extra:    []map[string]any{pfFile("features/steps/is-even__driver/main.go", "package main")},
			wantText: "features/steps/is-even__driver/main.go",
		},
		{
			name:     "declared helper and fixture outside scoped dir",
			intentMD: rhIntent(base, "features/steps/is-even__driver/main.go"),
			extra: []map[string]any{
				pfFile("features/steps/is-even__driver/main.go", "package main"),
				pfFile(".kogen/intents/is-even/fixtures/sample.json", "{}"),
			},
			wantClean: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			pkg := rhPackage(tc.intentMD, tc.extra...)
			f := newShpFx(t, pfInspectAnd(cpCheck("c1", pkg)))
			f.shape("Add calc.is_even(n).")
			reqs := f.Prov.requests()
			if len(reqs) < 2 {
				t.Fatalf("got %d requests, want at least 2", len(reqs))
			}
			got := shpOutputs(reqs[1])["c1"]
			if tc.wantClean {
				if !strings.Contains(got, "no deterministic problem found") {
					t.Fatalf("got %q, want clean lint", got)
				}
				return
			}
			if !strings.Contains(got, "[retained]") || !strings.Contains(got, tc.wantText) {
				t.Fatalf("got %q, want [retained] with %q", got, tc.wantText)
			}
		})
	}
}

func TestShapeRetainedHelpersConversation(t *testing.T) {
	parallel(t)
	base := shpScopedIntentMD + "\n## Proof size\nRequired by test.\n"
	cases := []struct {
		name        string
		helperPath  string
		content     string
		drop        bool
		report      string
		reportCode  int
		feedbackIdx int
		callID      string
	}{
		{
			name:        "undeclared helper corrected preserves bytes",
			helperPath:  "features/steps/is-even__driver/sub/data.txt",
			content:     "preserved-helper-bytes",
			report:      "PASSED",
			reportCode:  0,
			feedbackIdx: 1,
			callID:      "c1",
		},
		{
			name:        "dropped nested non-js helper restored preserves bytes",
			helperPath:  "features/steps/is-even__driver/nested/fixture.json",
			content:     "nested-json-bytes",
			drop:        true,
			report:      "FAILED",
			reportCode:  1,
			feedbackIdx: 2,
			callID:      "c2",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			declared := rhIntent(base, tc.helperPath)
			var steps []shpStep
			if tc.drop {
				turn1 := rhPackage(declared, pfFile(tc.helperPath, tc.content))
				turn2 := map[string]any{"files": []any{pfFile(pfIntentPath, base)}}
				turn3 := map[string]any{"files": []any{pfFile(pfIntentPath, declared)}}
				steps = []shpStep{shpSubmit("c1", turn1), shpSubmit("c2", turn2), shpSubmit("c3", turn3)}
			} else {
				turn1 := rhPackage(base, pfFile(tc.helperPath, tc.content))
				turn2 := map[string]any{"files": []any{pfFile(pfIntentPath, declared)}}
				steps = []shpStep{shpSubmit("c1", turn1), shpSubmit("c2", turn2)}
			}
			f := newShpFx(t, steps...)
			f.setReport(tc.report, tc.reportCode)
			exit, err := f.shape("Add calc.is_even(n).")
			if exit != 0 || err != nil {
				t.Fatalf("got exit=%d err=%v, want exit=0 err=nil", exit, err)
			}
			var gates []string
			for _, ev := range shpNamed(f.events(), "submission_refused") {
				if g, ok := ev["gate"].(string); ok {
					gates = append(gates, g)
				}
			}
			if !slices.Contains(gates, "retained") {
				t.Fatalf("got refused gates %v, want retained", gates)
			}
			reqs := f.Prov.requests()
			if len(reqs) <= tc.feedbackIdx {
				t.Fatalf("got %d requests, want > %d", len(reqs), tc.feedbackIdx)
			}
			fb := shpOutputs(reqs[tc.feedbackIdx])[tc.callID]
			if !strings.Contains(fb, tc.helperPath) {
				t.Fatalf("got feedback %q, want %q", fb, tc.helperPath)
			}
			if got := f.read(pfIntentPath); !strings.Contains(got, "- "+tc.helperPath) {
				t.Fatalf("got intent %q, want declaration for %q", got, tc.helperPath)
			}
			if !f.exists(tc.helperPath) {
				t.Fatalf("got missing %q, want published file", tc.helperPath)
			}
			if got := f.read(tc.helperPath); got != tc.content {
				t.Fatalf("got helper content %q, want %q", got, tc.content)
			}
		})
	}
}
