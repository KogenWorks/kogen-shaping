package shape

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-coordinator/record"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

func readAllRunRecords(t *testing.T, root string) []map[string]any {
	t.Helper()
	dir := filepath.Join(root, ".kogen", "local", "records")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read records dir: %v", err)
	}
	var out []map[string]any
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".ndjson") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		var events []map[string]any
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var ev map[string]any
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				t.Fatalf("parse %s line %q: %v", e.Name(), line, err)
			}
			events = append(events, ev)
		}
		out = append(out, map[string]any{"id": strings.TrimSuffix(e.Name(), ".ndjson"), "events": events})
	}
	return out
}

func recordEventsOf(rec map[string]any, name string) []map[string]any {
	events, _ := rec["events"].([]map[string]any)
	var out []map[string]any
	for _, ev := range events {
		if ev["event"] == name {
			out = append(out, ev)
		}
	}
	return out
}

func TestRecordMirrorsEvidenceWithoutChangingEventsNDJSON(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "ev")
	ev, err := NewEvidenceWithClock(dir, "demo", func() time.Time { return time.Unix(1700000000, 0) })
	if err != nil {
		t.Fatal(err)
	}
	w, err := record.Open(root, record.Options{
		Run:          "mirror-test",
		Command:      "shape",
		Intent:       "demo",
		Root:         root,
		KogenVersion: "1.2.3",
		Lineup:       shapeLineup(project.Role{Model: "m", Effort: "high"}, nil, nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	ev.AttachRecord(w, "shape")
	ev.Record(map[string]any{"event": "custom_probe", "detail": "hello"})
	ev.Record(map[string]any{"event": "executor_tool", "name": "Read", "round": 2, "elapsed_ms": int64(17), "denied": false})
	ev.Record(map[string]any{"event": "rate_limit", "name": "5h", "fraction": 0.25})
	if err := w.Close(record.Outcome{Outcome: "ready"}); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "events.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 3 {
		t.Fatalf("events.ndjson lines: got %d, want 3:\n%s", len(lines), string(raw))
	}
	var first map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatal(err)
	}
	if first["event"] != "custom_probe" || first["detail"] != "hello" {
		t.Fatalf("first event: got %v, want custom_probe/hello", first)
	}

	recs := readAllRunRecords(t, root)
	if len(recs) != 1 {
		t.Fatalf("records: got %d, want 1", len(recs))
	}
	if got := len(recordEventsOf(recs[0], "custom_probe")); got != 1 {
		t.Fatalf("mirrored custom_probe: got %d, want 1", got)
	}
	tools := recordEventsOf(recs[0], "tool_use")
	if len(tools) != 1 || tools[0]["name"] != "Read" || tools[0]["status"] != "ok" {
		t.Fatalf("tool_use from executor_tool: got %v", tools)
	}
	if got := len(recordEventsOf(recs[0], "allowance")); got != 1 {
		t.Fatalf("allowance events: got %d, want 1", got)
	}
	starts := recordEventsOf(recs[0], "run_start")
	if len(starts) != 1 || starts[0]["kogen_version"] != "1.2.3" {
		t.Fatalf("run_start: got %v, want kogen_version 1.2.3", starts)
	}
}

