package shape

import (
	"errors"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

func TestClosedShaperInstructions(t *testing.T) {
	t.Parallel()
	got := closedShaperInstructions()
	if n := strings.Count(got, earlierIntentsClosed); n != 1 {
		t.Errorf("replacement text: got %d occurrences, want 1", n)
	}
	if !strings.Contains(got, "are never a reason to block. "+earlierIntentsClosed+" Otherwise submit either") {
		t.Error("got the replacement text out of place, want it where the search passage stood")
	}
	for _, gone := range []string{"search every earlier Intent's", "made false by a removal"} {
		if strings.Contains(got, gone) {
			t.Errorf("got %q in the instructions, want it left out", gone)
		}
		if !strings.Contains(ShaperInstructions(), gone) {
			t.Errorf("ShaperInstructions: missing %q, want it unchanged", gone)
		}
	}
}

func TestNamesEarlierIntent(t *testing.T) {
	f := newShpFx(t)
	f.write(".kogen/intents/print-greeting/intent.md", "# Print greeting\n\nSlug: print-greeting\nAcceptance:\n- features/steps/hello.js\n\nPrint hello.\n")
	f.write(".kogen/intents/current-intent/intent.md", "# Current\n\nSlug: current-intent\nAcceptance:\n- features/steps/current.js\n")
	question := map[string]any{"question": "Which?", "options": []any{map[string]any{"label": "Keep print-greeting"}}}
	answered := func(answer string) []map[string]any {
		return []map[string]any{{"questions": []any{question}, "answers": map[string]any{"1": answer}}}
	}
	for _, tc := range []struct {
		name, request string
		rounds        []map[string]any
		want          bool
	}{
		{name: "no name", request: "Print goodbye."},
		{name: "folder name", request: "Update print-greeting.", want: true},
		{name: "quoted folder name", request: "Update `print-greeting`", want: true},
		{name: "folder path", request: "Look in .kogen/intents/print-greeting/ first", want: true},
		{name: "intent file path", request: "Update .kogen/intents/print-greeting/intent.md.", want: true},
		{name: "acceptance path", request: "Update features/steps/hello.js.", want: true},
		{name: "longer folder name", request: "Print print-greeting-v2 and reprint-greeting."},
		{name: "underscore suffix", request: "Print print-greeting_old."},
		{name: "extension suffix", request: "Read print-greeting.txt and features/steps/hello.json."},
		{name: "longer path", request: "Read features/steps/hello.js.bak and myfeatures/steps/hello.js."},
		{name: "current Intent", request: "Update current-intent and features/steps/current.js."},
		{name: "typed answer", request: "Print goodbye.", rounds: answered("Update print-greeting"), want: true},
		{name: "chosen option", request: "Print goodbye.", rounds: answered("a"), want: true},
		{name: "answer without a name", request: "Print goodbye.", rounds: answered("Goodbye")},
		{name: "unanswered", request: "Print goodbye.", rounds: answered("")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := namesEarlierIntent(f.Root, "current-intent", tc.request, tc.rounds)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExternalShapeFirstPromptAndEarlierIntents(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, request string
		closed        int
	}{
		{name: "request names none", request: "Print goodbye instead of hello.", closed: 2},
		{name: "request names one", request: "Update print-greeting to print goodbye."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t)
			f.write(".kogen/intents/print-greeting/intent.md", "# Print greeting\n\nSlug: print-greeting\nAcceptance:\n\nPrint hello.\n")
			f.git("add", "-A")
			f.git("commit", "-qm", "earlier Intent")
			f.useExternalShape()
			x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
				func(int, string) (executor.RoundResult, error) {
					return executor.RoundResult{}, errors.New("prompt observed")
				},
			}}
			f.shapeWith(x, tc.request)
			if len(x.starts) == 0 {
				t.Fatalf("got no session, want one; stderr: %s", f.Stderr)
			}
			prompt := x.starts[0].Brief.Stable
			if n := strings.Count(prompt, earlierIntentsClosed); n != tc.closed {
				t.Errorf("replacement text: got %d occurrences, want %d", n, tc.closed)
			}
			for _, passage := range []string{"search every earlier Intent's", "are not protected paths for this report", "made false by a removal"} {
				if got, want := strings.Contains(prompt, passage), tc.closed == 0; got != want {
					t.Errorf("prompt carries %q: got %v, want %v", passage, got, want)
				}
			}
		})
	}
}
