'use strict';
// Acceptance steps of failure-mode-assertion-accepts-step-keyword: compile a small Go test harness
// into package shape via go test -overlay, run it once and assert on the JSON observations.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, Then} = require('@cucumber/cucumber');

const P = 'failure-mode-assertion-accepts-step-keyword: ';
const TARGET = 'shape/failure_mode_assertion_accepts_step_keyword_acceptance_test.go';

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

const GO = String.raw`package shape

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

const fmaskDeferral = "{\"deferred\":\"too large to write within the shaping budget\",\"unproven\":[{\"scenario\":\"Even numbers\",\"needs\":\"big.dat\"},{\"scenario\":\"Odd numbers\",\"needs\":\"big.dat\"}]}\n"

func fmaskFilesWithDeferral() map[string]any {
	m := shpFiles()
	list := m["files"].([]any)
	list = append(list, map[string]any{"path": ".kogen/intents/is-even/controls.json", "content": fmaskDeferral})
	m["files"] = list
	return m
}

func fmaskReview(id string, modes []any) shpStep {
	args := map[string]any{
		"findings":      []any{},
		"environment":   []any{},
		"properties":    []any{},
		"guarantees":    []any{map[string]any{"property": "deliver exactly once", "request": "deliver exactly once", "needs_interrupted": false}},
		"failure_modes": modes,
	}
	return shpAnswer(shpCall(id, SubmitContractReviewTool, args))
}

func fmaskMode(direction, scenario, assertion string) map[string]any {
	return map[string]any{
		"property":             "deliver exactly once",
		"direction":            direction,
		"wrong_implementation": "wrong " + direction,
		"scenario":             scenario,
		"assertion":            assertion,
	}
}

func fmaskFeedback(f *shpFx) string {
	reqs := f.Prov.requests()
	if len(reqs) < 2 {
		return ""
	}
	return shpOutputs(reqs[1])["c1"]
}

func TestFailureModeAssertionAcceptance(t *testing.T) {
	obs := map[string]any{}

	// 1. Then keyword accepted (direct auditFailureLines on request example + end-to-end Shape run).
	endpointFeature := "Feature: Endpoint\n  Scenario: Start once\n    Given x: the service starts\n    Then x: the endpoint is started exactly 1 time\n"
	endpointScenarios, err := project.ParseGherkin(endpointFeature)
	if err != nil {
		t.Fatal(err)
	}
	endpointEv := contractEvidence{
		request:  "The endpoint is started exactly 1 time.",
		failures: map[string][]string{"Start once": {"boom"}},
	}
	endpointG := []auditGuarantee{{"start once", "started exactly 1 time", false}}
	sh := &shaping{}
	directLines, _ := sh.auditFailureLines(endpointEv, endpointScenarios, auditReport{
		guarantees: endpointG,
		modes: []auditFailureMode{
			{"start once", directionTooMuch, "starts twice", "Start once", "Then x: the endpoint is started exactly 1 time"},
			{"start once", directionTooLittle, "never starts", "Start once", "x: the endpoint is started exactly 1 time"},
		},
	}, "")

	f := newShpFx(t, shpSubmit("c1", fmaskFilesWithDeferral()), shpAck("c2"))
	f.write("big.dat", strings.Repeat("x", 70000))
	f.git("add", "big.dat")
	f.git("commit", "-qm", "large fixture")
	f.Prov.contract = []shpStep{fmaskReview("r1", []any{
		fmaskMode(directionTooMuch, "Even numbers", "Then is-even: it is even"),
		fmaskMode(directionTooLittle, "Even numbers", "is-even: it is even"),
	})}
	exit, _ := f.shape("Deliver exactly once.")
	obs["then-keyword"] = map[string]any{
		"direct_lines":   directLines,
		"shape_refusals": len(ccRefused(f)),
		"shape_exit":     exit,
	}

	// 2. Continuation keywords (And, But, *) accepted with their own keyword; wrong keyword and unmatched rejected.
	contFeature := "Feature: Endpoint\n  Scenario: Start once\n    Given x: the service starts\n    Then x: the endpoint is started exactly 1 time\n    And x: no duplicate job runs\n    But x: no retry is scheduled\n    * x: the counter stays at 1\n"
	contScenarios, err := project.ParseGherkin(contFeature)
	if err != nil {
		t.Fatal(err)
	}
	checkCont := func(assertion string) []string {
		lines, _ := sh.auditFailureLines(endpointEv, contScenarios, auditReport{
			guarantees: endpointG,
			modes: []auditFailureMode{
				{"start once", directionTooMuch, "starts twice", "Start once", assertion},
				{"start once", directionTooLittle, "never starts", "Start once", "x: the endpoint is started exactly 1 time"},
			},
		}, "")
		return lines
	}
	obs["continuation-keywords"] = map[string]any{
		"and_lines":       checkCont("And x: no duplicate job runs"),
		"but_lines":       checkCont("But x: no retry is scheduled"),
		"star_lines":      checkCont("* x: the counter stays at 1"),
		"wrong_kw_lines":  checkCont("Then x: no duplicate job runs"),
		"given_lines":     checkCont("Given x: the service starts"),
		"unmatched_lines": checkCont("Then x: never happens"),
	}

	// 3. Uncovered-only refusal drops "contradict the Intent" while confirmed contradiction keeps it.
	fUnc := newShpFx(t, shpSubmit("c1", fmaskFilesWithDeferral()))
	fUnc.write("big.dat", strings.Repeat("x", 70000))
	fUnc.git("add", "big.dat")
	fUnc.git("commit", "-qm", "large fixture")
	fUnc.Prov.contract = []shpStep{fmaskReview("r1", []any{
		fmaskMode(directionTooMuch, "Even numbers", "Then is-even: nonexistent"),
		fmaskMode(directionTooLittle, "Even numbers", "is-even: it is even"),
	})}
	_, _ = fUnc.shape("Deliver exactly once.")
	uncFeed := fmaskFeedback(fUnc)
	obs["uncovered-only"] = map[string]any{
		"refusals": len(ccRefused(fUnc)),
		"feedback": uncFeed,
	}

	fCon := newShpFx(t, shpSubmit("c1", shpFiles()))
	fCon.Prov.contract = []shpStep{
		ccReview("r1", ccContradiction()),
		ccConfirm("v1", ccVerdict(1, "confirmed", "four is even")),
	}
	_, _ = fCon.shape("Add calc.is_even(n).")
	conFeed := fmaskFeedback(fCon)
	obs["contradiction-only"] = map[string]any{
		"refusals": len(ccRefused(fCon)),
		"feedback": conFeed,
	}

	b, err := json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("FMASK_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
`;