func TestRecordOutcomeClassification(t *testing.T) {
	intr := &sys.Interrupted{Signal: "SIGINT"}
	withLines := func(class, reason string, lines ...string) error {
		e := sys.Fail(class, reason, "bad", 1)
		e.Lines = lines
		return e
	}
	cases := []struct {
		name        string
		exit        int
		err         error
		failedStage string
		wantOutcome string
		wantStage   string
		wantClass   string
		wantFirst   string
	}{
		{name: "ready", exit: 0, wantOutcome: "ready"},
		{name: "questions", exit: 5, wantOutcome: "questions"},
		{name: "refused", exit: 0, err: sys.Fail("shape", "invalid_output", "bad", 1), failedStage: "static", wantOutcome: "refused", wantStage: "static", wantClass: "shape/invalid_output", wantFirst: "shape/invalid_output: bad"},
		{name: "refused with problems", err: withLines("shape", "invalid_output", "first problem", "second problem"), failedStage: "static", wantOutcome: "refused", wantStage: "static", wantClass: "shape/invalid_output", wantFirst: "shape/invalid_output: bad: first problem"},
		{name: "other error with lines", err: withLines("shape", "not_ready", "detail line"), wantOutcome: "refused", wantStage: "not_ready", wantClass: "shape/not_ready", wantFirst: "shape/not_ready: bad"},
		{name: "failed env", exit: 0, err: sys.Fail("environment", "acceptance_unconfigured", "missing", 3), wantOutcome: "failed", wantStage: "acceptance_unconfigured", wantClass: "environment/acceptance_unconfigured", wantFirst: "environment/acceptance_unconfigured: missing"},
		{name: "not a Kogen error", err: errors.New("disk full"), wantOutcome: "failed", wantClass: "error", wantFirst: "disk full"},
		{name: "interrupted", exit: 0, err: intr, failedStage: "readiness", wantOutcome: "interrupted", wantStage: "readiness", wantClass: "interrupted", wantFirst: intr.Error()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := recordOutcome(tc.exit, tc.err, tc.failedStage)
			if got.Outcome != tc.wantOutcome {
				t.Fatalf("outcome: got %q, want %q", got.Outcome, tc.wantOutcome)
			}
			if got.FailedStage != tc.wantStage {
				t.Fatalf("failed_stage: got %q, want %q", got.FailedStage, tc.wantStage)
			}
			if got.ErrorClass != tc.wantClass {
				t.Fatalf("error_class: got %q, want %q", got.ErrorClass, tc.wantClass)
			}
			if got.FirstError != tc.wantFirst {
				t.Fatalf("first_error: got %q, want %q", got.FirstError, tc.wantFirst)
			}
		})
	}
}

func TestApproveAndRecheckWriteRunRecords(t *testing.T) {
	t.Run("recheck unavailable", func(t *testing.T) {
		root := t.TempDir()
		_, err := Recheck(context.Background(), RecheckInput{
			Project:      root,
			Pinned:       root,
			Slug:         "demo-recheck",
			KogenVersion: "9.8.7",
		})
		if err != nil {
			t.Fatalf("recheck err: %v", err)
		}
		recs := readAllRunRecords(t, root)
		if len(recs) != 1 {
			t.Fatalf("recheck records: got %d, want 1", len(recs))
		}
		starts := recordEventsOf(recs[0], "run_start")
		if len(starts) != 1 || starts[0]["command"] != "recheck" || starts[0]["intent"] != "demo-recheck" || starts[0]["kogen_version"] != "9.8.7" {
			t.Fatalf("recheck run_start: got %v", starts)
		}
		ends := recordEventsOf(recs[0], "run_end")
		if len(ends) != 1 || ends[0]["outcome"] != "refused" || ends[0]["failed_stage"] != "draft" {
			t.Fatalf("recheck run_end: got %v", ends)
		}
	})

	t.Run("approve", func(t *testing.T) {
		f := newShpFx(t)
		_, _ = Approve(context.Background(), f.S, ApproveInput{
			Project:      f.Root,
			Slug:         "missing-intent",
			KogenVersion: "2.3.4",
		})
		recs := readAllRunRecords(t, f.Root)
		if len(recs) != 1 {
			t.Fatalf("approve records: got %d, want 1", len(recs))
		}
		starts := recordEventsOf(recs[0], "run_start")
		if len(starts) != 1 || starts[0]["command"] != "approve" || starts[0]["intent"] != "missing-intent" || starts[0]["kogen_version"] != "2.3.4" {
			t.Fatalf("approve run_start: got %v", starts)
		}
		ends := recordEventsOf(recs[0], "run_end")
		if len(ends) != 1 {
			t.Fatalf("approve run_end count: got %d, want 1", len(ends))
		}
	})
}

func TestShapeLineupFromHandle(t *testing.T) {
	role := project.Role{Executor: "claude-code", Model: "sonnet", Effort: "medium"}
	h := &executor.Handle{Executor: "claude-code", Version: "1.0.42"}
	lineup := shapeLineup(role, nil, h)
	entry, ok := lineup[executor.RoleShape]
	if !ok {
		t.Fatalf("missing shape lineup entry: %v", lineup)
	}
	if entry.Tool != "claude-code" || entry.ToolVersion != "1.0.42" || entry.Model != "sonnet" || entry.Effort != "medium" {
		t.Fatalf("lineup entry: got %+v", entry)
	}
}

