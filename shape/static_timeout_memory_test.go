package shape

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
)

// A timed-out static check is not a reusable pass: it runs again whenever it is selected, in the
// same session and in a new one. These tests shape a request through the real entry point with a
// scripted shaper and fake check commands.

const stmTimeoutReason = "timed out after 1800 s"

type stmCheckFn func(n int) sys.Result

type stmFixture struct {
	*shpFx
	mu    sync.Mutex
	calls map[string]int
}

func (s *stmFixture) count(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[name]
}

// stmNew configures the named fake checks (in order) and one submission per id, then an acknowledgment.
func stmNew(t *testing.T, names []string, fns map[string]stmCheckFn, ids ...string) *stmFixture {
	t.Helper()
	return stmNewSessions(t, names, fns, ids)
}

// stmNewSessions scripts one session per list of ids: a different package per id, then an
// acknowledgment of the last one.
func stmNewSessions(t *testing.T, names []string, fns map[string]stmCheckFn, sessions ...[]string) *stmFixture {
	t.Helper()
	var steps []shpStep
	for _, ids := range sessions {
		for i, id := range ids {
			files := shpFiles()
			if i > 0 {
				files["files"].([]any)[2] = map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps + "// round " + id + "\n"}
			}
			steps = append(steps, shpSubmit(id, files))
		}
		steps = append(steps, shpAck(ids[len(ids)-1]+"-ack"))
	}
	s := &stmFixture{shpFx: newShpFx(t, steps...), calls: map[string]int{}}
	var y strings.Builder
	y.WriteString("version: 1\ncommands:\n  checks:\n")
	for _, name := range names {
		name, fn := name, fns[name]
		command := "true kogen-stm-unit-" + nonWord.ReplaceAllString(t.Name(), "-") + "-" + name
		fakeStaticChecks.Store(command, func(ctx context.Context) (sys.Result, error) {
			s.mu.Lock()
			s.calls[name]++
			n := s.calls[name]
			s.mu.Unlock()
			return fn(n), nil
		})
		t.Cleanup(func() { fakeStaticChecks.Delete(command) })
		y.WriteString("    - name: " + name + "\n      run: '" + command + "'\n")
	}
	y.WriteString("  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
	s.write(".kogen/project.yaml", y.String())
	s.write("mix.lock", "%{}\n")
	s.git("add", "-A")
	s.git("commit", "-qm", "stm checks")
	return s
}

// stmWork takes a measurable time without waiting on the clock, so that wall_ms is above 0.
func stmWork() {
	for start := time.Now(); time.Since(start) < 2*time.Millisecond; {
	}
}

func stmTimeout(int) sys.Result {
	stmWork()
	return sys.Result{Status: 137, TimedOut: true}
}

// stmEntry is the entry of the named check in the nth static_checks event of events.
func stmEntry(t *testing.T, events []map[string]any, n int, name string) map[string]any {
	t.Helper()
	all := shpNamed(events, "static_checks")
	if n > len(all) {
		t.Fatalf("static_checks event %d missing: have %d", n, len(all))
	}
	for _, c := range all[n-1]["checks"].([]any) {
		if c := c.(map[string]any); c["name"] == name {
			return c
		}
	}
	t.Fatalf("check %s missing from static_checks event %d", name, n)
	return nil
}

func (s *stmFixture) shapeOnce(t *testing.T) {
	t.Helper()
	exit, err := s.shape("Add calc.is_even(n).")
	if exit != 0 || err != nil {
		t.Fatalf("shape: exit %d err %v\n%s", exit, err, s.Stderr.String())
	}
}

