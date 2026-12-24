'use strict';
// Compiles package shape with the observation test of screen-shape-writes-the-intent-only__driver
// laid over it. The test makes a screen project (scripts/screen, a cited picture, two shared step
// definitions, stand-in acceptance and check commands that log their calls) and runs Shape and
// Approve on it with a scripted executor: no model, network or sign-in.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'screen-shape-writes-the-intent-only';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestSSWOObserve';
const SLOW = {timeout: 115000};

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sswo-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/sswo_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {encoding: 'utf8', timeout: 110000});
  assert.equal(r.status, 0, `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'),
    env: {...process.env, SSWO_MODE: mode, SSWO_OUT: out},
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(r.status === 0 && text.includes('--- PASS: ' + TEST + ' '), `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const said = run => `exit ${run.exit}\n${run.error}\n${run.stdout}\n${run.stderr}`;

function assertNothingRan(label, run) {
  assert.equal(run.feature_runs, 0, `${label}: runs of the Intent's feature: got ${run.feature_runs}, want 0\n${said(run)}`);
  assert.equal(run.check_runs, 0, `${label}: configured check runs: got ${run.check_runs}, want 0\n${said(run)}`);
  assert.equal(run.reviews, 0, `${label}: contract review requests: got ${run.reviews}, want 0\n${said(run)}`);
}

function assertLine(label, text, line) {
  assert.ok(text.split('\n').some(l => l.trim() === line), `${label}: got no line ${JSON.stringify(line)} in\n${text}`);
}

Given(P + 'the shape package is compiled with its scripted executor', SLOW, compile);

When(P + 'a picture package of intent.md and acceptance.feature is submitted and then revised', SLOW, function () {
  this[SLUG] = observe('submit');
});

Then(P + 'both are accepted and published with no controls.json', function () {
  const o = this[SLUG];
  assert.equal(o.submit.exit, 0, `submission: got\n${said(o.submit)}`);
  assert.ok(o.published, `submission: intent.md, acceptance.feature and the readiness record were not all published\n${said(o.submit)}`);
  assert.equal(o.controls, false, 'submission: got a controls.json, want none');
  assert.equal(o.revision.exit, 0, `revision: got\n${said(o.revision)}`);
  assert.ok(o.revised.includes('Buy bread'), `revision: the revised scenario was not published, got\n${o.revised}`);
});

Then(P + 'neither runs the feature or a configured check, or asks for a contract review', function () {
  assertNothingRan('submission', this[SLUG].submit);
  assertNothingRan('revision', this[SLUG].revision);
});

Then(P + 'a package with its own step file, or without an executable scripts\\/screen or a cited picture, is still checked as today', function () {
  const others = this[SLUG].others;
  for (const name of ['step file', 'script not executable', 'no cited picture']) {
    const run = others[name];
    for (const [what, got] of [['feature runs', run.feature_runs], ['configured check runs', run.check_runs], ['contract review requests', run.reviews]]) {
      assert.ok(got > 0, `${name}: ${what}: got ${got}, want at least 1\n${said(run)}`);
    }
  }
});

When(P + 'a shaped picture package is approved by card and by hash, then again after the base moved', SLOW, function () {
  this[SLUG] = observe('approve');
});

Then(P + 'the card holds the line {string}', function (line) {
  const card = this[SLUG].card;
  assert.equal(card.exit, 5, `approval card: got\n${said(card)}`);
  assertLine('approval card', card.stdout, line);
});

Then(P + 'the approval is written and its recorded readiness holds no scenario result', function () {
  const o = this[SLUG];
  assert.equal(o.approve.exit, 0, `approval by hash: got\n${said(o.approve)}`);
  assert.match(o.approval_sha256, /^[0-9a-f]{64}$/, `approval file: got sha256 ${JSON.stringify(o.approval_sha256)}`);
  assert.equal(o.readiness_sha256, o.approval_sha256, 'readiness record: sha256 differs from the approval');
  assert.equal(o.readiness_scenarios, 0, `readiness record: scenario results: got ${o.readiness_scenarios}, want 0`);
});

Then(P + 'no approval runs the feature or a configured check', function () {
  const o = this[SLUG];
  assertNothingRan('approval card', o.card);
  assertNothingRan('approval by hash', o.approve);
  assertNothingRan('card on the moved base', o.moved);
  assertNothingRan('card after a shared sentence was removed', o.removed);
});

Then(P + 'on the moved base the card is still offered with the line {string}', function (line) {
  const moved = this[SLUG].moved;
  assert.equal(moved.exit, 5, `card on the moved base: got\n${said(moved)}`);
  assertLine('card on the moved base', moved.stdout, line);
});

Then(P + 'once the shared sentence {string} is removed approval is refused naming its step', function (sentence) {
  const removed = this[SLUG].removed;
  assert.ok(removed.exit !== 0 && removed.exit !== 5, `card after the removal: want a refusal, got\n${said(removed)}`);
  const want = sentence.replace('{string}', '"Buy milk"');
  assert.ok(said(removed).includes(want), `card after the removal: got no mention of ${JSON.stringify(want)}\n${said(removed)}`);
});

When(P + 'picture packages with an unmatched and an ambiguous step, and with a failing model.qnt, are submitted', SLOW, function () {
  this[SLUG] = observe('match');
});

Then(P + 'one refusal names both {string} and {string}', function (ambiguous, unmatched) {
  const o = this[SLUG];
  assert.notEqual(o.submit.exit, 0, `submission: want a refusal, got\n${said(o.submit)}`);
  const answer = o.feedback.split('Cumulative proposal manifest:')[0];
  for (const step of [ambiguous, unmatched]) {
    assert.ok(answer.includes(step), `the one answer to the submission: got no ${JSON.stringify(step)} in\n${answer}\n${said(o.submit)}`);
  }
});

Then(P + 'no scenario and no step body ran for it', function () {
  const o = this[SLUG];
  assertNothingRan('refused submission', o.submit);
  assert.equal(o.step_bodies_ran, false, 'a step body ran');
});

Then(P + 'the package whose model breaks {string} is refused without running the feature or a check', function (invariant) {
  const o = this[SLUG];
  assert.notEqual(o.model.exit, 0, `submission with the failing model: want a refusal, got\n${said(o.model)}`);
  assert.ok(o.model_feedback.includes(invariant), `submission with the failing model: got no ${invariant} in\n${o.model_feedback}\n${said(o.model)}`);
  assertNothingRan('submission with the failing model', o.model);
});

When(P + 'Shape starts in the screen project and in the same project without scripts\\/screen', SLOW, function () {
  this[SLUG] = observe('prompt');
});

Then(P + 'the screen project\'s task text lists {string} and {string}', function (first, second) {
  const prompt = this[SLUG].prompt;
  for (const sentence of [first, second]) {
    assert.ok(prompt.includes(sentence), `task text of the screen project: got no shared sentence ${JSON.stringify(sentence)}`);
  }
});

Then(P + 'it does not list the Intent\'s own sentence {string}', function (sentence) {
  assert.ok(!this[SLUG].prompt.includes(sentence), `task text of the screen project: lists ${JSON.stringify(sentence)}`);
});

Then(P + 'the task text without scripts\\/screen lists neither {string} nor {string}', function (first, second) {
  const prompt = this[SLUG].plain_prompt;
  for (const sentence of [first, second]) {
    assert.ok(!prompt.includes(sentence), `task text without scripts/screen: lists ${JSON.stringify(sentence)}`);
  }
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
