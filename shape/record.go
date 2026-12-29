package shape

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-coordinator/record"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

// newRunID returns a unique, filename-safe run identifier.
func newRunID(now time.Time) string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return now.UTC().Format("20060102T150405.000000Z") + "-" + hex.EncodeToString(b[:])
}

// shapeLineup builds the run-record lineup for the shape role from project config
// and an optional external executor descriptor or handle.
func shapeLineup(role project.Role, ex executor.Executor, h *executor.Handle) map[string]record.LineupEntry {
	tool := "native"
	toolVersion := ""
	if h != nil && h.Executor != "" {
		tool = h.Executor
		toolVersion = h.Version
	} else if ex != nil {
		desc := ex.Describe()
		if desc.Name != "" {
			tool = desc.Name
		}
		toolVersion = desc.Version
	} else if role.External() {
		tool = role.Executor
	}
	return map[string]record.LineupEntry{
		executor.RoleShape: {
			Tool:        tool,
			ToolVersion: toolVersion,
			Model:       role.Model,
			Effort:      role.Effort,
		},
	}
}

// openRunRecord opens a per-run record under <root>/.kogen/local/records/<id>.ndjson.
// An I/O error never fails the run; record.Open returns a usable Writer.
func openRunRecord(root string, repo *git.Repo, command, slug, kogenVersion string, lineup map[string]record.LineupEntry, now func() time.Time) *record.Writer {
	clock := time.Now
	if now != nil {
		clock = now
	}
	head := ""
	if repo != nil {
		head = repo.Head()
	}
	w, _ := record.Open(root, record.Options{
		Run:          newRunID(clock()),
		Command:      command,
		Intent:       slug,
		Root:         root,
		KogenVersion: kogenVersion,
		Lineup:       lineup,
		HEAD:         head,
	})
	return w
}

// recordUsageFromMap extracts the five canonical token figures (input, cached, write,
// output, reasoning) from a usage map, mapping cache_write into write when write is absent.
// When no numeric counter is known, nil markers are preserved so run_end counts unknown_requests.
func recordUsageFromMap(u map[string]any) map[string]any {
	out := map[string]any{}
	if u == nil {
		return map[string]any{"input": nil}
	}
	copyInt := func(dst, src string) bool {
		v, ok := u[src]
		if !ok || v == nil {
			return false
		}
		switch n := v.(type) {
		case int:
			out[dst] = int64(n)
		case int64:
			out[dst] = n
		case float64:
			out[dst] = int64(n)
		case json.Number:
			i, err := n.Int64()
			if err != nil {
				return false
			}
			out[dst] = i
		case *int:
			if n == nil {
				return false
			}
			out[dst] = int64(*n)
		case *int64:
			if n == nil {
				return false
			}
			out[dst] = *n
		default:
			return false
		}
		return true
	}
	known := false
	known = copyInt("input", "input") || known
	known = copyInt("cached", "cached") || known
	if _, ok := u["write"]; ok && u["write"] != nil {
		known = copyInt("write", "write") || known
	} else {
		known = copyInt("write", "cache_write") || known
	}
	known = copyInt("output", "output") || known
	known = copyInt("reasoning", "reasoning") || known
	if !known {
		return map[string]any{"input": nil}
	}
	return out
}

// recordUsageFromExecutor extracts the five canonical token figures from executor.Usage.
// When no counter is known, input is recorded as nil so run_end counts unknown_requests.
func recordUsageFromExecutor(u executor.Usage) map[string]any {
	out := map[string]any{}
	if u.Input != nil {
		out["input"] = int64(*u.Input)
	}
	if u.Cached != nil {
		out["cached"] = int64(*u.Cached)
	}
	if u.CacheWrite != nil {
		out["write"] = int64(*u.CacheWrite)
	}
	if u.Output != nil {
		out["output"] = int64(*u.Output)
	}
	if u.Reasoning != nil {
		out["reasoning"] = int64(*u.Reasoning)
	}
	if len(out) == 0 {
		out["input"] = nil
	}
	return out
}