// stmAssertPreexisting asserts the entry of a check that timed out twice and without the shaped files.
func stmAssertPreexisting(t *testing.T, c map[string]any, round int, baseReused bool) {
	t.Helper()
	baseWall := c["base_wall_ms"].(float64)
	if c["status"] != "preexisting" || c["wall_ms"].(float64) <= 0 || c["reason"] != stmTimeoutReason || c["reused"] != false {
		t.Fatalf("round %d entry: got %v, want preexisting wall_ms>0 reason=%q reused=false", round, c, stmTimeoutReason)
	}
	if baseReused && baseWall != 0 {
		t.Fatalf("round %d entry: got base_wall_ms=%v, want 0 when base reused", round, baseWall)
	}
	if !baseReused && baseWall <= 0 {
		t.Fatalf("round %d entry: got base_wall_ms=%v, want >0 when base ran", round, baseWall)
	}
}

// stmAssertSkipped asserts the entry of a check skipped from session timeout memory.
func stmAssertSkipped(t *testing.T, c map[string]any, round, fromRound int, status string) {
	t.Helper()
	wantReason := "timed out after 1800 s in round " + string(rune('0'+fromRound)) + "; not run again in this session"
	if c["status"] != status || c["wall_ms"].(float64) != 0 || c["reason"] != wantReason || c["reused"] != false {
		t.Fatalf("round %d entry: got %v, want %s wall_ms=0 reason=%q", round, c, status, wantReason)
	}
}

func TestStaticTimeoutRetriedInSession(t *testing.T) {
	s := stmNew(t, []string{"slow"}, map[string]stmCheckFn{"slow": stmTimeout}, "c1", "c2")
	s.shapeOnce(t)
	if n := s.count("slow"); n != 3 {
		t.Fatalf("slow started %d times, want 3", n)
	}
	ev := s.events()
	stmAssertPreexisting(t, stmEntry(t, ev, 1, "slow"), 1, false)
	stmAssertSkipped(t, stmEntry(t, ev, 2, "slow"), 2, 1, "preexisting")
	line := "kogen: static check slow unavailable: " + stmTimeoutReason + "; the shaped files are not established by this check"
	if got := strings.Count(s.Stderr.String(), line+" ("); got != 1 {
		t.Fatalf("progress line printed %d times, want 1:\n%s", got, s.Stderr.String())
	}
	if !strings.Contains(s.Stderr.String(), "unchanged repository") {
		t.Fatalf("progress missing unchanged repository notice:\n%s", s.Stderr.String())
	}
	rec, err := os.ReadFile(filepath.Join(s.Root, ".kogen/local/static-checks/"+shpSlug+".json"))
	if err != nil || !strings.Contains(string(rec), stmTimeoutReason) {
		t.Fatalf("static-checks record: %v\n%s", err, rec)
	}
	if got := shpNamed(ev, "static_checks")[0]["outcome"]; got != "unknown" {
		t.Fatalf("round 1 outcome %v, want unknown", got)
	}
	if got := shpNamed(ev, "static_checks")[1]["outcome"]; got != "unknown" {
		t.Fatalf("round 2 outcome %v, want unknown", got)
	}
}

func TestStaticTimeoutMemoryOnlyForTimeouts(t *testing.T) {
	tool := func(n int) sys.Result {
		stmWork()
		if n == 1 {
			return sys.Result{Status: 127, Output: "/bin/sh: gofmt: command not found\n"}
		}
		return sys.Result{}
	}
	s := stmNew(t, []string{"tool"}, map[string]stmCheckFn{"tool": tool}, "c1", "c2")
	s.shapeOnce(t)
	if n := s.count("tool"); n != 2 {
		t.Fatalf("tool started %d times, want 2", n)
	}
	ev := s.events()
	if got := stmEntry(t, ev, 1, "tool")["status"]; got != "unavailable" {
		t.Fatalf("round 1: %v", got)
	}
	if got := stmEntry(t, ev, 2, "tool"); got["status"] != "passed" || got["wall_ms"].(float64) <= 0 {
		t.Fatalf("round 2: %v", got)
	}
}