func TestRecordRegressions(t *testing.T) {
	t.Run("empty feedback round is recorded", func(t *testing.T) {
		root := t.TempDir()
		ev, err := NewEvidence(filepath.Join(root, "ev"), "demo")
		if err != nil {
			t.Fatal(err)
		}
		w, err := record.Open(root, record.Options{Run: "empty-fb", Command: "shape", Intent: "demo"})
		if err != nil {
			t.Fatal(err)
		}
		ev.AttachRecord(w, "shape")
		emitRound(ev, 1, 4, 6, false, []map[string]any{{"name": "static", "result": "passed", "wall_ms": 6}}, "")
		if err := w.Close(record.Outcome{Outcome: "ready"}); err != nil {
			t.Fatal(err)
		}
		recs := readAllRunRecords(t, root)
		rounds := recordEventsOf(recs[0], "round")
		if len(rounds) != 1 {
			t.Fatalf("rounds: got %d, want 1", len(rounds))
		}
		if rounds[0]["feedback"] != nil {
			t.Fatalf("feedback: got %#v, want nil", rounds[0]["feedback"])
		}
	})

	t.Run("unknown native and external usage recorded", func(t *testing.T) {
		root := t.TempDir()
		ev, err := NewEvidence(filepath.Join(root, "ev"), "demo")
		if err != nil {
			t.Fatal(err)
		}
		w, err := record.Open(root, record.Options{Run: "unk", Command: "shape", Intent: "demo"})
		if err != nil {
			t.Fatal(err)
		}
		ev.AttachRecord(w, "shape")
		emitModelTurn(ev, executor.RoleShape, 1, "m", "high", 5, recordUsageFromMap(Unknown()))
		emitModelTurn(ev, executor.RoleShape, 2, "m", "high", 5, recordUsageFromExecutor(executor.Usage{State: executor.UsageUnknown}))
		if err := w.Close(record.Outcome{Outcome: "failed"}); err != nil {
			t.Fatal(err)
		}
		recs := readAllRunRecords(t, root)
		if got := len(recordEventsOf(recs[0], "model_turn")); got != 2 {
			t.Fatalf("model_turn count: got %d, want 2", got)
		}
		end := recordEventsOf(recs[0], "run_end")[0]
		shapeUsage := end["usage"].(map[string]any)["shape"].(map[string]any)
		if shapeUsage["unknown_requests"] != float64(2) {
			t.Fatalf("unknown_requests: got %v, want 2", shapeUsage["unknown_requests"])
		}
	})

	t.Run("executor rate_limit_info and int tool fields", func(t *testing.T) {
		root := t.TempDir()
		ev, err := NewEvidence(filepath.Join(root, "ev"), "demo")
		if err != nil {
			t.Fatal(err)
		}
		w, err := record.Open(root, record.Options{Run: "rl", Command: "shape", Intent: "demo"})
		if err != nil {
			t.Fatal(err)
		}
		ev.AttachRecord(w, "shape")
		ev.Record(map[string]any{"event": "executor_tool", "name": "Grep", "round": json.Number("2"), "elapsed_ms": int(11), "denied": false, "result_error": true})
		ev.Record(map[string]any{"event": "executor_round_ended", "rate_limit_info": map[string]any{"status": "allowed", "rateLimitType": "five_hour", "utilization": 0.42}})
		ev.Record(map[string]any{"event": "executor_round_failed", "rate_limit_info": map[string]any{"status": "rejected"}})
		if err := w.Close(record.Outcome{Outcome: "failed"}); err != nil {
			t.Fatal(err)
		}
		recs := readAllRunRecords(t, root)
		tools := recordEventsOf(recs[0], "tool_use")
		if len(tools) != 1 || tools[0]["name"] != "Grep" || tools[0]["status"] != "failed" || tools[0]["elapsed_ms"] != float64(11) || tools[0]["round"] != float64(2) {
			t.Fatalf("tool_use: got %v", tools)
		}
		allow := recordEventsOf(recs[0], "allowance")
		if len(allow) != 2 {
			t.Fatalf("allowance count: got %d, want 2 (%v)", len(allow), allow)
		}
		if allow[0]["name"] != "five_hour" || allow[0]["fraction"] != 0.42 {
			t.Fatalf("first allowance: got %v", allow[0])
		}
		if allow[1]["name"] != "rate_limit" || allow[1]["fraction"] != nil {
			t.Fatalf("second allowance: got %v", allow[1])
		}
	})

	t.Run("non-canonical refusing gates kept in order", func(t *testing.T) {
		tr := newRoundGateTracker()
		tr.set("unwritten_tests", "refused", 12)
		gates := tr.build(outcome{kind: outInvalid})
		refIdx := -1
		for i, g := range gates {
			if g["name"] == "unwritten_tests" {
				refIdx = i
				if g["result"] != "refused" || g["wall_ms"] != int64(12) {
					t.Fatalf("unwritten_tests gate: got %v", g)
				}
			}
		}
		if refIdx <= 0 || refIdx >= len(gates)-1 {
			t.Fatalf("refIdx=%d gates=%v", refIdx, gates)
		}
		if gates[refIdx-1]["result"] != "passed" || gates[refIdx+1]["result"] != "skipped" {
			t.Fatalf("neighbors around refused gate: prev=%v next=%v", gates[refIdx-1], gates[refIdx+1])
		}

		tr2 := newRoundGateTracker()
		tr2.set("question_check", "refused", 7)
		gates2 := tr2.build(outcome{kind: outQuestionRefused})
		found := false
		for _, g := range gates2 {
			if g["name"] == "question_check" && g["result"] == "refused" && g["wall_ms"] == int64(7) {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing refused question_check in %v", gates2)
		}
	})

	t.Run("shape refusal sets run_end failed_stage to refusing gate", func(t *testing.T) {
		steps := make([]shpStep, submissionRetryLimit+1)
		for i := range steps {
			steps[i] = shpSubmit(fmt.Sprintf("s%d", i), map[string]any{"files": []any{
				map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD},
				map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
				map[string]any{"path": "features/steps/is-even__steps.js", "content": fmt.Sprintf("// BAD_STATIC %d\n", i) + shpSteps},
			}})
		}
		f := newShpFx(t, steps...)
		f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'sh check.sh'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
		f.write("check.sh", "#!/bin/sh\nif grep -q 'BAD_STATIC' features/steps/is-even__steps.js 2>/dev/null; then\n  echo 'features/steps/is-even__steps.js:1:1: BAD_STATIC marker'\n  exit 1\nfi\nexit 0\n")
		if err := os.Chmod(filepath.Join(f.Root, "check.sh"), 0o755); err != nil {
			t.Fatal(err)
		}
		f.git("add", "-A")
		f.git("commit", "-qm", "bad static")
		exit, err := f.shape("Add calc.is_even(n). Non-integers raise TypeError.")
		if err == nil || exit != 1 {
			t.Fatalf("exit=%d err=%v, want refused exit 1", exit, err)
		}
		recs := readAllRunRecords(t, f.Root)
		if len(recs) != 1 {
			t.Fatalf("records: got %d, want 1", len(recs))
		}
		end := recordEventsOf(recs[0], "run_end")[0]
		if end["outcome"] != "refused" || end["failed_stage"] != staticGate {
			t.Fatalf("run_end: got outcome=%v failed_stage=%v, want refused/%s", end["outcome"], end["failed_stage"], staticGate)
		}
		rounds := recordEventsOf(recs[0], "round")
		if len(rounds) == 0 {
			t.Fatalf("expected round events in refused run, got none")
		}
		foundStatic := false
		for _, raw := range rounds[0]["gates"].([]any) {
			g := raw.(map[string]any)
			if g["name"] == staticGate && g["result"] == "refused" {
				foundStatic = true
			}
		}
		if !foundStatic {
			t.Fatalf("round 1 gates missing refused %s: %v", staticGate, rounds[0]["gates"])
		}
	})
}
