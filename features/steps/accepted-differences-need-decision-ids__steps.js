'use strict';
// Compiles the observation driver into the tests of package shape through a Go overlay, runs it
// once per observation and judges what it saw.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'accepted-differences-need-decision-ids: ';
const KEY = 'acceptedDifferencesNeedDecisionIds';
const TEST = 'TestAcceptedDifferencesNeedDecisionIdsObservation';
const TARGET = 'shape/accepted_differences_need_decision_ids_observation_test.go';
const SOURCE = path.join(__dirname, 'accepted-differences-need-decision-ids__driver', 'observe_test.go.txt');
const KNOWLEDGE = '.kogen/local/knowledge/shape.md';
const DIFFERENCE = 'The card title is cut to one line.';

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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'adni-'));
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

function observe(input) {
  const {dir, bin} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({ADNI_IN: JSON.stringify(input), ADNI_OUT: out}), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const show = (o) => JSON.stringify(o, null, 2);
const cells = (table) => table.raw().map((r) => r[0]);

// refusals are the lines of one judgment about a.png's accepted differences.
const refusals = (j) => (j.lines || []).filter((l) => l.startsWith('- a.png: accepted_differences'));

// assertRecordHint requires that a refusal says what to record.
function assertRecordHint(line) {
  for (const want of ['decision ID', 'in the request', 'omissions section', KNOWLEDGE, 'questions']) {
    assert.ok(line.includes(want), `the refusal does not have ${JSON.stringify(want)}: ${line}`);
  }
}

// designList are the lines of the answer from the design-reference rule line to the end of its list.
function designList(feedback) {
  const lines = feedback.split('\n');
  const start = lines.findIndex((l) => l.startsWith('design references: '));
  if (start < 0) return [];
  let end = start + 1;
  while (end < lines.length && lines[end].startsWith('- ')) end++;
  return lines.slice(start, end);
}

Given(P + 'the Shape knowledge', function (text) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {knowledge: text};
});

Given(P + 'the project has no Shape knowledge file', function () {
  this[KEY].knowledge = null;
});

When(P + 'for the request {string} the shaper submits a cited picture with these accepted_differences', {timeout: 115000}, function (request, json) {
  const world = this[KEY];
  world.obs = observe({mode: 'shape', knowledge: world.knowledge, request, differences: JSON.parse(json)});
});

Then(P + 'the Intent is not published', function () {
  const {obs} = this[KEY];
  assert.equal(obs.published, false, `got a published Intent, want the package refused: ${show(obs)}`);
});

Then(P + 'the design-reference refusal has a line starting {string} with each of', function (start, table) {
  const {obs} = this[KEY];
  const list = designList(obs.feedback);
  const want = cells(table);
  assert.ok(list.slice(1).some((l) => l.startsWith(start) && want.every((w) => l.includes(w))), `got the design-reference list ${show(list)}, want a line that starts with ${JSON.stringify(start)} and has each of ${show(want)}; the whole answer:\n${obs.feedback}`);
  assert.ok(!list.join('\n').includes('request_conflicts'), `the refusal mentions request_conflicts: ${show(list)}`);
});

