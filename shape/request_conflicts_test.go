package shape

import (
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

const (
	rcEven     = "Print even."
	rcYes      = "Print yes."
	rcKeep     = "Keep the log."
	rcDrop     = "Drop the log."
	rcRequest  = "Say whether a number is even.\n\n" + rcEven + "\n" + rcYes + "\n" + rcKeep + "\n" + rcDrop
	rcQuestion = "Which word should a caller see?"
	rcAsked    = "The request contradicts itself: line 3 \"Print even.\" and line 4 \"Print yes.\" cannot both hold. Which word should a caller see?"
	rcState    = ".kogen/local/shaping/is-even/"
)

// rcEntry is an entry about two lines with everything a question for a person needs.
func rcEntry(first, second string) map[string]any {
	return map[string]any{"request_quotes": []any{first, second}, "why": "one run prints one word",
		"question": rcQuestion, "options": []any{"Keep even", "Change to yes"}}
}

// rcReported is a pair as the decision check reports it for a person.
func rcReported(first, second string) map[string]any {
	m := rcEntry(first, second)
	m["needs_person"] = true
	return m
}

func rcConflicts(entries ...any) map[string]any {
	return map[string]any{"request_conflicts": entries}
}

func rcFilesWith(entries ...any) map[string]any {
	args := shpFiles()
	args["request_conflicts"] = entries
	return args
}

// rcFx scripts the shaper's submissions c1, c2, ... and the answer of every decision check.
func rcFx(t *testing.T, reported []any, submissions ...map[string]any) *shpFx {
	t.Helper()
	var steps []shpStep
	for i, s := range submissions {
		steps = append(steps, shpSubmit("c"+string(rune('1'+i)), s))
	}
	f := newShpFx(t, steps...)
	f.setReport("PASSED", 0)
	f.Prov.route = func(req map[string]any) *shpStep {
		var step shpStep
		switch {
		case slices.Contains(shpToolNames(req), SubmitQuestionCheckTool):
			step = shpUI(1)
		case reported != nil && decisionRequest(req):
			step = shpAnswer(shpCall("decision", SubmitDecisionCheckTool, map[string]any{"items": []any{}, "request_contradictions": reported}))
		default:
			return nil
		}
		return &step
	}
	return f
}

// rcWantQuestion checks that exactly the one question about lines 3 and 4 is saved.
func rcWantQuestion(t *testing.T, f *shpFx, exit int, err error) {
	t.Helper()
	if err != nil || exit != 5 {
		t.Fatalf("Shape: got exit %d, error %v, want exit 5", exit, err)
	}
	list := f.questionsDoc()["questions"].([]any)
	shpEq(t, "saved questions", len(list), 1)
	q := list[0].(map[string]any)
	shpEq(t, "question", q["question"].(string), rcAsked)
	var labels []string
	for _, o := range q["options"].([]any) {
		m := o.(map[string]any)
		labels = append(labels, m["label"].(string))
		if m["recommended"] != false {
			t.Fatalf("option %v: got recommended, want none", m["label"])
		}
	}
	shpEq(t, "options", strings.Join(labels, "|"), "Keep even|Change to yes")
}

func rcWantReady(t *testing.T, f *shpFx, exit int, err error) {
	t.Helper()
	if err != nil || exit != 0 {
		t.Fatalf("Shape: got exit %d, error %v, want exit 0", exit, err)
	}
	if !f.exists(".kogen/intents/is-even/intent.md") || f.exists(rcState+questionsFile) {
		t.Fatal("end of Shape: got no published Intent or a saved question, want a ready Intent")
	}
}

func TestRequestConflictIsAskedAtOnce(t *testing.T) {
	f := rcFx(t, nil, rcConflicts(rcEntry(rcYes, rcEven)))
	exit, err := f.shape(rcRequest)
	rcWantQuestion(t, f, exit, err)
	shpEq(t, "model requests", len(f.Prov.allRequests()), 1)
	if f.exists(".kogen/intents/is-even") {
		t.Fatal("Intent folder: got one, want none")
	}
}

func TestIncompleteRequestConflictIsRefused(t *testing.T) {
	without := func(key string, value any) map[string]any {
		e := rcEntry(rcEven, rcYes)
		if value == nil {
			delete(e, key)
		} else {
			e[key] = value
		}
		return e
	}
	cases := []struct {
		name    string
		entries []any
		want    []string
	}{
		{"part of a line", []any{rcEntry("Print", rcYes)}, []string{"entry 1: request_quotes"}},
		{"no question", []any{without("question", nil)}, []string{"entry 1: question"}},
		{"no options", []any{without("options", nil)}, []string{"entry 1: options"}},
		{"a repeated option", []any{without("options", []any{"Keep even", "Keep even", ""})}, []string{"entry 1: options"}},
		{"every entry", []any{without("question", " "), rcEntry(rcKeep, rcDrop), without("options", nil)}, []string{"entry 1: question", "entry 3: options"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := rcFx(t, nil, rcConflicts(tc.entries...), shpFiles())
			exit, err := f.shape(rcRequest)
			rcWantReady(t, f, exit, err)
			var refusal string
			for _, req := range f.Prov.allRequests() {
				if out, ok := shpOutputs(req)["c1"]; ok {
					refusal = out
					break
				}
			}
			shpContains(t, "refusal", refusal, "invalid submission:")
			for _, want := range tc.want {
				shpContains(t, "refusal", refusal, want)
			}
		})
	}
}

func TestDecisionCheckAsksAPersonAboutTheRequest(t *testing.T) {
	f := rcFx(t, []any{rcReported(rcEven, rcYes)}, shpFiles())
	exit, err := f.shape(rcRequest)
	rcWantQuestion(t, f, exit, err)
	if f.exists(".kogen/intents/is-even") || !f.exists(rcState+"proposed/.kogen/intents/is-even/intent.md") {
		t.Fatal("draft: got it published or lost, want it kept in the shaping folder only")
	}
}

func TestTechnicalRequestContradictionEndsShape(t *testing.T) {
	technical := rcReported(rcKeep, rcDrop)
	technical["needs_person"] = false
	unmarked := rcEntry(rcEven, rcYes)
	cases := []struct {
		name     string
		reported []any
		listed   []string
	}{
		{"technical", []any{technical}, []string{rcKeep}},
		{"without needs_person", []any{unmarked}, []string{rcEven}},
		{"beside a pair for a person", []any{rcReported(rcEven, rcYes), technical}, []string{rcEven, rcKeep}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := rcFx(t, tc.reported, shpFiles())
			exit, err := f.shape(rcRequest)
			e, ok := sys.AsError(err)
			if !ok || e.Class != "intent" || e.Reason != "not_ready" || e.Exit != 1 {
				t.Fatalf("Shape: got exit %d, error %v, want intent/not_ready", exit, err)
			}
			shpContains(t, "error", e.Error(), "the request contradicts itself")
			for _, line := range tc.listed {
				shpContains(t, "error lines", strings.Join(e.Lines, "\n"), "Request contradiction: \""+line+"\"")
			}
			if f.exists(rcState + questionsFile) {
				t.Fatal("questions file: got one, want none")
			}
		})
	}
}