// recordStandardEvent writes a standard event to the writer if present.
func recordStandardEvent(w *record.Writer, stage, name string, fields map[string]any) {
	if w == nil {
		return
	}
	_ = w.Event(stage, name, fields)
}

func emitModelTurn(ev *Evidence, role string, round int, model, effort string, wallMS int64, usage map[string]any) {
	if ev == nil {
		return
	}
	w, stage := ev.recordTarget()
	if w == nil {
		return
	}
	if wallMS < 0 {
		wallMS = 0
	}
	if round < 1 {
		round = 1
	}
	fields := map[string]any{
		"role":    role,
		"round":   round,
		"model":   model,
		"effort":  effort,
		"wall_ms": wallMS,
		"usage":   usage,
	}
	_ = w.Event(stage, "model_turn", fields)
}

func emitToolUse(ev *Evidence, role string, round int, name, status string, elapsedMS int64) {
	if ev == nil {
		return
	}
	w, stage := ev.recordTarget()
	if w == nil {
		return
	}
	if elapsedMS < 0 {
		elapsedMS = 0
	}
	if round < 1 {
		round = 1
	}
	if status != "ok" && status != "refused" && status != "failed" {
		status = "ok"
	}
	_ = w.Event(stage, "tool_use", map[string]any{
		"role":       role,
		"round":      round,
		"name":       name,
		"status":     status,
		"elapsed_ms": elapsedMS,
	})
}

// emitRound records one round. turnMS is its model time, or its measured span when modelUnknown:
// that span counts in wall_ms and is never reported as model_ms.
func emitRound(ev *Evidence, n int, turnMS, checksMS int64, modelUnknown bool, gates []map[string]any, feedback string) {
	if ev == nil {
		return
	}
	w, stage := ev.recordTarget()
	if w == nil {
		return
	}
	turnMS, checksMS = max(0, turnMS), max(0, checksMS)
	var model *int64
	if !modelUnknown {
		model = &turnMS
	}
	fields := map[string]any{
		"n":         n,
		"wall_ms":   turnMS + checksMS,
		"model_ms":  nullable(model),
		"checks_ms": checksMS,
		"gates":     gates,
		"feedback":  nil,
	}
	if feedback != "" {
		sidecar := fmt.Sprintf("round-%d-feedback.txt", n)
		if rel, err := w.File(sidecar, []byte(feedback)); err == nil && rel != "" {
			fields["feedback"] = rel
		}
	}
	_ = w.Event(stage, "round", fields)
}

func emitWait(ev *Evidence, kind string, wallMS int64) {
	if ev == nil {
		return
	}
	w, stage := ev.recordTarget()
	if w == nil {
		return
	}
	if wallMS < 0 {
		wallMS = 0
	}
	_ = w.Event(stage, "wait", map[string]any{
		"kind":    kind,
		"wall_ms": wallMS,
	})
}

func emitAllowance(ev *Evidence, fields map[string]any) {
	if ev == nil || len(fields) == 0 {
		return
	}
	w, stage := ev.recordTarget()
	if w == nil {
		return
	}
	out := maps.Clone(fields)
	if s, ok := out["name"].(string); !ok || s == "" {
		if t, ok := out["rateLimitType"].(string); ok && t != "" {
			out["name"] = t
		} else {
			out["name"] = "rate_limit"
		}
	}
	if _, has := out["fraction"]; !has {
		if u, ok := out["utilization"]; ok {
			out["fraction"] = u
		} else {
			out["fraction"] = nil
		}
	}
	_ = w.Event(stage, "allowance", out)
}

func eventInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	}
	return 0, false
}

// personWaitMS returns the elapsed milliseconds since the pending question files were written.
func personWaitMS(stateDir string, now time.Time) int64 {
	var earliest time.Time
	for _, name := range []string{questionsFile, "state.json"} {
		fi, err := os.Stat(filepath.Join(stateDir, name))
		if err != nil {
			continue
		}
		mt := fi.ModTime()
		if earliest.IsZero() || mt.Before(earliest) {
			earliest = mt
		}
	}
	if earliest.IsZero() {
		return 0
	}
	ms := now.Sub(earliest).Milliseconds()
	if ms < 0 {
		return 0
	}
	return ms
}

