'use strict';
// Compiles the observation driver into the tests of package shape through a Go overlay, runs one
// scripted Shape session per scenario and judges the task text that session started with.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'shaper-gets-the-picture-rule-first: ';
const KEY = 'shaperGetsThePictureRuleFirst';
const TEST = 'TestShaperGetsThePictureRuleFirstObservation';
const TARGET = 'shape/shaper_gets_the_picture_rule_first_observation_test.go';
const SOURCE = path.join(__dirname, 'shaper-gets-the-picture-rule-first__driver', 'observe_test.go.txt');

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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sgprf-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-trimpath', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${args.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin, runs: 0};
  return built;
}

// observe runs one scripted Shape session in its own temporary project.
function observe(shaper, cited, sentence) {
  const {dir, bin} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {
    cwd: path.resolve('shape'), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024,
    env: env({SGPRF_IN: JSON.stringify({shaper, cited}), SGPRF_SENTENCE: sentence, SGPRF_OUT: out}),
  });
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

// entry is the only entry of the only example block of the task text.
function entry(obs) {
  const blocks = obs.blocks || [];
  assert.equal(blocks.length, 1, `got ${blocks.length} closed kogen-design-reference blocks in the task text, want 1`);
  let list;
  assert.doesNotThrow(() => { list = JSON.parse(blocks[0]); }, `the example is not valid JSON:\n${blocks[0]}`);
  assert.ok(Array.isArray(list) && list.length === 1, `got the example\n${blocks[0]}\nwant an array with one entry`);
  return list[0];
}

Given(P + 'a project with these cited files', function (table) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {cited: Object.fromEntries(table.hashes().map((r) => [r.file, r.content])), sentence: ''};
});

Given(P + 'the sentence that intent.md must state outside the block', function (sentence) {
  this[KEY].sentence = sentence;
});

When(P + 'an/a {word} Shape session starts', {timeout: 115000}, function (shaper) {
  const world = this[KEY];
  assert.ok(['external', 'native'].includes(shaper), `unknown shaper ${shaper}`);
  world.obs = observe(shaper, world.cited, world.sentence);
});

Then(P + 'its task text has the rule line that refuses a package without the block', function () {
  const {task, refusal} = this[KEY].obs;
  const rule = (refusal || [])[0] || '';
  assert.ok(rule.startsWith('design references: '), `got the refusal ${JSON.stringify(refusal)}, want the rule as its first line`);
  assert.ok(task.includes(rule), `the task text does not have the rule\n${rule}\ngot\n${task}`);
});

Then(P + 'its task text has that sentence', function () {
  const {obs, sentence} = this[KEY];
  assert.ok(obs.task.includes(sentence), `the task text does not have the sentence\n${sentence}\ngot\n${obs.task}`);
});

Then(P + 'one line of its task text has each of', function (table) {
  const {task} = this[KEY].obs;
  const want = table.raw().flat();
  assert.ok(task.split('\n').some((l) => want.every((w) => l.includes(w))), `no line has all of ${JSON.stringify(want)}, got\n${task}`);
});

Then(P + 'its task text names each picture with its SHA-256', function (table) {
  const lines = this[KEY].obs.task.split('\n');
  const missing = table.hashes().filter((r) => !lines.some((l) => l.includes(r.file) && l.includes(r.sha256)));
  assert.deepEqual(missing, [], `no line has the name and the SHA-256 of these pictures; got\n${lines.join('\n')}`);
});

Then(P + 'its example block has one entry with these fields, each list with one object', function (table) {
  const got = entry(this[KEY].obs);
  const rows = table.hashes();
  assert.deepEqual(Object.keys(got).sort(), rows.map((r) => r.field).sort(), 'the fields of the entry');
  for (const {field, object} of rows) {
    if (object === '') continue;
    assert.ok(Array.isArray(got[field]) && got[field].length === 1, `got ${field} ${JSON.stringify(got[field])}, want one object`);
    assert.deepEqual(Object.keys(got[field][0]).sort(), object.split(', ').sort(), `the fields of the object in ${field}`);
  }
});

Then(P + 'its task text says beside the rule, in one line, that {string} is {string}', function (field, word) {
  const {task, refusal} = this[KEY].obs;
  const beside = task.split(refusal[0]).join('');
  assert.ok(beside.split('\n').some((l) => l.includes(field) && l.includes(word)), `no line beside the rule has ${field} and ${word}, got\n${beside}`);
});

Then(P + 'the example, fitted to {string} with its quotations in place, has no design-reference problem', function (picture) {
  const {obs, cited} = this[KEY];
  assert.equal(picture, 'a.png', 'the driver fits the example to a.png');
  assert.ok(cited[picture] !== undefined, `${picture} is not cited`);
  entry(obs);
  assert.equal(obs.example, '', 'the example was not judged');
  assert.deepEqual(obs.problems || [], [], `the judgment of the gate refuses the example\n${obs.blocks[0]}`);
});

Then(P + 'its task text is, with the testing rules and the navigation left out', function (want) {
  this[KEY].text = want;
  assert.equal(this[KEY].obs.task.trimEnd(), want);
});

Then(P + 'its task text is that text too', function () {
  assert.equal(this[KEY].obs.task.trimEnd(), this[KEY].text);
});

Then(P + 'a package without the block is refused with exactly these lines', function (want) {
  assert.equal((this[KEY].obs.refusal || []).join('\n'), want);
});
