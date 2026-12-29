package shape

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-verification/verify"
)

func TestStaticHostCheckLedgerReuseAndFaultInvalidation(t *testing.T) {
	parallel(t)
	trace := filepath.Join(t.TempDir(), "runs.log")
	colorTrace := filepath.Join(t.TempDir(), "nocolor.log")
	f := staticFx(t, "    - name: gate\n      run: 'echo run >> \""+trace+"\"; echo \"$NO_COLOR\" > \""+colorTrace+"\"; ! grep -q BAD app.txt'\n")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	runs := func() int {
		b, _ := os.ReadFile(trace)
		return strings.Count(string(b), "run\n")
	}
	runWith := func(extraEnv ...string) (*staticRun, string) {
		t.Helper()
		s, _, _ := f.session()
		var clean []string
		for _, kv := range s.Env {
			if strings.HasPrefix(kv, "NO_COLOR=") || strings.HasPrefix(kv, "FORCE_COLOR=") {
				continue
			}
			clean = append(clean, kv)
		}
		s.Env = append(clean, extraEnv...)
		head := f.Repo.Head()
		tree, err := f.Repo.Tree(head, nil)
		if err != nil {
			t.Fatal(err)
		}
		var progress []string
		g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(l string) { progress = append(progress, l) })
		run, err := g.run(context.Background(), head, tree, "pkg")
		if err != nil {
			t.Fatal(err)
		}
		return run, strings.Join(progress, "\n")
	}

	r1, _ := runWith("KOGEN_SHAPE_REQUEST_INTENT=1", "APP_MODE=one")
	if r1.Outcome != staticChecked || runs() != 1 {
		t.Fatalf("run 1: outcome=%s runs=%d", r1.Outcome, runs())
	}
	if got, err := os.ReadFile(colorTrace); err != nil || strings.TrimSpace(string(got)) != "1" {
		t.Fatalf("expected NO_COLOR=1 during static check, got %q (%v)", string(got), err)
	}

	r2, prog2 := runWith("NO_COLOR=1", "APP_MODE=one")
	if r2.Outcome != staticChecked || !r2.Checks[0].Reused || r2.CopyMS != 0 || runs() != 1 {
		t.Fatalf("run 2 did not reuse host ledger: outcome=%s reused=%v copy_ms=%d runs=%d", r2.Outcome, r2.Checks[0].Reused, r2.CopyMS, runs())
	}
	if !strings.Contains(prog2, "kogen: static check gate reused from host ledger") {
		t.Fatalf("missing host ledger progress: %s", prog2)
	}

	rOff, _ := runWith("NO_COLOR=1", "APP_MODE=one", "KOGEN_BASELINE_REUSE=off")
	if rOff.Outcome != staticChecked || rOff.Checks[0].Reused || runs() != 2 {
		t.Fatalf("KOGEN_BASELINE_REUSE=off did not bypass host ledger: reused=%v runs=%d", rOff.Checks[0].Reused, runs())
	}

	rEnv, _ := runWith("NO_COLOR=1", "APP_MODE=two")
	if rEnv.Outcome != staticChecked || rEnv.Checks[0].Reused || runs() != 3 {
		t.Fatalf("env change did not miss host ledger: reused=%v runs=%d", rEnv.Checks[0].Reused, runs())
	}

	f.write("app.txt", "BAD\n")
	before := runs()
	rBad, _ := runWith("NO_COLOR=1", "APP_MODE=one")
	if rBad.Outcome == staticChecked || rBad.Checks[0].Reused || runs() <= before {
		t.Fatalf("planted source fault was not caught: outcome=%s reused=%v runs=%d", rBad.Outcome, rBad.Checks[0].Reused, runs())
	}
	before = runs()
	rBad2, _ := runWith("NO_COLOR=1", "APP_MODE=one")
	if rBad2.Outcome == staticChecked || rBad2.Checks[0].Reused || runs() <= before {
		t.Fatalf("failed check was falsely cached: outcome=%s reused=%v runs=%d", rBad2.Outcome, rBad2.Checks[0].Reused, runs())
	}

}

func TestStaticHostCheckLedgerDoesNotCacheMutatingCheck(t *testing.T) {
	parallel(t)
	trace := filepath.Join(t.TempDir(), "runs.log")
	f := staticFx(t, "    - name: mutate\n      run: 'echo run >> \""+trace+"\"; echo dirty > app.txt'\n")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	runOnce := func() *staticRun {
		s, _, _ := f.session()
		head := f.Repo.Head()
		tree, err := f.Repo.Tree(head, nil)
		if err != nil {
			t.Fatal(err)
		}
		g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
		run, err := g.run(context.Background(), head, tree, "pkg")
		if err != nil {
			t.Fatal(err)
		}
		return run
	}
	r1 := runOnce()
	r2 := runOnce()
	if r1.Checks[0].Status != staticPassed || r2.Checks[0].Reused {
		t.Fatalf("mutating check was cached: r1=%+v r2=%+v", r1.Checks[0], r2.Checks[0])
	}
}

