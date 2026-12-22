'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'static-base-run-keeps-replaced-files: ';
const TEST = 'TestStaticBaseRunKeepsReplacedFilesObservation';
const TARGET = 'shape/static_base_run_keeps_replaced_files_observation_test.go';
const SOURCE = path.join(__dirname, 'static-base-run-keeps-replaced-files__driver', 'observe_test.go.txt');
const REPLACED = 'features/steps/old__driver/observe.cjs';
const ADDED = 'features/steps/new__driver/collect.exs';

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

// observe compiles the driver into the shape tests once and returns what its cases observed.
function observe() {
  if (cached !== null) return cached;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sbrk-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const bin = path.join(dir, 'shape.test');
  const build = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', build, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${build.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  const out = path.join(dir, 'observation.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({SBRK_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  cached = JSON.parse(fs.readFileSync(out, 'utf8'));
  return cached;
}

const show = (o) => JSON.stringify(o, null, 2);

// baseRun is the run of the check that directly follows its first failing run or, when the
// check timed out, its repeated run.
function baseRun(world) {
  const {obs, base} = world.staticBaseRunKeepsReplacedFiles;
  assert.ok(obs.runs.length > base, `got ${obs.runs.length} runs of the check, want a base run as run ${base + 1}: ${show(obs)}`);
  return obs.runs[base];
}

Given(P + 'an earlier Intent owns the executable tracked file {string}', function (file) {
  assert.equal(file, REPLACED);
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
});

When(P + 'Shape runs on a package that replaces it with valid content and adds {string} with {string} three times', {timeout: 115000}, function (file, word) {
  assert.equal(file, ADDED);
  assert.equal(word, 'Alpha');
  this.staticBaseRunKeepsReplacedFiles = {obs: observe().added, base: 1};
});

When(P + 'Shape runs on the same package with a second configured check', {timeout: 115000}, function () {
  this.staticBaseRunKeepsReplacedFiles = {obs: observe().again, base: 1};
});

When(P + 'Shape runs on a package whose replacement holds {string} three times and whose added file is valid', {timeout: 115000}, function (word) {
  assert.equal(word, 'Alpha');
  this.staticBaseRunKeepsReplacedFiles = {obs: observe().replacement, base: 1};
});

When(P + 'Shape runs on the first package with a failing base result stored for the tree without the replaced file', {timeout: 115000}, function () {
  this.staticBaseRunKeepsReplacedFiles = {obs: observe().stored, base: 1};
});

When(P + 'Shape runs on the first package with every failing run of the check timing out', {timeout: 115000}, function () {
  this.staticBaseRunKeepsReplacedFiles = {obs: observe().timeout, base: 2};
});

When(P + 'approval runs on the first package without a recorded static result', {timeout: 115000}, function () {
  this.staticBaseRunKeepsReplacedFiles = {obs: observe().approve, base: 1};
});

Then(P + 'the static checks refuse the submission naming only {string}', function (file) {
  const {obs} = this.staticBaseRunKeepsReplacedFiles;
  assert.notEqual(obs.exit, 0, `got exit 0, want a refusal: ${show(obs)}`);
  const want = `- check check: exit 2; files: ${file}; command: sh check.sh\n`;
  assert.ok(obs.refusal.includes(want), `got refusal ${JSON.stringify(obs.refusal)}, want it to contain ${JSON.stringify(want)}: ${show(obs)}`);
});

Then(P + 'the submission is refused with {string}', function (text) {
  const {obs} = this.staticBaseRunKeepsReplacedFiles;
  assert.equal(obs.published, false, `got a published Intent, want a refusal: ${show(obs)}`);
  assert.ok(obs.refusal.includes(text), `got refusal ${JSON.stringify(obs.refusal)}, want it to contain ${JSON.stringify(text)}: ${show(obs)}`);
});

Then(P + 'the check is recorded as {string}', function (status) {
  const {obs} = this.staticBaseRunKeepsReplacedFiles;
  assert.equal(obs.status, status, `got recorded status ${obs.status}, want ${status}: ${show(obs)}`);
});

Then(P + 'nothing is published and the checkout file keeps its original bytes', function () {
  const {obs} = this.staticBaseRunKeepsReplacedFiles;
  assert.equal(obs.published, false, `got published or approved, want neither: ${show(obs)}`);
  assert.equal(obs.checkout_unchanged, true, `got changed bytes of ${REPLACED} in the checkout: ${show(obs)}`);
});

Then(P + 'the base run saw the replaced file with its original bytes and as {string}', function (mode) {
  const run = baseRun(this);
  assert.equal(run.replaced, 'original', `got ${REPLACED} ${run.replaced} in the base run, want original`);
  assert.equal(run.mode, mode, `got ${REPLACED} ${run.mode} in the base run, want ${mode}`);
});

Then(P + 'the base run saw the added file as {string}', function (state) {
  const run = baseRun(this);
  assert.equal(run.added, state, `got ${ADDED} ${run.added} in the base run, want ${state}`);
});

Then(P + 'after the first base run the second check saw the replaced file as {string} and the added file as {string}', function (replaced, added) {
  const base = baseRun(this);
  assert.equal(base.replaced, 'original', `got ${REPLACED} ${base.replaced} in the first base run, want original`);
  const next = this.staticBaseRunKeepsReplacedFiles.obs.runs[2];
  assert.ok(next && next.check === 'again', `got ${show(next)} after the first base run, want a run of the second check`);
  assert.deepEqual([next.replaced, next.mode, next.added], [replaced, 'executable', added], `got ${show(next)} in the second check`);
});

Then(P + 'a stored base result for a package without replaced files is still reused', function () {
  const obs = observe().plain;
  assert.ok(obs.progress.includes('(base result reused)'), `got no reused base result: ${show(obs)}`);
  assert.equal(obs.runs.length, 1, `got ${obs.runs.length} runs of the check, want 1: ${show(obs)}`);
  assert.equal(obs.status, 'preexisting', `got recorded status ${obs.status}, want preexisting: ${show(obs)}`);
});
