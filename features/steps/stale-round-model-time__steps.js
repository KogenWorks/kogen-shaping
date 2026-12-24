'use strict';
// Acceptance of stale-round-model-time. The When steps compile the shape package's tests with the
// observer of stale-round-model-time__driver (through a Go overlay) and run it: one Shape run with
// a scripted executor over a main session directory that holds an earlier session's raw stream.
// The Then steps read what that run recorded.
const {Given, When, Then} = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const P = 'stale-round-model-time: ';
const DRIVER = 'features/steps/stale-round-model-time__driver/observe_test.go.txt';
const TARGET = 'shape/stale_round_model_time_acceptance_test.go';
const TEST = 'TestStaleRoundModelTimeObservation';

let built = null;

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

function binary() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'srmt-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: path.resolve(DRIVER)}}));
  const bin = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(r.status, 0, `building the shape test binary with ${TEST} exited ${r.status}:\n${r.stdout}${r.stderr}`);
  built = bin;
  return built;
}

function observe(stale, own) {
  const bin = binary();
  const out = path.join(path.dirname(bin), own === '' ? 'unwritten.json' : 'written.json');
  fs.rmSync(out, {force: true});
  const r = spawnSync(bin, ['-test.run', `^${TEST}$`, '-test.count=1', '-test.v', '-test.timeout=60s'], {
    cwd: path.resolve('shape'), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024,
    env: env({SRMT_NAME: stale.name, SRMT_STALE_MS: String(stale.ms), SRMT_OWN_MS: own, SRMT_OUT: out}),
  });
  const shown = `${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, `${TEST} exited ${r.status}:\n${shown}`);
  assert.ok(fs.existsSync(out), `${TEST} wrote no observation:\n${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

// one is the only event of a kind the run recorded.
function one(world, kind) {
  const events = world.staleRoundModelTime.seen[kind];
  assert.equal(events.length, 1, `${TEST}: want one ${kind} event of the Shape round, got ${JSON.stringify(events)}`);
  return events[0];
}

function assertField(event, key, want) {
  assert.ok(Object.hasOwn(event, key), `${TEST}: ${event.event} has no ${key}: ${JSON.stringify(event)}`);
  assert.equal(event[key], want, `${TEST}: ${event.event} ${key}: got ${JSON.stringify(event[key])}, want ${JSON.stringify(want)}: ${JSON.stringify(event)}`);
}

Given(P + 'an earlier session left {string} in the main session directory with a result line whose duration_api_ms is {int}', function (name, ms) {
  this.staleRoundModelTime = {stale: {name, ms}};
});

When(P + 'one Shape round runs whose executor writes no raw stream file', function () {
  this.staleRoundModelTime.seen = observe(this.staleRoundModelTime.stale, '');
});

When(P + 'a Shape round over the same left file writes its own stream with duration_api_ms {int}', function (ms) {
  this.staleRoundModelTime.seen = observe(this.staleRoundModelTime.stale, String(ms));
});

Then(P + 'the executor_round event has model_ms null', function () {
  assertField(one(this, 'executor_round'), 'model_ms', null);
});

Then(P + 'the round record event has model_ms null', function () {
  assertField(one(this, 'round'), 'model_ms', null);
});

Then(P + 'shape_time has shaper_model_ms null and shaper_tools_ms null', function () {
  assertField(one(this, 'shape_time'), 'shaper_model_ms', null);
  assertField(one(this, 'shape_time'), 'shaper_tools_ms', null);
});

Then(P + 'the executor_round event, the round record event and shape_time report a model time of {int}', function (ms) {
  assertField(one(this, 'executor_round'), 'model_ms', ms);
  assertField(one(this, 'round'), 'model_ms', ms);
  assertField(one(this, 'shape_time'), 'shaper_model_ms', ms);
});
