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
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

func TestStaticCheckUnavailable(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name   string
		res    sys.Result
		reason string
	}{
		{"timeout", sys.Result{Status: 137, TimedOut: true}, "timed out after 1800 s"},
		{"exit 127", sys.Result{Status: 127, Output: "boom"}, "exit 127"},
		{"exit 126", sys.Result{Status: 126}, "exit 126"},
		{"output words with exit 0", sys.Result{Output: "/bin/sh: gofmt: command not found\n"}, ""},
		{"output words with exit 1", sys.Result{Status: 1, Output: "x\n/bin/sh: 1: golint: not found\n"}, ""},
		{"plain failure", sys.Result{Status: 1, Output: "gofmt: not found in the output of something else"}, ""},
		{"pass", sys.Result{}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reason, ok := staticUnavailableReason(tc.res)
			if reason != tc.reason || ok != (tc.reason != "") {
				t.Errorf("got (%q, %v), want (%q, %v)", reason, ok, tc.reason, tc.reason != "")
			}
		})
	}
}

func TestStaticCheckNamedPaths(t *testing.T) {
	parallel(t)
	const p = "features/steps/a.go"
	for _, tc := range []struct {
		text  string
		named bool
		loc   string
	}{
		{p, true, ""},
		{p + ":14:3: bad", true, ":14:3"},
		{p + ":14: bad", true, ":14"},
		{p + ": bad", true, ""},
		{"./" + p + ":2:1", true, ":2:1"},
		{"/tmp/x/" + p + ":9", true, ":9"},
		{"+ test -z " + p + "\n", true, ""},
		{"xfeatures/steps/a.go", false, ""},
		{"my-" + p, false, ""},
		{"1" + p, false, ""},
		{".features/steps/a.go", false, ""},
		{p + "x", false, ""},
		{p + "_test", false, ""},
		{p + "-old", false, ""},
		{p + "/more", false, ""},
		{p + ".bak", false, ""},
		{p + ". Next", true, ""},
		{p + ".", true, ""},
		{p + ":x", true, ""},
		{p + "x " + p + ":3", true, ":3"},
	} {
		named, loc := occurrence(tc.text, p)
		if named != tc.named || loc != tc.loc {
			t.Errorf("%q: got %v %q, want %v %q", tc.text, named, loc, tc.named, tc.loc)
		}
	}
	paths := []string{"z.go", "a/b.go", "m.go"}
	got := namedPaths(paths, "z.go a/b.go:3:4", "m.go")
	if !slices.Equal(got, []string{"a/b.go", "m.go", "z.go"}) {
		t.Errorf("named paths %v", got)
	}
	entries := staticEntries([]string{"a/b.go", "m.go", "z.go"}, "a/b.go: x\nz.go:7:8: y", "a/b.go:1:1\nm.go:5\nz.go:9")
	if want := []string{"a/b.go:1:1", "m.go:5", "z.go:7:8"}; !slices.Equal(entries, want) {
		t.Errorf("entries %v, want %v", entries, want)
	}
}

func TestStaticCheckFeedback(t *testing.T) {
	parallel(t)
	one, two := 1, 2
	run := &staticRun{
		Outcome: staticRefused,
		Files: []staticFile{
			{Path: ".kogen/intents/demo/intent.md"},
			{Path: "features/steps/demo__steps.js"},
		},
		Checks: []staticCheck{
			{Name: "layout", Run: `test -z "$(gofmt -l .)"`, Status: staticAttributable, Exit: &one, Paths: []string{"h/main.go"}},
			{Name: "pre", Run: "false", Status: staticPreexisting, Exit: &one, Paths: []string{"old.go"}, Output: "old.go\n"},
			{Name: "vet", Run: "go vet ./...", Status: staticAttributable, Exit: &two, Paths: []string{}, Output: "# pkg\nfailure without path"},
			{Name: "both", Run: "sh check.sh", Status: staticAttributable, BaseFails: true, Exit: &two, Paths: []string{"h/main.go:3"}, Output: "h/main.go:3: bad"},
		},
	}
	headline, problems := run.refusal()
	if !strings.HasPrefix(headline, "Static checks: the shaped files fail 3 configured static check(s); nothing was published. ") ||
		!strings.HasSuffix(headline, "Resubmitting this package unchanged is refused again.") {
		t.Errorf("headline %q", headline)
	}
	want := []string{
		`- check layout: exit 1; files: h/main.go; command: test -z "$(gofmt -l .)"`,
		"  | (no output)",
		"- check vet: exit 2; files: .kogen/intents/demo/intent.md, features/steps/demo__steps.js; command: go vet ./...",
		"  | # pkg",
		"  | failure without path",
		"- check both: exit 2; files: h/main.go:3; command: sh check.sh",
		"  This check fails without the shaped files too. Repair only what it reports in the files named here; its other failures are not yours.",
		"  | h/main.go:3: bad",
	}
	if !slices.Equal(problems, want) {
		t.Errorf("problems\n%s\nwant\n%s", strings.Join(problems, "\n"), strings.Join(want, "\n"))
	}
}