func TestStaticTimeoutMemoryKeepsFailedChecks(t *testing.T) {
	bad := func(n int) sys.Result {
		stmWork()
		if n <= 2 { // the plain run and the base run of round 1
			return sys.Result{Status: 1, Output: "boom\n"}
		}
		return sys.Result{}
	}
	s := stmNew(t, []string{"bad", "slow"}, map[string]stmCheckFn{"bad": bad, "slow": stmTimeout}, "c1", "c2")
	s.shapeOnce(t)
	ev := s.events()
	if got := stmEntry(t, ev, 1, "bad")["status"]; got != "preexisting" {
		t.Fatalf("bad in round 1: %v", got)
	}
	if got := stmEntry(t, ev, 2, "bad"); got["status"] != "passed" || got["wall_ms"].(float64) <= 0 {
		t.Fatalf("bad in round 2: %v", got)
	}
	stmAssertSkipped(t, stmEntry(t, ev, 2, "slow"), 2, 1, "preexisting")
	if n := s.count("slow"); n != 3 {
		t.Fatalf("slow started %d times, want 3", n)
	}
}

func TestStaticTimeoutRetriedAcrossRoundsAndSessions(t *testing.T) {
	s := stmNew(t, []string{"slow"}, map[string]stmCheckFn{"slow": stmTimeout}, "c1", "c2", "c3")
	s.shapeOnce(t)
	ev := s.events()
	stmAssertPreexisting(t, stmEntry(t, ev, 1, "slow"), 1, false)
	stmAssertSkipped(t, stmEntry(t, ev, 2, "slow"), 2, 1, "preexisting")
	stmAssertSkipped(t, stmEntry(t, ev, 3, "slow"), 3, 1, "preexisting")
	if n := s.count("slow"); n != 3 {
		t.Fatalf("slow started %d times, want 3", n)
	}

	// A new session on the same tree starts with no session memory, but reuses the base timeout.
	n := stmNewSessions(t, []string{"slow"}, map[string]stmCheckFn{"slow": stmTimeout}, []string{"c1", "c2"}, []string{"d1", "d2"})
	n.shapeOnce(t)
	n.git("clean", "-fdq")
	before := len(shpNamed(n.events(), "static_checks"))
	n.shapeOnce(t)
	ev = n.events()
	if got := n.count("slow"); got != 5 {
		t.Fatalf("slow started %d times over two sessions, want 5", got)
	}
	stmAssertPreexisting(t, stmEntry(t, ev, before+1, "slow"), 1, true)
	stmAssertSkipped(t, stmEntry(t, ev, before+2, "slow"), 2, 1, "preexisting")
}