function cleanEnv(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  }
  return {...out, ...extra};
}

let cache = null;
function observe() {
  if (cache) return cache;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'fmask-'));
  owned.push(dir);
  const src = path.join(dir, 'h_test.go');
  fs.writeFileSync(src, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: src}}));
  const out = path.join(dir, 'obs.json');
  const r = spawnSync('go', ['test', '-count=1', '-vet=off', '-overlay', overlay, '-run', '^TestFailureModeAssertionAcceptance$', './shape'], {
    env: cleanEnv({FMASK_OUT: out}),
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 1 << 26,
  });
  assert.equal(r.status, 0, 'go test TestFailureModeAssertionAcceptance exited ' + r.status + ':\n' + r.stdout + r.stderr);
  assert.ok(fs.existsSync(out), 'TestFailureModeAssertionAcceptance wrote no observation file');
  cache = JSON.parse(fs.readFileSync(out, 'utf8'));
  return cache;
}

Given(P + 'the failure mode audit harness has run', {timeout: 115000}, function () {
  observe();
});

Then(P + 'the {string} case produces {int} uncovered_failure_mode lines and Shape publishes without refusal', function (name, n) {
  const c = observe()[name];
  const lines = c.direct_lines || [];
  assert.equal(lines.length, n, name + ': expected ' + n + ' direct uncovered_failure_mode lines, got ' + JSON.stringify(lines));
  assert.equal(c.shape_refusals, 0, name + ': expected 0 Shape contract refusals, got ' + c.shape_refusals);
  assert.equal(c.shape_exit, 0, name + ': expected Shape exit 0, got ' + c.shape_exit);
});

Then(P + 'the {string} case accepts And, But and star with their own keywords', function (name) {
  const c = observe()[name];
  for (const key of ['and_lines', 'but_lines', 'star_lines']) {
    const lines = c[key] || [];
    assert.equal(lines.length, 0, name + '.' + key + ': expected 0 lines, got ' + JSON.stringify(lines));
  }
});

Then(P + 'the {string} case reports wrong-keyword and unmatched assertions with {string}', function (name, want) {
  const c = observe()[name];
  for (const key of ['wrong_kw_lines', 'given_lines', 'unmatched_lines']) {
    const lines = c[key] || [];
    assert.equal(lines.length, 1, name + '.' + key + ': expected 1 refusal line, got ' + JSON.stringify(lines));
    assert.ok(lines[0].includes(want), name + '.' + key + ': line lacks "' + want + '": ' + lines[0]);
  }
});

Then(P + 'the {string} refusal names {string} and {string} without {string}', function (name, kind, detail, forbidden) {
  const c = observe()[name];
  assert.ok(c.refusals >= 1, name + ': expected at least 1 refusal, got ' + c.refusals);
  const feed = String(c.feedback || '');
  assert.ok(feed.includes(kind), name + ': feedback lacks "' + kind + '":\n' + feed);
  assert.ok(feed.includes(detail), name + ': feedback lacks "' + detail + '":\n' + feed);
  const firstLine = feed.split('\n')[0] || '';
  assert.ok(firstLine.trim().length > 0 && !firstLine.trim().startsWith('- '), name + ': expected a non-bullet headline line, got:\n' + firstLine);
  assert.ok(!feed.includes(forbidden), name + ': feedback must not contain "' + forbidden + '":\n' + feed);
});

Then(P + 'the {string} refusal still contains {string}', function (name, want) {
  const c = observe()[name];
  assert.ok(c.refusals >= 1, name + ': expected at least 1 refusal, got ' + c.refusals);
  const feed = String(c.feedback || '');
  assert.ok(feed.includes(want), name + ': feedback lacks "' + want + '":\n' + feed);
});
