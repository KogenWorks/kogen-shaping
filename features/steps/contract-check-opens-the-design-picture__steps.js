'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'contract-check-opens-the-design-picture: ';
const KEY = 'contractCheckOpensTheDesignPicture';
const TEST = 'TestContractCheckOpensTheDesignPictureObservation';
const TARGET = 'shape/contract_check_opens_the_design_picture_observation_test.go';
const SOURCE = path.join(__dirname, 'contract-check-opens-the-design-picture__driver', 'observe_test.go.txt');
const FOLDER = '.kogen/local/knowledge/cited/';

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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ccodp-'));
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

// observe runs one scripted shaping in its own temporary project and returns what it left.
function observe(input) {
  const {dir, bin} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({CCODP_IN: JSON.stringify(input), CCODP_OUT: out}), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

// brief is what a failure shows of an observation; the tasks are long and left out.
const brief = ({review, confirm, schema, ...rest}) => JSON.stringify(rest, null, 2);

// section is the text of an input section of the review or the confirmation; null when it has none.
function section(obs, call) {
  const task = obs[call === 'review' ? 'review' : 'confirm'];
  assert.notEqual(task, '', `got no ${call} task: ${brief(obs)}`);
  const parts = task.split('\n# Design references\n');
  return parts.length < 2 ? null : parts[1].split('\n# ')[0];
}

// refusal is the lines the shaper got for the first refusal of the contract_review gate; the
// lines of the recorded event are cut and only show that this gate refused.
function refusal(obs) {
  assert.ok(obs.problems.length > 0, `got no refusal in the gate contract_review: ${brief(obs)}`);
  return obs.feedback.split('\n').filter((l) => l.startsWith('- '));
}

const CHECKERS = {
  'external checker that can open images': 'images',
  'external checker that declares no images': 'blind',
  'native checker': 'native',
};

Given(P + 'an Intent that cites the picture {string}', function (picture) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {checker: '', picture, bytes: 0, revise: false, rounds: [], verdict: 'confirmed'};
});

Given(P + 'the Intent cites no picture', function () {
  this[KEY].picture = '';
});

Given(P + 'the picture has {int} bytes', function (bytes) {
  this[KEY].bytes = bytes;
});

Given(P + 'the package is a revision of a published Intent', function () {
  this[KEY].revise = true;
});

Given(P + 'a/an {string}', function (checker) {
  assert.ok(CHECKERS[checker], `unknown checker ${checker}`);
  this[KEY].checker = CHECKERS[checker];
});

function answers(opens, contradiction) {
  return function (json) {
    this[KEY].rounds.push({opens, contradiction, conflicts: json === undefined ? null : JSON.parse(json)});
  };
}

Given(P + 'the review opens the picture and reports these conflicts', answers(true, false));
Given(P + 'the review reports these conflicts without opening the picture', answers(false, false));
Given(P + 'the review opens the picture and reports a contradiction between two texts and these conflicts', answers(true, true));
Given(P + 'the review reports, however often it is asked and without opening the picture, a contradiction between two texts and these conflicts', answers(false, true));
Given(P + 'the review reports a contradiction between two texts and has no field picture_conflicts', function () {
  answers(false, true).call(this);
});

Given(P + 'the confirmation answers {string} for a picture conflict', function (verdict) {
  this[KEY].verdict = verdict;
});

When(P + 'the shaper submits the package', {timeout: 115000}, function () {
  const world = this[KEY];
  const {checker, picture, bytes, revise, rounds, verdict} = world;
  world.obs = observe({checker, picture, bytes, revise, rounds, verdict});
});

Then(P + 'the section Design references of the review has the path of {string} and', function (picture, table) {
  const {obs} = this[KEY];
  const text = section(obs, 'review');
  assert.ok(text !== null, 'the review task has no section Design references');
  for (const want of [FOLDER + picture, ...table.raw().flat()]) {
    assert.ok(text.includes(want), `got the section\n${text}\nwant it to contain ${JSON.stringify(want)}`);
  }
});

Then(P + 'that section of the review has this text', function (want) {
  const world = this[KEY];
  const text = section(world.obs, 'review');
  assert.ok(text !== null && text.includes(want), `got the section of the review\n${text}\nwant it to contain\n${want}`);
  world.asked = want;
});

