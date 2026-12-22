'use strict';
// Acceptance of check-too-long-for-shape-is-not-a-refusal. The When step compiles the shape
// package's tests with the Go harness check-too-long-for-shape-is-not-a-refusal__driver/harness_test.go.txt
// (through a Go overlay), runs one named harness test and reads the JSON observation it wrote to
// CTLS_OUT. The Then steps compare that observation with the feature.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {When, Then} = require('@cucumber/cucumber');

const SLUG = 'check-too-long-for-shape-is-not-a-refusal';
const P = SLUG + ': ';
const HARNESS = path.resolve('features/steps/check-too-long-for-shape-is-not-a-refusal__driver/harness_test.go.txt');
const TESTS = {
  'preexisting-timeout': 'TestCTLSPreexistingTimeout',
  'attributable-pass': 'TestCTLSAttributablePass',
  'attributable-fail': 'TestCTLSAttributableFail',
  'round-2-skip': 'TestCTLSRound2Skip',
  'base-reuse': 'TestCTLSBaseReuse',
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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ctls-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/ctls_acceptance_test.go')]: HARNESS}}));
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
  const r = spawnSync(b.bin, args, {cwd: path.resolve('shape'), env: env({CTLS_OUT: out}), encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024});
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + test + ' ')) {
    throw new Error(`${test}: shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}\n${text}`);
  }
  ran[key] = JSON.parse(fs.readFileSync(out, 'utf8'));
  return ran[key];
}

function shown(o) {
  return `published=${JSON.stringify(o.published)}, calls=${JSON.stringify(o.calls)}, feedback=${JSON.stringify(o.feedback)}, static_events=${JSON.stringify(o.static_events)}, refused_events=${JSON.stringify(o.refused_events)}, shape_time=${JSON.stringify(o.shape_time)}\nstderr (tail):\n${String(o.stderr || '').slice(-3000)}`;
}

function staticEvent(o, session, round) {
  const events = (o.static_events || [])[session - 1] || [];
  const ev = events.find(e => e.attempt === round);
  assert.ok(ev, `no static_checks event for session ${session} round ${round}\n` + shown(o));
  return ev;
}

function checkEntry(o, session, round, name) {
  const ev = staticEvent(o, session, round);
  const c = (ev.checks || []).find(x => x.name === name);
  assert.ok(c, `no check ${name} in session ${session} round ${round}\n` + shown(o));
  return c;
}

When(P + 'the project for {word} is shaped', {timeout: 300000}, function (key) {
  this[SLUG] = observe(key);
});

Then(P + 'the Intent is published in session {int}', function (s) {
  const o = this[SLUG];
  assert.equal((o.published || [])[s - 1], true, `expected Intent to be published in session ${s}\n` + shown(o));
});

Then(P + 'the Intent is not published in session {int}', function (s) {
  const o = this[SLUG];
  assert.equal((o.published || [])[s - 1], false, `expected Intent not to be published in session ${s}\n` + shown(o));
});

Then(P + 'after session {int} check {string} was started {int} time(s) in total', function (s, name, n) {
  const o = this[SLUG];
  const calls = (o.calls || [])[s - 1] || {};
  const got = calls[name] || 0;
  assert.equal(got, n, `after session ${s} check ${name} was started ${got} time(s), want ${n}\n` + shown(o));
});

Then(P + 'in session {int} round {int} check {string} has status {string}', function (s, round, name, expected) {
  const o = this[SLUG];
  const c = checkEntry(o, s, round, name);
  assert.equal(c.status, expected, `session ${s} round ${round} check ${name} status is ${c.status}, want ${expected}\n` + shown(o));
});

Then(P + 'in session {int} round {int} check {string} has status {string} with wall_ms {int}', function (s, round, name, expected, wall) {
  const o = this[SLUG];
  const c = checkEntry(o, s, round, name);
  assert.equal(c.status, expected, `session ${s} round ${round} check ${name} status is ${c.status}, want ${expected}\n` + shown(o));
  assert.equal(c.wall_ms, wall, `session ${s} round ${round} check ${name} wall_ms is ${c.wall_ms}, want ${wall}\n` + shown(o));
});

Then(P + 'in session {int} round {int} check {string} has status {string} with base_wall_ms {int}', function (s, round, name, expected, baseWall) {
  const o = this[SLUG];
  const c = checkEntry(o, s, round, name);
  assert.equal(c.status, expected, `session ${s} round ${round} check ${name} status is ${c.status}, want ${expected}\n` + shown(o));
  assert.equal(c.base_wall_ms, baseWall, `session ${s} round ${round} check ${name} base_wall_ms is ${c.base_wall_ms}, want ${baseWall}\n` + shown(o));
});

Then(P + 'in session {int} round {int} the static outcome is {string}', function (s, round, expected) {
  const o = this[SLUG];
  const ev = staticEvent(o, s, round);
  assert.equal(ev.outcome, expected, `session ${s} round ${round} static outcome is ${ev.outcome}, want ${expected}\n` + shown(o));
});

Then(P + 'in session {int} round {int} the refusal text is {string}', function (s, round, expected) {
  const o = this[SLUG];
  const fb = (o.feedback || [])[s - 1] || {};
  const got = fb['c' + round] || '';
  assert.equal(got, expected, `session ${s} round ${round} refusal text mismatch\n` + shown(o));
});

Then(P + 'in session {int} round {int} a submission_refused event was recorded for gate {string}', function (s, round, gate) {
  const o = this[SLUG];
  const events = ((o.refused_events || [])[s - 1] || []).filter(e => e.attempt === round && e.gate === gate);
  assert.ok(events.length >= 1, `no submission_refused event for session ${s} round ${round} gate ${gate}\n` + shown(o));
});

Then(P + 'in session {int} round {int} no submission_refused event was recorded for gate {string}', function (s, round, gate) {
  const o = this[SLUG];
  const events = ((o.refused_events || [])[s - 1] || []).filter(e => e.attempt === round && e.gate === gate);
  assert.equal(events.length, 0, `unexpected submission_refused event for session ${s} round ${round} gate ${gate}\n` + shown(o));
});

Then(P + 'the progress reports that check {string} cannot finish within the limit on the unchanged repository', function (name) {
  const o = this[SLUG];
  const lines = String(o.stderr || '').split('\n');
  const ok = lines.some(l => l.includes(name) && /unchanged repository/i.test(l));
  assert.ok(ok, `no progress line reports that check ${name} cannot finish within the limit on the unchanged repository\n` + shown(o));
});

Then(P + 'session {int} shape_time recorded static_uncharged_ms {int}', function (s, expected) {
  const o = this[SLUG];
  const st = (o.shape_time || [])[s - 1];
  assert.ok(st, `no shape_time event recorded for session ${s}\n` + shown(o));
  assert.equal(st.static_uncharged_ms, expected, `session ${s} static_uncharged_ms is ${st.static_uncharged_ms}, want ${expected}\n` + shown(o));
});
