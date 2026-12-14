package shape

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
)

type pendingExec struct {
	*shapeExec
	resumed     int
	unavailable bool
}
type pendingSession struct{ executor.Session }

func (s pendingSession) QuestionCheckpoint() (json.RawMessage, error) {
	return json.Marshal(s.Handle().SessionID)
}

func (x *pendingExec) Start(ctx context.Context, task executor.Task, sink executor.Sink) (executor.Session, error) {
	s, e := x.shapeExec.Start(ctx, task, sink)
	return pendingSession{s}, e
}

func (x *pendingExec) ResumeQuestion(ctx context.Context, task executor.Task, sink executor.Sink, data json.RawMessage) (executor.Session, error) {
	x.resumed++
	if x.unavailable {
		return nil, errors.New("missing saved conversation")
	}
	if string(data) != `"shape-session-1"` {
		x.t.Fatalf("wrong saved session: %s", data)
	}
	return pendingSession{&shapeSession{x: x.shapeExec, task: task, emit: sink, id: "shape-session-1"}}, nil
}

func TestSavedExternalQuestion(t *testing.T) {
	for _, mode := range []string{"complete", "unavailable", "drift", "interrupted", "followup"} {
		t.Run(mode, func(t *testing.T) {
			f := newShpFx(t)
			f.useExternalShape()
			x := &pendingExec{shapeExec: &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
				result(map[string]any{"questions": []any{shpQuestion("What should is_even do with a non-integer?", "raise TypeError", "return False"), shpQuestion("How should it be named?", "snake_case", "camelCase")}}),
				result(map[string]any{"items": []any{map[string]any{"number": 1, "class": "ui_ux", "why": "behavior"}, map[string]any{"number": 2, "class": "ui_ux", "why": "naming"}}}),
				result(shpFiles()),
				result(map[string]any{"files": []any{map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature}}}),
			}}}
			run := func(text string) (int, error) {
				f.newSession()
				return Shape(t.Context(), f.S, ShapeInput{Project: f.Root, Tools: fixtureTools(f.S), Slug: shpSlug, Request: text, Client: f.Client, External: func(project.Role) (executor.Executor, error) { return x, nil }})
			}
			if code, err := run("Add calc.is_even(n)."); err != nil || code != 5 {
				t.Fatalf("initial %d %v", code, err)
			}
			if code, err := run("1: a"); err != nil || code != 5 || x.calls != 2 || x.resumed != 0 {
				t.Fatalf("partial %d %v calls=%d", code, err, x.calls)
			}
			switch mode {
			case "followup":
				x.rounds = append(x.rounds[:2], append([]func(int, string) (executor.RoundResult, error){
					result(map[string]any{"questions": []any{shpQuestion("Which heading?", "Compact", "Expanded")}}),
					result(map[string]any{"items": []any{map[string]any{"number": 1, "class": "ui_ux", "why": "display"}}}),
				}, x.rounds[2:]...)...)
			case "unavailable":
				x.unavailable = true
			case "drift":
				f.write(".kogen/local/knowledge/shape.md", "changed knowledge")
			case "interrupted":
				x.rounds[2] = func(int, string) (executor.RoundResult, error) { return executor.RoundResult{}, context.Canceled }
			}
			code, err := run("2: is_even")
			switch mode {
			case "followup":
				if err != nil || code != 5 {
					t.Fatalf("second question %d %v", code, err)
				}
				code, err = run("1: b")
				if err != nil || code != 0 {
					t.Fatalf("second answer %d %v", code, err)
				}
				shpEq(t, "resumes", x.resumed, 2)
				if len(x.inputs) < 5 || !strings.Contains(x.inputs[4].Feedback, "1: Expanded") || strings.Contains(x.inputs[4].Feedback, "raise TypeError") {
					t.Fatal("expected only the new answer")
				}
			case "unavailable", "drift":
				if err == nil || x.calls != 2 {
					t.Fatalf("expected pre-inference refusal, got %d %v calls=%d", code, err, x.calls)
				}
				if mode == "drift" {
					shpEq(t, "changed guidance", x.resumed, 0)
				} else {
					shpEq(t, "missing session", x.resumed, 1)
				}
				shapeAbsent(t, f)
			case "interrupted":
				if err == nil || x.calls != 3 {
					t.Fatalf("expected interrupted round, got %d %v calls=%d", code, err, x.calls)
				}
				_, err = run("1: a\n2: is_even")
				shpWantError(t, err, "shape", "question_custody_answer_dispatched", "Keep the checkpoint", 1)
				shpEq(t, "sent only once", x.calls, 3)
			default:
				if err != nil || code != 0 {
					t.Fatalf("completion %d %v %s", code, err, f.Stderr)
				}
				shpEq(t, "resumes", x.resumed, 1)
				if len(x.inputs) < 3 || !strings.Contains(x.inputs[2].Feedback, "1: raise TypeError (answer: 1: a)\nanswer: 2: is_even") {
					t.Fatal("missing answers")
				}
				shpEq(t, "feature", f.read(".kogen/intents/is-even/acceptance.feature"), shpFeature)
			}
			expected := 2
			if mode == "followup" {
				expected++
			}
			shpEq(t, "original main session and independent helpers only", len(x.starts), expected)
			noNativeRequests(t, f)
		})
	}
}
