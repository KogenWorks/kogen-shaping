'use strict';
// The Go source of the shape-rule-checks-before-model-checks acceptance harness, compiled into
// the shape package's tests through a Go overlay as
// shape/shape_rule_checks_before_model_checks_acceptance_test.go.
// Contains no backquote and no dollar-brace so String.raw preserves it byte for byte.
module.exports = String.raw`package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
)

const (
	rbmRequest = "Add calc.is_even(n) that returns True for even integers."
	rbmFeature = "Feature: Is even\n  Scenario Outline: Even <n>\n    Given is-even: the number <n>\n    Then is-even: it is even\n    Examples:\n      | n |\n      | 2 |\n      | 4 |\n"
)

type rbmExec struct {
	base         *shapeExec
	mu           sync.Mutex
	exampleCalls int
	seq          int
}

func (e *rbmExec) Describe() executor.Descriptor { return e.base.Describe() }

func (e *rbmExec) Start(ctx context.Context, t executor.Task, emit executor.Sink) (executor.Session, error) {
	if strings.Contains(string(t.Schema), "\"derived\"") {
		e.mu.Lock()
		e.seq++
		id := fmt.Sprintf("rbm-example-%d", e.seq)
		e.mu.Unlock()
		emit(map[string]any{"event": "executor_started", "role": t.Role, "model": t.Model, "session_id": id})
		return &rbmExampleSession{exec: e, task: t, id: id}, nil
	}
	return e.base.Start(ctx, t, emit)
}

func (e *rbmExec) external() External {
	return func(project.Role) (executor.Executor, error) { return e, nil }
}

type rbmExampleSession struct {
	exec *rbmExec
	task executor.Task
	id   string
}

func (s *rbmExampleSession) Handle() executor.Handle {
	return executor.Handle{Role: s.task.Role, Executor: executor.ClaudeCode, Version: "claude-code 9.9.9", SessionID: s.id, Resume: executor.ResumeNone}
}
func (s *rbmExampleSession) Close() error { return nil }
func (s *rbmExampleSession) Round(_ context.Context, _ executor.Input) (executor.RoundResult, error) {
	s.exec.mu.Lock()
	s.exec.exampleCalls++
	s.exec.mu.Unlock()
	b, _ := json.Marshal(map[string]any{"items": []any{}})
	return executor.RoundResult{
		Ending:     executor.EndFinish,
		Handle:     s.Handle(),
		Structured: b,
		Usage:      executor.Usage{State: executor.UsageUnknown, Source: executor.UsageHarness},
	}, nil
}

func rbmPackage(rulesFail bool) map[string]any {
	intent := shpScopedIntentMD
	if rulesFail {
		intent = strings.Replace(intent,
			"- Non-integers raise TypeError. (source: request)",
			"- Non-integers raise TypeError. (assumption confirm the type) (source: request)\n- Even integers return true. (evidence: no/such/file.go) (source: request)",
			1)
	}
	files := []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intent},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": rbmFeature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
	}
	if rulesFail {
		files = append(files, map[string]any{
			"path":    ".kogen/intents/is-even/controls.json",
			"content": "{\"correct\":{\"files\":{\"calc.js\":\"// ok\\n\"}}}",
		})
	}
	return map[string]any{"files": files}
}

func TestShapeRuleChecksBeforeModelChecksAcceptance(t *testing.T) {
	out := os.Getenv("RBM_OUT")
	if out == "" {
		t.Fatal("shape-rule-checks-before-model-checks: RBM_OUT is empty")
	}
	var mu sync.Mutex
	seen := map[string]any{}
	t.Run("cases", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			rulesFail bool
		}{
			{"rules-fail", true},
			{"clean", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				o := rbmRun(t, tc.name, tc.rulesFail)
				mu.Lock()
				seen[tc.name] = o
				mu.Unlock()
			})
		}
	})
	b, err := json.MarshalIndent(seen, "", "  ")
	if err == nil {
		err = os.WriteFile(out, b, 0o644)
	}
	if err != nil {
		t.Fatalf("shape-rule-checks-before-model-checks: writing observations to %s: %v", out, err)
	}
}

func rbmRun(t *testing.T, name string, rulesFail bool) map[string]any {
	f := newShpFx(t)
	f.useExternalShape()
	f.setFeatureReport("report", rbmFeature, "PASSED", 0)
	pkg := rbmPackage(rulesFail)
	rounds := []func(int, string) (executor.RoundResult, error){result(pkg), result(pkg), result(pkg)}
	x := &shapeExec{t: t, rounds: rounds}
	w := &rbmExec{base: x}
	f.newSession()
	exit, err := Shape(context.Background(), f.S, ShapeInput{
		Project:  f.Root,
		Tools:    fixtureTools(f.S),
		Slug:     shpSlug,
		Request:  rbmRequest,
		Client:   f.Client,
		External: w.external(),
	})
	feedbacks := make([]string, 0)
	for i := 1; i < len(x.inputs); i++ {
		feedbacks = append(feedbacks, x.inputs[i].Feedback)
	}
	published := exit == 0 && err == nil && strings.Contains(f.Stdout.String(), "Next: kogen intent approve is-even")
	refused := len(shpNamed(f.events(), "submission_refused"))
	return map[string]any{
		"case":           name,
		"exit":           exit,
		"err":            fmt.Sprint(err),
		"published":      published,
		"sessions":       len(x.starts),
		"rounds":         len(x.inputs),
		"feedbacks":      feedbacks,
		"decision_calls": x.decisionCalls,
		"literal_calls":  x.literalCalls,
		"example_calls":  w.exampleCalls,
		"contract_calls": x.contractCalls,
		"refused":        refused,
		"stderr":         f.Stderr.String(),
	}
}
`;
