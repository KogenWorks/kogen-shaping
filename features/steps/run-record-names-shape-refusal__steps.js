'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'run-record-names-shape-refusal: ';
const KEY = 'runRecordNamesShapeRefusal';
const TEST = 'TestRunRecordNamesShapeRefusalObservation';
const TARGET = 'shape/run_record_names_shape_refusal_observation_test.go';
const SOURCE = path.join(__dirname, 'run-record-names-shape-refusal__driver', 'observe_test.go.txt');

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

let built = null;

// build compiles the driver into the shape tests once.
function build() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rrn-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${args.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin, runs: 0};
  return built;
}

// observe makes one run in its own temporary project and reads its record afterwards.
function observe(name, extra) {
  const {dir, bin} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({RRN_CASE: name, RRN_OUT: out, ...extra}), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) for ${name} exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  const obs = JSON.parse(fs.readFileSync(out, 'utf8'));
  assert.equal((obs.ends || []).length, 1, `got ${(obs.ends || []).length} run_end events, want 1: ${JSON.stringify(obs)}`);
  return {exit: obs.exit, printed: obs.error.split('\n'), end: obs.ends[0]};
}

const show = (o) => JSON.stringify(o, null, 2);

Given(P + 'the scripted project is available', function () {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
});

When(P + 'the shaper submits three times an Intent that names {string}, a file of an earlier Intent, without a declaration', {timeout: 115000}, function (file) {
  this[KEY] = observe('undeclared', {RRN_PATH: file});
});

When(P + 'the shaper submits three times {string} and {string} by their absolute paths in the checkout', {timeout: 115000}, function (first, second) {
  this[KEY] = observe('absolute', {RRN_PATH: first + ' ' + second});
});

When(P + 'the shaper asks an empty list of questions until the shaping stops', {timeout: 115000}, function () {
  this[KEY] = observe('empty', {});
});

When(P + 'the round of the external agent is interrupted', {timeout: 115000}, function () {
  this[KEY] = observe('interrupted', {});
});

When(P + 'the round of the external agent fails with {string}', {timeout: 115000}, function (error) {
  this[KEY] = observe('agent', {RRN_ERROR: error});
});

When(P + 'an Intent that does not exist is approved', {timeout: 115000}, function () {
  this[KEY] = observe('approve', {});
});

When(P + 'a draft is rechecked in a project whose configuration is invalid', {timeout: 115000}, function () {
  this[KEY] = observe('recheck', {});
});

Then(P + 'run_end has {string} {string}', function (field, want) {
  const {end} = this[KEY];
  assert.equal(end[field], want, `got ${field} ${JSON.stringify(end[field])}, want ${JSON.stringify(want)}: ${show(this[KEY])}`);
});

Then(P + 'first_error starts with {string}', function (want) {
  const {end} = this[KEY];
  assert.ok(end.first_error.startsWith(want), `got first_error ${JSON.stringify(end.first_error)}, want it to start with ${JSON.stringify(want)}`);
});

Then(P + 'first_error is one line of at most {int} characters', function (limit) {
  const {end} = this[KEY];
  assert.doesNotMatch(end.first_error, /[\r\n]/);
  const got = [...end.first_error].length;
  assert.ok(got > 0 && got <= limit, `got first_error of ${got} characters, want 1 to ${limit}`);
});

Then(P + 'error_class is the class and reason of the printed error', function () {
  const {end, printed} = this[KEY];
  const want = printed[0].split(': ')[0];
  assert.match(want, /^[a-z_]+\/[a-z_]+$/, `the printed error has no class and reason: ${show(printed)}`);
  assert.equal(end.error_class, want, `got error_class ${JSON.stringify(end.error_class)}, want ${JSON.stringify(want)}`);
});

Then(P + 'first_error is only the headline of the printed error', function () {
  const {end, printed} = this[KEY];
  assert.equal(end.first_error, printed[0], `got first_error ${JSON.stringify(end.first_error)}, want ${JSON.stringify(printed[0])}`);
});

Then(P + 'line {int} of the printed error is {string}', function (n, want) {
  const {printed} = this[KEY];
  assert.equal(printed[n - 1], want, `got line ${n} ${JSON.stringify(printed[n - 1])}, want ${JSON.stringify(want)}`);
});

Then(P + 'line {int} of the printed error starts with {string}', function (n, want) {
  const {printed} = this[KEY];
  assert.ok((printed[n - 1] || '').startsWith(want), `got line ${n} ${JSON.stringify(printed[n - 1])}, want it to start with ${JSON.stringify(want)}`);
});

Then(P + 'the run ends with exit code {int}', function (want) {
  assert.equal(this[KEY].exit, want, `got exit code ${this[KEY].exit}, want ${want}`);
});