// staticFx is the approve fixture with its Intent's step file and app.txt checked by the
// commands of cfg.
func staticFx(t *testing.T, checks string) *approveFx {
	t.Helper()
	f := newApproveFx(t)
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n"+checks+"  acceptance:\n    run: sh accept.sh\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "checks")
	return f
}

func TestStaticChecksAttribution(t *testing.T) {
	parallel(t)
	const step = "features/steps/fixture_steps.js"
	f := staticFx(t, `    - name: steps
      run: '! grep -q BAD `+step+`'
    - name: stale
      run: 'if grep -q BAD app.txt; then echo "app.txt"; exit 1; fi'
    - name: located
      run: 'if [ -f `+step+` ]; then echo "`+step+`:3:5: bad"; exit 1; fi'
    - name: preexisting-names-shaped
      run: 'if [ -f `+step+` ]; then echo "`+step+`:3:5: also scanned"; fi; exit 1'
    - name: suite
      run: 'sh test/suite.sh'
    - name: absent
      run: 'exit 127'
    - name: restored
      run: 'grep -q BAD `+step+`'
`)
	f.write("test/suite.sh", "#!/bin/sh\ntest -f app.txt\n")
	if err := os.Chmod(filepath.Join(f.Root, "test/suite.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write(step, "// BAD\n")
	f.write("app.txt", "BAD\n")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	var progress []string
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(l string) { progress = append(progress, l) })
	run, err := g.run(context.Background(), head, tree, "package")
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != staticRefused || run.Head != head || run.Tree != tree || run.SHA256 != "package" {
		t.Fatalf("run %+v", run)
	}
	type got struct {
		status string
		paths  []string
		reason string
	}
	want := map[string]got{
		"steps":                    {staticAttributable, []string{}, ""},
		"stale":                    {staticPreexisting, []string{"app.txt"}, ""},
		"located":                  {staticAttributable, []string{step + ":3:5"}, ""},
		"preexisting-names-shaped": {staticAttributable, []string{step + ":3:5"}, ""},
		"suite":                    {staticPassed, []string{}, ""},
		"absent":                   {staticUnavailable, []string{}, "exit 127"},
		"restored":                 {staticPassed, []string{}, ""},
	}
	for _, c := range run.Checks {
		w := want[c.Name]
		if c.Status != w.status || !slices.Equal(c.Paths, w.paths) || c.Reason != w.reason {
			t.Errorf("check %s: got %s %v %q, want %s %v %q", c.Name, c.Status, c.Paths, c.Reason, w.status, w.paths, w.reason)
		}
		if c.Exit == nil {
			t.Errorf("check %s: exit nil", c.Name)
		}
		if c.Trace != "" {
			t.Errorf("check %s: unexpected trace %q", c.Name, c.Trace)
		}
	}
	if rel, err := filepath.Rel(f.Root, run.Dir); err != nil || !strings.HasPrefix(rel, "..") {
		t.Errorf("the copy %s is inside the checkout", run.Dir)
	}
	if _, err := os.Stat(run.Dir); !os.IsNotExist(err) {
		t.Errorf("the copy %s was not removed: %v", run.Dir, err)
	}
	var files []string
	for _, sf := range run.Files {
		files = append(files, sf.Path)
	}
	if !slices.Contains(files, step) || !slices.Contains(files, project.IntentMDPath(approveSlug)) || slices.Contains(files, "app.txt") || !slices.IsSorted(files) {
		t.Errorf("shaped files %v", files)
	}
	if want := "kogen: running static checks on the shaped files in a fresh copy: steps, stale, located, preexisting-names-shaped, suite, absent, restored"; !slices.Contains(progress, want) {
		t.Errorf("no progress line %q in %q", want, progress)
	}
	for _, line := range []string{
		"kogen: static check steps failed (exit 1) because of the shaped files: " + strings.Join(files, ", "),
		"kogen: static check stale failed (exit 1) without the shaped files too: pre-existing failure in app.txt; the shaped files are not established by this check",
		"kogen: static check located failed (exit 1) because of the shaped files: " + step + ":3:5",
		"kogen: static check preexisting-names-shaped failed (exit 1) because of the shaped files: " + step + ":3:5; it fails without the shaped files too",
		"kogen: static check suite passed",
		"kogen: static check absent unavailable: exit 127; the shaped files are not established by this check",
		"kogen: static check restored passed",
	} {
		if !slices.Contains(progress, line) {
			t.Errorf("no progress line %q in %q", line, progress)
		}
	}
	if f.read(step) != "// BAD\n" || f.read("app.txt") != "BAD\n" {
		t.Error("the checkout changed")
	}
}

// A run without the shaped files that timed out or exited 126 or 127 is not compared. Not
// parallel: it replaces staticRunCommand.
func TestStaticChecksBaseRunNotCompared(t *testing.T) {
	const step = "features/steps/fixture_steps.js"
	for _, tc := range []struct {
		name   string
		base   sys.Result
		status string
	}{
		{"fails", sys.Result{Status: 1}, staticAttributable},
		{"timed out", sys.Result{Status: 137, TimedOut: true}, staticPreexisting},
		{"exit 126", sys.Result{Status: 126}, staticPreexisting},
		{"exit 127", sys.Result{Status: 127}, staticPreexisting},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := staticFx(t, "    - name: repo\n      run: 'false'\n")
			f.write(step, "// shaped\n")
			cfg, err := project.LoadConfig(f.Root)
			if err != nil {
				t.Fatal(err)
			}
			real := staticRunCommand
			t.Cleanup(func() { staticRunCommand = real })
			staticRunCommand = func(_ context.Context, _ *sys.Session, _, dir string, _ sys.Options) (sys.Result, error) {
				if _, err := os.Stat(filepath.Join(dir, step)); err != nil {
					return tc.base, nil
				}
				return sys.Result{Status: 1, Output: step + ":3:5: bad\n"}, nil
			}
			s, _, _ := f.session()
			head := f.Repo.Head()
			tree, err := f.Repo.Tree(head, nil)
			if err != nil {
				t.Fatal(err)
			}
			g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
			run, err := g.run(context.Background(), head, tree, "package")
			if err != nil {
				t.Fatal(err)
			}
			if got := run.Checks[0].Status; got != tc.status {
				t.Errorf("got %s, want %s", got, tc.status)
			}
		})
	}
}

