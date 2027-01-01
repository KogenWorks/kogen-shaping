'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {After, Given, When, Then} = require('@cucumber/cucumber');

const P = 'adopt-kogen-shape-deterministic-prelude: ';
const KEY = 'adoptKogenShapeDeterministicPrelude';
const TEST = 'TestAdoptKogenShapeDeterministicPreludeObservation';
let built;

function environment(extra) {
  const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !k.startsWith('KOGEN_ACCEPTANCE_')));
  return {...env, ...extra};
}

function build() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'aksdp-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const overlay = path.join(dir, 'overlay.json');
  const binary = path.join(dir, 'shape.test');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {
    [path.resolve('shape/adopt_kogen_shape_deterministic_prelude_observation_test.go')]:
      path.join(__dirname, 'adopt-kogen-shape-deterministic-prelude__driver/observe_test.go.txt'),
  }}));
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', binary, './shape'], {env: environment(), encoding: 'utf8', timeout: 110000});
  assert.equal(r.status, 0, `go test -c failed: ${r.error || ''}\n${r.stdout}${r.stderr}`);
  built = {dir, binary};
  return built;
}

function observe() {
  const {dir, binary} = build();
  const output = path.join(fs.mkdtempSync(path.join(dir, 'run-')), 'output.json');
  const r = spawnSync(binary, ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.timeout=60s'], {
    cwd: path.resolve('shape'), env: environment({AKSDP_OUTPUT: output}), encoding: 'utf8', timeout: 70000,
  });
  assert.equal(r.status, 0, `${TEST} failed: ${r.error || ''}\n${r.stdout}${r.stderr}`);
  assert.ok(fs.existsSync(output), `${TEST} produced no observation`);
  return JSON.parse(fs.readFileSync(output, 'utf8'));
}

function firstTurnTexts(observation) {
  assert.ok(Array.isArray(observation.input), `got no model request; exit ${observation.exit}: ${observation.error}`);
  return observation.input.flatMap((message) =>
    typeof message.content === 'string' ? [message.content] : (message.content || []).map((block) => block.text || ''));
}

function preparedContext(observation) {
  const found = firstTurnTexts(observation).filter((text) => text.split('\n').includes('src/widgets/ 1'));
  assert.equal(found.length, 1, `got ${found.length} first-turn blocks listing src/widgets/, want 1`);
  return found[0];
}

After(function () {
  delete this[KEY];
});

Given(P + 'a checkout with a tracked source directory and an untracked scratch file', {timeout: 115000}, function () {
  build();
  this[KEY] = {runs: []};
});

When(P + 'Shape runs with a scripted model', {timeout: 75000}, function () {
  this[KEY].runs.push(observe());
});

Then(P + 'the first model request already lists the tracked source directory', function () {
  preparedContext(this[KEY].runs[0]);
});

Then(P + 'the prepared context leaves out the untracked file', function () {
  const context = preparedContext(this[KEY].runs[0]);
  assert.ok(!context.includes('scratch/'), `got untracked directory in prepared context: ${context}`);
});

Then(P + 'progress reports the prelude before the first model request', function () {
  const {progress} = this[KEY].runs[0];
  const prelude = progress.indexOf('kogen: prelude ');
  const request = progress.indexOf('kogen: shaping (request 1,');
  assert.ok(prelude >= 0 && request > prelude, `got prelude at ${prelude} and request at ${request} in: ${progress}`);
});

Then(P + 'both runs prepare identical context', function () {
  const [first, second] = this[KEY].runs;
  assert.equal(preparedContext(second), preparedContext(first));
});

Then(P + 'Shape succeeds and writes the submitted Intent and acceptance feature', function () {
  const run = this[KEY].runs[0];
  preparedContext(run);
  assert.equal(run.exit, 0, `got exit ${run.exit}: ${run.error}`);
  assert.equal(run.error, '');
  assert.match(run.intent, /is-even/i, `got intent ${run.intent}`);
  assert.match(run.feature, /^Feature:/m, `got feature ${run.feature}`);
  assert.match(run.feature, /Scenario/, `got feature ${run.feature}`);
});
