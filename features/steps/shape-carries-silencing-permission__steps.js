'use strict';
// Compiles package shape with the observation test of shape-carries-silencing-permission__driver
// laid over it, runs each journey and asserts the observed outcomes.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'shape-carries-silencing-permission';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestSCSPObserve';

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'scsp-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/scsp_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {encoding: 'utf8', timeout: 280000});
  assert.equal(r.status, 0, `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'),
    env: {...process.env, SCSP_MODE: mode, SCSP_OUT: out},
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(
    r.status === 0 && text.includes('--- PASS: ' + TEST + ' '),
    `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`,
  );
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const summary = o => `\nexit=${o.exit} err=${JSON.stringify(o.error)} published=${o.published} requests=${o.requests} feedback=${JSON.stringify(o.feedback)} stdout=${JSON.stringify(o.stdout)}`;

Given(P + 'the shape package is compiled with its scripted shaper', {timeout: 300000}, compile);

When(P + 'the {string} journey runs', {timeout: 115000}, function (mode) {
  this[SLUG] = observe(mode);
});

Then(P + 'the submission is refused with nothing published', function () {
  const o = this[SLUG];
  assert.notEqual(o.exit, 0, 'expected nonzero exit when refused' + summary(o));
  assert.equal(o.published, false, 'expected nothing published when refused' + summary(o));
  assert.ok((o.feedback || []).length > 0, 'expected refusal feedback' + summary(o));
});

Then(P + 'the refusal contains {string}', function (want) {
  const o = this[SLUG];
  const got = (o.feedback || [])[0] || '';
  assert.ok(got.includes(want), `refusal feedback: got ${JSON.stringify(got)}, want ${JSON.stringify(want)} in it` + summary(o));
});

Then(P + 'the shaping publishes with exit {int}', function (wantExit) {
  const o = this[SLUG];
  assert.equal(o.exit, wantExit, `exit: got ${o.exit}, want ${wantExit}` + summary(o));
  assert.equal(o.published, true, 'expected Intent to be published' + summary(o));
});

Then(P + 'the approval card shows {string} with {string}', function (heading, line) {
  const o = this[SLUG];
  assert.equal(o.card_exit, 5, `card exit: got ${o.card_exit}, err=${JSON.stringify(o.card_error)}, card=${JSON.stringify(o.card)}`);
  const idx = (o.card || '').indexOf(heading);
  assert.ok(idx >= 0, `approval card missing heading ${JSON.stringify(heading)}:\n${o.card}`);
  assert.ok(o.card.slice(idx).includes(line), `approval card missing ${JSON.stringify(line)} under ${JSON.stringify(heading)}:\n${o.card}`);
});

Then(P + 'the request check refuses with line number {int} and {int} model requests', function (lineNo, reqs) {
  const o = this[SLUG];
  assert.notEqual(o.exit, 0, 'expected nonzero exit from request check' + summary(o));
  assert.equal(o.requests, reqs, `model requests: got ${o.requests}, want ${reqs}` + summary(o));
  assert.ok((o.error || '').includes(String(lineNo)), `request check error missing line ${lineNo}: ${JSON.stringify(o.error)}`);
});

Then(P + 'round 1 is refused with {string} and line {string}', function (filePath, lineNo) {
  const o = this[SLUG];
  const got = (o.feedback || [])[0] || '';
  assert.ok(got.includes(filePath), `round 1 feedback missing path ${JSON.stringify(filePath)}: ${JSON.stringify(got)}`);
  assert.ok(got.includes(lineNo), `round 1 feedback missing line ${JSON.stringify(lineNo)}: ${JSON.stringify(got)}`);
});

Then(P + 'round 1 is refused with {string}', function (want) {
  const o = this[SLUG];
  const got = (o.feedback || [])[0] || '';
  assert.ok(got.includes(want), `round 1 feedback: got ${JSON.stringify(got)}, want ${JSON.stringify(want)} in it` + summary(o));
});

Then(P + 'the approval card does not contain {string}', function (unwanted) {
  const o = this[SLUG];
  assert.equal(o.card_exit, 5, `card exit: got ${o.card_exit}, err=${JSON.stringify(o.card_error)}, card=${JSON.stringify(o.card)}`);
  assert.ok(!(o.card || '').includes(unwanted), `approval card unexpectedly contained ${JSON.stringify(unwanted)}:\n${o.card}`);
});

Then(P + 'the revision publishes with exit {int} and approval passes', function (wantExit) {
  const o = this[SLUG];
  assert.equal(o.revise_exit, wantExit, `revise exit: got ${o.revise_exit}, err=${JSON.stringify(o.revise_error)}`);
  assert.equal(o.approve_exit, 0, `approve after revise exit: got ${o.approve_exit}, err=${JSON.stringify(o.approve_error)}`);
});

Then(P + 'approval refuses the hand-added permission line', function () {
  const o = this[SLUG];
  assert.notEqual(o.hand_approve_exit, 0, `hand-edited approval unexpectedly passed: exit=${o.hand_approve_exit}`);
  assert.ok(
    (o.hand_approve_error || '').includes('Only the request can permit a silenced check. Remove this line and plan the repair instead.'),
    `hand-edited approval error: got ${JSON.stringify(o.hand_approve_error)}, want silencing permission refusal`,
  );
});

Then(P + 'shaping ends blocked with exit {int}, writes nothing, and prints {string} without protected-files text', function (wantExit, line) {
  const o = this[SLUG];
  assert.equal(o.exit, wantExit, `exit: got ${o.exit}, want ${wantExit}` + summary(o));
  assert.equal(o.published, false, 'expected no Intent written on blocked report' + summary(o));
  assert.ok((o.stdout || '').includes(line), `stdout missing permission line ${JSON.stringify(line)}:\n${o.stdout}`);
  assert.ok(!(o.stdout || '').includes('required edits touch protected files'), `stdout unexpectedly printed protected-files text:\n${o.stdout}`);
});

Then(P + 'check_package reports {string} and {string}', function (msg, filePath) {
  const o = this[SLUG];
  assert.ok((o.lint || '').includes(msg), `check_package missing ${JSON.stringify(msg)}:\n${o.lint}`);
  assert.ok((o.lint || '').includes(filePath), `check_package missing ${JSON.stringify(filePath)}:\n${o.lint}`);
});

Then(P + 'shaping and revise instructions contain {string}', function (rule) {
  const o = this[SLUG];
  for (const [name, text] of [['shaper', o.shaper_prompt], ['refine', o.refine_prompt], ['revise', o.revise_prompt]]) {
    assert.ok((text || '').includes(rule), `${name} instructions missing rule ${JSON.stringify(rule)}`);
  }
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
