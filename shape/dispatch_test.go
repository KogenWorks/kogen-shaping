package shape

import (
	"context"
	"testing"
)

func TestDispatchKeepsOriginalRequestAcrossQuestions(t *testing.T) {
	f := newShpFx(t, shpSubmit("q", map[string]any{
		"questions": []any{shpQuestion("Which wording?", "short", "full"), shpQuestion("Which color?", "red", "blue")},
	}), shpUI(2))
	run := func(original, input string) (int, error) {
		f.newSession()
		return Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Tools: fixtureTools(f.S), Slug: shpSlug, Request: input, DispatchRequest: original, Client: f.Client, Now: f.Now})
	}
	const task = "Add calc.is_even(n)."
	code, err := run(task, "Change the archive.")
	shpWantError(t, err, "knowledge", "request_changed", "another request", 3)
	shpEq(t, "exit", code, 3)
	shpEq(t, "calls", len(f.Prov.requests()), 0)
	if code, err = run(task, task); code != 5 || err != nil {
		t.Fatalf("start %d %v", code, err)
	}
	const checkpoint = ".kogen/local/shaping/is-even/state.json"
	before, calls := f.read(checkpoint), len(f.Prov.requests())
	code, err = run("Change the archive.", "1: a")
	shpWantError(t, err, "knowledge", "request_changed", "another request", 3)
	shpEq(t, "exit", code, 3)
	refText(t, "unchanged checkpoint", f.read(checkpoint), before)
	if code, err = run(task, "1: a"); code != 5 || err != nil {
		t.Fatalf("partial answer %d %v", code, err)
	}
	shpEq(t, "calls after partial", len(f.Prov.requests()), calls)
	if f.read(checkpoint) == before {
		t.Fatal("partial answer was not recorded")
	}
}
