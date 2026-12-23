'use strict';
// Compiles package shape with the observation test of first-files-without-intent-are-refused__driver
// laid over it, runs one shaping per scenario and checks what that shaping left behind.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'first-files-without-intent-are-refused';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestFFWIObserve';
const INTENT = '.kogen/intents/is-even/intent.md';
const FEATURE = '.kogen/intents/is-even/acceptance.feature';
const STEP = 'features/steps/is-even__steps.js';

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ffwi-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/ffwi_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {encoding: 'utf8', timeout: 280000});
  assert.equal(r.status, 0, `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'), env: {...process.env, FFWI_MODE: mode, FFWI_OUT: out}, encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(r.status === 0 && text.includes('--- PASS: ' + TEST + ' '), `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const seen = o => `\nexit ${o.exit}, error ${JSON.stringify(o.error)}, rounds ${o.rounds}, refused ${JSON.stringify(o.refused)}`;

Given(P + 'the shape package is compiled with its scripted shaper', {timeout: 300000}, compile);

When(P + 'the {string} shaping runs', {timeout: 115000}, function (mode) {
  this[SLUG] = observe(mode);
});

Then(P + 'the feedback of round 1 contains {string}', function (want) {
  const o = this[SLUG];
  const got = (o.feedback || [])[0];
  assert.ok(got !== undefined, `the feedback of round 1: got none, want ${JSON.stringify(want)}` + seen(o));
  assert.ok(got.includes(want), `the feedback of round 1: got ${JSON.stringify(got)}, want ${JSON.stringify(want)} in it` + seen(o));
});

Then(P + 'the events hold {int} submission_refused for round {int}, with the gate {string}', function (count, round, gate) {
  const o = this[SLUG];
  const got = (o.refused || []).filter(e => e.attempt === round).map(e => e.gate);
  assert.deepEqual(got, Array.from({length: count}, () => gate), `gates of the submission_refused events of round ${round}` + seen(o));
});

Then(P + 'the run record shows the gate {string} of round 1 as {string}', function (gate, want) {
  const o = this[SLUG];
  assert.equal(gate, 'intent', 'the driver observes the gate intent only');
  assert.equal(o.round1_intent, want, `the gate ${gate} of round 1: got ${o.round1_intent}, want ${want}` + seen(o));
});

Then(P + 'the checkout had no Intent folder and no step file when round 2 started', function () {
  const o = this[SLUG];
  assert.ok(o.rounds >= 2, `rounds: got ${o.rounds}, want a second round` + seen(o));
  assert.deepEqual({folder: o.folder_at_2, step: o.step_at_2}, {folder: false, step: false}, 'present in the checkout when round 2 started' + seen(o));
});

Then(P + 'round 2 publishes intent.md, acceptance.feature and the step file of round 1 with exit 0', function () {
  const o = this[SLUG];
  assert.equal(o.exit, 0, `exit: got ${o.exit}, want 0` + seen(o));
  assert.equal(o.rounds, 2, `rounds: got ${o.rounds}, want 2` + seen(o));
  for (const [file, text] of [[INTENT, '# Add an is-even check'], [FEATURE, 'Feature: Is even'], [STEP, "Then('is-even: it is even'"]]) {
    assert.ok((o.files[file] || '').includes(text), `${file}: got ${JSON.stringify(o.files[file])}, want ${JSON.stringify(text)} in it` + seen(o));
  }
});

Then(P + 'the shaping ends with {string} and exit {int} after {int} refused submissions', function (name, exit, refused) {
  const o = this[SLUG];
  assert.deepEqual({name: o.error_name, exit: o.exit, refused: (o.refused || []).length}, {name, exit, refused}, 'the end of the shaping' + seen(o));
});

Then(P + 'no submission is refused with {string}', function (problem) {
  const o = this[SLUG];
  const got = (o.refused || []).filter(e => (e.problems || []).includes(problem));
  assert.deepEqual(got, [], `refusals with ${JSON.stringify(problem)}` + seen(o));
});

Then(P + 'the retained draft is published with the repaired step file and exit 0', function () {
  const o = this[SLUG];
  assert.equal(o.exit, 0, `exit: got ${o.exit}, want 0` + seen(o));
  assert.ok((o.files[INTENT] || '').includes('# Add an is-even check'), `${INTENT}: got ${JSON.stringify(o.files[INTENT])}, want the draft` + seen(o));
  assert.ok((o.files[STEP] || '').endsWith('// repaired\n'), `${STEP}: got ${JSON.stringify(o.files[STEP])}, want the repaired file` + seen(o));
});

Then(P + 'check_package answers with no problem and the note {string}', function (note) {
  const got = this[SLUG].lint;
  assert.ok(got.startsWith('check_package: no deterministic problem found.'), `check_package: got ${JSON.stringify(got)}, want no problem`);
  assert.ok(got.includes('Notes:\n' + note), `check_package: got ${JSON.stringify(got)}, want the note ${JSON.stringify(note)}`);
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
