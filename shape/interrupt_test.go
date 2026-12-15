package shape

import (
	"context"
	"errors"
	"testing"

	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestShapeGoalInterrupt(t *testing.T) {
	s := sys.New()
	err := runGoal(s.Context(), nil, func(ctx context.Context, _ []any) (*provider.Response, []any, error) {
		s.Interrupt("SIGINT")
		return nil, nil, ctx.Err()
	}, func(context.Context, *provider.Response) (string, error) { return "", nil })
	var in *sys.Interrupted
	if !errors.As(err, &in) || ExitCode(err) != 130 {
		t.Fatalf("got %v (%T), want SIGINT exit 130", err, err)
	}
}
