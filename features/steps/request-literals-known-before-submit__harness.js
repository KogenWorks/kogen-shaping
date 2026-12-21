'use strict';
// The Go source of the request-literals-known-before-submit acceptance harness, compiled into
// the shape package's tests through a Go overlay as
// shape/request_literals_known_before_submit_acceptance_test.go.
// Contains no backquote and no dollar-brace so String.raw preserves it byte for byte.
module.exports = String.raw`package shape

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

const (
	rlkbsCodeRequest = "Format output with \x60--max-width 80\x60.\n\n\x60\x60\x60\nwidth: 80\n\x60\x60\x60\n"
	rlkbsSpanRequest = "Format output with \x60--max-width 80\x60."
	rlkbsPlain       = "Add calc.is_even(n)."
)

func rlkbsContextText(t *testing.T, request string) string {
	t.Helper()
	f, sh := newGuardedShaping(t)
	protected, err := project.Protected(f.Root, sh.cfg)
	if err != nil {
		t.Fatalf("protected: %v", err)
	}
	blocks, err := contextBlocks(promptInput{
		root:      f.Root,
		slug:      shpSlug,
		cfg:       sh.cfg,
		state:     &state{Request: request},
		protected: protected,
		selected:  "x",
	})
	if err != nil {
		t.Fatalf("contextBlocks: %v", err)
	}
	if len(blocks) == 0 {
		return ""
	}
	m, _ := blocks[0].(map[string]any)
	text, _ := m["text"].(string)
	return text
}

func rlkbsObserveFirstInput(t *testing.T) map[string]any {
	f := newShpFx(t, shpSubmit("b1", map[string]any{
		"blocked": map[string]any{"paths": []string{".kogen/project.yaml"}, "reason": "stop after first shaper call"},
	}))
	f.shape(rlkbsCodeRequest)
	body := ""
	if reqs := f.Prov.requests(); len(reqs) > 0 {
		body = shpBody(reqs[0])
	}
	return map[string]any{
		"with_literals_context": rlkbsContextText(t, rlkbsCodeRequest),
		"plain_context":         rlkbsContextText(t, rlkbsPlain),
		"first_shaper_body":     body,
	}
}

func rlkbsObserveMissingLiteral(t *testing.T) map[string]any {
	withDup := shpFiles()
	withDup["literals"] = []any{"--max-width 80"}
	f := newShpFx(t,
		pfInspectAnd(cpCheck("c1", shpFiles())),
		cpCheck("c2", withDup),
	)
	f.shape(rlkbsSpanRequest)
	reqs := f.Prov.requests()
	out1, out2 := "", ""
	if len(reqs) > 1 {
		out1 = shpOutputs(reqs[1])["c1"]
	}
	if len(reqs) > 2 {
		out2 = shpOutputs(reqs[2])["c2"]
	}
	return map[string]any{
		"without_literals":        out1,
		"with_duplicate_literals": out2,
		"refusals":                len(shpNamed(f.events(), "submission_refused")),
		"model_calls":             len(f.Prov.decisionRequests()) + len(f.Prov.literalRequests()) + len(f.Prov.contractRequests()),
		"wrote_intent":            f.exists(pfIntentPath),
	}
}

func rlkbsObservePresentLiteral(t *testing.T) map[string]any {
	pkg := shpFiles()
	pkg["files"].([]any)[0].(map[string]any)["content"] = strings.Replace(
		shpScopedIntentMD,
		"calc.is_even(n) returns True for even integers.",
		"calc.is_even(n) returns True for even integers with --max-width 80.",
		1,
	)
	f := newShpFx(t, pfInspectAnd(cpCheck("c1", pkg)))
	f.shape(rlkbsSpanRequest)
	reqs := f.Prov.requests()
	out := ""
	if len(reqs) > 1 {
		out = shpOutputs(reqs[1])["c1"]
	}
	return map[string]any{
		"answer":       out,
		"refusals":     len(shpNamed(f.events(), "submission_refused")),
		"model_calls":  len(f.Prov.decisionRequests()) + len(f.Prov.literalRequests()) + len(f.Prov.contractRequests()),
		"wrote_intent": f.exists(pfIntentPath),
	}
}

func rlkbsObservePlainRequest(t *testing.T) map[string]any {
	badControls := shpFiles()
	badControls["files"] = append(badControls["files"].([]any), pfFile(".kogen/intents/is-even/controls.json", "{not json"))
	f := newShpFx(t,
		pfInspectAnd(cpCheck("c1", shpFiles())),
		cpCheck("c2", badControls),
	)
	f.shape(rlkbsPlain)
	reqs := f.Prov.requests()
	cleanOut, badOut := "", ""
	if len(reqs) > 1 {
		cleanOut = shpOutputs(reqs[1])["c1"]
	}
	if len(reqs) > 2 {
		badOut = shpOutputs(reqs[2])["c2"]
	}
	return map[string]any{
		"clean_answer": cleanOut,
		"bad_answer":   badOut,
		"refusals":     len(shpNamed(f.events(), "submission_refused")),
		"model_calls":  len(f.Prov.decisionRequests()) + len(f.Prov.literalRequests()) + len(f.Prov.contractRequests()),
		"wrote_intent": f.exists(pfIntentPath),
	}
}

func TestRequestLiteralsKnownBeforeSubmitAcceptance(t *testing.T) {
	out := os.Getenv("RLKBS_OUT")
	if out == "" {
		t.Fatal("request-literals-known-before-submit: RLKBS_OUT is empty")
	}
	seen := map[string]any{
		"first-input":     rlkbsObserveFirstInput(t),
		"missing-literal": rlkbsObserveMissingLiteral(t),
		"present-literal": rlkbsObservePresentLiteral(t),
		"plain-request":   rlkbsObservePlainRequest(t),
	}
	b, err := json.MarshalIndent(seen, "", "  ")
	if err == nil {
		err = os.WriteFile(out, b, 0o644)
	}
	if err != nil {
		t.Fatalf("request-literals-known-before-submit: writing observations to %s: %v", out, err)
	}
}
`;