// recordOutcome maps a command's final exit code, error and refusing gate to a record.Outcome.
func recordOutcome(exit int, err error, failedStage string) record.Outcome {
	if err == nil {
		switch exit {
		case 0:
			return record.Outcome{Outcome: "ready"}
		case 5:
			return record.Outcome{Outcome: "questions"}
		default:
			return record.Outcome{Outcome: "refused", FailedStage: failedStage}
		}
	}
	var intr *sys.Interrupted
	if errors.As(err, &intr) {
		return record.Outcome{
			Outcome:     "interrupted",
			ErrorClass:  "interrupted",
			FailedStage: failedStage,
			FirstError:  err.Error(),
		}
	}
	if e, ok := sys.AsError(err); ok {
		out := "failed"
		if e.Exit == 1 || failedStage != "" {
			out = "refused"
		}
		if e.Class == "environment" || e.Class == "provider" {
			out = "failed"
		}
		stage := failedStage
		if stage == "" {
			stage = e.Reason
		}
		first := e.Error()
		// The headline of a refused shaping does not say why: add the first problem.
		if e.Class == "shape" && e.Reason == "invalid_output" && len(e.Lines) > 0 {
			first += ": " + e.Lines[0]
		}
		return record.Outcome{
			Outcome:     out,
			ErrorClass:  e.Class + "/" + e.Reason,
			FailedStage: stage,
			FirstError:  first,
		}
	}
	return record.Outcome{
		Outcome:     "failed",
		ErrorClass:  "error",
		FailedStage: failedStage,
		FirstError:  err.Error(),
	}
}

// mirrorEvent appends an Evidence event to the run record without modifying events.ndjson.
func (e *Evidence) mirrorEvent(event map[string]any) {
	w, stage := e.recordTarget()
	if w == nil {
		return
	}
	name, _ := event["event"].(string)
	if name == "" || name == "run_start" || name == "run_end" {
		return
	}
	// Reserved standard event names are emitted via typed helpers so they carry exact schema fields.
	switch name {
	case "model_turn", "tool_use", "round", "wait", "allowance":
		return
	}
	fields := make(map[string]any, len(event))
	for k, v := range event {
		if k == "event" {
			continue
		}
		fields[strings.ToValidUTF8(k, "")] = scrub(v)
	}
	_ = w.Event(stage, name, fields)
	if name == "executor_tool" {
		toolName, _ := event["name"].(string)
		if toolName == "" {
			toolName = "unknown"
		}
		status := "ok"
		if denied, _ := event["denied"].(bool); denied {
			status = "refused"
		} else if failed, _ := event["result_error"].(bool); failed {
			status = "failed"
		}
		var elapsedMS int64
		if v, ok := eventInt64(event["elapsed_ms"]); ok {
			elapsedMS = v
		} else if v, ok := eventInt64(event["wall_ms"]); ok {
			elapsedMS = v
		}
		round := e.attemptNow()
		if v, ok := eventInt64(event["round"]); ok && v > 0 {
			round = int(v)
		}
		emitToolUse(e, executor.RoleShape, round, toolName, status, elapsedMS)
	}
	if name == "rate_limit" || name == "executor_rate_limit" {
		emitAllowance(e, fields)
	} else if name == "executor_round_ended" || name == "executor_round_failed" {
		if info, ok := fields["rate_limit_info"].(map[string]any); ok && len(info) > 0 {
			emitAllowance(e, info)
		}
	}
}

// roundGateTracker records the ordered gate outcomes and timings for one shaping round.
type roundGateTracker struct {
	order   []string
	results map[string]string
	times   map[string]int64
}

// canonicalRoundGates is the fixed gate order of Shape submissions.
var canonicalRoundGates = []string{
	"validation",
	"decision_record",
	"intent",
	"step_ownership",
	"retained",
	"publication",
	"scope",
	"protected_edits",
	"protected_history",
	"design_references",
	"carried_decisions",
	"decision_evidence",
	"boundary",
	"step_selfcheck",
	staticGate,
	"decision_check",
	"literal_check",
	"example_check",
	"readiness",
	"contract_review",
	"wrong_implementation",
}

