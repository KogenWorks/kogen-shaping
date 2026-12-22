'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'refused-decision-line-is-not-restored: ';
const KEY = 'refusedDecisionLineIsNotRestored';
const TEST = 'TestRefusedDecisionLineIsNotRestoredObservation';
const TARGET = 'shape/refused_decision_line_is_not_restored_observation_test.go';
const SOURCE = path.join(__dirname, 'refused-decision-line-is-not-restored__driver', 'observe_test.go.txt');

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

// build compiles the driver into the shape tests once.
function build() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rdl-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${args.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin, runs: 0};
  return built;
}

// observe runs one scripted Shape session and returns what it left.
function observe(input) {
  const {dir, bin} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({RDL_IN: JSON.stringify(input), RDL_OUT: out}), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

// submissionsOf reads the table: each row adds one thing to the submission it numbers.
function submissionsOf(rows) {
  const list = [];
  for (const {submission, does, what} of rows) {
    const n = Number(submission);
    assert.ok(n === list.length || n === list.length + 1, `submission ${submission} is out of order`);
    if (n > list.length) list.push({records: [], writes: [], feature_only: false, asks: ''});
    const s = list[n - 1];
    if (does === 'records') s.records.push(JSON.parse(what));
    else if (does === 'writes') s.writes.push(what);
    else if (does === 'asks') s.asks = what;
    else if (does === 'sends only') {
      assert.equal(what, 'the feature file');
      s.feature_only = true;
    } else assert.fail(`unknown action ${does}`);
  }
  return list;
}

const show = (o) => JSON.stringify(o, null, 2);

// recordedLines are the published Decisions lines that carry the decision's recorded identity.
function recordedLines(intent, decision) {
  const section = intent.split('\n## Decisions\n')[1].split('\n## ')[0];
  return section.split('\n').filter((l) => l.startsWith(`- ${decision} (decision: D`));
}

Given(P + 'an earlier Intent owns {string}', function (file) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {owned: file};
});

When(P + 'the shaper makes these submissions', {timeout: 115000}, function (table) {
  const world = this[KEY];
  world.obs = observe({owned: world.owned, submissions: submissionsOf(table.hashes())});
});

Then(P + 'submission {int} is refused with {string}', function (n, text) {
  const {obs} = this[KEY];
  assert.ok((obs.feedback[n - 1] || '').includes(text), `got feedback ${JSON.stringify(obs.feedback[n - 1])} for submission ${n}, want it to contain ${JSON.stringify(text)}: ${show(obs)}`);
});

Then(P + 'Shape publishes the Intent', function () {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got exit ${obs.exit} and no published Intent, want it published: ${show(obs)}`);
});

Then(P + 'Shape ends with {string} and publishes nothing', function (reason) {
  const {obs} = this[KEY];
  assert.equal(obs.published, false, `got a published Intent, want none: ${show(obs)}`);
  assert.ok(obs.error.includes(reason), `got error ${JSON.stringify(obs.error)}, want ${reason}: ${show(obs)}`);
});

Then(P + 'the published Intent does not contain {string}', function (text) {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got no published Intent: ${show(obs)}`);
  assert.ok(!obs.intent.includes(text), `got ${JSON.stringify(text)} in the published Intent, want it absent:\n${obs.intent}`);
});

Then(P + 'the published Decisions hold one recorded line of {string} with {string}', function (decision, part) {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got no published Intent: ${show(obs)}`);
  const lines = recordedLines(obs.intent, decision);
  assert.equal(lines.length, 1, `got ${lines.length} recorded lines of ${JSON.stringify(decision)}, want 1:\n${obs.intent}`);
  assert.ok(lines[0].includes(part), `got ${JSON.stringify(lines[0])}, want it to contain ${JSON.stringify(part)}`);
});
