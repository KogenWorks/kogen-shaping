package shape

import (
	"context"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

func TestStaticPassReuseSameTree(t *testing.T) {
	parallel(t)
	zero := 0
	stored := staticCheck{
		Name:   "repo-check",
		Run:    "sh test/suite.sh",
		Status: staticPassed,
		Exit:   &zero,
		Paths:  []string{},
		WallMS: 42,
	}
	for _, tc := range []struct {
		name       string
		checkName  string
		checkRun   string
		tree       string
		round      int
		wantReused bool
	}{
		{"same name command tree", "repo-check", "sh test/suite.sh", "tree-1", 2, true},
		{"different tree", "repo-check", "sh test/suite.sh", "tree-2", 2, false},
		{"different command", "repo-check", "sh test/other.sh", "tree-1", 2, false},
		{"different name", "other-check", "sh test/suite.sh", "tree-1", 2, false},
		{"same round", "repo-check", "sh test/suite.sh", "tree-1", 1, false},
		{"empty tree", "repo-check", "sh test/suite.sh", "", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var progress []string
			g := &staticGateRunner{
				passes: map[staticPassKey]staticPass{
					{name: "repo-check", command: "sh test/suite.sh", tree: "tree-1"}: {check: stored, round: 1},
				},
				round:    tc.round,
				progress: func(l string) { progress = append(progress, l) },
			}
			run := &staticRun{
				Tree:   tc.tree,
				Checks: []staticCheck{{Name: tc.checkName, Run: tc.checkRun, Paths: []string{}}},
			}
			keys := g.reusePasses(run)
			got := run.Checks[0]
			if got.Reused != tc.wantReused {
				t.Fatalf("reused = %v, want %v", got.Reused, tc.wantReused)
			}
			if tc.wantReused {
				if got.Status != staticPassed || got.WallMS != 0 || got.BaseWallMS != 0 {
					t.Errorf("reused check = %+v", got)
				}
				if !slices.Contains(progress, "kogen: static check repo-check reused from round 1") {
					t.Errorf("progress = %q", progress)
				}
			} else if len(progress) != 0 {
				t.Errorf("unexpected progress = %q", progress)
			}
			if tc.tree == "" && keys[0].tree != "" {
				t.Errorf("empty tree produced key %+v", keys[0])
			}
		})
	}
}

// TestStaticPassReuseIdentity shapes two submissions with an arbitrary check command: an identical
// candidate tree reuses the round-one pass without running the check again; a changed candidate
// tree runs the check again.
func TestStaticPassReuseIdentity(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed bool
		reused  bool
	}{
		{"same_tree", false, true},
		{"changed_tree", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			secondFiles := shpFiles()
			if tc.changed {
				secondFiles["files"].([]any)[2] = map[string]any{
					"path":    "features/steps/is-even__steps.js",
					"content": shpSteps + "// round 2\n",
				}
			}
			f := newShpFx(t, shpSubmit("c1", shpFiles()), shpSubmit("c2", secondFiles))
			command := "sh test/suite.sh # kogen-tree-reuse-" + nonWord.ReplaceAllString(t.Name(), "-")
			var calls atomic.Int32
			fakeStaticChecks.Store(command, func(context.Context) (sys.Result, error) {
				calls.Add(1)
				stmWork()
				return sys.Result{}, nil
			})
			t.Cleanup(func() { fakeStaticChecks.Delete(command) })
			f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n    - name: repo-check\n      run: '"+command+"'\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
			f.git("add", "-A")
			f.git("commit", "-qm", "reuse fixture")
			literal := orderLiteralRefusal()
			f.Prov.route = func(req map[string]any) *shpStep {
				if literalRequest(req) {
					return &literal
				}
				return nil
			}
			_, _ = f.shape(orderCodeRequest)
			events := shpNamed(f.events(), "static_checks")
			if len(events) != 2 {
				t.Fatalf("need two static gate rounds, got %d\n%s", len(events), f.Stderr.String())
			}
			first, second := stmEntry(t, events, 1, "repo-check"), stmEntry(t, events, 2, "repo-check")
			if first["status"] != "passed" || first["reused"] != false || first["wall_ms"].(float64) <= 0 {
				t.Fatalf("round 1 entry: %v", first)
			}
			if second["status"] != "passed" || second["reused"] != tc.reused {
				t.Fatalf("round 2 entry: %v (want reused %v)", second, tc.reused)
			}
			if tc.reused {
				if second["wall_ms"].(float64) != 0 || calls.Load() != 1 || events[1]["copy_ms"].(float64) != 0 || events[1]["reused"] != true {
					t.Fatalf("round 2 did not reuse the pass: %v calls %d copy_ms %v", second, calls.Load(), events[1]["copy_ms"])
				}
				if !strings.Contains(f.Stderr.String(), "kogen: static check repo-check reused from round 1") {
					t.Fatalf("missing reuse progress:\n%s", f.Stderr.String())
				}
			} else {
				if second["wall_ms"].(float64) <= 0 || calls.Load() != 2 {
					t.Fatalf("round 2 did not run again: %v calls %d", second, calls.Load())
				}
			}
		})
	}
}
