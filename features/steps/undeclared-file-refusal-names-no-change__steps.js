'use strict';
// Acceptance steps of undeclared-file-refusal-names-no-change: compile a small Go test harness
// into package shape via go test -overlay, run it once and assert on the JSON observations.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, Then} = require('@cucumber/cucumber');

const P = 'undeclared-file-refusal-names-no-change: ';
const TARGET = 'shape/undeclared_file_refusal_names_no_change_acceptance_test.go';

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

const GO = String.raw`package shape

import (
	"encoding/json"
	"os"
	"testing"
)

func TestUndeclaredFileRefusalNamesNoChangeAcceptance(t *testing.T) {
	const alphaIntent = ".kogen/intents/alpha/intent.md"
	const alphaFeature = ".kogen/intents/alpha/acceptance.feature"
	const alphaDriver = "features/steps/alpha__driver.js"

	root := t.TempDir()
	writeHistoryFile(t, root, ".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n")
	writeHistoryFile(t, root, alphaIntent,
		"# Alpha\n\nSlug: alpha\nModel: not applicable — test\nAcceptance:\n- "+alphaFeature+"\n- "+alphaDriver+"\n\nAlpha.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Alpha: test (scenario)\n\n## Feasibility\n- none\n")
	writeHistoryFile(t, root, alphaFeature, "Feature: Alpha\n  Scenario: One\n    Then alpha: runs\n")
	writeHistoryFile(t, root, alphaDriver, "// alpha driver\n")

	undeclared, err := protectedHistoryProblems(root, "cur", alphaDriver+" stays as it is.\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	omitted, err := protectedHistoryProblems(root, "cur", "Move the other step files to the shared helper.\n", nil)
	if err != nil {
		t.Fatal(err)
	}

	f := newShpFx(t, shpSubmit("c1", isEvenWith(alphaDriver+" stays as it is.")))
	f.write(alphaIntent,
		"# Alpha\n\nSlug: alpha\nModel: not applicable — test\nAcceptance:\n- "+alphaFeature+"\n- "+alphaDriver+"\n\nAlpha.\n\n## Decisions\n- Keep. (source: request)\n\n## Source comparison\n- Done.\n\n## Tests\n- Alpha: test (scenario)\n\n## Feasibility\n- none\n")
	f.write(alphaFeature, "Feature: Alpha\n  Scenario: One\n    Then alpha: runs\n")
	f.write(alphaDriver, "// alpha driver\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "earlier alpha Intent")
	_, _ = f.shape("Move step files to a helper.")

	obs := map[string]any{
		"undeclared_problems": undeclared,
		"omitted_problems":    omitted,
		"shape_feedback":      f.allToolOutputs(),
	}
	b, err := json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("UFRNC_OUT"), b, 0o600); err != nil {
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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ufrnc-'));
  owned.push(dir);
  const src = path.join(dir, 'h_test.go');
  fs.writeFileSync(src, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: src}}));
  const out = path.join(dir, 'obs.json');
  const r = spawnSync('go', ['test', '-count=1', '-vet=off', '-overlay', overlay, '-run', '^TestUndeclaredFileRefusalNamesNoChangeAcceptance$', './shape'], {
    env: cleanEnv({UFRNC_OUT: out}),
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 1 << 26,
  });
  assert.equal(r.status, 0, 'go test TestUndeclaredFileRefusalNamesNoChangeAcceptance exited ' + r.status + ':\n' + r.stdout + r.stderr);
  assert.ok(fs.existsSync(out), 'TestUndeclaredFileRefusalNamesNoChangeAcceptance wrote no observation file');
  cache = JSON.parse(fs.readFileSync(out, 'utf8'));
  return cache;
}

Given(P + 'the protected-history harness has run', {timeout: 115000}, function () {
  observe();
});

Then(P + 'the refusal for naming {string} without a declaration starts with {string} and keeps all three existing ways out', function (filePath, prefix) {
  const obs = observe();
  const problems = obs.undeclared_problems || [];
  assert.equal(problems.length, 1, 'expected 1 undeclared-file problem, got ' + JSON.stringify(problems));
  const msg = String(problems[0]);
  const wantStart = filePath + ' ' + prefix;
  assert.ok(msg.startsWith(wantStart), 'refusal does not start with ' + JSON.stringify(wantStart) + ': ' + msg);
  const existingWaysOut = [
    'submit its complete new content as a file at that path',
    'This change retires ' + filePath + '.',
    'name the Intent instead of the file',
  ];
  for (const clause of existingWaysOut) {
    assert.ok(msg.includes(clause), 'refusal is missing existing way out ' + JSON.stringify(clause) + ': ' + msg);
  }
  const outputs = obs.shape_feedback || [];
  assert.ok(outputs.some(s => String(s).includes(msg)), 'Shape tool output did not return the refusal to the shaper: ' + JSON.stringify(outputs));
});

Then(P + 'that refusal tells the shaper to leave the path out of the Intent text when the file needs no change', function () {
  const obs = observe();
  const problems = obs.undeclared_problems || [];
  assert.equal(problems.length, 1, 'expected 1 undeclared-file problem, got ' + JSON.stringify(problems));
  const msg = String(problems[0]);
  const filePath = 'features/steps/alpha__driver.js';
  const remainder = msg
    .replace(filePath + ' belongs to an earlier Intent and is named without a declaration', '')
    .replace('to change it, submit its complete new content as a file at that path', '')
    .replace('to delete it whole, add the standalone sentence "This change retires ' + filePath + '."', '')
    .replace('if the text only cites it, name the Intent instead of the file', '');
  assert.match(remainder, /\b(no change|unchanged|not chang|needs no edit|does(?:n't| not) (?:need|require) (?:a )?change)\b/i,
    'refusal lacks a no-change condition in the added clause: ' + msg);
  assert.match(remainder, /\b((?:leave|omit|exclude|drop)\b.*\b(?:path|it)\b.*\b(?:out of|from)\b|(?:do not|don't)\s+(?:name|include|mention)\b.*\b(?:path|it)\b)/i,
    'refusal lacks an instruction to leave the path out of the Intent text: ' + msg);
  assert.match(remainder, /\b(stays?|as it is|sentences?|saying|stating)\b/i,
    'refusal does not cover sentences stating the file stays as it is: ' + msg);
});

Then(P + 'an Intent text that does not name {string} is not refused for it', function (filePath) {
  const obs = observe();
  const problems = obs.omitted_problems || [];
  assert.deepEqual(problems, [], 'expected no refusal when ' + filePath + ' is omitted, got ' + JSON.stringify(problems));
});

Then(P + 'an Intent text that names {string} without a declaration is still refused', function (filePath) {
  const obs = observe();
  const problems = obs.undeclared_problems || [];
  assert.ok(problems.length >= 1, 'expected a refusal when ' + filePath + ' is named without a declaration, got none');
  assert.ok(problems.some(p => String(p).includes(filePath)), 'expected refusal to name ' + filePath + ', got ' + JSON.stringify(problems));
});
