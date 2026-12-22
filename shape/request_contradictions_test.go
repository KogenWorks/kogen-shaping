package shape

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestRequestContradictionsRequireVerbatimLines(t *testing.T) {
	entry := func(a, b string) any {
		return map[string]any{"request_quotes": []any{a, b}, "why": "incompatible requirements"}
	}
	args := map[string]any{"request_contradictions": []any{
		entry("Uploads are limited.", "Uploads are unlimited."),
		entry("invented request line", "Uploads are unlimited."),
		entry("Uploads", "Uploads are unlimited."),
		entry("Newest first.", "Oldest first."),
	}}
	got := requestContradictions(args, "Uploads are limited.\nUploads are unlimited.\nNewest first.\nOldest first.")
	if len(got) != 2 {
		t.Fatalf("contradictions: %v", got)
	}
	for i, pair := range [][2]string{{"Uploads are limited.", "Uploads are unlimited."}, {"Newest first.", "Oldest first."}} {
		if !strings.Contains(got[i], pair[0]) || !strings.Contains(got[i], pair[1]) || strings.Index(got[i], pair[0]) >= strings.Index(got[i], pair[1]) {
			t.Fatalf("line %d: %s", i, got[i])
		}
	}
}

func TestShapeIgnoresUngroundedRequestContradiction(t *testing.T) {
	f := newShpFx(t, shpSubmit("one", shpFiles()), shpAck("ack"))
	f.Prov.route = func(req map[string]any) *shpStep {
		if !decisionRequest(req) {
			return nil
		}
		step := shpAnswer(shpCall("check", SubmitDecisionCheckTool, map[string]any{
			"items":                  []any{},
			"request_contradictions": []any{map[string]any{"request_quotes": []any{"Add calc.is_even(n).", "Never add calc.is_even(n)."}, "why": "incompatible"}},
		}))
		return &step
	}
	exit, err := f.shape("Add calc.is_even(n).")
	if err != nil || exit != 0 {
		t.Fatalf("exit %d: %v", exit, err)
	}
	shpEq(t, "published", f.read(refIntentPath), shpScopedIntentMD)
}

const requestTextFixture = "Uploads are limited.\n\nUploads are unlimited."

func (f *shpFx) checkRequestText(request string, x *shapeExec) (RequestTextResult, error) {
	f.t.Helper()
	f.newSession()
	in := RequestTextInput{Project: f.Root, Request: request, Client: f.Client}
	if x != nil {
		in.External = x.external()
	}
	return CheckRequestText(context.Background(), f.S, in)
}

func requestTextCall(id string, args any) shpStep {
	return shpAnswer(shpCall(id, submitRequestCheckTool, args))
}

func requestTextPair(first, second string) map[string]any {
	return map[string]any{"request_contradictions": []any{map[string]any{"request_quotes": []any{first, second}, "why": "incompatible"}}}
}

func TestCheckRequestTextReportsLinesNumbersAndReason(t *testing.T) {
	want := []RequestContradiction{{First: "Uploads are limited.", Second: "Uploads are unlimited.", FirstLine: 1, SecondLine: 3, Why: "incompatible"}}
	answer := requestTextPair("Uploads are limited.", "Uploads are unlimited.")
	for _, external := range []bool{false, true} {
		t.Run(map[bool]string{false: "native", true: "claude-code"}[external], func(t *testing.T) {
			f := newShpFx(t, requestTextCall("answer", answer))
			var x *shapeExec
			if external {
				f.useExternalShape()
				x = &shapeExec{t: t, decision: []func(int, string) (executor.RoundResult, error){result(answer)}}
			}
			got, err := f.checkRequestText(requestTextFixture, x)
			if err != nil || len(got.Findings) != 0 || !reflect.DeepEqual(got.Contradictions, want) {
				t.Fatalf("got %+v, %v; want %+v", got, err, want)
			}
		})
	}
}

func TestRequestContradictionPairsDropUnknownLines(t *testing.T) {
	args := requestTextPair("Uploads are limited.", "Uploads are limited to 5.")
	if got := requestContradictionPairs(args, requestTextFixture); len(got) != 0 {
		t.Fatalf("got %+v, want none", got)
	}
}

func TestCheckRequestTextAnswers(t *testing.T) {
	none := map[string]any{"request_contradictions": []any{}}
	read := shpAnswer(shpCall("read", "read_file", map[string]any{"path": "calc.js"}))
	readOther := shpAnswer(shpCall("other", "read_file", map[string]any{"path": "README.md"}))
	invalid := requestTextCall("invalid", map[string]any{})
	for _, tc := range []struct {
		name          string
		steps         []shpStep
		class, reason string // of the error; empty: an empty list
		asked         int
	}{
		{name: "no contradiction", steps: []shpStep{requestTextCall("a", none)}, asked: 1},
		{name: "null is no contradiction", steps: []shpStep{requestTextCall("a", map[string]any{"request_contradictions": nil})}, asked: 1},
		{name: "corrected answer", steps: []shpStep{requestTextCall("a", map[string]any{}), requestTextCall("b", none)}, asked: 2},
		{name: "read then answer", steps: []shpStep{read, requestTextCall("a", none)}, asked: 2},
		{name: "failed call", steps: []shpStep{{status: 400, code: "invalid_request_error"}}, class: "provider", asked: 1},
		{name: "same invalid answer", steps: []shpStep{requestTextCall("a", map[string]any{}), requestTextCall("b", map[string]any{})}, class: "shape", reason: "request_check_invalid", asked: 2},
		{name: "only repeated reads", steps: []shpStep{read, read, read}, class: "shape", reason: "request_check_invalid", asked: 3},
		{name: "repeated reads with a new one between", steps: []shpStep{read, read, readOther, read, requestTextCall("a", none)}, asked: 5},
		{name: "same invalid answer after a repeated read", steps: []shpStep{read, invalid, read, invalid}, class: "shape", reason: "request_check_invalid", asked: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t, tc.steps...)
			got, err := f.checkRequestText(requestTextFixture, nil)
			if tc.class == "" {
				if err != nil || got.Contradictions == nil || len(got.Contradictions) != 0 {
					t.Fatalf("got %+v, %v; want an empty list", got, err)
				}
			} else {
				var e *sys.Error
				if !errors.As(err, &e) || e.Class != tc.class || tc.reason != "" && e.Reason != tc.reason {
					t.Fatalf("got %+v, %v; want %s/%s", got, err, tc.class, tc.reason)
				}
			}
			if n := len(f.Prov.allRequests()); n != tc.asked {
				t.Fatalf("got %d model calls, want %d", n, tc.asked)
			}
		})
	}
}

func TestCheckRequestTextRefusedRequestReachesNoModel(t *testing.T) {
	f := newShpFx(t)
	got, err := f.checkRequestText("## Acceptance\n1. Four. Outcome: is_even(4) returns true.\n2. Again. Outcome: true is returned by is_even(4).", nil)
	want := []string{"scenarios 1 (request line 2) and 2 (request line 3) have the same observable outcome: merge them into one scenario or give one of them a different outcome"}
	if err != nil || !slices.Equal(got.Findings, want) || len(f.Prov.allRequests()) != 0 {
		t.Fatalf("got %+v, %v, %d model calls; want %q and none", got, err, len(f.Prov.allRequests()), want)
	}
}
