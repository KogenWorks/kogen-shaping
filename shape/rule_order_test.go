package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
)

const (
	ruleOrderRequest = "Add calc.is_even(n) that returns True for even integers."
	ruleOrderFeature = "Feature: Is even\n  Scenario Outline: Even <n>\n    Given is-even: the number <n>\n    Then is-even: it is even\n    Examples:\n      | n |\n      | 2 |\n      | 4 |\n"
)

type ruleOrderExec struct {
	base         *shapeExec
	mu           sync.Mutex
	exampleCalls int
	seq          int
}

func (e *ruleOrderExec) Describe() executor.Descriptor { return e.base.Describe() }

func (e *ruleOrderExec) Start(ctx context.Context, t executor.Task, emit executor.Sink) (executor.Session, error) {
	if strings.Contains(string(t.Schema), `"derived"`) {
		e.mu.Lock()
		e.seq++
		id := fmt.Sprintf("rule-order-example-%d", e.seq)
		e.mu.Unlock()
		emit(map[string]any{"event": "executor_started", "role": t.Role, "model": t.Model, "session_id": id})
		return &ruleOrderExampleSession{exec: e, task: t, id: id}, nil
	}
	return e.base.Start(ctx, t, emit)
}

func (e *ruleOrderExec) external() External {
	return func(project.Role) (executor.Executor, error) { return e, nil }
}

type ruleOrderExampleSession struct {
	exec *ruleOrderExec
	task executor.Task
	id   string
}

func (s *ruleOrderExampleSession) Handle() executor.Handle {
	return executor.Handle{Role: s.task.Role, Executor: executor.ClaudeCode, Version: "claude-code 9.9.9", SessionID: s.id, Resume: executor.ResumeNone}
}
func (s *ruleOrderExampleSession) Close() error { return nil }
func (s *ruleOrderExampleSession) Round(_ context.Context, _ executor.Input) (executor.RoundResult, error) {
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

func ruleOrderPackage(rulesFail bool) map[string]any {
	intent := shpScopedIntentMD
	if rulesFail {
		intent = strings.Replace(intent,
			"- Non-integers raise TypeError. (source: request)",
			"- Non-integers raise TypeError. (assumption confirm the type) (source: request)\n- Even integers return true. (evidence: no/such/file.go) (source: request)",
			1)
	}
	files := []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intent},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": ruleOrderFeature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
	}
	if rulesFail {
		files = append(files, map[string]any{
			"path":    ".kogen/intents/is-even/controls.json",
			"content": `{"correct":{"files":{"calc.js":"// ok\n"}}}`,
		})
	}
	return map[string]any{"files": files}
}

func TestExternalRuleChecksBeforeModelChecks(t *testing.T) {
	parallel(t)
	t.Run("rules fail together with zero model calls", func(t *testing.T) {
		parallel(t)
		f := newShpFx(t)
		f.useExternalShape()
		f.setFeatureReport("report", ruleOrderFeature, "PASSED", 0)
		pkg := ruleOrderPackage(true)
		x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){result(pkg), result(pkg), result(pkg)}}
		w := &ruleOrderExec{base: x}
		f.newSession()
		_, _ = Shape(context.Background(), f.S, ShapeInput{
			Project:  f.Root,
			Tools:    fixtureTools(f.S),
			Slug:     shpSlug,
			Request:  ruleOrderRequest,
			Client:   f.Client,
			External: w.external(),
		})
		if len(x.starts) != 1 {
			t.Fatalf("sessions = %d, want 1", len(x.starts))
		}
		if len(x.inputs) < 2 {
			t.Fatalf("rounds = %d, want at least 2", len(x.inputs))
		}
		fb := x.inputs[1].Feedback
		for _, want := range []string{"no/such/file.go", "controls.json", `"wrong"`, "assumption confirm the type"} {
			if !strings.Contains(fb, want) {
				t.Errorf("first feedback missing %q:\n%s", want, fb)
			}
		}
		if x.decisionCalls != 0 || x.literalCalls != 0 || w.exampleCalls != 0 || x.contractCalls != 0 {
			t.Fatalf("model calls = (decision=%d literal=%d example=%d contract=%d), want all 0",
				x.decisionCalls, x.literalCalls, w.exampleCalls, x.contractCalls)
		}
	})

	t.Run("clean package calls each model check once and publishes", func(t *testing.T) {
		parallel(t)
		f := newShpFx(t)
		f.useExternalShape()
		f.setFeatureReport("report", ruleOrderFeature, "PASSED", 0)
		pkg := ruleOrderPackage(false)
		x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){result(pkg)}}
		w := &ruleOrderExec{base: x}
		f.newSession()
		exit, err := Shape(context.Background(), f.S, ShapeInput{
			Project:  f.Root,
			Tools:    fixtureTools(f.S),
			Slug:     shpSlug,
			Request:  ruleOrderRequest,
			Client:   f.Client,
			External: w.external(),
		})
		if err != nil || exit != 0 {
			t.Fatalf("exit=%d err=%v\n%s", exit, err, f.Stderr.String())
		}
		if !strings.Contains(f.Stdout.String(), "Next: kogen intent approve is-even") {
			t.Fatalf("expected publication, stdout=%s", f.Stdout.String())
		}
		if got := len(shpNamed(f.events(), "submission_refused")); got != 0 {
			t.Fatalf("submission_refused = %d, want 0", got)
		}
		if x.decisionCalls != 1 || x.literalCalls != 0 || w.exampleCalls != 1 || x.contractCalls != 1 {
			t.Fatalf("model calls = (decision=%d literal=%d example=%d contract=%d), want decision=1 literal=0 example=1 contract=1",
				x.decisionCalls, x.literalCalls, w.exampleCalls, x.contractCalls)
		}
	})

	t.Run("carried decisions and step limit fail together with zero model calls", func(t *testing.T) {
		parallel(t)
		ask := dlAsk("Which wording?", map[string]any{"decision": "Return boolean.", "uncertainty": "caller expects bool"})
		intent := strings.Replace(shpScopedIntentMD,
			"- Non-integers raise TypeError. (source: request)",
			"- Use both. (decision: D1, round 1) (decision: D2, round 1) (source: request)", 1)
		pkg := map[string]any{"files": []any{
			map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intent},
			map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": ruleOrderFeature},
			map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps + "\nconst runAll = () => require('node:child_process').execSync('go test ./...');\n"},
		}}
		f := newShpFx(t, shpSubmit("q1", ask), shpUI(1), shpSubmit("c1", pkg), shpSubmit("c2", pkg), shpSubmit("c3", pkg))
		f.setFeatureReport("report", ruleOrderFeature, "PASSED", 0)
		if exit, err := f.shape(ruleOrderRequest); err != nil || exit != 5 {
			t.Fatalf("question run exit=%d err=%v\n%s", exit, err, f.Stderr.String())
		}
		if _, err := f.shape("1: a"); err == nil {
			t.Fatal("refused package was published")
		}
		var fb string
		for _, r := range f.Prov.requests() {
			if out := shpOutputs(r)["c1"]; out != "" {
				fb = out
				break
			}
		}
		for _, want := range []string{"[carried_decisions]", "use one recorded decision per line", "[step_selfcheck]", "step_limit"} {
			if !strings.Contains(fb, want) {
				t.Errorf("first feedback missing %q:\n%s", want, fb)
			}
		}
		if got := len(f.Prov.decisionRequests()) + len(f.Prov.literalRequests()) + len(f.Prov.contractRequests()); got != 0 {
			t.Fatalf("model check requests = %d, want 0", got)
		}
	})
}