func TestStaticHostCheckLedgerDoesNotCacheMutatedShapedFileAfterWithoutRestore(t *testing.T) {
	parallel(t)
	f := staticFx(t, "    - name: mutator\n      run: 'echo mutated >> features/steps/fixture_steps.js'\n    - name: failer\n      run: 'echo features/steps/fixture_steps.js:1: fail; exit 1'\n")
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
	r1, err := g.run(context.Background(), head, tree, "pkg")
	if err != nil {
		t.Fatal(err)
	}
	if r1.Checks[0].Status != staticPassed {
		t.Fatalf("expected mutator to exit 0, got %+v", r1.Checks[0])
	}
	g2 := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
	r2, err := g2.run(context.Background(), head, tree, "pkg")
	if err != nil {
		t.Fatal(err)
	}
	if r2.Checks[0].Reused {
		t.Fatalf("mutating check was falsely cached after without() restored shaped files: %+v", r2.Checks[0])
	}
}

func TestStaticIndependentGoChecksOverlapAndCatchFault(t *testing.T) {
	parallel(t)
	bin := t.TempDir()
	aux := t.TempDir()
	fmtStarted := filepath.Join(aux, "fmt-started")
	buildStarted := filepath.Join(aux, "build-started")
	vetStarted := filepath.Join(aux, "vet-started")
	orderLog := filepath.Join(aux, "order.log")
	gofmtScript := fmt.Sprintf("#!/bin/sh\nif grep -qx BAD_FMT features/steps/fixture_steps.js; then echo features/steps/fixture_steps.js; exit 0; fi\ntouch '%s'\nn=0\nwhile [ ! -f '%s' ] && [ $n -lt 200 ]; do sleep 0.02; n=$((n+1)); done\n[ -f '%s' ] || echo no-overlap\necho gofmt >> '%s'\n", fmtStarted, buildStarted, buildStarted, orderLog)
	goScript := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\n  build)\n    touch '%s'\n    n=0\n    while { [ ! -f '%s' ] || [ ! -f '%s' ]; } && [ $n -lt 200 ]; do sleep 0.02; n=$((n+1)); done\n    [ -f '%s' ] && [ -f '%s' ] || exit 1\n    echo build >> '%s'\n    ;;\n  vet)\n    touch '%s'\n    n=0\n    while [ ! -f '%s' ] && [ $n -lt 200 ]; do sleep 0.02; n=$((n+1)); done\n    [ -f '%s' ] || exit 1\n    echo vet >> '%s'\n    ;;\n  test)\n    [ -f '%s' ] && [ -f '%s' ] && [ -f '%s' ] || exit 1\n    echo test >> '%s'\n    ;;\nesac\n", buildStarted, fmtStarted, vetStarted, fmtStarted, vetStarted, orderLog, vetStarted, buildStarted, buildStarted, orderLog, fmtStarted, buildStarted, vetStarted, orderLog)
	if err := os.WriteFile(filepath.Join(bin, "gofmt"), []byte(gofmtScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(goScript), 0o755); err != nil {
		t.Fatal(err)
	}
	checksYAML := strings.Join([]string{
		`    - name: format`,
		`      run: 'test -z "$(gofmt -l .)"'`,
		`    - name: compile`,
		`      run: 'go build ./...'`,
		`    - name: vet`,
		`      run: 'go vet ./...'`,
		`    - name: go-test`,
		`      run: 'go test ./...'`,
	}, "\n") + "\n"
	f := staticFx(t, checksYAML)
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	runWithPath := func() *staticRun {
		s, _, _ := f.session()
		var env []string
		for _, kv := range s.Env {
			if strings.HasPrefix(kv, "PATH=") {
				env = append(env, "PATH="+bin+string(os.PathListSeparator)+strings.TrimPrefix(kv, "PATH="))
			} else {
				env = append(env, kv)
			}
		}
		s.Env = append(env, "KOGEN_BASELINE_REUSE=off")
		head := f.Repo.Head()
		tree, err := f.Repo.Tree(head, nil)
		if err != nil {
			t.Fatal(err)
		}
		g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(string) {})
		run, err := g.run(context.Background(), head, tree, "pkg")
		if err != nil {
			t.Fatal(err)
		}
		return run
	}

	okRun := runWithPath()
	if okRun.Outcome != staticChecked {
		t.Fatalf("overlapping gofmt+build+vet+sequential test failed: %+v", okRun.Checks)
	}
	lines := strings.Fields(string(mustReadFile(t, orderLog)))
	if len(lines) != 4 || lines[3] != "test" {
		t.Fatalf("expected go test to run sequentially after gofmt/build/vet, order=%v", lines)
	}

	f.write("features/steps/fixture_steps.js", "BAD_FMT\n")
	badRun := runWithPath()
	if badRun.Outcome != staticRefused || badRun.Checks[0].Status != staticAttributable {
		t.Fatalf("planted format fault in overlapping cohort missed: outcome=%s check0=%+v", badRun.Outcome, badRun.Checks[0])
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
