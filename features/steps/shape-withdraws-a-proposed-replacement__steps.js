'use strict';
// Compiles the observation driver into package shape through a Go overlay, runs one scripted
// Shape per scenario and asserts what it published and what it kept.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'shape-withdraws-a-proposed-replacement: ';
const KEY = 'shapeWithdrawsAProposedReplacement';
const TEST = 'TestShapeWithdrawsAProposedReplacementObservation';
const TARGET = 'shape/shape_withdraws_a_proposed_replacement_observation_test.go';
const SOURCE = path.join(__dirname, 'shape-withdraws-a-proposed-replacement__driver', 'observe_test.go.txt');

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

function build() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'swpr-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-trimpath', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${args.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin};
  return built;
}

function observe(caseName) {
  const {dir, bin} = build();
  const out = path.join(dir, `${caseName}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {
    cwd: path.resolve('shape'),
    encoding: 'utf8',
    timeout: 70000,
    maxBuffer: 32 * 1024 * 1024,
    env: env({SWPR_CASE: caseName, SWPR_OUT: out}),
  });
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const stepFile = (slug) => `features/steps/${slug}__steps.js`;

function feedback(o) {
  const refusals = (o.outputs || []).filter((s) => /^(invalid|not ready)/.test(s));
  return `exit ${o.exit} ${o.err}\nrefusals:\n${refusals.join('\n---\n')}`;
}

// expectedRow is the replacement row of an earlier Intent's step file with its old and new bytes.
function expectedRow(o, file) {
  const prefix = file === stepFile('list-items') ? 'list' : 'add';
  assert.ok(file === stepFile('list-items') || file === stepFile('add-item'), `unknown earlier file ${file}`);
  return {path: file, before: o[`${prefix}_before`], after: o[`${prefix}_new`]};
}

Given(P + 'a scripted author and a repository with the earlier Intents {string} and {string}', function (first, second) {
  assert.deepEqual([first, second], ['list-items', 'add-item']);
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {};
});

When(P + 'round 1 replaces the step file of {string} and is refused, and round 2 sends that file\'s original content with the repair', {timeout: 115000}, function (slug) {
  assert.equal(slug, 'list-items');
  this[KEY].obs = observe('original-content');
});

When(P + 'round 1 replaces the step files of {string} and {string} and is refused, and round 2 sends the original content of the {string} step file with the repair', {timeout: 115000}, function (first, second, withdrawn) {
  assert.deepEqual([first, second, withdrawn], ['list-items', 'add-item', 'list-items']);
  this[KEY].obs = observe('one-of-two');
});

When(P + 'round 1 replaces the step file of {string} and is refused, and round 2 sends [] as {string} with the repair', {timeout: 115000}, function (slug, name) {
  assert.deepEqual([slug, name], ['list-items', 'protected-changes.json']);
  this[KEY].obs = observe('empty-array');
});

When(P + 'round 1 replaces the step file of {string} and is refused, and round 2 sends empty content as {string} with the repair', {timeout: 115000}, function (slug, name) {
  assert.deepEqual([slug, name], ['list-items', 'protected-changes.json']);
  this[KEY].obs = observe('empty-content');
});

When(P + 'round 1 replaces the step file of {string} and is refused, round 2 proposes empty content as {string}, and round 3 replaces the step file of {string} with the repair', {timeout: 115000}, function (first, name, later) {
  assert.deepEqual([first, name, later], ['list-items', 'protected-changes.json', 'add-item']);
  this[KEY].obs = observe('later-proposal');
});

Then(P + 'round 1 kept a replacement of {string}', function (file) {
  const o = this[KEY].obs;
  assert.deepEqual((o.round1_rows || []).map((r) => r.path), [file], `replacements kept after round 1; ${feedback(o)}`);
});

Then(P + 'the kept proposal has no {string} after round 2', function (name) {
  const o = this[KEY].obs;
  assert.equal(name, 'protected-changes.json');
  assert.equal(o.kept_round2, '', `the kept copy of ${name} after the withdrawal; ${feedback(o)}`);
});

Then(P + 'Shape publishes the Intent', function () {
  const o = this[KEY].obs;
  assert.equal(o.exit, 0, `Shape did not publish: ${feedback(o)}`);
  assert.equal(o.intent_written, true, `intent.md was not written: ${feedback(o)}`);
});

Then(P + 'neither the published Intent nor the kept proposal has {string}', function (name) {
  const o = this[KEY].obs;
  assert.equal(name, 'protected-changes.json');
  assert.equal(o.published, '', `the published Intent has ${name}; ${feedback(o)}`);
  assert.equal(o.kept, '', `the kept copy of the retained proposal has ${name}; ${feedback(o)}`);
});

Then(P + 'the published {string} holds only the replacement of {string}', function (name, file) {
  const o = this[KEY].obs;
  assert.equal(name, 'protected-changes.json');
  assert.deepEqual(o.published_rows, [expectedRow(o, file)], `rows of the published ${name}; ${feedback(o)}`);
});
