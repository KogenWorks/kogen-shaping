package shape

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

func TestSumUsagePartialWhenStatesDiffer(t *testing.T) {
	parallel(t)
	a, b := 1.5, 2.0
	one := executor.Usage{CostUSD: &a, State: executor.UsageComplete}
	two := executor.Usage{CostUSD: &b, State: executor.UsageUnknown}
	got := sumUsage(one, two, false)
	if got.State != executor.UsagePartial {
		t.Fatalf("state %q, want partial", got.State)
	}
	if got.CostUSD == nil || *got.CostUSD != 3.5 {
		t.Fatalf("cost %v, want 3.5", got.CostUSD)
	}
}

// TestOwnModelMSIsPerRound: Claude Code's duration_api_ms of a resumed session is cumulative, so
// summing the reported values counted earlier rounds again and left the shape time account with
// more model time than shaper time (a negative tools time).
func TestOwnModelMSIsPerRound(t *testing.T) {
	parallel(t)
	x := &extSession{}
	var got []int64
	for _, total := range []int64{27180, 37176, 43626, 10, 10} {
		own := x.ownModelMS(&total)
		got = append(got, *own)
	}
	want := []int64{27180, 9996, 6450, 10, 0}
	if !slices.Equal(got, want) {
		t.Fatalf("per-round model time = %v, want %v", got, want)
	}
	if x.ownModelMS(nil) != nil {
		t.Fatal("an unknown model time became known")
	}
}

// TestLeftRoundStreamIsNotThisRoundsModelTime: the session directory is kept per slug, so a round
// that writes no raw stream must not report the model time of the one an earlier session left.
func TestLeftRoundStreamIsNotThisRoundsModelTime(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.useExternalShape()
	dir := filepath.Join(f.Root, ".kogen/local/shaping", shpSlug, "executor-shape")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	left := `{"type":"result","duration_api_ms":466204}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "round-1.jsonl"), []byte(left), 0o600); err != nil {
		t.Fatal(err)
	}
	x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		result(map[string]any{"questions": []any{shpQuestion("What should is_even do with a non-integer?", "raise TypeError", "return False")}}),
		result(map[string]any{"items": []any{map[string]any{"number": 1, "class": "ui_ux", "why": "a choice of behavior"}}}),
	}}
	if exit, err := f.shapeWith(x, "Add calc.is_even(n)."); err != nil || exit != 5 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	null := func(e map[string]any, key string) {
		t.Helper()
		if v, ok := e[key]; !ok || v != nil {
			t.Errorf("%s: got %v (present %t), want null: %v", key, v, ok, e)
		}
	}
	events := f.events()
	var main int
	for _, e := range shpNamed(events, "executor_round") {
		if e["session"] == mainSession {
			main++
			null(e, "model_ms")
		}
	}
	shpEq(t, "main executor rounds", main, 1)
	accounts := shpNamed(events, "shape_time")
	shpEq(t, "accounts", len(accounts), 1)
	null(accounts[0], "shaper_model_ms")
	null(accounts[0], "shaper_tools_ms")
	var recorded []map[string]any
	for _, rec := range readAllRunRecords(t, f.Root) {
		recorded = append(recorded, recordEventsOf(rec, "round")...)
	}
	shpEq(t, "round record events", len(recorded), 1)
	null(recorded[0], "model_ms")
}

func TestSumUsageCacheWritesRequireBothReports(t *testing.T) {
	parallel(t)
	a, b := 3, 4
	u := executor.Usage{CacheWrite: &a}
	both := sumUsage(u, executor.Usage{CacheWrite: &b}, false)
	if both.CacheWrite == nil || *both.CacheWrite != 7 {
		t.Fatal("missing cache writes")
	}
	if sumUsage(u, executor.Usage{}, false).CacheWrite != nil {
		t.Fatal("unreported writes treated as zero")
	}
}
