'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawn} = require('node:child_process');
const {Given, When, Then, After, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'shaping-quint-into-spec-quint-v2';
const P = SLUG + ': ';
const REPO = path.resolve(__dirname, '../..');
const DRIVER = path.join(__dirname, SLUG + '__driver', 'observe_test.go.txt');
const QUINT = process.env.KOGEN_QUINT || path.join(REPO, 'testdata/tools/quint/node_modules/@informalsystems/quint/dist/src/cli.js');
const NODE = process.env.KOGEN_NODE || process.execPath;
const SLOW = {timeout: -1};

let dir;
let driver;
let scorer;

function execute(command, args, options = {}) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, {cwd: REPO, ...options});
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', chunk => { stdout += chunk; });
    child.stderr.on('data', chunk => { stderr += chunk; });
    child.on('error', reject);
    child.on('close', code => resolve({code, stdout, stderr}));
  });
}

async function built(args) {
  const run = await execute('go', args);
  assert.equal(run.code, 0, `go ${args.join(' ')}: got exit ${run.code}, want 0\n${run.stdout}${run.stderr}`);
}

function scratch() {
  dir ||= fs.mkdtempSync(path.join(os.tmpdir(), 'sqsq-'));
  return dir;
}

async function observe(mode) {
  if (!driver) {
    const overlay = path.join(scratch(), 'overlay.json');
    fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.join(REPO, 'shape/sqsq_observe_test.go')]: DRIVER}}));
    const out = path.join(dir, 'shape.test');
    await built(['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape']);
    driver = out;
  }
  const out = path.join(dir, mode + '.json');
  const run = await execute(driver, ['-test.run=^TestSQSQObserve$', '-test.v'], {
    cwd: path.join(REPO, 'shape'),
    env: {...process.env, KOGEN_NODE: NODE, KOGEN_QUINT: QUINT, SQSQ_MODE: mode, SQSQ_OUT: out},
  });
  assert.equal(run.code, 0, `driver ${mode}: got exit ${run.code}, want 0\n${run.stdout}${run.stderr}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const said = run => `exit ${run.exit}\n${run.error}\n${run.stdout}\n${run.stderr}\n${run.feedback}`;

Given(P + 'a project with the model {string}', function (model) {
  assert.equal(model, 'spec/quint/counter.qnt');
});

When(P + 'a stateful change is shaped that rewrites {string} and adds {string}', SLOW, async function (model, feature) {
  this[SLUG] = {model, feature, seen: await observe('shape')};
});

Then(P + 'shaping exits 0 and both files hold the submitted text', function () {
  const {seen, model, feature} = this[SLUG];
  assert.equal(seen.run.exit, 0, `shaping: got\n${said(seen.run)}`);
  for (const file of [model, feature]) {
    assert.equal(seen.files[file], seen.submitted[file], `${file}: got ${JSON.stringify(seen.files[file])}, want the submitted text`);
  }
});

function assertRefusedNaming(run, file) {
  assert.notEqual(run.exit, 0, `submission with a bad ${file}: want a refusal, got\n${said(run)}`);
  assert.match(run.feedback, new RegExp('^' + file.replaceAll('.', '\\.') + ': ', 'm'), `refusal: got no line about ${file}\n${said(run)}`);
}

Then(P + 'a submission with an ill-typed {string} is refused naming that file', function (file) {
  assertRefusedNaming(this[SLUG].seen.bad_model, file);
});

Then(P + 'a submission with an unparseable {string} is refused naming that file', function (file) {
  assertRefusedNaming(this[SLUG].seen.bad_feature, file);
});

Then(P + 'the Intent\'s acceptance.feature is written, not staged, and HEAD has not moved', function () {
  const {seen} = this[SLUG];
  assert.equal(seen.run.exit, 0, `shaping: got\n${said(seen.run)}`);
  assert.equal(seen.acceptance, true, 'acceptance.feature was not written');
  assert.equal(seen.staged, '', `staged paths: got ${seen.staged}, want none`);
  assert.equal(seen.head_after, seen.head_before, 'HEAD moved');
});

Given(P + 'a ready Intent in a project with {string} and {string}', function (model, feature) {
  this[SLUG] = {model, feature};
});

When(P + 'a refinement rewrites both spec files', SLOW, async function () {
  this[SLUG].seen = await observe('refine');
});

Then(P + 'the refinement exits 0 and both files hold the refined text', function () {
  const {seen, model, feature} = this[SLUG];
  assert.equal(seen.run.exit, 0, `refinement: got\n${said(seen.run)}`);
  for (const file of [model, feature]) {
    assert.equal(seen.files[file], seen.submitted[file], `${file}: got ${JSON.stringify(seen.files[file])}, want the refined text`);
  }
});

Given(P + 'the requests sent to the model by shaping and by refinement are recorded', SLOW, async function () {
  this[SLUG] = await observe('prompts');
});

Then(P + 'both name {string} and {string}', function (first, second) {
  for (const [who, text] of Object.entries(this[SLUG].requests)) {
    for (const want of [first, second]) {
      assert.ok(text.includes(want), `${who} request: got no ${want}`);
    }
  }
  assert.equal(Object.keys(this[SLUG].requests).length, 2);
});

Then(P + 'neither names {string}', function (unwanted) {
  for (const [who, text] of Object.entries(this[SLUG].requests)) {
    const line = text.split('\n').find(l => l.includes(unwanted));
    assert.equal(line, undefined, `${who} request still names ${unwanted}: ${line}`);
  }
});

const wellTyped = name => `module ${name} {\n  var count: int\n  action init = count' = 0\n  action step = count' = count + 1\n}\n`;
const illTyped = name => `module ${name} {\n  val count: int = "text"\n}\n`;

Given(P + 'an Intent with the ill-typed {string}, the well-typed {string} and an ill-typed model.qnt in its own folder', function (broken, good) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'sqsq-score-'));
  this[SLUG] = {root};
  const files = {
    '.kogen/project.yaml': 'version: 1\n',
    '.kogen/intents/demo/intent.md': '# Demo\n\n## Requirements\n- R1: Print output.\n',
    '.kogen/intents/demo/acceptance.feature': 'Feature: Demo\n  @R1\n  Scenario: Output\n    Then the output is 0\n',
    '.kogen/intents/demo/model.qnt': illTyped('model'),
    [broken]: illTyped('broken'),
    [good]: wellTyped('good'),
  };
  for (const [name, content] of Object.entries(files)) {
    fs.mkdirSync(path.dirname(path.join(root, name)), {recursive: true});
    fs.writeFileSync(path.join(root, name), content);
  }
});

When(P + 'the Intent is scored', SLOW, async function () {
  if (!scorer) {
    const out = path.join(scratch(), 'intent-score');
    await built(['build', '-o', out, './cmd/kogen-intent-score']);
    scorer = out;
  }
  const run = await execute(scorer, ['--project', this[SLUG].root, '--slug', 'demo'], {
    env: {...process.env, KOGEN_NODE: NODE, KOGEN_QUINT: QUINT},
  });
  this[SLUG].run = run;
});

Then(P + 'the only {string} miss names {string}', function (rule, file) {
  const {run} = this[SLUG];
  const misses = JSON.parse(run.stdout).misses.filter(miss => miss.rule === rule);
  assert.equal(misses.length, 1, `${rule} misses: got ${run.stdout}${run.stderr}, want one`);
  assert.ok(misses[0].detail.startsWith(file + ': '), `miss: got ${misses[0].detail}, want it to name ${file}`);
});

After(function () {
  if (this[SLUG]?.root) fs.rmSync(this[SLUG].root, {recursive: true, force: true});
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
