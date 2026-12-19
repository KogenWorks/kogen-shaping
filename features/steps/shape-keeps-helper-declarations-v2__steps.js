'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'shape-keeps-helper-declarations-v2: ';
const TEST = 'TestRetainedHelperHarness';
const HARNESS = path.resolve('features/steps/shape-keeps-helper-declarations-v2__driver/harness_test.go.txt');

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

function runHarness(input) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'retained-helper-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  const target = path.resolve('shape/retained_helper_harness_test.go');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: HARNESS}}));
  const out = path.join(dir, 'observation.json');
  const args = ['test', '-vet=off', '-overlay', overlay, '-count=1', '-run', '^' + TEST + '$', '-v', './shape'];
  const r = spawnSync('go', args, {env: env({RETAINED_HELPER_IN: JSON.stringify(input), RETAINED_HELPER_OUT: out}), encoding: 'utf8', timeout: 110000, maxBuffer: 32 * 1024 * 1024});
  const shown = `go ${args.join(' ')} exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok((r.stdout || '').split('\n').some(l => l.startsWith('--- PASS: ' + TEST + ' ')), `${TEST} did not pass: ${shown}`);
  assert.ok(fs.existsSync(out), `${TEST} wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

let spec = null;
let result = null;

Given(P + 'a candidate package proposes helper {string} with content {string} without declaring it in Acceptance', function (helperPath, content) {
  spec = {mode: 'lint', helperPath, content};
  result = null;
});

Given(P + 'a scripted Shape conversation declares nested helper {string} with content {string} on turn 1 and omits it from Acceptance on turn 2 before restoring it on turn 3', function (helperPath, content) {
  spec = {mode: 'drop', helperPath, content};
  result = null;
});

Given(P + 'a scripted Shape conversation proposes helper {string} with content {string} undeclared on turn 1 and adds only the Acceptance declaration on turn 2', function (helperPath, content) {
  spec = {mode: 'undeclared', helperPath, content};
  result = null;
});

Given(P + 'a candidate package declares helper {string} and also proposes data file {string} outside the scoped step directory', function (helperPath, dataPath) {
  spec = {mode: 'clean', helperPath, content: 'package main', dataPath};
  result = null;
});

When(P + 'Shape runs package lint', function () {
  assert.ok(spec, 'no package spec configured');
  result = runHarness(spec);
});

When(P + 'Shape runs the scripted conversation', function () {
  assert.ok(spec, 'no conversation spec configured');
  result = runHarness(spec);
});

When(P + 'Shape runs package lint and direct retainedProblems check with an extra path {string}', function (extraPath) {
  assert.ok(spec, 'no clean spec configured');
  result = runHarness({...spec, extraPath});
});

Then(P + 'the lint output reports the retained gate with missing path {string}', function (missingPath) {
  assert.ok(result, 'no harness result');
  const out = result.lintOutput || '';
  assert.ok(out.includes('[retained]'), `expected [retained] gate in lint output:\n${out}`);
  assert.ok(out.includes(missingPath), `expected missing path ${missingPath} in lint output:\n${out}`);
});

Then(P + 'turn {int} is refused before publication with missing path {string}', function (turn, missingPath) {
  assert.ok(result, 'no harness result');
  const gates = result.refusedGates || [];
  assert.ok(gates.includes('retained'), `turn ${turn}: expected retained refusal in gates ${JSON.stringify(gates)}; feedback:\n${result.turnFeedback || ''}`);
  const fb = result.turnFeedback || '';
  assert.ok(fb.includes(missingPath), `turn ${turn}: expected missing path ${missingPath} in feedback:\n${fb}`);
});

Then(P + 'the published Intent declares {string} and preserves its exact submitted content', function (helperPath) {
  assert.ok(result, 'no harness result');
  assert.equal(result.exit, 0, `expected exit 0, got ${result.exit}, err=${result.err || ''}`);
  const intent = result.publishedIntent || '';
  assert.ok(intent.includes('- ' + helperPath), `published intent.md missing declaration for ${helperPath}:\n${intent}`);
  assert.equal(result.helperExists, true, `published helper file ${helperPath} does not exist`);
  assert.equal(result.publishedHelper, spec.content, `published helper content mismatch`);
});

Then(P + 'package lint reports no deterministic problem', function () {
  assert.ok(result, 'no harness result');
  const out = result.lintOutput || '';
  assert.ok(out.includes('no deterministic problem found'), `expected clean lint output:\n${out}`);
});

Then(P + 'retainedProblems reports no missing paths', function () {
  assert.ok(result, 'no harness result');
  assert.deepEqual(result.retained || [], [], `expected no retained problems, got ${JSON.stringify(result.retained)}`);
});