Then(P + 'the section Design references of the confirmation has this text instead', function (want) {
  const world = this[KEY];
  const text = section(world.obs, 'confirmation');
  assert.ok(text !== null && text.includes(want), `got the section of the confirmation\n${text}\nwant it to contain\n${want}`);
  assert.ok(text.includes(FOLDER + world.picture), `got the section of the confirmation\n${text}\nwant it to name the picture`);
  assert.ok(!text.includes(world.asked), `the section of the confirmation has the text of the review:\n${text}`);
});

Then(P + 'the {word} has no section Design references', function (call) {
  assert.equal(section(this[KEY].obs, call), null, `got a section Design references in the ${call}, want none`);
});

Then(P + 'the instructions of both say {string}', function (words) {
  const {obs} = this[KEY];
  assert.ok(obs.review.includes(words), `the review task does not say ${JSON.stringify(words)}`);
  assert.ok(obs.confirm.includes(words), `the confirmation task does not say ${JSON.stringify(words)}: ${brief(obs)}`);
});

Then(P + 'the instructions of the review say', function (words) {
  assert.ok(this[KEY].obs.review.includes(words), `the review task does not say ${JSON.stringify(words)}`);
});

Then(P + 'both are offered the tool {string}', function (tool) {
  const {obs} = this[KEY];
  assert.equal(obs.tools.length, 2, `got the tools ${JSON.stringify(obs.tools)}, want those of a review and a confirmation`);
  for (const names of obs.tools) assert.ok(names.includes(tool), `got the tools ${JSON.stringify(names)}, want ${tool} among them`);
});

Then(P + 'the package is refused in contract_review with one line that has', function (table) {
  const {obs} = this[KEY];
  const want = table.raw().flat();
  const lines = refusal(obs).filter((l) => want.every((w) => l.includes(w)));
  assert.equal(lines.length, 1, `got the feedback\n${obs.feedback}\nwant one line with each of ${JSON.stringify(want)}`);
});

Then(P + 'no refusal line has {string}', function (text) {
  const {obs} = this[KEY];
  assert.deepEqual(refusal(obs).filter((l) => l.includes(text)), [], `a refusal line has ${JSON.stringify(text)}`);
});

Then(P + 'the only finding sent to the confirmation has {string}', function (text) {
  const {obs} = this[KEY];
  assert.equal(obs.findings.length, 1, `got the findings ${JSON.stringify(obs.findings)}, want exactly one: ${brief(obs)}`);
  assert.ok(obs.findings[0].includes(text), `got the finding ${JSON.stringify(obs.findings[0])}, want it to have ${JSON.stringify(text)}`);
});

Then(P + 'the Intent is published', function () {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got exit ${obs.exit} and no published Intent: ${brief(obs)}`);
});

Then(P + 'the review was asked once more, with the path of {string}', function (picture) {
  const {obs} = this[KEY];
  assert.equal(obs.again.length, 1, `the review was asked again ${obs.again.length} times, want once: ${brief(obs)}`);
  assert.ok(obs.again[0].includes(FOLDER + picture), `got ${JSON.stringify(obs.again[0])}, want the path of ${picture} in it`);
});

Then(P + 'the review was not asked again', function () {
  const {obs} = this[KEY];
  assert.deepEqual(obs.again, [], 'the review was asked again');
});

Then(P + 'the progress has the line {string} with the path of {string}', function (line, picture) {
  const {obs} = this[KEY];
  assert.ok(obs.progress.split('\n').some((l) => l.startsWith(`${line} ${FOLDER}${picture}`)), `got the progress\n${obs.progress}\nwant a line ${JSON.stringify(line)} with the path of ${picture}`);
});

Then(P + 'no progress line has {string}', function (text) {
  const {obs} = this[KEY];
  assert.deepEqual(obs.progress.split('\n').filter((l) => l.includes(text)), [], `a progress line has ${JSON.stringify(text)}`);
});

Then(P + 'the review schema requires {string}, objects of exactly the strings {string}', function (field, names) {
  const {schema} = this[KEY].obs;
  const list = schema && schema.properties[field];
  assert.ok(list, `the review schema has no ${field}`);
  assert.ok(schema.required.includes(field), `got required ${JSON.stringify(schema.required)}, want ${field} in it`);
  const want = names.split(', ').sort();
  assert.equal(list.type, 'array');
  assert.deepEqual(Object.keys(list.items.properties).sort(), want);
  assert.deepEqual([...list.items.required].sort(), want);
  assert.deepEqual(Object.values(list.items.properties).map((p) => p.type), want.map(() => 'string'));
  assert.equal(list.items.additionalProperties, false);
});
