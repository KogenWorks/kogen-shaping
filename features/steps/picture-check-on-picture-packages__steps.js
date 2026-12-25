'use strict';
// Compiles package shape with the observation test of picture-check-on-picture-packages__driver
// laid over it. The test makes a screen project (scripts/screen, a cited picture, shared step
// definitions) and runs Shape, revision and approval on it with a scripted executor that answers
// the picture check in sessions of its own: no model, network or sign-in.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'picture-check-on-picture-packages';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestPCPObserve';
const SLOW = {timeout: 115000};
const PICTURE = '.kogen/local/knowledge/cited/tasks.png';
const INTENT = '.kogen/intents/is-even/intent.md';
const FEATURE = '.kogen/intents/is-even/acceptance.feature';
const REQUEST = 'The task screen shows the title of each task.';

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'pcp-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/pcp_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {encoding: 'utf8', timeout: 110000});
  assert.equal(r.status, 0, `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'),
    env: {...process.env, PCP_MODE: mode, PCP_OUT: out},
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(r.status === 0 && text.includes('--- PASS: ' + TEST + ' '), `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const said = run => `exit ${run.exit}\n${run.error}\nevents ${JSON.stringify(run.events)}\ngates ${JSON.stringify(run.gates)}\n${run.stdout}\n${run.stderr}`;
const list = value => value || [];
const feedback = run => list(run.feedback).join('\n');

function assertTurns(label, run, sessions, calls = sessions) {
  assert.deepEqual([run.sessions, run.calls], [sessions, calls], `${label}: picture_check [sessions, turns]: got ${JSON.stringify([run.sessions, run.calls])}, want ${JSON.stringify([sessions, calls])}\n${said(run)}`);
}

function assertNothingRan(label, run) {
  assert.deepEqual([run.reviews, run.feature_runs, run.check_runs], [0, 0, 0], `${label}: [contract reviews, feature runs, configured checks]: got ${JSON.stringify([run.reviews, run.feature_runs, run.check_runs])}, want none\n${said(run)}`);
}

function assertPublished(label, o, name) {
  assert.equal(o.runs[name].exit, 0, `${label}: got\n${said(o.runs[name])}`);
  assert.ok(o.published[name], `${label}: intent.md was not published\n${said(o.runs[name])}`);
}

function assertGate(label, run, result) {
  const gates = list(run.gates);
  const at = gates.indexOf('picture_check=' + result);
  assert.ok(at > 0 && gates[at - 1].startsWith('example_check='), `${label}: round gates: got ${JSON.stringify(gates)}, want picture_check=${result} right after example_check`);
}

Given(P + 'the shape package is compiled with its scripted executor', SLOW, compile);

When(P + 'a picture package that matches its picture is submitted, and one with its own step file', SLOW, function () {
  this[SLUG] = observe('clean');
});

Then(P + 'it is published after {int} picture_check turn with no contract review, feature run, configured check or controls.json', function (turns) {
  const o = this[SLUG];
  assertPublished('matching package', o, 'picture');
  assertTurns('matching package', o.runs.picture, turns);
  assertNothingRan('matching package', o.runs.picture);
  assert.equal(o.controls, false, 'matching package: got a controls.json, want none');
  assert.deepEqual(o.runs.picture.events, ['clean'], `picture_check events: got ${JSON.stringify(o.runs.picture.events)}, want ["clean"]`);
});

Then(P + 'the picture_check instructions are verbatim:', function (instructions) {
  const run = this[SLUG].runs.picture;
  const brief = list(run.briefs)[0] || '';
  assert.ok(brief.includes(instructions), `picture_check task: the instructions are not in it verbatim, got\n${brief}\n${said(run)}`);
});

Then(P + 'the result schema requires only picture_conflicts, with items of exactly the string fields {string}, {string}, {string}, {string} and {string}', function (file, picture, pathField, quote, why) {
  const fields = [file, picture, pathField, quote, why];
  const run = this[SLUG].runs.picture;
  assert.ok(run.schema, `no picture_check session was started\n${said(run)}`);
  const schema = JSON.parse(run.schema);
  assert.equal(schema.additionalProperties, false, 'schema: additional properties are allowed');
  assert.deepEqual(schema.required, ['picture_conflicts'], 'schema: required fields');
  assert.deepEqual(Object.keys(schema.properties), ['picture_conflicts'], 'schema: fields');
  const item = schema.properties.picture_conflicts.items;
  assert.equal(schema.properties.picture_conflicts.type, 'array', 'schema: picture_conflicts type');
  assert.equal(item.additionalProperties, false, 'item schema: additional properties are allowed');
  assert.deepEqual([...item.required].sort(), [...fields].sort(), 'item schema: required fields');
  assert.deepEqual(Object.keys(item.properties).sort(), [...fields].sort(), 'item schema: fields');
  for (const field of fields) assert.equal(item.properties[field].type, 'string', `item schema: type of ${field}`);
});

Then(P + 'the check is given the slug, intent.md, acceptance.feature, the request and the design references', function () {
  const o = this[SLUG];
  const brief = list(o.runs.picture.briefs)[0] || '';
  const feature = 'Feature: Task screen\n  Scenario: The title is shown\n    Given the task screen is open\n    Then the task list shows "Buy milk"';
  for (const [what, want] of [
    ['slug', 'Slug: is-even'],
    ['intent.md path', INTENT],
    ['intent.md text', (o.published.picture || 'no published intent.md').trimEnd()],
    ['acceptance.feature path', FEATURE],
    ['acceptance.feature text', feature],
    ['request heading', '# Request\n\n' + REQUEST],
    ['cited path', PICTURE],
    ['shows', '"words":"' + REQUEST + '"'],
    ['removes', 'removes: []'],
    ['accepted_differences', 'accepted_differences: []'],
  ]) {
    assert.ok(brief.includes(want), `picture_check input: no ${what} (${JSON.stringify(want)}) in\n${brief}`);
  }
  assert.ok(!brief.includes("require('@cucumber/cucumber')"), `picture_check input: it holds step code\n${brief}`);
});

Then(P + 'the round gates list picture_check as {string} right after example_check', function (result) {
  assertGate('matching package', this[SLUG].runs.picture, result);
});

Then(P + 'the Shape usage line counts the picture_check round', function () {
  const run = this[SLUG].runs.picture;
  const line = (run.stdout + run.stderr).match(/ (\d+) round\(s\) wall_ms=/);
  assert.ok(line, `no usage line\n${said(run)}`);
  assertTurns('matching package', run, 1);
  assert.equal(Number(line[1]), run.rounds, `usage line: got ${line[1]} rounds, want every round of every session, ${run.rounds}\n${said(run)}`);
});

Then(P + 'the package with its own step file runs no picture_check and lists no picture_check gate', function () {
  const run = this[SLUG].runs['own steps'];
  assertTurns('package with a step file', run, 0);
  assert.ok(run.reviews > 0, `package with a step file: got no contract review\n${said(run)}`);
  assert.ok(list(run.gates).length > 0 && !list(run.gates).some(g => g.startsWith('picture_check=')), `package with a step file: round gates: got ${JSON.stringify(run.gates)}, want no picture_check`);
});

When(P + 'packages with an omitted button, with quoted contradictions and with unbacked reports are submitted', SLOW, function () {
  this[SLUG] = observe('conflicts');
});

Then(P + 'the omission is refused naming {string} and the fixed package is published', function (seen) {
  const o = this[SLUG];
  const run = o.runs.omission;
  assert.ok(feedback(run).includes(seen), `omission: the refusal does not name ${JSON.stringify(seen)}\n${feedback(run)}\n${said(run)}`);
  assertGate('omission', run, 'refused');
  assertPublished('fixed package after the omission', o, 'omission');
  assertTurns('omission then fix', run, 2);
  assert.ok(o.published.omission.includes('and the Add button'), 'omission: the published intent.md is not the fixed one');
});

Then(P + 'the contradictions are refused naming {string} and {string} with their quotes, and the fixed package is published', function (first, second) {
  const o = this[SLUG];
  const run = o.runs.contradiction;
  for (const want of [first, second, FEATURE + ': the task list shows "Buy milk"', INTENT + ': ' + REQUEST]) {
    assert.ok(feedback(run).includes(want), `contradiction: the refusal does not hold ${JSON.stringify(want)}\n${feedback(run)}\n${said(run)}`);
  }
  assertPublished('fixed package after the contradictions', o, 'contradiction');
  assertTurns('contradiction then fix', run, 2);
});

Then(P + 'a report whose quote the named file does not hold, or whose why is blank, refuses nothing', function () {
  const o = this[SLUG];
  assertPublished('unbacked reports', o, 'unbacked');
  assertTurns('unbacked reports', o.runs.unbacked, 1);
  assert.deepEqual(o.runs.unbacked.events, ['clean'], `unbacked reports: picture_check events: got ${JSON.stringify(o.runs.unbacked.events)}, want ["clean"]`);
});

When(P + 'a refused picture package is resubmitted unchanged, with and without a decision_check refusal beside it', SLOW, function () {
  this[SLUG] = observe('repeat');
});

Then(P + 'the unchanged package is refused after {int} picture_check turn and nothing is published', function (turns) {
  const {solo} = this[SLUG];
  const run = solo.runs.unchanged;
  assert.equal(run.exit, 1, `unchanged resubmissions: got\n${said(run)}`);
  assertTurns('unchanged resubmissions', run, turns);
  assert.ok(list(run.feedback).length > 0, `unchanged resubmissions: none was made\n${said(run)}`);
  assert.equal(solo.published.unchanged, '', 'a refused package was published');
});

function assertBlocked(label, o, seen) {
  assert.ok(list(o.record).some(l => l.includes(seen)), `${label}: contract-contradictions.json lines: got ${JSON.stringify(o.record)}, want one naming ${JSON.stringify(seen)}`);
  assert.equal(o.record_ok, true, `${label}: contract-contradictions.json does not hold the hash of the package on disk`);
  assert.equal(o.approve.exit, 1, `${label}: approval of that hash: want a refusal, got\n${said(o.approve)}`);
  assert.equal(o.approval, false, `${label}: an approval was written`);
}

Then(P + 'contract-contradictions.json names {string} and approval of that hash is refused', function (seen) {
  assertBlocked('picture_check refusal', this[SLUG].solo, seen);
});

Then(P + 'the same record names {string} when a decision_check refusal comes with it', function (seen) {
  const {both} = this[SLUG];
  const run = both.runs['with decision'];
  assert.equal(run.exit, 1, `with a decision_check refusal: got\n${said(run)}`);
  assert.ok(list(run.gates).includes('decision_check=refused'), `with a decision_check refusal: got gates ${JSON.stringify(run.gates)}`);
  assertGate('with a decision_check refusal', run, 'refused');
  assertBlocked('with a decision_check refusal', both, seen);
});

When(P + 'the picture check reports a conflict without opening the picture', SLOW, function () {
  this[SLUG] = observe('unopened');
});

Then(P + 'it is asked once more in the same session, naming {string} and {string}', function (picture, tool) {
  const run = this[SLUG].runs.unopened;
  assertTurns('unopened picture', run, 1, 2);
  for (const want of [picture, tool]) {
    assert.ok(list(run.asked).join('\n').includes(want), `follow-up: no ${JSON.stringify(want)} in ${JSON.stringify(run.asked)}`);
  }
});

Then(P + 'stderr says {string} and the package is published', function (line) {
  const o = this[SLUG];
  assert.ok(o.runs.unopened.stderr.includes(line), `stderr: no ${JSON.stringify(line)} in\n${o.runs.unopened.stderr}`);
  assertPublished('conflict on an unopened picture', o, 'unopened');
});

When(P + 'a picture package is submitted with an executor that declares no images', SLOW, function () {
  this[SLUG] = observe('noimages');
});

Then(P + 'the package is published with no picture_check turn and its event says {string}', function (result) {
  const o = this[SLUG];
  assertPublished('no images', o, 'no images');
  assertTurns('no images', o.runs['no images'], 0);
  assert.deepEqual(o.runs['no images'].events, [result], `picture_check events: got ${JSON.stringify(o.runs['no images'].events)}, want ["${result}"]`);
});

When(P + 'the picture check answers with an invalid payload, and in another run its model fails', SLOW, function () {
  this[SLUG] = observe('failure');
});

Then(P + 'the invalid answer is recorded as {string} and the package is published', function (result) {
  const o = this[SLUG];
  assert.deepEqual(o.runs.invalid.events, [result], `invalid payload: picture_check events: got ${JSON.stringify(o.runs.invalid.events)}, want ["${result}"]\n${said(o.runs.invalid)}`);
  assertPublished('invalid payload', o, 'invalid');
});

Then(P + 'the model failure stops Shape with nothing published', function () {
  const o = this[SLUG];
  const run = o.runs.model;
  assertTurns('model failure', run, 1);
  assert.notEqual(run.exit, 0, `model failure: want Shape stopped, got\n${said(run)}`);
  assert.equal(o.published.model, '', 'model failure: a package was published');
});

When(P + 'a one-time-only picture package is submitted', SLOW, function () {
  this[SLUG] = observe('onetime');
});

Then(P + 'it is published after {int} picture_check turn that is given intent.md and no acceptance.feature', function (turns) {
  const o = this[SLUG];
  const run = o.runs['one-time'];
  assertPublished('one-time-only package', o, 'one-time');
  assertTurns('one-time-only package', run, turns);
  const brief = list(run.briefs)[0] || '';
  assert.ok(brief.includes(o.published['one-time'].trimEnd()), `picture_check input: no intent.md in\n${brief}`);
  assert.ok(!brief.includes(FEATURE), `picture_check input: it names ${FEATURE}\n${brief}`);
});

When(P + 'a published picture package is revised with a change the check refuses, resubmitted unchanged, then changed again', SLOW, function () {
  this[SLUG] = observe('revise');
});

Then(P + 'the revision is refused naming {string} and the last change is published', function (seen) {
  const o = this[SLUG];
  const run = o.runs.revision;
  assert.ok(run, `the first Shape published nothing\n${said(o.runs.first)}`);
  assert.equal(run.exit, 0, `revision: got\n${said(run)}`);
  assert.ok(feedback(run).includes(seen), `revision: the refusal does not name ${JSON.stringify(seen)}\n${feedback(run)}\n${said(run)}`);
  assert.ok(o.revised.includes('Buy tea'), `revision: the last change was not published, got\n${o.revised}`);
});

Then(P + 'its three submissions take {int} picture_check turns, with no contract review, feature run or configured check', function (turns) {
  const run = this[SLUG].runs.revision;
  assert.equal(list(run.feedback).length, 2, `revision: rounds after the first: got ${list(run.feedback).length}, want 2\n${said(run)}`);
  assertTurns('revision', run, turns);
  assertNothingRan('revision', run);
});

Then(P + 'a revision with an unmatched step or a failing model.qnt takes no picture_check turn', function () {
  const o = this[SLUG];
  const run = o.runs['ordered revision'];
  assert.ok(run, `the Shape with a model published nothing\n${said(o.runs.model)}`);
  assert.equal(run.exit, 0, `revision: got\n${said(run)}`);
  const refusals = list(run.feedback);
  assert.equal(refusals.length, 2, `revision: refused submissions: got ${refusals.length}, want 2\n${said(run)}`);
  assert.ok(refusals[0].includes('the task counter shows 3'), `revision: the first refusal is not the step match\n${refusals[0]}`);
  assert.ok(refusals[1].includes('staysZero'), `revision: the second refusal is not the model check\n${refusals[1]}`);
  assertTurns('revision after step match and model check', run, 1);
});

When(P + 'packages that break a rule or match no step are fixed, and the decision_check and picture_check wait for each other', SLOW, function () {
  this[SLUG] = observe('order');
});

Then(P + 'the picture_check and the decision_check are in flight at the same time', function () {
  const o = this[SLUG];
  assert.equal(o.met, true, `picture_check and decision_check never ran at the same time\n${said(o.runs.parallel)}`);
  assertPublished('parallel checks', o, 'parallel');
});

Then(P + 'a submission that breaks a rule or has an unmatched step takes no picture_check turn', function () {
  const o = this[SLUG];
  for (const [name, seen] of [['rule', '## Tests'], ['unmatched', 'the task counter shows 3']]) {
    const run = o.runs[name];
    assert.equal(list(run.feedback).length, 1, `${name}: rounds after the refused one: got ${list(run.feedback).length}, want 1\n${said(run)}`);
    assert.ok(feedback(run).includes(seen), `${name}: the refusal does not name ${JSON.stringify(seen)}\n${feedback(run)}`);
    assertPublished(`${name}, then fixed`, o, name);
    assertTurns(`${name}, then fixed`, run, 1);
  }
});

When(P + 'the request contradicts itself and the picture check also finds an omission', SLOW, function () {
  this[SLUG] = observe('question');
});

Then(P + 'Shape asks its question with exit {int} after {int} picture_check turn and publishes nothing', function (exit, turns) {
  const o = this[SLUG];
  const run = o.runs.question;
  assert.equal(run.exit, exit, `request contradiction: got\n${said(run)}`);
  assertTurns('request contradiction', run, turns);
  assert.equal(o.published.question, '', 'request contradiction: a package was published');
});

Then(P + 'README.md under {string} names picture_check for submission and revision and keeps controls.json, readiness, checks and contract review skipped', function (heading) {
  const readme = fs.readFileSync(path.resolve('README.md'), 'utf8');
  const start = readme.indexOf('\n## ' + heading + '\n');
  assert.ok(start >= 0, `README.md has no section ${heading}`);
  const end = readme.indexOf('\n## ', start + 1);
  const section = readme.slice(start, end < 0 ? undefined : end);
  for (const want of [/picture_check/, /submission/i, /revis/i, /controls\.json/, /readiness/, /configured checks/, /contract\s+review/]) {
    assert.match(section, want, `README.md, ${heading}: no ${want}`);
  }
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
