'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'empty-intent-folder-is-not-shaped: ';
const KEY = 'emptyIntentFolderIsNotShaped';
const TEST = 'TestEmptyIntentFolderObservation';
const TARGET = 'shape/empty_intent_folder_observation_test.go';
const SOURCE = path.join(__dirname, 'empty-intent-folder-is-not-shaped__driver', 'observe_test.go.txt');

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

function go(args) {
  const r = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(r.status, 0, `for ${TEST}: go ${args.join(' ')} exited ${r.status}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout}${r.stderr}`);
}

// build compiles the standalone Shape command and, with the driver added, the shape tests once.
function build() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'eif-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const binary = path.join(dir, 'kogen-shape');
  const tests = path.join(dir, 'shape.test');
  go(['build', '-o', binary, './cmd/kogen-shape']);
  go(['test', '-c', '-vet=off', '-overlay', overlay, '-o', tests, './shape']);
  built = {dir, binary, tests, runs: 0};
  return built;
}

// observe runs the command once in a project of its own and returns what it left behind.
function observe(file, model) {
  const {dir, binary, tests} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(tests, args, {cwd: path.resolve('shape'), env: env({EIF_BINARY: binary, EIF_FILE: file, EIF_MODEL: model, EIF_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${tests} ${args.join(' ')}) exited ${r.status}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const show = (o) => JSON.stringify(o, null, 2);

Given(P + 'a project with an empty Intent folder and no saved state for its slug', {timeout: 115000}, function () {
  build();
  this[KEY] = {file: ''};
});

Given(P + 'a project whose Intent folder holds only {string}', {timeout: 115000}, function (file) {
  build();
  this[KEY] = {file};
});

When(P + 'Shape runs for that slug with a model that refuses every request', {timeout: 115000}, function () {
  this[KEY].seen = observe(this[KEY].file, 'refuses');
});

When(P + 'Shape runs for that slug with a model that submits a valid package', {timeout: 115000}, function () {
  this[KEY].seen = observe(this[KEY].file, 'package');
});

Then(P + 'the model received a request', function () {
  const {seen} = this[KEY];
  assert.ok(seen.requests >= 1, `got ${seen.requests} model requests, want at least 1: ${show(seen)}`);
});

Then(P + 'the model received no request', function () {
  const {seen} = this[KEY];
  assert.equal(seen.requests, 0, `got ${seen.requests} model requests, want 0: ${show(seen)}`);
});

Then(P + 'the error does not name {string}', function (reason) {
  const {seen} = this[KEY];
  assert.ok(!seen.error.includes(reason), `got error ${JSON.stringify(seen.error)}, want it without ${reason}`);
});

Then(P + 'the error starts with {string}', function (want) {
  const {seen} = this[KEY];
  assert.ok(seen.error.startsWith(want), `got error ${JSON.stringify(seen.error)}, want it to start with ${JSON.stringify(want)}`);
});

Then(P + 'the exit code is {int}', function (want) {
  const {seen} = this[KEY];
  assert.equal(seen.exit, want, `got exit code ${seen.exit}, want ${want}: ${show(seen)}`);
});

Then(P + 'the Intent folder holds {string} and {string} as the model submitted them', function (first, second) {
  const {seen} = this[KEY];
  assert.deepEqual(Object.keys(seen.files).sort(), [first, second].sort(), `got files ${Object.keys(seen.files)}, want ${first} and ${second}`);
  assert.deepEqual(seen.files, seen.package, `got ${show(seen.files)}, want the submitted files ${show(seen.package)}`);
});

Then(P + 'the Intent folder still holds only {string}, unchanged', function (file) {
  const {seen} = this[KEY];
  assert.deepEqual(seen.files, {[file]: 'kept as it was\n'}, `got ${show(seen.files)}, want only ${file}, unchanged`);
});
