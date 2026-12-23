'use strict';
// Compiles package shape with the observation test of the __driver folder laid over it, runs one
// case per scenario and checks what its Shape commands left behind.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'request-conflicts-for-a-person-stop-shape-first';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestRCFPObserve';
const REQUEST = 'Say whether a number is even.\n\nPrint even.\nPrint yes.';

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rcfp-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/rcfp_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {encoding: 'utf8', timeout: 280000});
  assert.equal(r.status, 0, `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'), env: {...process.env, RCFP_MODE: mode, RCFP_OUT: out}, encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(r.status === 0 && text.includes('--- PASS: ' + TEST + ' '), `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

// run is what the n-th Shape command left behind, and seen its summary for a failure message.
function run(world, n) {
  const r = world[SLUG].runs[n - 1];
  assert.ok(r, `Shape commands: got ${world[SLUG].runs.length}, want at least ${n}`);
  return r;
}
const seen = r => `\nexit ${r.exit}, error ${JSON.stringify(r.error)}, questions ${JSON.stringify(r.questions)}`;

function question(world) {
  const r = run(world, 1);
  const list = (r.questions || {}).questions || [];
  assert.equal(list.length, 1, `saved questions: got ${list.length}, want 1` + seen(r));
  return list[0];
}

Given(P + 'the shape package is compiled with its scripted shaper', {timeout: 300000}, compile);

When(P + 'the {string} shaping runs', {timeout: 115000}, function (mode) {
  this[SLUG] = observe(mode);
});

Then(P + 'run {int} ends with exit 5 and one saved question', function (n) {
  const r = run(this, n);
  assert.equal(r.exit, 5, `exit of run ${n}: got ${r.exit}, want 5` + seen(r));
  question(this);
});

Then(P + 'the question says the request contradicts itself, gives line {int} {string} and line {int} {string}, then asks {string}', function (n1, first, n2, second, asked) {
  const text = question(this).question;
  let from = 0;
  for (const want of ['contradicts itself', `line ${n1}`, first, `line ${n2}`, second, asked]) {
    const at = text.indexOf(want, from);
    assert.ok(at >= 0, `the question: got ${JSON.stringify(text)}, want ${JSON.stringify(want)} in it, in this order`);
    from = at + want.length;
  }
});

Then(P + 'the options are {string} and {string}', function (a, b) {
  const got = question(this).options.map(o => [o.letter, o.label]);
  assert.deepEqual(got, [['a', a], ['b', b]], 'the options of the saved question');
});

Then(P + 'no option is recommended', function () {
  const q = question(this);
  assert.deepEqual({recommended: q.recommended, options: q.options.map(o => o.recommended)}, {recommended: null, options: [false, false]}, 'the recommendation of the saved question');
});

Then(P + 'the model was asked exactly once in run {int}', function (n) {
  const r = run(this, n);
  assert.equal(r.asked, 1, `model requests of run ${n}: got ${r.asked}, want 1` + seen(r));
});

Then(P + 'the project holds no Intent files after run {int}', function (n) {
  const r = run(this, n);
  assert.equal(r.published, false, `the Intent folder after run ${n}: got it, want none` + seen(r));
});

Then(P + 'the draft is kept in the shaping folder', function () {
  const r = run(this, 1);
  assert.equal(r.kept, true, 'the proposed intent.md in the shaping folder: got none, want it' + seen(r));
});

Then(P + 'the shaper of run {int} receives {string}', function (n, want) {
  const r = run(this, n);
  assert.ok(r.received.includes(want), `the first shaper request of run ${n}: got none of ${JSON.stringify(want)} in ${r.received.length} characters, want it` + seen(r));
});

Then(P + 'run {int} ends ready with exit 0 and no question', function (n) {
  const r = run(this, n);
  assert.deepEqual({exit: r.exit, published: r.published, questions: r.questions}, {exit: 0, published: true, questions: null}, `the end of run ${n}` + seen(r));
});

Then(P + 'the refusal of the first submission names {string} and {string}', function (entry, missing) {
  const got = this[SLUG].feedback;
  assert.ok(got.startsWith('invalid submission:'), `the answer to the first submission: got ${JSON.stringify(got)}, want an invalid submission`);
  for (const want of [entry, missing]) assert.ok(got.includes(want), `the refusal: got ${JSON.stringify(got)}, want ${JSON.stringify(want)} in it`);
});

Then(P + 'run {int} ends with exit {int}, {string} and {string}', function (n, exit, name, text) {
  const r = run(this, n);
  assert.deepEqual({exit: r.exit, name: r.name}, {exit, name}, `the end of run ${n}` + seen(r));
  assert.ok(r.error.includes(text), `the error of run ${n}: got ${JSON.stringify(r.error)}, want ${JSON.stringify(text)} in it`);
});

Then(P + 'run {int} saved no question', function (n) {
  const r = run(this, n);
  assert.equal(r.questions, null, `the questions of run ${n}: got some, want none` + seen(r));
});

Then(P + 'the executor started {int} sessions', function (want) {
  const o = this[SLUG];
  assert.equal(o.starts, want, `sessions: got ${o.starts}, want ${want}` + o.runs.map(seen).join(''));
});

Then(P + 'the brief of session {int} contains the request, the saved question and the answer {string}', function (n, answer) {
  const brief = this[SLUG].briefs[n - 1] || '';
  for (const want of [REQUEST, question(this).question, 'answer: ' + answer]) {
    assert.ok(brief.includes(want), `the brief of session ${n}: got none of ${JSON.stringify(want)} in ${brief.length} characters, want it`);
  }
});

function firstStep(o) {
  const rest = o.shaper.split('\nHow to shape:\n- ')[1];
  assert.ok(rest !== undefined, 'the shaper\'s instructions: got no list "How to shape", want one');
  return rest.split('\n- ')[0];
}

Then(P + 'the first step of {string} says to compare the request\'s lines', function (list) {
  assert.equal(list, 'How to shape', 'the only list the step reads');
  const got = firstStep(this[SLUG]);
  assert.match(got, /compare the request's lines/i, 'the first step of the list');
});

Then(P + 'that step and the decision check\'s instructions contain {string}', function (sentence) {
  const o = this[SLUG];
  for (const [what, text] of [['the first step', firstStep(o)], ['the decision check\'s instructions', o.decision]]) {
    assert.ok(text.includes(sentence), `${what}: got no ${JSON.stringify(sentence)}, want it`);
  }
});

Then(P + 'the check of a request text on its own still asks only for {string} and {string}', function (a, b) {
  assert.deepEqual(this[SLUG].text, [a, b], 'the fields of an entry');
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
