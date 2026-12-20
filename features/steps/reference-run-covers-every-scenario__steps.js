'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const TEST = 'TestReferenceRunCoversEveryScenarioObservation';
const TARGET = 'shape/reference_run_covers_every_scenario_observation_test.go';
const P = 'reference-run-covers-every-scenario: ';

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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rrces-'));
  owned.push(dir);
  const source = path.join(__dirname, 'reference-run-covers-every-scenario__driver', 'observe_test.go.txt');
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
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({RRCES_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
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
  const source = path.join(__dirname, 'reference-run-covers-every-scenario__driver', 'observe_test.go.txt');
  assert.ok(fs.existsSync(source), `missing driver source at ${source}`);
});

When(P + 'Shape runs on a sample repo whose review returns no checked property and whose controls.json has a passing correct implementation and one wrong implementation', {timeout: 115000}, function () {
  this.rrces = observe().unchecked_passes;
});

When(P + 'Shape runs on a sample repo whose review returns no checked property and whose correct implementation fails scenario {string} at step {string} with error line {string}', {timeout: 115000}, function (scenario, step, errorLine) {
  assert.equal(scenario, 'Second scenario');
  assert.equal(step, 'Then is-even: second check passes');
  assert.equal(errorLine, 'Finding already exists: c-001');
  this.rrces = observe().unchecked_fails;
});

When(P + 'Shape runs on a sample repo whose review checks only scenario {string} and whose correct implementation passes {string} but fails {string}', {timeout: 115000}, function (checked, passed, failed) {
  assert.equal(checked, 'First scenario');
  assert.equal(passed, 'First scenario');
  assert.equal(failed, 'Second scenario');
  this.rrces = observe().outside_checked_property_fails;
});

Then(P + 'Shape offers the package', function () {
  const c = this.rrces;
  assert.equal(c.offered, true, `expected Shape to offer the package, got offered=${c.offered}, exit=${c.exit}, error=${c.error}, refusal=${c.refusal_output}`);
});

Then(P + "Shape's control record shows {int} acceptance run for the correct implementation and {int} wrong implementations tested", function (runs, wrongTested) {
  const c = this.rrces;
  assert.equal(c.control_events, 1, `expected 1 wrong_implementation_check event, got ${c.control_events} (${JSON.stringify(c)})`);
  assert.equal(c.control_result, 'clean', `expected clean control record, got ${c.control_result} (${JSON.stringify(c)})`);
  assert.equal(c.control_runs, runs, `expected ${runs} acceptance run in control record, got ${c.control_runs} (${JSON.stringify(c)})`);
  assert.equal(c.wrong_tested, wrongTested, `expected ${wrongTested} wrong implementations tested, got ${c.wrong_tested} (${JSON.stringify(c)})`);
});

Then(P + 'Shape offers no package', function () {
  const c = this.rrces;
  assert.equal(c.offered, false, `expected Shape to offer no package, got offered=${c.offered}, exit=${c.exit}, error=${c.error}`);
});

Then(P + "Shape's refusal output names scenario {string}, step {string}, and error line {string}", function (scenario, step, errorLine) {
  const out = this.rrces.refusal_output || '';
  assert.ok(out.includes(scenario), `expected refusal output to name scenario ${JSON.stringify(scenario)}, got:\n${out}`);
  assert.ok(out.includes(step), `expected refusal output to name step ${JSON.stringify(step)}, got:\n${out}`);
  assert.ok(out.includes(errorLine), `expected refusal output to name error line ${JSON.stringify(errorLine)}, got:\n${out}`);
});

Then(P + "Shape's refusal output names scenario {string}", function (scenario) {
  const out = this.rrces.refusal_output || '';
  assert.ok(out.includes(scenario), `expected refusal output to name scenario ${JSON.stringify(scenario)}, got:\n${out}`);
});
