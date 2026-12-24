'use strict';
// Acceptance of static-checks-run-declared-groups-together. The Given step compiles the shape
// package's tests with the Go harness of this Intent (through a Go overlay), the When step runs one
// named harness test and reads the JSON observation it wrote to GRPT_OUT, and the Then steps
// compare that observation with the feature.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const SLUG = 'static-checks-run-declared-groups-together';
const P = SLUG + ': ';
const HARNESS = path.resolve('features/steps/static-checks-run-declared-groups-together__driver/harness_test.go.txt');
const TESTS = {
  'paired': 'TestGRPTPaired',
  'base-run': 'TestGRPTBaseRun',
  'overlapped-timeouts': 'TestGRPTOverlappedTimeouts',
};

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

let built;
function build() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'grpt-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/grptogether_acceptance_test.go')]: HARNESS}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env({}), encoding: 'utf8', timeout: 110000});
  if (b.status !== 0) throw new Error(`go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`);
  built = {dir, bin};
  return built;
}

const ran = {};
function observe(key) {
  const test = TESTS[key];
  assert.ok(test, `unknown harness project ${key}`);
  if (ran[key]) return ran[key];
  const b = build();
  const out = path.join(b.dir, test + '.json');
  const args = ['-test.run', '^' + test + '$', '-test.count=1', '-test.v', '-test.timeout=100s'];
  const r = spawnSync(b.bin, args, {cwd: path.resolve('shape'), env: env({GRPT_OUT: out}), encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024});
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + test + ' ')) {
    throw new Error(`${test}: shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}\n${text}`);
  }
  ran[key] = JSON.parse(fs.readFileSync(out, 'utf8'));
  return ran[key];
}

function shown(o) {
  return `checks=${JSON.stringify((o.event.checks || []).map(c => [c.name, c.status]))}, progress=${JSON.stringify(o.progress)}, runs=${JSON.stringify(o.runs)}, uncharged=${JSON.stringify(o.uncharged)}\nstderr (tail):\n${String(o.stderr || '').slice(-3000)}`;
}

Given(P + 'the scripted shaper harness is built', {timeout: 115000}, function () {
  build();
});

When(P + 'the {word} project is shaped', {timeout: 115000}, function (key) {
  this[SLUG] = observe(key);
});

Then(P + 'the first {string} event shows check {string} with status {string}', function (event, name, status) {
  const o = this[SLUG];
  assert.equal(o.event.event, event, shown(o));
  const c = (o.event.checks || []).find(x => x.name === name);
  assert.ok(c, `the first ${event} event has no check ${name}\n` + shown(o));
  assert.equal(c.status, status, `check ${name} is ${c.status}, want ${status}\n` + shown(o));
});

Then(P + 'the static check progress lines are {string} and then {string}', function (first, second) {
  const o = this[SLUG];
  // A progress line of Shape ends in the elapsed time, " (<n> s)".
  const lines = (o.progress || []).map(l => l.replace(/ \(\d+ s\)$/, ''));
  assert.deepEqual(lines, [first, second], `static check progress lines: got ${JSON.stringify(lines)}, want ${JSON.stringify([first, second])}\n` + shown(o));
});

Then(P + 'slow.saw-shaped exists afterwards', function () {
  const o = this[SLUG];
  assert.equal(o.slow_saw_shaped, true, 'slow.saw-shaped does not exist: the step file was gone while slow still ran\n' + shown(o));
});

function runsOf(o, name) {
  return (o.runs || []).filter(r => r.name === name);
}

Then(P + 'checks {string} and {string} ran together first and each was then repeated alone', function (a, b) {
  const o = this[SLUG];
  for (const [name, other] of [[a, b], [b, a]]) {
    const runs = runsOf(o, name);
    assert.equal(runs.length, 2, `check ${name} ran ${runs.length} time(s), want 2\n` + shown(o));
    assert.deepEqual(runs[0].beside, [other], `the first run of ${name} ran beside ${JSON.stringify(runs[0].beside)}, want [${other}]\n` + shown(o));
    assert.deepEqual(runs[1].beside, [], `the repeat of ${name} ran beside ${JSON.stringify(runs[1].beside)}, want no other run\n` + shown(o));
  }
});

Then(P + 'check {string} ran once, beside no other check', function (name) {
  const o = this[SLUG];
  const runs = runsOf(o, name);
  assert.equal(runs.length, 1, `check ${name} ran ${runs.length} time(s), want 1\n` + shown(o));
  assert.deepEqual(runs[0].beside, [], `${name} ran beside ${JSON.stringify(runs[0].beside)}\n` + shown(o));
});

Then(P + 'the time not charged to the shaping budget is {int} ms', function (ms) {
  const o = this[SLUG];
  assert.equal(o.uncharged, ms, `static_uncharged_ms is ${o.uncharged}, want ${ms}\n` + shown(o));
});