func TestStaticTimeoutAttributableRefused(t *testing.T) {
	cases := []struct {
		name          string
		baseWall      time.Duration
		baseResult    sys.Result
		wantUncharged int64
	}{
		{
			name:          "base passes within limit",
			baseWall:      30 * time.Second,
			baseResult:    sys.Result{},
			wantUncharged: 3630000,
		},
		{
			name:          "base fails within limit",
			baseWall:      20 * time.Second,
			baseResult:    sys.Result{Status: 1, Output: "existing failure\n"},
			wantUncharged: 3620000,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clock := newBudgetClock()
			var mu sync.Mutex
			calls := 0
			f := newShpFx(t, shpSubmit("c1", shpFiles()), shpStep{status: 400, code: "invalid_request_error"})
			f.Now = clock.Now
			command := fakeStaticCheck(t, func(ctx context.Context) (sys.Result, error) {
				mu.Lock()
				calls++
				n := calls
				mu.Unlock()
				stmWork()
				if n <= 2 {
					clock.Advance(30 * time.Minute)
					return sys.Result{Status: 137, TimedOut: true}, nil
				}
				clock.Advance(tc.baseWall)
				return tc.baseResult, nil
			})
			f.write(".kogen/project.yaml", fakeStaticChecksConfig(command))
			f.write("mix.lock", "%{}\n")
			f.git("add", "-A")
			f.git("commit", "-qm", "attr check")

			exit, _ := f.shape("Add calc.is_even(n).")
			if exit == 0 && strings.Contains(f.Stdout.String(), "Next: kogen intent approve "+shpSlug) {
				t.Fatalf("shape unexpectedly published:\n%s", f.Stdout.String())
			}
			if calls != 3 {
				t.Fatalf("slow started %d times, want 3", calls)
			}
			ev := f.events()
			if got := shpNamed(ev, "static_checks")[0]["outcome"]; got != "refused" {
				t.Fatalf("outcome = %v, want refused", got)
			}
			if got := stmEntry(t, ev, 1, "slow")["status"]; got != "unavailable" {
				t.Fatalf("status = %v, want unavailable", got)
			}
			wantRefusal := "Static check slow timed out after 1800 s, alone and beside other checks; the shaped files are not established by it. Nothing was published."
			refused := shpNamed(ev, "submission_refused")
			if len(refused) == 0 {
				t.Fatalf("no submission_refused event recorded")
			}
			times := shpNamed(ev, "shape_time")
			if len(times) != 1 || stcMS(t, times[0], "static_uncharged_ms") != tc.wantUncharged {
				t.Fatalf("shape_time = %v, want static_uncharged_ms %d", times, tc.wantUncharged)
			}
			found := false
			for _, req := range f.Prov.reqs {
				items, _ := req["input"].([]any)
				for _, raw := range items {
					m, ok := raw.(map[string]any)
					if ok && m["type"] == "function_call_output" && m["call_id"] == "c1" && m["output"] == wantRefusal {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("refusal text %q not found in provider feedback", wantRefusal)
			}
		})
	}
}

// TestStaticCheckLateFailureRefused: a check that fails long after the limit of an acceptance step
// because of an added file is refused naming that file. The run with the package and the base run
// are given the same limit, 30 minutes. It replaces the package's stand-in seam, so it runs in a
// process of its own.
func TestStaticCheckLateFailureRefused(t *testing.T) {
	if !isolatedTmp(t) {
		return
	}
	const added = "features/steps/is-even__steps.js"
	const command = "true kogen-late-failure"
	f := newShpFx(t, shpSubmit("c1", shpFiles()), shpStep{status: 400, code: "invalid_request_error"})
	var limits []time.Duration
	var withPackage []bool
	real := staticRunCommand
	t.Cleanup(func() { staticRunCommand = real })
	staticRunCommand = func(ctx context.Context, s *sys.Session, run, dir string, opts sys.Options) (sys.Result, error) {
		if strings.TrimPrefix(run, "set -x\n") != command {
			return real(ctx, s, run, dir, opts)
		}
		_, err := os.Stat(filepath.Join(dir, added))
		limits, withPackage = append(limits, opts.Timeout), append(withPackage, err == nil)
		if opts.Timeout < 336*time.Second {
			return sys.Result{Status: 137, TimedOut: true}, nil
		}
		if err == nil {
			return sys.Result{Status: 1, Output: added + ":1:1: bad\n"}, nil
		}
		return sys.Result{}, nil
	}
	f.write(".kogen/project.yaml", fakeStaticChecksConfig(command))
	f.git("add", "-A")
	f.git("commit", "-qm", "late check")

	f.shape("Add calc.is_even(n).")

	if want := []time.Duration{30 * time.Minute, 30 * time.Minute}; !slices.Equal(limits, want) {
		t.Fatalf("limits: got %v, want %v", limits, want)
	}
	if want := []bool{true, false}; !slices.Equal(withPackage, want) {
		t.Fatalf("runs with the package: got %v, want %v", withPackage, want)
	}
	c := stmEntry(t, f.events(), 1, "slow")
	paths, _ := c["paths"].([]any)
	if c["status"] != "attributable" || len(paths) != 1 || paths[0] != added+":1:1" {
		t.Fatalf("check: got %v, want attributable naming only %s", c, added)
	}
}