// A check that deletes a shaped file in the copy and fails is judged, and the file is written
// back for the next check.
func TestStaticChecksShapedFileDeletedByCheck(t *testing.T) {
	parallel(t)
	const step = "features/steps/fixture_steps.js"
	f := staticFx(t, "    - name: clean\n      run: 'rm -f "+step+"; exit 1'\n    - name: present\n      run: 'test -f "+step+"'\n")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
	run, err := g.run(context.Background(), head, tree, "package")
	if err != nil {
		t.Fatal(err)
	}
	if run.Checks[0].Status != staticPreexisting || run.Checks[1].Status != staticPassed || run.Outcome != staticUnknown {
		t.Fatalf("run %+v", run)
	}
}

func TestStaticChecksNoneApply(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	var progress []string
	g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(l string) { progress = append(progress, l) })
	run, err := g.run(context.Background(), "h", "t", "p")
	if err != nil || run.Outcome != staticNone || run.Dir != "" || progress[0] != "kogen: no configured static check applies to the shaped files" {
		t.Fatalf("run %+v, err %v, progress %q", run, err, progress)
	}
}

// The base run of a package that replaces an earlier Intent's file and adds one sees the repository as it
// was before the package, so a failure of the added file is the package's, and the copy holds the
// package's files again afterwards.
func TestStaticBaseRunKeepsReplacedFiles(t *testing.T) {
	parallel(t)
	const replaced, added = "helper.sh", "features/steps/fixture_steps.js"
	// Each run of the first check records the helper's content, whether it is executable and
	// whether the added file is there; the second check records the same after the base run.
	const see = `echo "$(cat helper.sh) $(test -x helper.sh && echo executable) $(test -f ` + added + ` && echo added)" >>`
	log := filepath.Join(t.TempDir(), "seen")
	f := staticFx(t, "    - name: helper\n      run: '"+see+" "+log+"; test -f "+replaced+" || exit 2; if grep -q BAD "+added+"; then echo "+added+"; exit 2; fi'\n"+
		"    - name: after\n      run: '"+see+" "+log+"'\n")
	f.write(replaced, "original\n")
	// An earlier Intent owns the helper, so the package may replace it.
	f.write(project.IntentMDPath("old"), "# Old\n\nSlug: old\nAcceptance:\n- "+project.FeaturePath("old")+"\n- "+replaced+"\n")
	f.write(project.FeaturePath("old"), "Feature: Old\n  Scenario: Old\n    Then old\n")
	if err := os.Chmod(filepath.Join(f.Root, replaced), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git("add", "-A")
	f.git("commit", "-qm", "earlier Intent and helper")
	f.write(added, "// BAD\n")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
	run, err := g.run(context.Background(), head, tree, "package")
	if err != nil {
		t.Fatal(err)
	}
	if c := run.Checks[0]; c.Status != staticAttributable || !slices.Equal(c.Paths, []string{added}) {
		t.Errorf("got %s %v, want %s [%s]", c.Status, c.Paths, staticAttributable, added)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "original executable added\n" +
		"original executable \n" +
		"original executable added\n"
	if string(b) != want {
		t.Errorf("the checks saw\n%s\nwant\n%s", b, want)
	}
	if got := f.read(replaced); got != "original\n" {
		t.Errorf("the checkout holds %q, want %q", got, "original\n")
	}
}

// TestStaticBaseRunReused: the base run of a failing check is computed once per check name,
// command and base tree, and a later gate runner (the next round, or Approve) reuses it.
func TestStaticBaseRunReused(t *testing.T) {
	parallel(t)
	f := staticFx(t, `    - name: stale
      run: '! grep -q BAD app.txt'
`)
	f.write("app.txt", "BAD\n")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	round := func(cfg *project.Config) (*staticRun, string) {
		var progress []string
		g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(l string) { progress = append(progress, l) })
		run, err := g.run(context.Background(), head, tree, "package")
		if err != nil {
			t.Fatal(err)
		}
		return run, strings.Join(progress, "\n")
	}
	const mark = "without the shaped files too (base result reused): pre-existing failure"
	first, out := round(cfg)
	if first.Checks[0].Status != staticPreexisting || strings.Contains(out, "reused") {
		t.Fatalf("round 1: %s\n%s", first.Checks[0].Status, out)
	}
	second, out := round(cfg)
	if second.Checks[0].Status != staticPreexisting || !strings.Contains(out, mark) {
		t.Fatalf("round 2: %s\n%s", second.Checks[0].Status, out)
	}
	renamed := &project.Config{Checks: []project.Check{{Name: "renamed", Run: cfg.Checks[0].Run}}}
	if _, out := round(renamed); strings.Contains(out, "reused") {
		t.Errorf("a changed name reused the base result:\n%s", out)
	}
	changed := &project.Config{Checks: []project.Check{{Name: "stale", Run: cfg.Checks[0].Run + " && true"}}}
	if _, out := round(changed); strings.Contains(out, "reused") {
		t.Errorf("a changed command reused the base result:\n%s", out)
	}
}

// TestStaticBaseTimeoutReused: a base timeout result is stored and reused across runners for the
// same check name, command and base tree, and not reused when the name or command changes.
func TestStaticBaseTimeoutReused(t *testing.T) {
	dir := t.TempDir()
	redact := verify.NewRedactor(nil, "")
	m := loadStaticBase(dir, "slug")
	m.store("slow", "cmd-a", "tree-1", sys.Result{Status: 137, TimedOut: true, Output: "hung"}, redact)

	reloaded := loadStaticBase(dir, "slug")
	got, ok := reloaded.lookup("slow", "cmd-a", "tree-1")
	if !ok || !got.TimedOut || got.Status != 137 {
		t.Fatalf("lookup same key: got (%+v, %v), want TimedOut=true Status=137", got, ok)
	}
	for _, tc := range []struct{ label, name, cmd, tree string }{
		{"different name", "other", "cmd-a", "tree-1"},
		{"different command", "slow", "cmd-b", "tree-1"},
		{"different tree", "slow", "cmd-a", "tree-2"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			if res, ok := reloaded.lookup(tc.name, tc.cmd, tc.tree); ok {
				t.Fatalf("lookup %s: got (%+v, true), want miss", tc.label, res)
			}
		})
	}
}

