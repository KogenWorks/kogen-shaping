'use strict';
// Acceptance of shape-checks-run-until-done. The first When step compiles the driver
// shape-checks-run-until-done__driver/observe_test.go.txt into the shape package's tests through a
// Go overlay and runs it once; every scenario reads its own case of that observation.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {When, Then} = require('@cucumber/cucumber');

const SLUG = 'shape-checks-run-until-done';
const P = SLUG + ': ';
const TEST = 'TestShapeChecksRunUntilDoneObservation';
const TARGET = 'shape/shape_checks_run_until_done_observation_test.go';
const SOURCE = path.join(__dirname, SLUG + '__driver', 'observe_test.go.txt');

const owned = [];
process.on('exit', () => {
  for (const d of owned) fs.rmSync(d, {recursive: true, force: true});
});

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  }
  return {...out, ...extra};
}

let cached = null;

function observe(name) {
  if (cached === null) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'scrd-'));
    owned.push(dir);
    const overlay = path.join(dir, 'overlay.json');
    fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
    const bin = path.join(dir, 'shape.test');
    const build = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
    const b = spawnSync('go', build, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
    assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${build.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
    const out = path.join(dir, 'observation.json');
    const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
    const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({SCRD_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
    const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
    assert.equal(r.status, 0, shown);
    assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
    cached = JSON.parse(fs.readFileSync(out, 'utf8'));
  }
  return cached[name];
}

const show = (o) => JSON.stringify(o, null, 2);

// entry is the one check of the static_checks event of a round.
function entry(obs, round) {
  const event = (obs.static || [])[round - 1];
  assert.ok(event && event.checks.length === 1, `got no static_checks event with one check for round ${round}: ${show(obs)}`);
  return event.checks[0];
}

When(P + 'Shape runs on a package whose check needs 336 s and fails only with the added file {string}', {timeout: 115000}, function (file) {
  assert.equal(file, 'features/steps/is-even__steps.js');
  this[SLUG] = observe('fails');
});

When(P + 'Shape runs on two packages in one session whose check never ends', {timeout: 115000}, function () {
  this[SLUG] = observe('hangs');
});

When(P + 'Shape runs on a package whose check never ends with the package and passes without it', {timeout: 115000}, function () {
  this[SLUG] = observe('hangs-with-package');
});

When(P + 'approval runs on a package without a recorded static result whose check needs 336 s and fails only with the added file {string}', {timeout: 115000}, function (file) {
  assert.equal(file, 'features/steps/fixture_steps.js');
  this[SLUG] = observe('approval');
});

Then(P + 'the static checks refuse the submission naming only {string}', function (file) {
  const obs = this[SLUG];
  assert.equal(obs.published, false, `got a published or approved package, want a refusal: ${show(obs)}`);
  const lines = obs.refusal.split('\n').filter((l) => l.startsWith('- check '));
  assert.equal(lines.length, 1, `got ${lines.length} failed checks in the refusal, want 1: ${show(obs)}`);
  const files = (/; files: (.*?); command: /.exec(lines[0]) || [])[1];
  assert.equal(files, `${file}:1:1`, `got files ${JSON.stringify(files)} in the refusal, want ${file}: ${show(obs)}`);
});

Then(P + 'the run with the package and the base run were each given {int} s', function (seconds) {
  const obs = this[SLUG];
  const want = [{limit_seconds: seconds, with_package: true}, {limit_seconds: seconds, with_package: false}];
  assert.deepEqual(obs.runs.slice(0, 2), want, `got runs ${show(obs.runs)}, want ${show(want)} first`);
});

Then(P + 'the first run, the repeat alone and the base run were each given {int} s and no other run was made', function (seconds) {
  const obs = this[SLUG];
  const want = [true, true, false].map((withPackage) => ({limit_seconds: seconds, with_package: withPackage}));
  assert.deepEqual(obs.runs, want, `got runs ${show(obs.runs)}, want ${show(want)}`);
});

Then(P + 'the Intent is published with static outcome {string}', function (outcome) {
  const obs = this[SLUG];
  assert.equal(obs.published, true, `got no published Intent: ${show(obs)}`);
  assert.deepEqual(obs.static.map((e) => e.outcome), [outcome, outcome], `got static outcomes of rounds 1 and 2: ${show(obs.static)}`);
});

Then(P + 'the recorded reason of the check is {string} in round 1 and {string} in round 2', function (first, second) {
  const obs = this[SLUG];
  assert.deepEqual([entry(obs, 1).reason, entry(obs, 2).reason], [first, second], `got recorded checks ${show(obs.static)}`);
});

Then(P + 'every progress line about the time-out names {string}', function (text) {
  const obs = this[SLUG];
  const lines = obs.progress.split('\n').filter((l) => l.includes('static check slow') && l.includes('timed out after'));
  assert.equal(lines.length, 3, `got ${lines.length} progress lines about the time-out, want the first run, the base run and round 2:\n${obs.progress}`);
  assert.deepEqual(lines.filter((l) => !l.includes(text)), [], `got progress lines that do not name ${JSON.stringify(text)}:\n${obs.progress}`);
});

Then(P + 'shape_time reports static_uncharged_ms {int}', function (ms) {
  const obs = this[SLUG];
  assert.equal(obs.shape_time && obs.shape_time.static_uncharged_ms, ms, `got shape_time ${show(obs.shape_time)}, want static_uncharged_ms ${ms}`);
});

Then(P + 'the submission is refused with {string}', function (text) {
  const obs = this[SLUG];
  assert.equal(obs.published, false, `got a published Intent, want a refusal: ${show(obs)}`);
  assert.equal(obs.refusal, text, `got refusal ${JSON.stringify(obs.refusal)}, want ${JSON.stringify(text)}`);
});
