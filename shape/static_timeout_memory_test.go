package shape

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
)

// A timed-out static check is not a reusable pass: it runs again whenever it is selected, in the
// same session and in a new one. These tests shape a request through the real entry point with a
// scripted shaper and fake check commands.

const stmTimeoutReason = "timed out after 120 s"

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

// stmNewRefusedSessions scripts one session per list of ids: a different package per id, ending
// with a provider error so a session refused by the static gate ends cleanly.
func stmNewRefusedSessions(t *testing.T, names []string, fns map[string]stmCheckFn, sessions ...[]string) *stmFixture {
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
		steps = append(steps, shpStep{status: 400, code: "invalid_request_error"})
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

func (s *stmFixture) shapeRefused(t *testing.T) {
	t.Helper()
	exit, _ := s.shape("Add calc.is_even(n).")
	if exit == 0 && strings.Contains(s.Stdout.String(), "Next: kogen intent approve "+shpSlug) {
		t.Fatalf("shape unexpectedly published:\n%s", s.Stdout.String())
	}
}

// stmAssertTimedOut asserts the entry of a check that ran and timed out: unavailable, measured, not reused.
func stmAssertTimedOut(t *testing.T, c map[string]any, round int) {
	t.Helper()
	if c["status"] != "unavailable" || c["wall_ms"].(float64) <= 0 || c["reason"] != stmTimeoutReason || c["reused"] != false {
		t.Fatalf("round %d entry: %v", round, c)
	}
}

// stmAssertSkipped asserts the entry of a check skipped from session timeout memory.
func stmAssertSkipped(t *testing.T, c map[string]any, round, fromRound int) {
	t.Helper()
	wantReason := "timed out after 120 s in round " + string(rune('0'+fromRound)) + "; not run again in this session"
	if c["status"] != "unavailable" || c["wall_ms"].(float64) != 0 || c["reason"] != wantReason || c["reused"] != false {
		t.Fatalf("round %d entry: got %v, want unavailable wall_ms=0 reason=%q", round, c, wantReason)
	}
}

func TestStaticTimeoutRetriedInSession(t *testing.T) {
	s := stmNewRefusedSessions(t, []string{"slow"}, map[string]stmCheckFn{"slow": stmTimeout}, []string{"c1", "c2"})
	s.shapeRefused(t)
	if n := s.count("slow"); n != 2 {
		t.Fatalf("slow started %d times, want 2", n)
	}
	ev := s.events()
	stmAssertTimedOut(t, stmEntry(t, ev, 1, "slow"), 1)
	stmAssertSkipped(t, stmEntry(t, ev, 2, "slow"), 2, 1)
	line := "kogen: static check slow unavailable: " + stmTimeoutReason + "; the shaped files are not established by this check"
	if got := strings.Count(s.Stderr.String(), line+" ("); got != 1 {
		t.Fatalf("progress line printed %d times, want 1:\n%s", got, s.Stderr.String())
	}
	rec, err := os.ReadFile(filepath.Join(s.Root, ".kogen/local/static-checks/"+shpSlug+".json"))
	if err != nil || !strings.Contains(string(rec), stmTimeoutReason) {
		t.Fatalf("static-checks record: %v\n%s", err, rec)
	}
	if got := shpNamed(ev, "static_checks")[0]["outcome"]; got != "refused" {
		t.Fatalf("round 1 outcome %v, want refused", got)
	}
	if got := shpNamed(ev, "static_checks")[1]["outcome"]; got != "refused" {
		t.Fatalf("round 2 outcome %v, want refused", got)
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
	s := stmNewRefusedSessions(t, []string{"bad", "slow"}, map[string]stmCheckFn{"bad": bad, "slow": stmTimeout}, []string{"c1", "c2"})
	s.shapeRefused(t)
	ev := s.events()
	if got := stmEntry(t, ev, 1, "bad")["status"]; got != "preexisting" {
		t.Fatalf("bad in round 1: %v", got)
	}
	if got := stmEntry(t, ev, 2, "bad"); got["status"] != "passed" || got["wall_ms"].(float64) <= 0 {
		t.Fatalf("bad in round 2: %v", got)
	}
	stmAssertSkipped(t, stmEntry(t, ev, 2, "slow"), 2, 1)
	if n := s.count("slow"); n != 2 {
		t.Fatalf("slow started %d times, want 2", n)
	}
}

func TestStaticTimeoutRetriedAcrossRoundsAndSessions(t *testing.T) {
	s := stmNewRefusedSessions(t, []string{"slow"}, map[string]stmCheckFn{"slow": stmTimeout}, []string{"c1", "c2", "c3"})
	s.shapeRefused(t)
	ev := s.events()
	stmAssertTimedOut(t, stmEntry(t, ev, 1, "slow"), 1)
	stmAssertSkipped(t, stmEntry(t, ev, 2, "slow"), 2, 1)
	stmAssertSkipped(t, stmEntry(t, ev, 3, "slow"), 3, 1)
	if n := s.count("slow"); n != 2 {
		t.Fatalf("slow started %d times, want 2", n)
	}

	// A new session on the same tree starts with no memory.
	n := stmNewRefusedSessions(t, []string{"slow"}, map[string]stmCheckFn{"slow": stmTimeout}, []string{"c1", "c2"}, []string{"d1", "d2"})
	n.shapeRefused(t)
	n.git("clean", "-fdq")
	before := len(shpNamed(n.events(), "static_checks"))
	n.shapeRefused(t)
	ev = n.events()
	if got := n.count("slow"); got != 4 {
		t.Fatalf("slow started %d times over two sessions, want 4", got)
	}
	stmAssertTimedOut(t, stmEntry(t, ev, before+1, "slow"), 1)
	stmAssertSkipped(t, stmEntry(t, ev, before+2, "slow"), 2, 1)
}