func TestAbsentAndEmptyRequestConflictsChangeNothing(t *testing.T) {
	calls := map[string]int{}
	for name, args := range map[string]map[string]any{"absent": shpFiles(), "empty": rcFilesWith()} {
		f := rcFx(t, nil, args)
		exit, err := f.shape(rcRequest)
		rcWantReady(t, f, exit, err)
		calls[name] = len(f.Prov.allRequests())
	}
	shpEq(t, "model requests with an empty list", calls["empty"], calls["absent"])
}

func TestAnsweredRequestConflictIsSettled(t *testing.T) {
	for name, pair := range map[string][2]string{"same order": {rcEven, rcYes}, "other order": {rcYes, rcEven}} {
		t.Run(name, func(t *testing.T) {
			// Even a later report of the pair as technical is ignored.
			late := rcReported(pair[0], pair[1])
			late["needs_person"] = false
			f := rcFx(t, []any{late}, rcConflicts(rcEntry(rcEven, rcYes)), rcFilesWith(rcEntry(pair[0], pair[1])))
			exit, err := f.shape(rcRequest)
			rcWantQuestion(t, f, exit, err)
			exit, err = f.shape("1: a")
			rcWantReady(t, f, exit, err)
		})
	}
}

func TestRequestConflictAnswerRestartsAnUnresumableExecutor(t *testing.T) {
	f := newShpFx(t)
	f.useExternalShape()
	f.setReport("PASSED", 0)
	uiux := map[string]any{"items": []any{map[string]any{"number": 1, "class": "ui_ux", "why": "wording"}}}
	x := &shapeExec{t: t}
	x.rounds = append(x.rounds, result(rcConflicts(rcEntry(rcEven, rcYes))),
		result(map[string]any{"questions": []any{shpQuestion("Which wording?", "short", "full")}}), result(uiux))

	exit, err := f.shapeWith(x, rcRequest)
	rcWantQuestion(t, f, exit, err)

	exit, err = f.shapeWith(x, "1: a")
	if err != nil || exit != 5 {
		t.Fatalf("answer: got exit %d, error %v, want the next question", exit, err)
	}
	brief := x.starts[1].Brief.Stable + "\n" + x.starts[1].Brief.Dynamic
	for _, want := range []string{rcRequest, rcAsked, "answer: 1: a"} {
		shpContains(t, "brief of the new conversation", brief, want)
	}

	_, err = f.shapeWith(x, "1: a")
	shpWantError(t, err, "shape", "question_custody_external_unresumable", "cannot reopen the saved conversation", 1)
}

func TestBothInstructionsSayWhatAConflictIs(t *testing.T) {
	_, list, found := strings.Cut(ShaperInstructions(), "\nHow to shape:\n- ")
	if !found {
		t.Fatal("shaper instructions: got no list \"How to shape\", want one")
	}
	first, _, _ := strings.Cut(list, "\n- ")
	shpContains(t, "first step", first, "compare the request's lines")
	for _, sentence := range []string{
		"Two lines conflict only when no reasonable reading lets one change satisfy both.",
		"A statement of fact, missing information and an open choice are not conflicts.",
	} {
		shpContains(t, "first step", first, sentence)
		shpContains(t, "decision check instructions", decisionInstructions, sentence)
	}
}
