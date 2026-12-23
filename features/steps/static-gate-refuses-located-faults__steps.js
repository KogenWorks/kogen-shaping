'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'static-gate-refuses-located-faults: ';
const KEY = 'staticGateRefusesLocatedFaults';
const TEST = 'TestStaticGateRefusesLocatedFaultsObservation';
const TARGET = 'shape/static_gate_refuses_located_faults_observation_test.go';
const SOURCE = path.join(__dirname, 'static-gate-refuses-located-faults__driver', 'observe_test.go.txt');
const RUN = {timeout: 118000};

const owned = [];
process.on('exit', () => {
  for (const d of owned) fs.rmSync(d, {recursive: true, force: true});
});

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  }
  return {...out, ...extra};
}

let built = null;

function build() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sgr-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-trimpath', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 90000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${args.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin, runs: 0};
  return built;
}

function observe(input) {
  const {dir, bin} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=25s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({SGR_IN: JSON.stringify(input), SGR_OUT: out}), encoding: 'utf8', timeout: 27000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const show = (o) => JSON.stringify(o, null, 2);
const quote = (text) => `'${text.replaceAll("'", "'\\''")}'`;

function round(world, n) {
  const {obs} = world[KEY];
  assert.ok(obs.rounds.length >= n, `got ${obs.rounds.length} static check rounds, want at least ${n}: ${show(obs)}`);
  return obs.rounds[n - 1];
}

// The check script is built from the Given lines: first holds what runs before any output, lines
// what it prints, exit how it ends.
Given(P + 'a sample repository whose check always exits {int} and always prints {string}', function (exit, line) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {first: [], lines: [`echo ${quote(line)}`], exit, obs: null};
});

Given(P + 'the check exits {int} at once when the step file is absent', function (exit) {
  this[KEY].first.push(`[ -f __STEP__ ] || exit ${exit}`);
});

Given(P + 'the check also prints the path of the feature file followed by {string}', function (text) {
  this[KEY].lines.push(`echo "__FEATURE__"${quote(text)}`);
});

Given(P + 'the check also prints the path of the step file followed by {string}', function (text) {
  this[KEY].lines.push(`echo "__STEP__"${quote(text)}`);
});

Given(P + 'the check also prints the path of the step file followed by {string} while that file contains {string}', function (text, marker) {
  this[KEY].lines.push(`if grep -qs ${quote(marker)} "__STEP__"; then echo "__STEP__"${quote(text)}; fi`);
});

Given(P + 'the check also prints {int} other lines', function (n) {
  this[KEY].lines.push(`i=0; while [ $i -lt ${n} ]; do echo "other line $i"; i=$((i+1)); done`);
});

function script(state) {
  return [...state.first, ...state.lines, `exit ${state.exit}`].join('\n');
}

When(P + 'the scripted shaper submits the package, in each round with this text in the step file', RUN, function (table) {
  const state = this[KEY];
  state.obs = observe({check: script(state), rounds: table.raw().map(([text]) => text)});
});

When(P + 'a package with no recorded static result whose step file contains {string} is approved', RUN, function (text) {
  const state = this[KEY];
  state.obs = observe({check: script(state), approve: text});
});

Then(P + 'round {int} records the check as {string} with the outcome {string}', function (n, status, outcome) {
  const got = round(this, n);
  assert.deepEqual({status: got.status, outcome: got.outcome}, {status, outcome}, `round ${n}: ${show(this[KEY].obs)}`);
});

Then(P + 'round {int} lists only {string} for the check', function (n, entry) {
  assert.deepEqual(round(this, n).paths, [entry], `round ${n}: ${show(this[KEY].obs)}`);
});

Then(P + 'the answer to round {int} contains these lines together', function (n, text) {
  const {obs} = this[KEY];
  assert.ok(('\n' + obs.feedback[n - 1] + '\n').includes('\n' + text + '\n'), `got the answer to round ${n}:\n${obs.feedback[n - 1]}\nwant these lines together:\n${text}`);
});

Then(P + 'the progress contains the line {string}', function (line) {
  const {obs} = this[KEY];
  assert.ok(obs.progress.split('\n').includes(line), `got the progress:\n${obs.progress}\nwant the line:\n${line}`);
});

Then(P + 'the check was started without the shaped files {int} time(s) in total', function (n) {
  const {obs} = this[KEY];
  assert.equal(obs.without, n, `got ${obs.without} runs without the step file, want ${n}: ${show(obs)}`);
});

Then(P + 'the Intent is published', function () {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got no published Intent, want one: ${show(obs)}`);
});

Then(P + 'nothing is published', function () {
  const {obs} = this[KEY];
  assert.equal(obs.published, false, `got a published Intent, want none: ${show(obs)}`);
});

Then(P + 'the approval is refused with the path of the step file followed by {string}', function (location) {
  const {obs} = this[KEY];
  assert.equal(obs.published, false, `got a written approval, want a refusal: ${show(obs)}`);
  const files = obs.error.split('\n').find((l) => l.startsWith('- check repo-check: ')) || '';
  assert.ok(files.includes(`; files: ${obs.step_file}${location}; `), `got the refusal:\n${obs.error}\nwant it to list ${obs.step_file}${location}`);
});