// TestStaticChecksRecordTimes: each check records the wall time of its run on the candidate and of
// the base run that executed in this gate run, the run records the time of the copy, a check whose
// base run did not happen records 0 for it, a later round that reuses the base result records 0
// for it, and the recorded result file carries the same fields.
func TestStaticChecksRecordTimes(t *testing.T) {
	parallel(t)
	f := staticFx(t, `    - name: slow
      run: 'sleep 0.05'
    - name: stale
      run: 'sleep 0.05; echo "stale: app.txt"; exit 1'
    - name: bad
      run: 'sleep 0.05; echo "app.txt:1:1: bad"; exit 1'
`)
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	round := func() *staticRun {
		g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
		run, err := g.run(context.Background(), head, tree, "package")
		if err != nil {
			t.Fatal(err)
		}
		return run
	}
	first := round()
	if first.CopyMS <= 0 {
		t.Errorf("copy_ms %d, want > 0", first.CopyMS)
	}
	for i, want := range []struct{ wall, base bool }{{true, false}, {true, true}, {true, true}} {
		c := first.Checks[i]
		if (c.WallMS > 0) != want.wall || (c.BaseWallMS > 0) != want.base {
			t.Errorf("round 1 check %s: wall_ms %d, base_wall_ms %d; want wall>0 %v, base>0 %v", c.Name, c.WallMS, c.BaseWallMS, want.wall, want.base)
		}
	}
	if w := first.Checks[1].WallMS; w < 50 {
		t.Errorf("stale wall_ms %d, want at least the plain run (50)", w)
	}
	second := round()
	for _, c := range second.Checks[1:3] {
		if c.WallMS <= 0 || c.BaseWallMS != 0 {
			t.Errorf("round 2 check %s: wall_ms %d, base_wall_ms %d; the reused base result has no base time", c.Name, c.WallMS, c.BaseWallMS)
		}
	}

	if err := writeStaticRecord(f.Root, approveSlug, first); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(staticRecordPath(f.Root, approveSlug))
	if err != nil {
		t.Fatal(err)
	}
	var rec struct {
		CopyMS int64 `json:"copy_ms"`
		Checks []struct {
			WallMS     int64 `json:"wall_ms"`
			BaseWallMS int64 `json:"base_wall_ms"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	if rec.CopyMS != first.CopyMS || len(rec.Checks) != 3 || rec.Checks[1].WallMS != first.Checks[1].WallMS || rec.Checks[1].BaseWallMS != first.Checks[1].BaseWallMS {
		t.Errorf("the recorded result %s does not carry the timings of the run", b)
	}
}

func TestOnlyAcceptanceStepFiles(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name      string
		paths     []string
		intentDir string
		stepsDir  string
		want      bool
	}{
		{
			name:      "step file and intent metadata",
			paths:     []string{".kogen/intents/demo/intent.md", ".kogen/intents/demo/acceptance.feature", "features/steps/demo__steps.js"},
			intentDir: ".kogen/intents/demo",
			stepsDir:  "features/steps",
			want:      true,
		},
		{
			name:      "step file and driver program",
			paths:     []string{".kogen/intents/demo/intent.md", "features/steps/demo__steps.js", "features/steps/demo__driver/main.go", "features/steps/demo__driver/observe_test.go"},
			intentDir: ".kogen/intents/demo",
			stepsDir:  "features/steps",
			want:      true,
		},
		{
			name:      "trailing slash normalized",
			paths:     []string{".kogen/intents/demo/intent.md", "features/steps/demo__steps.js"},
			intentDir: ".kogen/intents/demo/",
			stepsDir:  "features/steps/",
			want:      true,
		},
		{
			name:      "includes source file",
			paths:     []string{".kogen/intents/demo/intent.md", "features/steps/demo__steps.js", "shape/static.go"},
			intentDir: ".kogen/intents/demo",
			stepsDir:  "features/steps",
			want:      false,
		},
		{
			name:      "no step files",
			paths:     []string{".kogen/intents/demo/intent.md", ".kogen/intents/demo/acceptance.feature"},
			intentDir: ".kogen/intents/demo",
			stepsDir:  "features/steps",
			want:      false,
		},
		{
			name:      "empty steps dir",
			paths:     []string{".kogen/intents/demo/intent.md", "features/steps/demo__steps.js"},
			intentDir: ".kogen/intents/demo",
			stepsDir:  "",
			want:      false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := onlyAcceptanceStepFiles(tc.paths, tc.intentDir, tc.stepsDir); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsUnrelatedRepoSuiteCheck(t *testing.T) {
	parallel(t)
	shaped := []string{".kogen/intents/demo/intent.md", "features/steps/demo__steps.js", "features/steps/demo__driver/main.go"}
	for _, tc := range []struct {
		name string
		cmd  string
		want bool
	}{
		{"go test repo", "GOFLAGS=-trimpath go test ./...", true},
		{"go test plain", "go test ./...", true},
		{"spec check sh", "sh spec/check.sh", true},
		{"spec check bash", "bash spec/check.sh", true},
		{"spec check dot slash", "./spec/check.sh", true},
		{"test suite sh", "sh test/suite.sh", true},
		{"mix test", "mix test", true},
		{"cargo test", "cargo test", true},
		{"npm test", "npm test", true},
		{"npm run spec", "npm run spec", true},
		{"make test", "make test", true},
		{"make spec", "make spec", true},
		{"pytest", "pytest", true},
		{"rails test", "bin/rails test", true},
		{"validate repo", "python3 scripts/validate_repo.py", true},
		{"gofmt check", `test -z "$(gofmt -l .)"`, false},
		{"go build", "go build ./...", false},
		{"go vet", "go vet ./...", false},
		{"lint script", "sh scripts/lint.sh", false},
		{"targeted driver go test", "go test ./features/steps/demo__driver/...", false},
		{"targeted steps dir", "go test ./features/steps", false},
		{"grep shaped file", "! grep -q BAD features/steps/demo__steps.js", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isUnrelatedRepoSuiteCheck(tc.cmd, "features/steps", shaped); got != tc.want {
				t.Errorf("%q: got %v, want %v", tc.cmd, got, tc.want)
			}
		})
	}
}

func TestStaticChecksSkipUnrelatedForAcceptanceOnly(t *testing.T) {
	parallel(t)
	const step = "features/steps/fixture_steps.js"
	const driver = "features/steps/fixture__driver/main.go"
	log := filepath.Join(t.TempDir(), "ran")
	f := newApproveFx(t)
	f.write(project.IntentMDPath(approveSlug), "# Fixture\n\nSlug: "+approveSlug+"\nAcceptance:\n- "+project.FeaturePath(approveSlug)+"\n- "+step+"\n- "+driver+"\n\nFixture.\n")
	f.write(step, "module.exports = {};\n")
	f.write(driver, "package main\nfunc main() {}\n")
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n"+
		"    - name: format\n      run: 'echo format >> "+log+"'\n"+
		"    - name: compile\n      run: 'echo compile >> "+log+"'\n"+
		"    - name: vet\n      run: 'echo vet >> "+log+" && if [ -f "+driver+" ]; then echo "+driver+":2:1: bad; exit 1; fi'\n"+
		"    - name: go-test\n      run: 'echo go-test >> "+log+" && GOFLAGS=-trimpath go test ./...'\n"+
		"    - name: spec\n      run: 'echo spec >> "+log+" && sh spec/check.sh'\n"+
		"    - name: driver-test\n      run: 'echo driver-test >> "+log+" && true || go test ./features/steps/fixture__driver/...'\n"+
		"  acceptance:\n    run: sh accept.sh\n    steps_dir: features/steps\n")
	f.write("go.mod", "module example.com/fx\n\ngo 1.24\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "acceptance only")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	var progress []string
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(l string) { progress = append(progress, l) })
	run, err := g.run(context.Background(), head, tree, "package")
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != staticRefused {
		t.Fatalf("outcome: got %s, want %s", run.Outcome, staticRefused)
	}
	wantStatus := map[string]string{
		"format":      staticPassed,
		"compile":     staticPassed,
		"vet":         staticAttributable,
		"go-test":     staticNotRun,
		"spec":        staticNotRun,
		"driver-test": staticPassed,
	}
	for _, c := range run.Checks {
		if c.Status != wantStatus[c.Name] {
			t.Errorf("check %s: got status %s, want %s", c.Name, c.Status, wantStatus[c.Name])
		}
		if c.Status == staticNotRun {
			if c.Exit != nil || c.WallMS != 0 || c.BaseWallMS != 0 || c.Reason == "" {
				t.Errorf("skipped check %s: got exit=%v wall=%d base=%d reason=%q", c.Name, c.Exit, c.WallMS, c.BaseWallMS, c.Reason)
			}
		} else if c.Exit == nil {
			t.Errorf("executed check %s: got nil exit", c.Name)
		}
	}
	ran, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	ranText := string(ran)
	if strings.Contains(ranText, "go-test") || strings.Contains(ranText, "spec") {
		t.Errorf("unrelated checks executed:\n%s", ranText)
	}
	for _, name := range []string{"format", "compile", "vet", "driver-test"} {
		if !strings.Contains(ranText, name) {
			t.Errorf("expected check %s to execute, ran:\n%s", name, ranText)
		}
	}
}

func TestStaticChecksRunAllWhenNonStepFileShaped(t *testing.T) {
	parallel(t)
	const step = "features/steps/fixture_steps.js"
	const nonStep = "app.txt"
	log := filepath.Join(t.TempDir(), "ran")
	f := newApproveFx(t)
	f.write(project.IntentMDPath(approveSlug), "# Fixture\n\nSlug: "+approveSlug+"\nAcceptance:\n- "+project.FeaturePath(approveSlug)+"\n- "+step+"\n- "+nonStep+"\n\nFixture.\n")
	f.write(step, "module.exports = {};\n")
	f.write(nonStep, "ok\n")
	f.write("spec/check.sh", "#!/bin/sh\nexit 0\n")
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n"+
		"    - name: go-test\n      run: 'echo go-test >> "+log+" && true || GOFLAGS=-trimpath go test ./...'\n"+
		"    - name: spec\n      run: 'echo spec >> "+log+" && sh spec/check.sh'\n"+
		"  acceptance:\n    run: sh accept.sh\n    steps_dir: features/steps\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "includes non-step")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
	run, err := g.run(context.Background(), head, tree, "package")
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != staticChecked {
		t.Fatalf("outcome: got %s, want %s", run.Outcome, staticChecked)
	}
	for _, c := range run.Checks {
		if c.Status != staticPassed {
			t.Errorf("check %s: got status %s, want %s", c.Name, c.Status, staticPassed)
		}
	}
	ran, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ran), "go-test") || !strings.Contains(string(ran), "spec") {
		t.Errorf("expected both checks to execute, got:\n%s", ran)
	}
}

func TestStaticChecksAllSkippedIsNotPassed(t *testing.T) {
	parallel(t)
	const step = "features/steps/fixture_steps.js"
	f := newApproveFx(t)
	f.write(project.IntentMDPath(approveSlug), "# Fixture\n\nSlug: "+approveSlug+"\nAcceptance:\n- "+project.FeaturePath(approveSlug)+"\n- "+step+"\n\nFixture.\n")
	f.write(step, "module.exports = {};\n")
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n"+
		"    - name: go-test\n      run: 'GOFLAGS=-trimpath go test ./...'\n"+
		"    - name: spec\n      run: 'sh spec/check.sh'\n"+
		"  acceptance:\n    run: sh accept.sh\n    steps_dir: features/steps\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "all skipped")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := f.session()
	var progress []string
	head := f.Repo.Head()
	tree, err := f.Repo.Tree(head, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(l string) { progress = append(progress, l) })
	run, err := g.run(context.Background(), head, tree, "package")
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != staticNone {
		t.Fatalf("outcome: got %s, want %s", run.Outcome, staticNone)
	}
	if run.Dir != "" {
		t.Errorf("copy dir: got %q, want empty", run.Dir)
	}
	for _, c := range run.Checks {
		if c.Status != staticNotRun || c.Exit != nil || c.Reason == "" {
			t.Errorf("check %s: got status=%s exit=%v reason=%q, want %s nil non-empty", c.Name, c.Status, c.Exit, c.Reason, staticNotRun)
		}
	}
}
