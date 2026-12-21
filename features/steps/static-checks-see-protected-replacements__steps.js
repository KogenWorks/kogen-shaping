'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const TEST = 'TestStaticChecksSeeProtectedReplacementsObservation';
const TARGET = 'shape/static_checks_see_protected_replacements_observation_test.go';
const P = 'static-checks-see-protected-replacements: ';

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

function observe() {
  if (cached !== null) return cached;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'scspr-'));
  owned.push(dir);
  const source = path.join(__dirname, 'static-checks-see-protected-replacements__driver', 'observe_test.go.txt');
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: source}}));
  const bin = path.join(dir, 'shape.test');
  const build = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', build, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  if (b.status !== 0) {
    throw new Error(`building ${TEST} in ./shape: go ${build.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  }
  const out = path.join(dir, 'observation.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({SCSPR_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  const output = (r.stdout || '') + (r.stderr || '');
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${output}`;
  assert.equal(r.error, undefined, shown);
  assert.equal(r.status, 0, shown);
  const passes = output.split('\n').filter(l => l.startsWith('--- PASS: ' + TEST + ' ')).length;
  assert.equal(passes, 1, `${TEST} did not pass exactly once (${passes} PASS lines, absent or skipped): ${shown}`);
  assert.ok(fs.existsSync(out), `${TEST} wrote no observation file: ${shown}`);
  cached = JSON.parse(fs.readFileSync(out, 'utf8'));
  return cached;
}

Given(P + 'the scripted Shape harness is ready', function () {
  const source = path.join(__dirname, 'static-checks-see-protected-replacements__driver', 'observe_test.go.txt');
  assert.ok(fs.existsSync(source), `missing driver source at ${source}`);
});

When(P + 'round 1 submits a failing replacement of {string} with {string} on 3 lines and round 2 updates it to {string} once', {timeout: 115000}, function (file, token1, token2) {
  assert.equal(file, 'features/steps/old__driver/check.exs');
  assert.equal(token1, 'Alpha');
  assert.equal(token2, 'Alpha');
  this.staticChecksSeeProtectedReplacements = observe().round1_and_round2;
});

Then(P + 'round 1 is refused naming check {string} and {string} with output {string} and publishes nothing', function (checkName, filePath, outputLine) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.round1_published, false, `expected round 1 to publish nothing, got published=${c.round1_published}, exit=${c.round1_exit}, feedback=${c.round1_feedback}`);
  assert.ok((c.round1_feedback || '').includes(checkName), `expected round 1 feedback to name check ${JSON.stringify(checkName)}, got:\n${c.round1_feedback}`);
  assert.ok((c.round1_feedback || '').includes(filePath), `expected round 1 feedback to name ${JSON.stringify(filePath)}, got:\n${c.round1_feedback}`);
  assert.ok((c.round1_feedback || '').includes(outputLine), `expected round 1 feedback to contain ${JSON.stringify(outputLine)}, got:\n${c.round1_feedback}`);
});

Then(P + 'round 1 records check {string} as {string} with a passing base run', function (checkName, status) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.round1_check_name, checkName, `expected check ${checkName}, got ${c.round1_check_name}`);
  assert.equal(c.round1_check_status, status, `expected recorded check status ${status}, got ${c.round1_check_status} (base_passed=${c.round1_base_passed}, feedback=${c.round1_feedback})`);
  assert.equal(c.round1_base_passed, true, `expected base run to pass without the replaced file, got base_log=${JSON.stringify(c.round1_base_log)}`);
});

Then(P + 'the checkout file {string} still has its original bytes after round 1', function (filePath) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.round1_checkout_bytes, c.before_bytes, `expected checkout ${filePath} to keep original bytes ${JSON.stringify(c.before_bytes)}, got ${JSON.stringify(c.round1_checkout_bytes)}`);
});

Then(P + 'round 2 passes on the kept copy and publishes the Intent with outcome {string}', function (outcome) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.round2_published, true, `expected round 2 to publish Intent, got published=${c.round2_published}, exit=${c.round2_exit}, err=${c.round2_error}`);
  assert.equal(c.round2_outcome, outcome, `expected static outcome ${outcome}, got ${c.round2_outcome}`);
  assert.equal(c.round2_reused_copy, true, `expected round 2 to reuse the kept copy (dir1=${c.round1_dir}, dir2=${c.round2_dir}, stderr=${c.round2_stderr})`);
});

When(P + 'round 1 runs static checks with the failing replacement of {string} and round 2 removes protected-changes.json', {timeout: 115000}, function (file) {
  assert.equal(file, 'features/steps/old__driver/check.exs');
  this.staticChecksSeeProtectedReplacements = observe().removed_replacement;
});

Then(P + 'round 1 records check {string} as {string}', function (checkName, status) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.round1_check_name, checkName, `expected check ${checkName}, got ${c.round1_check_name}`);
  assert.equal(c.round1_check_status, status, `expected round 1 check status ${status}, got ${c.round1_check_status}`);
});

Then(P + 'round 2 reuses the kept copy and records check {string} as {string}', function (checkName, status) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.round2_check_name, checkName, `expected check ${checkName}, got ${c.round2_check_name}`);
  assert.equal(c.round2_reused_copy, true, `expected round 2 to reuse kept copy (dir1=${c.round1_dir}, dir2=${c.round2_dir}, progress=${c.round2_progress})`);
  assert.equal(c.round2_check_status, status, `expected round 2 check status ${status}, got ${c.round2_check_status}`);
  assert.equal(c.checkout_bytes, c.before_bytes, `expected checkout bytes unchanged, got ${JSON.stringify(c.checkout_bytes)}`);
});

When(P + 'Approve runs with no recorded static result on the round 1 failing replacement package', {timeout: 115000}, function () {
  this.staticChecksSeeProtectedReplacements = observe().approve_unrecorded;
});

Then(P + 'approval is refused with output {string} and writes no approval', function (outputLine) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.notEqual(c.exit, 0, `expected Approve to be refused, got exit=${c.exit}, err=${c.error}, stdout=${c.stdout}`);
  assert.equal(c.approved, false, `expected no approval to be written`);
  assert.ok((c.error || '').includes(outputLine), `expected Approve refusal to include ${JSON.stringify(outputLine)}, got:\n${c.error}`);
});

When(P + 'Shape runs with the same replacement row and a passing scripted check', {timeout: 115000}, function () {
  this.staticChecksSeeProtectedReplacements = observe().passing_once;
});

Then(P + 'the Intent is published with outcome {string} and the check started {int} time', function (outcome, starts) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.published, true, `expected Intent to be published, got published=${c.published}, exit=${c.exit}, err=${c.error}`);
  assert.equal(c.outcome, outcome, `expected static outcome ${outcome}, got ${c.outcome}`);
  assert.equal(c.starts, starts, `expected check to start ${starts} time, got ${c.starts}`);
});

When(P + 'static checks run on a package whose protected-changes.json rows are not decodable', {timeout: 115000}, function () {
  this.staticChecksSeeProtectedReplacements = observe().undecodable_rows;
});

Then(P + 'static checks complete without error with outcome {string}', function (outcome) {
  const c = this.staticChecksSeeProtectedReplacements;
  assert.equal(c.error, '', `expected no error for undecodable protected-changes.json, got: ${c.error}`);
  assert.equal(c.outcome, outcome, `expected outcome ${outcome}, got ${c.outcome}`);
});
