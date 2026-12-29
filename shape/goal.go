package shape

import (
	"context"
	"errors"
	"reflect"

	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/loop"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
)

type modelRequest func(context.Context, []any) (*provider.Response, []any, error)

func (request modelRequest) Request(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
	return request(ctx, r.Input)
}

var stopped = errors.New("shape stopped before reaching its goal")

func runGoal(ctx context.Context, input []any, request modelRequest, check func(context.Context, *provider.Response) (string, error)) error {
	var response *provider.Response
	g := loop.GoalLoop{
		Requester: request,
		Hooks: loop.Hooks{
			AfterResponse: func(_ context.Context, r *provider.Response, _ []any) error { response = r; return nil },
			HandleCall: func(context.Context, tools.Call) (loop.Handled, error) {
				return loop.Handled{Handled: true, Terminal: true}, nil
			},
		},
		Goal: func(ctx context.Context) ([]string, error) {
			why, err := check(ctx, response)
			if err != nil || why == "" {
				return nil, err
			}
			return []string{why}, nil
		},
	}
	result, err := g.Run(ctx, input)
	if err != nil {
		return err
	}
	if result.Outcome != loop.GoalReached {
		return sys.Fail("shape", "goal_unchanged", result.Unmet[0], 1)
	}
	return nil
}

func (x *extSession) runGoal(ctx context.Context, first string, prepare func(string) (string, error), check func(executor.RoundResult) (string, error)) error {
	feedback := first
	var res executor.RoundResult
	return runGoal(ctx, nil, func(ctx context.Context, _ []any) (*provider.Response, []any, error) {
		var err error
		if prepare != nil {
			feedback, err = prepare(feedback)
			if err != nil {
				return nil, nil, err
			}
		}
		res, err = x.round(ctx, feedback)
		if err != nil {
			return nil, nil, err
		}
		return &provider.Response{Items: []map[string]any{{"role": "assistant", "content": string(res.Structured)}}}, nil, nil
	}, func(context.Context, *provider.Response) (string, error) {
		var err error
		feedback, err = check(res)
		return feedback, err
	})
}

type answerGoal struct {
	tool     string
	invalid  func(string) error
	parse    func(map[string]any) error
	previous map[string]any
	failure  error
	// followUp, when set, is asked about each valid answer: a question to put to the session
	// before an answer is taken, or "". It refuses nothing: the same answer stays valid.
	followUp func() string
}

func (a *answerGoal) check(args map[string]any) (string, error) {
	if a.failure != nil && reflect.DeepEqual(args, a.previous) {
		return "", a.failure
	}
	a.previous = args
	a.failure = a.parse(args)
	if a.failure != nil {
		return a.failure.Error(), nil
	}
	if a.followUp != nil {
		return a.followUp(), nil
	}
	return "", nil
}

func (a *answerGoal) reject(why string) (string, error) {
	err := a.invalid(why)
	if a.failure != nil && a.failure.Error() == err.Error() {
		return "", a.failure
	}
	a.previous = nil
	a.failure = err
	return err.Error(), nil
}

func (a *answerGoal) external(ctx context.Context, x *extSession) error {
	repeats := readinessRepeats{}
	return x.runGoal(ctx, "", nil, func(res executor.RoundResult) (string, error) {
		if res.Ending != executor.EndFinish {
			a.failure = a.invalid("the session ended without a result")
			return "", a.failure
		}
		args, err := submissionArgs(res.Structured)
		if err != nil {
			feedback, rerr := a.reject("not a JSON object")
			if rerr == nil && feedback != "" && repeats.note(feedback) >= readinessRepeatLimit {
				return "", executor.RoundLimit(x.rounds)
			}
			return feedback, rerr
		}
		feedback, cerr := a.check(args)
		if cerr == nil && feedback != "" && repeats.note(feedback) >= readinessRepeatLimit {
			return "", executor.RoundLimit(x.rounds)
		}
		return feedback, cerr
	})
}

func (a *answerGoal) native(ctx context.Context, req provider.Request, send func(provider.Request) (*provider.Response, error)) error {
	return runGoal(ctx, req.Input, func(ctx context.Context, input []any) (*provider.Response, []any, error) {
		req.Input = input
		resp, err := send(req)
		return resp, input, err
	}, func(ctx context.Context, resp *provider.Response) (string, error) {
		calls := tools.Calls(resp.Items)
		if len(calls) != 1 || calls[0].Name != a.tool {
			return a.reject("expected one " + a.tool + " call")
		}
		return a.check(calls[0].Args())
	})
}
