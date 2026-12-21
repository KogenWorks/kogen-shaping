'use strict';
// Acceptance of timed-out-static-check-refuses-shape. The When step compiles the shape package's
// tests with the Go harness timed-out-static-check-refuses-shape__driver/harness_test.go.txt
// (through a Go overlay), runs one named harness test and reads the JSON observation it wrote to
// TSCR_OUT. The Then steps compare that observation with the feature.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {When, Then} = require('@cucumber/cucumber');

const P = 'timed-out-static-check-refuses-shape: ';
const HARNESS = path.resolve('features/steps/timed-out-static-check-refuses-shape__driver/harness_test.go.txt');
const TESTS = {
  'double-timeout': 'TestTSCRDoubleTimeout',
  'repeat-passes': 'TestTSCRRepeatPasses',
  'repeat-fails': 'TestTSCRRepeatFails',
  'not-found': 'TestTSCRNotFound',
  'skipped-round-2': 'TestTSCRSkippedRound2',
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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'tscr-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/tscr_acceptance_test.go')]: HARNESS}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env({}), encoding: 'utf8', timeout: 280000});
  if (b.status !== 0) throw new Error(`go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`);
  built = {dir, bin};
  return built;
}

const ran = {};
function observe(key) {
  const test = TESTS[key];
  assert.ok(test, `unknown harness scenario ${key}`);
  if (ran[key]) return ran[key];
  const b = build();
  const out = path.join(b.dir, test + '.json');
  const args = ['-test.run', '^' + test + '$', '-test.count=1', '-test.v', '-test.timeout=100s'];
  const r = spawnSync(b.bin, args, {cwd: path.resolve('shape'), env: env({TSCR_OUT: out}), encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024});
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + test + ' ')) {
    throw new Error(`${test}: shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}\n${text}`);
  }
  ran[key] = JSON.parse(fs.readFileSync(out, 'utf8'));
  return ran[key];
}

function shown(o) {
  return `published=${o.published}, calls=${JSON.stringify(o.calls)}, repeat_alone=${o.repeat_alone}, feedback=${JSON.stringify(o.feedback)}, static_events=${JSON.stringify(o.static_events)}, refused_events=${JSON.stringify(o.refused_events)}, shape_time=${JSON.stringify(o.shape_time)}\nstderr (tail):\n${String(o.stderr || '').slice(-3000)}`;
}

When(P + 'the project for {word} is shaped', {timeout: 300000}, function (key) {
  this.tscr = observe(key);
});

Then(P + 'the Intent is published', function () {
  assert.equal(this.tscr.published, true, 'expected Intent to be published\n' + shown(this.tscr));
});

Then(P + 'the Intent is not published', function () {
  assert.equal(this.tscr.published, false, 'expected Intent not to be published\n' + shown(this.tscr));
});

Then(P + 'check {string} was started {int} time(s) in total', function (name, n) {
  const got = (this.tscr.calls || {})[name] || 0;
  assert.equal(got, n, `check ${name} was started ${got} time(s), want ${n}\n` + shown(this.tscr));
});

Then(P + 'the second run of {string} ran alone', function (name) {
  assert.equal(this.tscr.repeat_alone, true, `second run of ${name} did not run alone\n` + shown(this.tscr));
});

Then(P + 'the round {int} refusal text is {string}', function (round, expected) {
  const got = (this.tscr.feedback || {})['c' + round] || '';
  assert.equal(got, expected, `round ${round} refusal text mismatch\n` + shown(this.tscr));
});

Then(P + 'the round {int} refusal text contains {string}', function (round, sub) {
  const got = (this.tscr.feedback || {})['c' + round] || '';
  assert.ok(got.includes(sub), `round ${round} refusal text ${JSON.stringify(got)} does not contain ${JSON.stringify(sub)}\n` + shown(this.tscr));
});

Then(P + 'the progress line {string} appeared {int} time(s)', function (line, n) {
  const lines = String(this.tscr.stderr || '').split('\n').filter(l => l.includes(line));
  assert.equal(lines.length, n, `progress line ${JSON.stringify(line)} appeared ${lines.length} time(s), want ${n}\n` + shown(this.tscr));
});

Then(P + 'round {int} recorded a submission_refused event for gate {string}', function (round, gate) {
  const events = (this.tscr.refused_events || []).filter(e => e.attempt === round && e.gate === gate);
  assert.ok(events.length >= 1, `no submission_refused event for attempt ${round} gate ${gate}\n` + shown(this.tscr));
});

Then(P + 'the round {int} static outcome is {string}', function (round, expected) {
  const ev = (this.tscr.static_events || []).find(e => e.attempt === round);
  assert.ok(ev, `no static_checks event for round ${round}\n` + shown(this.tscr));
  assert.equal(ev.outcome, expected, `round ${round} static outcome is ${ev.outcome}, want ${expected}\n` + shown(this.tscr));
});

Then(P + 'shape_time recorded static_uncharged_ms {int}', function (expected) {
  const st = this.tscr.shape_time;
  assert.ok(st, 'no shape_time event recorded\n' + shown(this.tscr));
  assert.equal(st.static_uncharged_ms, expected, `static_uncharged_ms is ${st.static_uncharged_ms}, want ${expected}\n` + shown(this.tscr));
});
