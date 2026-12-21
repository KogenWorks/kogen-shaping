//go:build ignore

package shape

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-executor/executor"
)

type swrrRecord struct {
	ID           string            `json:"id"`
	Path         string            `json:"path"`
	Events       []map[string]any  `json:"events"`
	SidecarBytes map[string]string `json:"sidecar_bytes"`
}

func swrrReadRecords(t *testing.T, root string) []swrrRecord {
	t.Helper()
	dir := filepath.Join(root, ".kogen", "local", "records")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []swrrRecord{}
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".ndjson") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := make([]swrrRecord, 0, len(names))
	for _, name := range names {
		id := strings.TrimSuffix(name, ".ndjson")
		rel := filepath.ToSlash(filepath.Join(".kogen/local/records", name))
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read record %s: %v", name, err)
		}
		var events []map[string]any
		sidecars := map[string]string{}
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var ev map[string]any
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				t.Fatalf("parse record %s line %q: %v", name, line, err)
			}
			events = append(events, ev)
			if fb, ok := ev["feedback"].(string); ok && strings.HasPrefix(fb, ".kogen/local/records/") {
				if sb, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(fb))); err == nil {
					sidecars[fb] = string(sb)
				}
			}
		}
		out = append(out, swrrRecord{ID: id, Path: rel, Events: events, SidecarBytes: sidecars})
	}
	return out
}

func swrrStepWithWrite(write int, items ...map[string]any) shpStep {
	return shpStep{handler: func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Request-Id", "req-write")
		for i, it := range items {
			shpFrame(w, map[string]any{"type": "response.output_item.done", "output_index": i, "item": it})
		}
		shpFrame(w, map[string]any{"type": "response.completed", "response": map[string]any{
			"id": "resp-write", "model": "gpt-6.1-sol", "reasoning": map[string]any{"effort": "high"},
			"usage": map[string]any{
				"input_tokens": 110, "input_tokens_details": map[string]any{"cached_tokens": 40, "cache_write_tokens": write, "cache_write_tokens_details": map[string]any{"ttl_30m_tokens": write, "ttl_12h_tokens": 0}},
				"output_tokens": 30, "output_tokens_details": map[string]any{"reasoning_tokens": 10},
			},
		}})
	}}
}

func swrrFourRound(t *testing.T) map[string]any {
	badStatic := map[string]any{"files": []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": "// BAD_STATIC\n" + shpSteps},
	}}
	round2Feature := "# ROUND2_UNDEFINED\n" + shpFeature
	badReadiness := map[string]any{"files": []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": shpScopedIntentMD},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": round2Feature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
	}}
	f := newShpFx(t,
		shpSubmit("c1", badStatic),
		shpSubmit("c2", badReadiness),
		shpSubmit("c3", shpFiles()),
		shpAck("c4"),
	)
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'sh check.sh'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
	f.write("check.sh", "#!/bin/sh\nif grep -q 'BAD_STATIC' features/steps/is-even__steps.js 2>/dev/null; then\n  echo 'features/steps/is-even__steps.js:1:1: BAD_STATIC marker'\n  exit 1\nfi\nexit 0\n")
	if err := os.Chmod(filepath.Join(f.Root, "check.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.setFeatureReport("undef-report", round2Feature, "UNDEFINED", 1)
	f.setReport("FAILED", 1)
	script := fmt.Sprintf(`#!/bin/sh
echo run >> '%[1]s/trace'
case "$KOGEN_ACCEPTANCE_FEATURES" in */check.feature) : > "$KOGEN_ACCEPTANCE_REPORT"; exit 0;; esac
if grep -q 'ROUND2_UNDEFINED' "$KOGEN_ACCEPTANCE_FEATURES" 2>/dev/null; then
  cp '%[1]s/undef-report' "$KOGEN_ACCEPTANCE_REPORT"
  exit 1
fi
cp '%[1]s/report' "$KOGEN_ACCEPTANCE_REPORT"
exit 1
`, f.Aux)
	f.write("accept.sh", script)
	if err := os.Chmod(filepath.Join(f.Root, "accept.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git("add", "-A")
	f.git("commit", "-qm", "four round scripts")

	exit, err := f.shape("Add calc.is_even(n). Non-integers raise TypeError.")
	if err != nil || exit != 0 {
		t.Fatalf("four-round exit=%d err=%v\nstdout:\n%s\nstderr:\n%s", exit, err, f.Stdout, f.Stderr)
	}
	round3FB := ""
	for _, r := range f.Prov.requests() {
		if fb, ok := shpOutputs(r)["c3"]; ok {
			round3FB = fb
			break
		}
	}
	return map[string]any{
		"exit":                 exit,
		"round3_feedback":      round3FB,
		"events_ndjson_exists": f.exists(".kogen/local/shaping/is-even/events.ndjson"),
		"records":              swrrReadRecords(t, f.Root),
	}
}

func swrrCheckPackage(t *testing.T) map[string]any {
	f1 := newShpFx(t, cpCheck("c0", shpFiles()), shpSubmit("c1", shpFiles()), shpAck("c2"))
	exit1, err1 := f1.shape("Add calc.is_even(n). Non-integers raise TypeError.")
	if err1 != nil || exit1 != 0 {
		t.Fatalf("with check_package exit=%d err=%v", exit1, err1)
	}
	f2 := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
	exit2, err2 := f2.shape("Add calc.is_even(n). Non-integers raise TypeError.")
	if err2 != nil || exit2 != 0 {
		t.Fatalf("without check_package exit=%d err=%v", exit2, err2)
	}
	return map[string]any{
		"with_call":    map[string]any{"exit": exit1, "records": swrrReadRecords(t, f1.Root)},
		"without_call": map[string]any{"exit": exit2, "records": swrrReadRecords(t, f2.Root)},
	}
}

func swrrUsageTotals(t *testing.T) map[string]any {
	f1 := newShpFx(t,
		swrrStepWithWrite(15, shpCall("c1-inspect", "read_file", map[string]any{"path": "README.md"}), shpCall("c1", SubmitTool, shpFiles())),
		swrrStepWithWrite(19, shpCall("c2-inspect", "read_file", map[string]any{"path": "README.md"}), shpCall("c2", SubmitTool, map[string]any{"files": []any{map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature}}})),
	)
	exit1, err1 := f1.shape("Add calc.is_even(n). Non-integers raise TypeError.")
	if err1 != nil || exit1 != 0 {
		t.Fatalf("native usage exit=%d err=%v", exit1, err1)
	}
	f2 := newShpFx(t)
	f2.useExternalShape()
	extRound := func(v any, inTok, caTok, wrTok, outTok, reasTok int) func(int, string) (executor.RoundResult, error) {
		return func(int, string) (executor.RoundResult, error) {
			b, _ := json.Marshal(v)
			inV, caV, wrV, outV, reasV := inTok, caTok, wrTok, outTok, reasTok
			return executor.RoundResult{
				Structured: b,
				Usage: executor.Usage{
					Input: &inV, Cached: &caV, CacheWrite: &wrV, Output: &outV, Reasoning: &reasV,
					State: executor.UsageComplete, Source: executor.UsageHarness,
				},
			}, nil
		}
	}
	x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		extRound(shpFiles(), 120, 30, 25, 40, 10),
		extRound(map[string]any{"files": []any{map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature}}}, 130, 35, 17, 20, 5),
	}}
	exit2, err2 := f2.shapeWith(x, "Add calc.is_even(n). Non-integers raise TypeError.")
	if err2 != nil || exit2 != 0 {
		t.Fatalf("external usage exit=%d err=%v\nstderr:\n%s", exit2, err2, f2.Stderr)
	}
	return map[string]any{
		"native":   map[string]any{"exit": exit1, "records": swrrReadRecords(t, f1.Root)},
		"external": map[string]any{"exit": exit2, "records": swrrReadRecords(t, f2.Root)},
	}
}

