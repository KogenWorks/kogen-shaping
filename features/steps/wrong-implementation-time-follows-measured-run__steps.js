'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, Then} = require('@cucumber/cucumber');

const TEST = 'TestWrongImplTimeMeasuredAcceptance';
const TARGET = 'shape/wrong_impl_time_measured_acceptance_test.go';
const P = 'wrong-implementation-time-follows-measured-run: ';

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

let observation = null;

function harness() {
  if (observation !== null) return observation;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'witm-'));
  owned.push(dir);
  const source = path.join(__dirname, 'wrong-implementation-time-follows-measured-run__driver', 'harness_test.go.txt');
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: source}}));
  const bin = path.join(dir, 'shape.test');
  const build = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', build, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  if (b.status !== 0) {
    throw new Error(`building the harness of ${TEST}: go ${build.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  }
  const out = path.join(dir, 'observation.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({WITM_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  const output = (r.stdout || '') + (r.stderr || '');
  const shown = `${TEST} (shape.test ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${output}`;
  assert.equal(r.error, undefined, shown);
  assert.equal(r.status, 0, shown);
  const passes = output.split('\n').filter(l => l.startsWith('--- PASS: ' + TEST + ' ')).length;
  assert.equal(passes, 1, `${TEST} did not pass exactly once (${passes} PASS lines): ${shown}`);
  assert.ok(fs.existsSync(out), `${TEST} wrote no observation file: ${shown}`);
  observation = JSON.parse(fs.readFileSync(out, 'utf8'));
  return observation;
}

Given(P + 'the measured time allowance harness has run', {timeout: 115000}, function () {
  harness();
});

Then(P + 'all five planned runs complete cleanly with each wrong implementation rejected and no time-cap problem', function () {
  const c = harness().slow_completes;
  assert.equal(c.error, '', `slow_completes error: ${c.error}`);
  assert.equal(c.event_result, 'clean', `expected clean result, got ${c.event_result}; refusal: ${JSON.stringify(c.refusal)}`);
  assert.deepEqual(c.refusal, [], `expected no refusal lines, got ${JSON.stringify(c.refusal)}`);
  assert.equal(c.runs, 5, `expected 5 runs started, got ${c.runs}`);
  assert.equal(c.event_runs, 5, `expected 5 event runs, got ${c.event_runs}`);
  assert.equal((c.controls || []).length, 4, `expected 4 wrong implementation verdicts, got ${JSON.stringify(c.controls)}`);
  for (const ev of c.controls) {
    assert.ok(ev.failed_step && ev.assertion, `wrong implementation ${ev.name} was not rejected with assertion evidence: ${JSON.stringify(ev)}`);
  }
});

Then(P + 'the check ends on time, names the hung wrong implementation as having no completed result, and keeps the verdicts of the finished runs', function () {
  const c = harness().slow_hangs;
  assert.equal(c.error, '', `slow_hangs error: ${c.error}`);
  assert.equal(c.event_result, 'refused', `expected refused result, got ${c.event_result}`);
  assert.equal(c.runs, 4, `expected check to stop after 4 started runs (correct, two finished wrongs, hung wrong), got ${c.runs}`);
  const capLine = (c.refusal || []).find(l => l.startsWith('- time cap:'));
  assert.ok(capLine, `expected a time cap line in refusal: ${JSON.stringify(c.refusal)}`);
  const missingLine = (c.refusal || []).find(l => l.includes('sub hung') && /no completed result/i.test(l));
  assert.ok(missingLine, `expected refusal to name "sub hung" as having no completed result: ${JSON.stringify(c.refusal)}`);
  const looseLine = (c.refusal || []).find(l => l.includes('add loose') && l.includes('passes scenario'));
  assert.ok(looseLine, `expected refusal to keep verdict of finished wrong implementation "add loose": ${JSON.stringify(c.refusal)}`);
  const subEv = (c.controls || []).find(e => e.name === 'sub removed 0');
  assert.ok(subEv && subEv.failed_step && subEv.assertion, `expected finished wrong implementation "sub removed 0" to keep its rejection verdict: ${JSON.stringify(c.controls)}`);
});

Then(P + "the hung wrong implementation is ended within today's 300 second cap and named as having no completed result", function () {
  const c = harness().fast_hangs;
  assert.equal(c.error, '', `fast_hangs error: ${c.error}`);
  assert.equal(c.event_result, 'refused', `expected refused result, got ${c.event_result}`);
  assert.ok(c.time_cap_seconds > 0 && c.time_cap_seconds <= 300, `expected time_cap_seconds <= 300 for fast project, got ${c.time_cap_seconds}`);
  const capLine = (c.refusal || []).find(l => l.startsWith('- time cap:'));
  assert.ok(capLine, `expected a time cap line in refusal: ${JSON.stringify(c.refusal)}`);
  const missingLine = (c.refusal || []).find(l => l.includes('sub hung') && /no completed result/i.test(l));
  assert.ok(missingLine, `expected refusal to name "sub hung" as having no completed result: ${JSON.stringify(c.refusal)}`);
});

Then(P + 'the time cap message states the measured time of the correct run and the allowance that followed from it', function () {
  const o = harness();
  for (const [name, measuredSec] of [['slow_hangs', 120], ['fast_hangs', 2]]) {
    const c = o[name];
    assert.equal(c.error, '', `${name} error: ${c.error}`);
    const capLine = (c.refusal || []).find(l => l.startsWith('- time cap:'));
    assert.ok(capLine, `${name} had no time cap line: ${JSON.stringify(c.refusal)}`);
    assert.ok(c.time_cap_seconds > 0, `${name} recorded no time_cap_seconds: ${JSON.stringify(c)}`);
    assert.match(capLine, new RegExp(`\\b${measuredSec}\\s+seconds\\b`),
      `${name} time cap line does not state the measured correct run time (${measuredSec} seconds): ${capLine}`);
    assert.match(capLine, new RegExp(`\\b${c.time_cap_seconds}\\s+seconds\\b`),
      `${name} time cap line does not state the allowance (${c.time_cap_seconds} seconds): ${capLine}`);
  }
  assert.ok(o.slow_hangs.time_cap_seconds > 300, `expected slow_hangs allowance > 300, got ${o.slow_hangs.time_cap_seconds}`);
  assert.ok(o.fast_hangs.time_cap_seconds <= 300, `expected fast_hangs allowance <= 300, got ${o.fast_hangs.time_cap_seconds}`);
});