func newRoundGateTracker() *roundGateTracker {
	return &roundGateTracker{
		order:   canonicalRoundGates,
		results: map[string]string{},
		times:   map[string]int64{},
	}
}

func (t *roundGateTracker) set(gate, result string, ms int64) {
	if t == nil {
		return
	}
	if ms < 0 {
		ms = 0
	}
	if gate == contractGate {
		gate = "contract_review"
	}
	t.results[gate] = result
	t.times[gate] = ms
}

func (t *roundGateTracker) setTime(gate string, ms int64) {
	if t == nil {
		return
	}
	if ms < 0 {
		ms = 0
	}
	if gate == contractGate {
		gate = "contract_review"
	}
	t.times[gate] = ms
}

// build produces the ordered gate slice for the round event. Any gate before a refusing
// gate that has no explicit status is marked "passed", and any gate after the first refusing
// gate that did not explicitly run is marked "skipped". Refusing readiness sub-gates and
// question_check are placed at their natural position in the gate order so they are never dropped.
func (t *roundGateTracker) build(out outcome) []map[string]any {
	if t == nil {
		return []map[string]any{}
	}
	order := t.order
	if t.results["question_check"] != "" {
		expanded := make([]string, 0, len(order)+1)
		for _, name := range order {
			expanded = append(expanded, name)
			if name == "decision_record" {
				expanded = append(expanded, "question_check")
			}
		}
		order = expanded
	}
	if _, timed := t.times[pictureCheckGate]; timed || t.results[pictureCheckGate] != "" {
		expanded := make([]string, 0, len(order)+1)
		for _, name := range order {
			expanded = append(expanded, name)
			if name == "example_check" {
				expanded = append(expanded, pictureCheckGate)
			}
		}
		order = expanded
	}
	if t.results[controlsCompileGate] != "" {
		expanded := make([]string, 0, len(order))
		for _, name := range order {
			if name == "contract_review" {
				expanded = append(expanded, controlsCompileGate)
				continue
			}
			expanded = append(expanded, name)
		}
		if _, ok := t.times[controlsCompileGate]; !ok {
			t.times[controlsCompileGate] = t.times["contract_review"]
		}
		order = expanded
	}
	for _, sub := range []string{"unwritten_tests", "runner_observer", "step_file_collision", "preparation", "unpassable_step"} {
		if t.results[sub] != "" {
			expanded := make([]string, 0, len(order)+1)
			for _, name := range order {
				if name == "readiness" {
					expanded = append(expanded, sub)
					continue
				}
				expanded = append(expanded, name)
			}
			if _, ok := t.times[sub]; !ok {
				t.times[sub] = t.times["readiness"]
			}
			order = expanded
			break
		}
	}
	refusedIdx := -1
	for i, name := range order {
		if t.results[name] == "refused" {
			refusedIdx = i
			break
		}
	}
	gates := make([]map[string]any, 0, len(order))
	for i, name := range order {
		res, ok := t.results[name]
		if !ok {
			switch {
			case refusedIdx >= 0 && i > refusedIdx:
				res = "skipped"
			case out.kind == outReady || out.kind == outObservations:
				res = "passed"
			case refusedIdx >= 0 && i < refusedIdx:
				res = "passed"
			default:
				res = "skipped"
			}
		}
		gates = append(gates, map[string]any{
			"name":    name,
			"result":  res,
			"wall_ms": t.times[name],
		})
	}
	return gates
}

func refineRoundGates(out refineOutcome) []map[string]any {
	gate := out.gate
	if gate == "" {
		gate = "validation"
	}
	res := "passed"
	switch out.kind {
	case refineInvalid:
		res = "refused"
	case refineConstrained:
		res = "refused"
	}
	return []map[string]any{{"name": gate, "result": res, "wall_ms": int64(0)}}
}
