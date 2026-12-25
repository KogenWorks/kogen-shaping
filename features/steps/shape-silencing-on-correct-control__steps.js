'use strict';
// Compiles package shape with the observation test of shape-silencing-on-correct-control__driver
// laid over it, runs each journey and asserts the observed outcomes.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'shape-silencing-on-correct-control';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestSSCCObserve';

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sscc-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/sscc_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {encoding: 'utf8', timeout: 280000});
  assert.equal(r.status, 0, `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'),
    env: {...process.env, SSCC_MODE: mode, SSCC_OUT: out},
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(
    r.status === 0 && text.includes('--- PASS: ' + TEST + ' '),
    `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`,
  );
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const summary = o => `\nexit=${o.exit} err=${JSON.stringify(o.error)} published=${o.published} gates=${JSON.stringify(o.gates)} feedback=${JSON.stringify(o.feedback)} stdout=${JSON.stringify(o.stdout)}`;

Given(P + 'the shape package is compiled with its scripted shaper', {timeout: 300000}, compile);

When(P + 'the {string} journey runs', {timeout: 115000}, function (mode) {
  this[SLUG] = observe(mode);
});

Then(P + 'shaping ends blocked with exit {int} and nothing published', function (wantExit) {
  const o = this[SLUG];
  assert.equal(o.exit, wantExit, `exit: got ${o.exit}, want ${wantExit}` + summary(o));
  assert.equal(o.published, false, 'expected no Intent published when blocked' + summary(o));
});

Then(P + 'stdout contains {string}', function (want) {
  const o = this[SLUG];
  assert.ok((o.stdout || '').includes(want), `stdout missing ${JSON.stringify(want)}:\n${o.stdout}` + summary(o));
});

Then(P + 'the shaping publishes with exit {int}', function (wantExit) {
  const o = this[SLUG];
  assert.equal(o.exit, wantExit, `exit: got ${o.exit}, want ${wantExit}` + summary(o));
  assert.equal(o.published, true, 'expected Intent to be published' + summary(o));
});

Then(P + 'round 1 is refused at gate {string} with {string} and {string}', function (gate, wantA, wantB) {
  const o = this[SLUG];
  const gotGate = (o.gates || [])[0] || '';
  assert.equal(gotGate, gate, `round 1 gate: got ${JSON.stringify(gotGate)}, want ${JSON.stringify(gate)}` + summary(o));
  const got = (o.feedback || [])[0] || '';
  assert.ok(got.includes(wantA), `round 1 feedback missing ${JSON.stringify(wantA)}: ${JSON.stringify(got)}` + summary(o));
  assert.ok(got.includes(wantB), `round 1 feedback missing ${JSON.stringify(wantB)}: ${JSON.stringify(got)}` + summary(o));
});

Then(P + 'round 1 is refused at gate {string} with {string}', function (gate, want) {
  const o = this[SLUG];
  const gotGate = (o.gates || [])[0] || '';
  assert.equal(gotGate, gate, `round 1 gate: got ${JSON.stringify(gotGate)}, want ${JSON.stringify(gate)}` + summary(o));
  const got = (o.feedback || [])[0] || '';
  assert.ok(got.includes(want), `round 1 feedback missing ${JSON.stringify(want)}: ${JSON.stringify(got)}` + summary(o));
});

Then(P + 'check_package reports {string} with {string}, {string}, and {string}', function (gateHeader, prefix, filePath, cfgPath) {
  const o = this[SLUG];
  const lint = o.lint || '';
  assert.ok(lint.includes(gateHeader), `check_package missing ${JSON.stringify(gateHeader)}:\n${lint}`);
  assert.ok(lint.includes(prefix), `check_package missing ${JSON.stringify(prefix)}:\n${lint}`);
  assert.ok(lint.includes(filePath), `check_package missing ${JSON.stringify(filePath)}:\n${lint}`);
  assert.ok(lint.includes(cfgPath), `check_package missing ${JSON.stringify(cfgPath)}:\n${lint}`);
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
