'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'starved-control-run-is-repeated-alone: ';
const TEST = 'TestStarvedControlRepeatAcceptance';
const TARGET = 'shape/starved_control_repeat_acceptance_test.go';

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

let built = null;

function harness() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'scr-'));
  owned.push(dir);
  const source = path.join(__dirname, 'starved-control-run-is-repeated-alone__driver', 'harness_test.go.txt');
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: source}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 110000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building the harness of ${TEST}: go ${args.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin};
  return built;
}

const checks = new Map();

// check runs one wrong-implementation check of the fixture, once per distinct input.
function check(wrongs, cpus, clock) {
  const key = JSON.stringify([wrongs, cpus, clock]);
  if (!checks.has(key)) {
    const {dir, bin} = harness();
    const out = path.join(dir, `observation-${checks.size}.json`);
    const inputs = {SCR_WRONGS: wrongs, SCR_CPUS: String(cpus), SCR_OUT: out, ...clock};
    const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=100s'];
    const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env(inputs), encoding: 'utf8', timeout: 110000, maxBuffer: 32 * 1024 * 1024});
    const shown = `${TEST} (${JSON.stringify(inputs)}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout}${r.stderr}`;
    assert.equal(r.status, 0, shown);
    const passes = (r.stdout || '').split('\n').filter(l => l.startsWith(`--- PASS: ${TEST} `)).length;
    assert.equal(passes, 1, `${TEST} did not pass exactly once (${passes} PASS lines): ${shown}`);
    checks.set(key, JSON.parse(fs.readFileSync(out, 'utf8')));
  }
  return checks.get(key);
}

// The positions of each run of an implementation in the acceptance command's counter.
function runs(o, name) {
  const at = prefix => o.trace.flatMap((line, i) => line === `${prefix} ${name}` ? [i] : []);
  const starts = at('start'), ends = at('end');
  return starts.map((start, i) => ({start, end: ends[i]}));
}

function run(o, name, n) {
  const all = runs(o, name);
  assert.ok(all.length >= n && all[n - 1].end !== undefined, `run ${n} of ${name} did not start and end: ${JSON.stringify(o.trace)}`);
  return all[n - 1];
}

// The strings of the event's records about one implementation, in whatever shape they are kept.
function recorded(event, name) {
  const out = [];
  const collect = v => {
    if (typeof v === 'string') out.push(v);
    else if (v && typeof v === 'object') Object.values(v).forEach(collect);
  };
  const find = v => {
    if (!v || typeof v !== 'object') return;
    if (!Array.isArray(v) && Object.values(v).includes(name)) return collect(v);
    for (const [k, child] of Object.entries(v)) (k === name ? collect : find)(child);
  };
  find(event);
  return out;
}

const shown = o => JSON.stringify({refusal: o.refusal, event: o.event, trace: o.trace});

Given(P + 'the parcel-label harness is built', {timeout: 115000}, function () {
  harness();
});

When(P + 'Shape checks the parcel-label controls {string} on {int} processor(s)', {timeout: 115000}, function (wrongs, cpus) {
  this.observed = check(wrongs, cpus, {});
});

When(P + 'Shape checks the parcel-label controls {string} on {int} processors with a batch of {int} seconds and a repeat of {int} seconds', {timeout: 115000}, function (wrongs, cpus, batch, repeat) {
  this.observed = check(wrongs, cpus, {SCR_BATCH: String(batch), SCR_REPEAT: String(repeat)});
});

Then(P + 'the check is clean', function () {
  const o = this.observed;
  assert.deepEqual(o.refusal, [], `the draft was refused: ${shown(o)}`);
  assert.equal(o.event.result, 'clean', shown(o));
});

Then(P + '{string} ran {int} time(s)', function (name, n) {
  const o = this.observed;
  assert.equal(runs(o, name).length, n, `runs of ${name}: ${JSON.stringify(o.trace)}`);
});

Then(P + 'the first runs of {string} and {string} overlapped', function (a, b) {
  const o = this.observed, x = run(o, a, 1), y = run(o, b, 1);
  assert.ok(x.start < y.end && y.start < x.end, `the runs did not overlap: ${JSON.stringify(o.trace)}`);
});

Then(P + 'the second run of {string} started after the run of {string} had ended', function (repeated, other) {
  const o = this.observed, second = run(o, repeated, 2), first = run(o, other, 1);
  assert.ok(second.start > first.end && second.start > run(o, repeated, 1).end, `the repeat of ${repeated} did not wait: ${JSON.stringify(o.trace)}`);
});

Then(P + 'the second runs of {string} and {string} did not overlap', function (a, b) {
  const o = this.observed, x = run(o, a, 2), y = run(o, b, 2);
  assert.ok(x.end < y.start || y.end < x.start, `the solo runs overlapped: ${JSON.stringify(o.trace)}`);
});

Then(P + 'the control evidence of {string} has the failed step {string}', function (name, step) {
  const o = this.observed;
  const entries = (o.event.controls || []).filter(c => c.name === name);
  assert.equal(entries.length, 1, `control evidence of ${name}: ${shown(o)}`);
  assert.equal(entries[0].failed_step, step, shown(o));
});

Then(P + 'the event also records that {string} failed at {string}', function (name, step) {
  const o = this.observed;
  assert.ok(recorded(o.event, name).includes(step), `the event does not record ${name} at "${step}": ${shown(o)}`);
});

Then(P + 'the event records {string} failing at {string} in both of its runs', function (name, step) {
  const o = this.observed;
  const n = recorded(o.event, name).filter(s => s === step).length;
  assert.ok(n >= 2, `the event records ${name} at "${step}" ${n} time(s), want the batch result and the solo result: ${shown(o)}`);
});

Then(P + 'the draft is refused with exactly these lines:', function (lines) {
  const o = this.observed;
  assert.deepEqual(o.refusal, lines.split('\n'), shown(o));
});

Then(P + 'the draft is refused by the time cap and no line names the step {string}', function (step) {
  const o = this.observed;
  assert.ok(o.refusal.some(l => l.startsWith('- time cap: the runs exceeded the total time cap of ')), `no time cap line: ${shown(o)}`);
  assert.ok(!o.refusal.some(l => l.includes(step)), `a batch result reached the refusal: ${shown(o)}`);
});
