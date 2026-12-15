package shape

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/provider"
)

func TestAnswerGoalFeedback(t *testing.T) {
	for _, repair := range []bool{false, true} {
		t.Run(fmt.Sprint("repair=", repair), func(t *testing.T) {
			requests, checks := 0, 0
			missing := errors.New("missing scenario verdict")
			goal := answerGoal{tool: "review", invalid: errors.New, parse: func(args map[string]any) error {
				checks++
				if args["verdict"] == nil {
					return missing
				}
				return nil
			}}
			err := goal.native(context.Background(), provider.Request{}, func(req provider.Request) (*provider.Response, error) {
				requests++
				args := map[string]any{}
				if requests == 2 {
					if !strings.Contains(fmt.Sprint(req.Input), missing.Error()) {
						t.Fatalf("missing detail in %v", req.Input)
					}
					if repair {
						args["verdict"] = "confirmed"
					}
				} else if requests > 2 {
					t.Fatal("unexpected request")
				}
				return &provider.Response{Items: []map[string]any{shpCall(fmt.Sprint(requests), "review", args)}}, nil
			})
			if requests != 2 || repair && (checks != 2 || err != nil) || !repair && (checks != 1 || err != missing) {
				t.Fatalf("requests %d checks %d error %v", requests, checks, err)
			}
		})
	}
}