func swrrQuestionsWait(t *testing.T) map[string]any {
	t0 := time.Now()
	now := t0
	f := newShpFx(t,
		shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("What should is_even do with a non-integer?", "raise TypeError", "return False")}}), shpUI(1),
		shpSubmit("c1", shpFilesWithDecisions("- Non-integers raise TypeError. (source: answer 1)")),
		shpAck("c2"),
	)
	f.Now = func() time.Time { return now }
	exit1, err1 := f.shape("Add calc.is_even(n).")
	if err1 != nil || exit1 != 5 {
		t.Fatalf("questions run exit=%d err=%v", exit1, err1)
	}
	firstRecords := swrrReadRecords(t, f.Root)
	seen := map[string]bool{}
	for _, r := range firstRecords {
		seen[r.ID] = true
	}
	now = now.Add(42 * time.Second)
	past := t0.Add(-42 * time.Second)
	for _, name := range []string{"questions.json", "state.json"} {
		p := filepath.Join(f.Root, ".kogen/local/shaping", shpSlug, name)
		_ = os.Chtimes(p, past, past)
	}
	exit2, err2 := f.shape("1: a")
	if err2 != nil || exit2 != 0 {
		t.Fatalf("answer run exit=%d err=%v", exit2, err2)
	}
	allRecords := swrrReadRecords(t, f.Root)
	secondRecords := []swrrRecord{}
	for _, r := range allRecords {
		if !seen[r.ID] {
			secondRecords = append(secondRecords, r)
		}
	}
	return map[string]any{
		"exit1":          exit1,
		"exit2":          exit2,
		"first_records":  firstRecords,
		"second_records": secondRecords,
	}
}

func TestShapeWritesRunRecordObservation(t *testing.T) {
	mode := os.Getenv("SWRR_MODE")
	outPath := os.Getenv("SWRR_OUT")
	if mode == "" || outPath == "" {
		t.Skip("SWRR_MODE and SWRR_OUT not set")
	}
	var res map[string]any
	switch mode {
	case "four-round":
		res = swrrFourRound(t)
	case "check-package":
		res = swrrCheckPackage(t)
	case "usage-totals":
		res = swrrUsageTotals(t)
	case "questions-wait":
		res = swrrQuestionsWait(t)
	default:
		t.Fatalf("unknown mode %q", mode)
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outPath, b, 0o600); err != nil {
		t.Fatal(err)
	}
}