Then(P + 'the Intent is published and its approval card has the line {string}', function (line) {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got no published Intent, want it published: ${show(obs)}`);
  assert.ok(obs.card.split('\n').some((l) => l.trim() === line), `got no line ${JSON.stringify(line)} on the card:\n${obs.card}`);
});

When(P + 'design references are judged for one difference backed by each decision', {timeout: 115000}, function (table) {
  const world = this[KEY];
  world.rows = table.hashes();
  const cases = world.rows.map((r) => ({pictures: 1, differences: [{difference: DIFFERENCE, decision: r.decision}]}));
  world.obs = observe({mode: 'judge', knowledge: world.knowledge, cases});
});

Then(P + 'every decision gets its verdict, and each refusal names the difference, the decision and the knowledge file', function () {
  const {rows, obs} = this[KEY];
  assert.equal(obs.judged.length, rows.length);
  const wrong = [];
  rows.forEach((row, i) => {
    const j = obs.judged[i];
    const lines = j.lines || [];
    const named = refusals(j).some((l) => [DIFFERENCE, row.decision, KNOWLEDGE].every((w) => l.includes(w)));
    const ok = row.verdict === 'passes' ? lines.length === 0 : row.verdict === 'refused' && named;
    if (j.error || !ok) wrong.push({...row, got: j});
  });
  assert.deepEqual(wrong, [], `decisions judged wrongly: ${show(wrong)}`);
});

When(P + 'design references are judged for each of these accepted_differences values', {timeout: 115000}, function (table) {
  const world = this[KEY];
  world.rows = table.hashes();
  const cases = world.rows.map((r) => ({pictures: 1, differences: JSON.parse(r.value)}));
  world.obs = observe({mode: 'judge', knowledge: world.knowledge, cases});
});

Then(P + 'each value is refused for a.png, and one without a decision names its difference, says it has no decision ID and what to record', function () {
  const {rows, obs} = this[KEY];
  assert.equal(obs.judged.length, rows.length);
  rows.forEach((row, i) => {
    const lines = refusals(obs.judged[i]);
    assert.ok(lines.length > 0, `${row.value}: got no accepted_differences refusal: ${show(obs.judged[i])}`);
    if (row.difference === '') return;
    const line = lines.find((l) => l.includes(row.difference));
    assert.ok(line, `${row.value}: no refusal names ${JSON.stringify(row.difference)}: ${show(lines)}`);
    assert.ok(/\bno decision ID\b/.test(line), `${row.value}: the refusal does not say that there is no decision ID: ${line}`);
    assertRecordHint(line);
  });
});

When(P + 'design references are judged while the knowledge file can be read only once', {timeout: 115000}, function (table) {
  const world = this[KEY];
  world.rows = table.hashes();
  const cases = world.rows.map((r) => {
    const n = Number(r['differences in each']);
    let differences = null;
    if (r.kind === 'empty list') differences = [];
    if (r.kind === 'request field') differences = [{difference: DIFFERENCE, request: 'as today'}];
    if (r.kind === 'decision ID') differences = Array.from({length: n}, (_, i) => ({difference: `Difference ${i}.`, decision: 'dec-omit-activity'}));
    return {pictures: Number(r.pictures), differences};
  });
  world.obs = observe({mode: 'reads', knowledge: world.knowledge, cases});
});

Then(P + 'the knowledge file is read as each row says, and every decision ID passes', function () {
  const {rows, obs} = this[KEY];
  assert.equal(obs.judged.length, rows.length);
  rows.forEach((row, i) => {
    const j = obs.judged[i];
    assert.equal(j.reads, row.reads, `${show(row)}: got the knowledge file read ${j.reads}: ${show(j)}`);
    assert.equal(j.error, '', `${show(row)}: ${j.error}`);
    if (row.kind !== 'request field') assert.deepEqual(j.lines || [], [], `${show(row)}: got refusals`);
  });
});

When(P + 'Shape writes its texts about cited pictures', {timeout: 115000}, function () {
  const world = this[KEY];
  world.obs = observe({mode: 'texts', knowledge: world.knowledge});
});

// ruleLine is the rule line of the section about cited pictures.
function ruleLine(section) {
  assert.ok(section.startsWith('# Cited pictures\n'), `got the section\n${section}\nwant it under # Cited pictures`);
  const line = section.split('\n').find((l) => l.startsWith('design references: '));
  assert.ok(line, `got no rule line in\n${section}`);
  return line;
}

Then(P + 'the cited-pictures section lists these IDs, each on a line with its title', function (table) {
  const {section} = this[KEY].obs;
  ruleLine(section);
  for (const {id, title} of table.hashes()) {
    assert.ok(section.split('\n').some((l) => l.includes(id) && l.includes(title)), `no line has ${id} and ${JSON.stringify(title)} in\n${section}`);
  }
});

Then(P + 'the section has none of these', function (table) {
  const {section} = this[KEY].obs;
  const found = cells(table).filter((w) => section.includes(w));
  assert.deepEqual(found, [], `the section has ${show(found)}:\n${section}`);
});

Then(P + 'its rule line has each of', function (table) {
  const line = ruleLine(this[KEY].obs.section);
  const missing = cells(table).filter((w) => !line.includes(w));
  assert.deepEqual(missing, [], `the rule line lacks ${show(missing)}:\n${line}`);
});

Then(P + 'its example accepted difference has exactly the fields difference and decision', function () {
  const {section} = this[KEY].obs;
  const match = section.match(/```kogen-design-reference\n([\s\S]*?)\n```\n/);
  assert.ok(match, `got no example block in\n${section}`);
  const differences = JSON.parse(match[1])[0].accepted_differences;
  assert.deepEqual(Object.keys(differences[0]).sort(), ['decision', 'difference'], `got the example ${show(differences)}`);
});

Then(P + 'one line of the cited-pictures section has each of', function (table) {
  const {section} = this[KEY].obs;
  ruleLine(section);
  const want = cells(table);
  assert.ok(section.split('\n').some((l) => !l.startsWith('design references: ') && want.every((w) => l.includes(w))), `no line has each of ${show(want)} in\n${section}`);
});

Then(P + 'the picture refusal headline has each of', function (table) {
  const {headline} = this[KEY].obs;
  const missing = cells(table).filter((w) => !headline.includes(w));
  assert.deepEqual(missing, [], `the headline lacks ${show(missing)}: ${headline}`);
});

Then(P + 'the headline does not say {string}', function (words) {
  const {headline} = this[KEY].obs;
  assert.ok(!headline.includes(words), `the headline says ${JSON.stringify(words)}: ${headline}`);
});
