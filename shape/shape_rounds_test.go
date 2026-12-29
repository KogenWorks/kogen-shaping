package shape

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

func TestExternalRoundFilesSavedPerRound(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.useExternalShape()
	f.setReport("PASSED", 0)
	round1Files := preFiles(
		preFile(".kogen/intents/is-even/intent.md", "round 1 draft intent"),
		preFile("one.js", "round 1 one"),
		preFile("two.js", "round 1 two"),
		preFile("three.js", "round 1 three"),
	)
	round2Files := shpFiles()
	x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		result(round1Files),
		result(round2Files),
	}}
	exit, err := f.shapeWith(x, "Add calc.is_even(n).")
	if err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr.String())
	}
	if len(x.inputs) != 2 {
		t.Fatalf("got %d executor rounds, want 2", len(x.inputs))
	}
	roundsDir := filepath.Join(f.Root, ".kogen/local/shaping/is-even/shape-rounds")
	for _, tc := range []struct {
		rel  string
		want string
	}{
		{"1/.kogen/intents/is-even/intent.md", "round 1 draft intent"},
		{"1/one.js", "round 1 one"},
		{"1/two.js", "round 1 two"},
		{"1/three.js", "round 1 three"},
		{"2/.kogen/intents/is-even/intent.md", shpScopedIntentMD},
		{"2/.kogen/intents/is-even/acceptance.feature", shpFeature},
		{"2/features/steps/is-even__steps.js", shpSteps},
	} {
		t.Run(tc.rel, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(roundsDir, filepath.FromSlash(tc.rel)))
			if err != nil {
				t.Fatalf("read %s: %v", tc.rel, err)
			}
			if got := string(b); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(f.Root, ".kogen/intents/is-even/shape-rounds")); err == nil {
		t.Fatalf("shape-rounds directory appeared in published intent folder")
	}
}

func TestSaveRoundFilesSkipsInvalidPathsAndNonFiles(t *testing.T) {
	parallel(t)
	cases := []struct {
		name      string
		args      map[string]any
		wantFiles []string
		wantEmpty bool
	}{
		{
			name:      "no files key",
			args:      map[string]any{"questions": []any{"why?"}},
			wantEmpty: true,
		},
		{
			name: "skips traversal and absolute paths",
			args: preFiles(
				preFile("../escape.txt", "bad"),
				preFile("/abs.txt", "bad"),
				preFile("good/sub.txt", "ok"),
			),
			wantFiles: []string{"good/sub.txt"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			sh := &shaping{stateDir: dir}
			if err := sh.saveRoundFiles(1, tc.args); err != nil {
				t.Fatalf("saveRoundFiles: %v", err)
			}
			roundDir := filepath.Join(dir, "shape-rounds", "1")
			if tc.wantEmpty {
				if _, err := os.Stat(roundDir); !os.IsNotExist(err) {
					t.Fatalf("got stat err %v, want not exist", err)
				}
				return
			}
			for _, rel := range tc.wantFiles {
				b, err := os.ReadFile(filepath.Join(roundDir, filepath.FromSlash(rel)))
				if err != nil {
					t.Fatalf("read %s: %v", rel, err)
				}
				if got := string(b); got != "ok" {
					t.Fatalf("got %q, want %q", got, "ok")
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "shape-rounds", "escape.txt")); !os.IsNotExist(err) {
				t.Fatalf("traversal path escaped round dir: %v", err)
			}
		})
	}
}
