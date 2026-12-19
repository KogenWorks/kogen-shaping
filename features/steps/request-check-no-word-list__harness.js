'use strict';
// The Go source of the request-check-no-word-list acceptance harness, compiled into
// the shape package's tests through a Go overlay as
// shape/request_check_no_word_list_acceptance_test.go.
// Contains no backquote and no dollar-brace so String.raw preserves it byte for byte.
module.exports = String.raw`package shape

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

const (
	rcnwQuotedLines = "Update kogen-setup.\n\n## Acceptance\n" +
		"1. An extra flag containing a space or a quote (\x60--name=a b\x60, \x60--x='y'\x60) reaches the command as one literal argument.\n" +
		"2. Phoenix list form: with \x60-- --no-html --no-assets\x60 the recorded create command is \x60mix phx.new <app> ... --no-html --no-assets\x60 (assert the command line with a fake \x60mix\x60), and the template, \x60make check\x60 and first-commit steps still run after it.\n"

	rcnwNoOutcome = "Update the CLI.\n\n## Acceptance\n" +
		"1. Existing behavior. Outcome: the command exits 0.\n" +
		"2. The flag.\n"

	rcnwAllOutcomes = "Add it to \x60calc.js\x60.\n\n## Acceptance\n" +
		"1. Evenness. Outcome: is_even(4) returns true.\n" +
		"2. Oddness. Outcome: is_even(3) returns false.\n"

	rcnwSameOutcome = "Add it to \x60calc.js\x60.\n\n## Acceptance\n" +
		"1. First. Outcome: is_even(4) returns true.\n" +
		"2. Second. Outcome: is_even(4) returns true.\n"

	rcnwUnlandedDep = "Depends-on: product-index\n\n## Acceptance\n" +
		"1. Existing behavior. Outcome: x is 1.\n"
)

func rcnwObserveShape(t *testing.T, request string, initGit bool) map[string]any {
	f := newShpFx(t, shpSubmit("b1", map[string]any{
		"blocked": map[string]any{"paths": []string{".kogen/project.yaml"}, "reason": "stop after first shaper call"},
	}))
	f.signIn()
	if initGit {
		git := func(args ...string) {
			t.Helper()
			cmd := exec.Command("git", append([]string{"-C", f.Root}, args...)...)
			cmd.Env = append(os.Environ(),
				"GIT_CONFIG_GLOBAL="+os.DevNull,
				"GIT_CONFIG_NOSYSTEM=1",
				"GIT_AUTHOR_NAME=t",
				"GIT_AUTHOR_EMAIL=t@t.invalid",
				"GIT_COMMITTER_NAME=t",
				"GIT_COMMITTER_EMAIL=t@t.invalid",
			)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		git("commit", "-q", "--allow-empty", "-m", "Add search", "-m", "Kogen-Intent: knowledge-search")
	}
	findings := requestFindings(f.Root, request)
	if findings == nil {
		findings = []string{}
	}
	_, err := f.shape(request)
	output := f.Stdout.String() + f.Stderr.String()
	if err != nil {
		output += "\n" + err.Error()
		if e, ok := sys.AsError(err); ok {
			output += "\n" + strings.Join(e.Lines, "\n")
		}
	}
	reqs := f.Prov.requests()
	shaperBody := ""
	if len(reqs) > 0 {
		shaperBody = shpBody(reqs[0])
	}
	protected, _ := project.Protected(f.Root, f.cfg())
	blocks, berr := contextBlocks(promptInput{
		root:      f.Root,
		slug:      shpSlug,
		cfg:       f.cfg(),
		state:     &state{Request: request},
		protected: protected,
		selected:  "x",
	})
	contextText := ""
	if berr == nil && len(blocks) > 0 {
		if m, ok := blocks[0].(map[string]any); ok {
			contextText, _ = m["text"].(string)
		}
	}
	return map[string]any{
		"findings":     findings,
		"calls":        len(reqs),
		"refused":      strings.Contains(output, "request/needs_rewrite"),
		"output":       output,
		"context_text": contextText,
		"shaper_body":  shaperBody,
	}
}

func (f *shpFx) cfg() *project.Config {
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		f.t.Fatalf("load config: %v", err)
	}
	return cfg
}

func TestRequestCheckNoWordListAcceptance(t *testing.T) {
	out := os.Getenv("RCNW_OUT")
	if out == "" {
		t.Fatal("request-check-no-word-list: RCNW_OUT is empty")
	}
	longName := "Add it.\n\n## Acceptance\n1. " + strings.Repeat("word ", 50) + "Outcome: x is 1.\n"
	cases := []struct {
		name    string
		request string
		initGit bool
	}{
		{"quoted-lines", rcnwQuotedLines, false},
		{"no-outcome", rcnwNoOutcome, false},
		{"all-outcomes", rcnwAllOutcomes, false},
		{"long-name", longName, false},
		{"unlanded-dep", rcnwUnlandedDep, true},
		{"same-outcome", rcnwSameOutcome, false},
	}
	var mu sync.Mutex
	seen := map[string]any{}
	t.Run("cases", func(t *testing.T) {
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				obs := rcnwObserveShape(t, tc.request, tc.initGit)
				mu.Lock()
				seen[tc.name] = obs
				mu.Unlock()
			})
		}
	})
	b, err := json.MarshalIndent(seen, "", "  ")
	if err == nil {
		err = os.WriteFile(out, b, 0o644)
	}
	if err != nil {
		t.Fatalf("request-check-no-word-list: writing observations to %s: %v", out, err)
	}
}
`;
