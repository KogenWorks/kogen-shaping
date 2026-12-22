'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'design-picture-parts-are-listed: ';
const KEY = 'designPicturePartsAreListed';
const TEST = 'TestDesignPicturePartsAreListedObservation';
const TARGET = 'shape/design_picture_parts_are_listed_observation_test.go';
const SOURCE = path.join(__dirname, 'design-picture-parts-are-listed__driver', 'observe_test.go.txt');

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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'dppl-'));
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
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({DPPL_IN: JSON.stringify(input), DPPL_OUT: out}), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const show = (o) => JSON.stringify(o, null, 2);

// refusedLines are the lines below the design-reference rule line, to the end of its list.
function refusedLines(obs) {
  assert.equal(obs.published, false, `got a published Intent, want the package refused: ${show(obs)}`);
  const lines = obs.feedback.split('\n');
  const start = lines.findIndex((l) => l.startsWith('design references: '));
  assert.ok(start >= 0, `got no design-reference refusal in the answer:\n${obs.feedback}`);
  let end = start + 1;
  while (end < lines.length && lines[end].startsWith('- ')) end++;
  return lines.slice(start + 1, end);
}

Given(P + 'a project with the cited picture {string}', function (picture) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {sentences: [], decides: '', wrap: false, input: {picture, fields: null, slug: '', invented: ''}};
});

Given(P + 'the Intent has the sentence {string}', function (sentence) {
  this[KEY].sentences.push(sentence);
});

Given(P + 'the Intent has this text outside the design-reference block', function (text) {
  this[KEY].decides = text;
});

Given(P + 'the Intent leaves out the text that the picture decides', function () {
  this[KEY].decides = '';
});

Given(P + 'the Intent breaks these sentences after every word', function () {
  this[KEY].wrap = true;
});

Given(P + 'the submitted Intent has the wrong slug {string}', function (slug) {
  this[KEY].input.slug = slug;
});

Given(P + 'the contract review reports this sentence of the Intent as invented', function (literal) {
  this[KEY].input.invented = literal;
});

When(P + 'the shaper submits the picture with these fields', {timeout: 115000}, function (json) {
  const world = this[KEY];
  const prose = [...world.sentences, world.decides].filter((s) => s !== '');
  world.input.prose = world.wrap ? prose.map((s) => s.split(' ').join('\n')) : prose;
  world.input.fields = JSON.parse(json);
  world.obs = observe(world.input);
});

When(P + 'designReferenceProblems judges a package without a block', {timeout: 115000}, function () {
  const world = this[KEY];
  world.obs = observe(world.input);
});

Then(P + 'the package passes and the Intent is published', function () {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got exit ${obs.exit} and no published Intent, want it published: ${show(obs)}`);
});

Then(P + 'the design-reference refusal has a line that starts with {string}', function (start) {
  const {obs} = this[KEY];
  const list = refusedLines(obs);
  assert.ok(list.some((l) => l.startsWith(start)), `got the design-reference lines ${show(list)}, want one that starts with ${JSON.stringify(start)}; the whole answer:\n${obs.feedback}`);
});

Then(P + 'the design-reference refusal has a line below the rule line that quotes', function (text) {
  const {obs} = this[KEY];
  const list = refusedLines(obs);
  assert.ok(list.some((l) => l.includes(text)), `got the design-reference lines ${show(list)}, want one that quotes ${JSON.stringify(text)}; the whole answer:\n${obs.feedback}`);
});

Then(P + 'the same refusal has the {string} list', function (gate) {
  const {obs} = this[KEY];
  assert.ok(obs.feedback.split('\n').includes(`[${gate}]`), `got no [${gate}] list in the answer:\n${obs.feedback}`);
});

Then(P + 'the approval card has the line {string} followed at once by', function (line, block) {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got no published Intent and no card: ${show(obs)}`);
  const card = obs.card.split('\n');
  const at = card.indexOf(line);
  assert.ok(at >= 0, `got no line ${JSON.stringify(line)} on the card:\n${obs.card}`);
  const want = block.split('\n');
  assert.deepEqual(card.slice(at + 1, at + 1 + want.length), want, `the lines after ${JSON.stringify(line)} differ on the card:\n${obs.card}`);
});

Then(P + 'the contract review ran and its report refused and dropped nothing', function () {
  const {obs} = this[KEY];
  assert.ok(obs.reviews > 0, `got no contract review, want the scripted one to run: ${show(obs)}`);
  assert.deepEqual({refused: obs.refused, dropped: obs.dropped}, {refused: [], dropped: []}, 'the report of the contract review counted');
});

Then(P + 'the first line ends with this text', function (text) {
  const {obs} = this[KEY];
  const first = (obs.problems || [])[0] || '';
  assert.ok(first.endsWith(text), `got the first line ${JSON.stringify(first)}, want it to end with ${JSON.stringify(text)}`);
});
