'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const TEST = 'TestDeferredControlsProveReachableScenariosObservation';
const TARGET = 'shape/deferred_controls_prove_reachable_scenarios_observation_test.go';
const P = 'deferred-controls-prove-reachable-scenarios: ';

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

let cached = null;

function observe() {
  if (cached !== null) return cached;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'dcprs-'));
  owned.push(dir);
  const source = path.join(__dirname, 'deferred-controls-prove-reachable-scenarios__driver', 'observe_test.go.txt');
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: source}}));
  const bin = path.join(dir, 'shape.test');
  const build = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', build, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  if (b.status !== 0) {
    throw new Error(`building ${TEST}: go ${build.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  }
  const out = path.join(dir, 'observation.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({DCPRS_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  const output = (r.stdout || '') + (r.stderr || '');
  const shown = `${TEST} (shape.test ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${output}`;
  assert.equal(r.error, undefined, shown);
  assert.equal(r.status, 0, shown);
  const passes = output.split('\n').filter(l => l.startsWith('--- PASS: ' + TEST + ' ')).length;
  assert.equal(passes, 1, `${TEST} did not pass exactly once (${passes} PASS lines): ${shown}`);
  assert.ok(fs.existsSync(out), `${TEST} wrote no observation file: ${shown}`);
  cached = JSON.parse(fs.readFileSync(out, 'utf8'));
  return cached;
}

Given(P + 'the scripted Shape harness is ready', function () {
  const source = path.join(__dirname, 'deferred-controls-prove-reachable-scenarios__driver', 'observe_test.go.txt');
  assert.ok(fs.existsSync(source), `missing driver source at ${source}`);
});

When(P + 'Shape runs with deferred controls where correct passes A and B, fails C with {string}, and C is listed unproven with a 70000-byte tracked file', {timeout: 115000}, function (failureLine) {
  assert.equal(failureLine, 'needs large generated file');
  this.dcprs = observe().partial_large_file;
});

When(P + 'Shape runs with deferred controls where correct passes A and B, fails C, and C is not listed in unproven', {timeout: 115000}, function () {
  this.dcprs = observe().unlisted_failure;
});

When(P + 'Shape runs with deferred controls where C is listed unproven needing a 1000-byte unprotected tracked file {string}', {timeout: 115000}, function (file) {
  assert.equal(file, 'small.dat');
  this.dcprs = observe().small_unprotected_file;
});

When(P + 'Shape runs with deferred controls where C is listed unproven needing a path listed in protected-changes.json', {timeout: 115000}, function () {
  this.dcprs = observe().protected_change_path;
});

When(P + 'Shape runs with deferred controls where correct passes A, B and C while C is listed unproven', {timeout: 115000}, function () {
  this.dcprs = observe().passing_unproven;
});

When(P + 'Shape runs on a 3-scenario package with bare deferred controls', {timeout: 115000}, function () {
  this.dcprs = observe().bare_deferral;
});

When(P + 'Shape runs on a 3-scenario package with all scenarios listed unproven and no correct implementation', {timeout: 115000}, function () {
  this.dcprs = observe().all_unproven_no_correct;
});

Then(P + 'Shape offers the package', function () {
  const c = this.dcprs;
  assert.equal(c.offered, true, `expected Shape to offer the package, got offered=${c.offered}, exit=${c.exit}, error=${c.error}, refusal=${c.refusal_output}`);
});

Then(P + 'Shape offers no package', function () {
  const c = this.dcprs;
  assert.equal(c.offered, false, `expected Shape to offer no package, got offered=${c.offered}, exit=${c.exit}, error=${c.error}`);
});

Then(P + 'the control record shows {int} acceptance run(s) and result {string}', function (runs, result) {
  const c = this.dcprs;
  assert.equal(c.control_events, 1, `expected 1 wrong_implementation_check event, got ${c.control_events} (${JSON.stringify(c)})`);
  assert.equal(c.control_runs, runs, `expected ${runs} acceptance run(s) in control record, got ${c.control_runs} (${JSON.stringify(c)})`);
  assert.equal(c.control_result, result, `expected control record result ${JSON.stringify(result)}, got ${JSON.stringify(c.control_result)} (${JSON.stringify(c)})`);
});

Then(P + 'the offered notice states {string} passed and names scenario {string} with failure line {string}', function (fraction, scenario, failureLine) {
  const notice = this.dcprs.notice || '';
  assert.ok(notice.includes(fraction), `expected offered notice to state ${JSON.stringify(fraction)} passed, got:\n${notice}`);
  assert.ok(notice.includes(scenario), `expected offered notice to name scenario ${JSON.stringify(scenario)}, got:\n${notice}`);
  assert.ok(notice.includes(failureLine), `expected offered notice to include failure line ${JSON.stringify(failureLine)}, got:\n${notice}`);
});

Then(P + 'the refusal output names scenario {string} and step {string}', function (scenario, step) {
  const out = this.dcprs.refusal_output || '';
  assert.ok(out.includes(scenario), `expected refusal output to name scenario ${JSON.stringify(scenario)}, got:\n${out}`);
  assert.ok(out.includes(step), `expected refusal output to name step ${JSON.stringify(step)}, got:\n${out}`);
});

Then(P + 'the refusal output names scenario {string}', function (scenario) {
  const out = this.dcprs.refusal_output || '';
  assert.ok(out.includes(scenario), `expected refusal output to name scenario ${JSON.stringify(scenario)}, got:\n${out}`);
});

Then(P + 'the refusal output contains {string}', function (text) {
  const out = this.dcprs.refusal_output || '';
  assert.ok(out.includes(text), `expected refusal output to contain ${JSON.stringify(text)}, got:\n${out}`);
});
