'use strict';
// Compiles the observation driver into package shape via a Go overlay, runs one scripted
// observation case per scenario and asserts the observed behavior.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'earlier-files-are-changed-by-patch: ';
const KEY = 'earlierFilesAreChangedByPatch';
const TEST = 'TestEarlierFilesAreChangedByPatchObservation';
const TARGET = 'shape/earlier_files_are_changed_by_patch_observation_test.go';
const SOURCE = path.join(__dirname, 'earlier-files-are-changed-by-patch__driver', 'observe_test.go.txt');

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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'efcbp-'));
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

function observe(caseName) {
  const {dir, bin} = build();
  const out = path.join(dir, `obs-${++built.runs}-${caseName}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {
    cwd: path.resolve('shape'),
    encoding: 'utf8',
    timeout: 70000,
    maxBuffer: 32 * 1024 * 1024,
    env: env({EFCBP_CASE: caseName, EFCBP_OUT: out}),
  });
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

// shpSubmit prepends a read_file on README.md before submit when args has "files", so the first
// submit tool output is at index 1 rather than index 0.
function firstSubmitOutput(o) {
  const list = o.outputs || [];
  return list.find((s) => s.includes('invalid submission')) || list[1] || list[0] || '';
}

function checkPatchGuidance(text, label) {
  assert.ok(typeof text === 'string' && text.length > 0, `${label} is empty`);
  assert.ok(/small change.*earlier file.*best sent as a patch/i.test(text), `${label} does not say a small change of an earlier file is best sent as a patch:\n${text}`);
  assert.ok(/all changes of earlier files.*same submission/i.test(text), `${label} does not say all changes of earlier files belong in the same submission:\n${text}`);
}

Given(P + 'an earlier Intent {string} with a 400-line step file whose line 200 contains {string}', function (slug, token) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {slug, token};
});

Given(P + 'a project configured for an external shaper', function () {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {};
});

Given(P + 'eighteen earlier Intents each with a step file containing {string}', function (token) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {token};
});

Given(P + 'a project with no cited images', function () {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {};
});

When(P + 'Shape receives a submission replacing {string} with {string} on line 200 by patch', {timeout: 115000}, function (_oldToken, _newToken) {
  this[KEY].obs = observe('patch-publish');
});

When(P + 'Shape receives a bad-context patch followed by only a corrected patch', {timeout: 115000}, function () {
  this[KEY].obs = observe('bad-context-retry');
});

When(P + 'Shape receives a no-change patch followed by only a corrected patch', {timeout: 115000}, function () {
  this[KEY].obs = observe('no-change-retry');
});

When(P + 'Shape receives a submission with a patch for {string}', {timeout: 115000}, function (_targetPath) {
  this[KEY].obs = observe('own-intent-patch');
});

When(P + 'Shape receives a submission whose item for {string} has both content and patch', {timeout: 115000}, function (_targetPath) {
  this[KEY].obs = observe('content-and-patch');
});

When(P + 'Shape receives a patch whose result exceeds 65536 bytes', {timeout: 115000}, function () {
  this[KEY].obs = observe('oversize-patch');
});

When(P + 'an external Shape session submits a file item with only a path', {timeout: 115000}, function () {
  this[KEY].obs = observe('external-schema');
});

When(P + 'Shape receives one submission with patches for all eighteen earlier files', {timeout: 115000}, function () {
  this[KEY].obs = observe('eighteen-patches');
});

When(P + 'the native shaper stages the patch with propose_files and submits the Intent files', {timeout: 115000}, function () {
  this[KEY].obs = observe('propose-files-patch');
});

When(P + 'Shape builds the submission schema, submit description, shaper prompt and protection text', {timeout: 115000}, function () {
  this[KEY].obs = observe('guidance');
});

Then(P + 'Shape publishes the Intent with exit 0', function () {
  const o = this[KEY].obs;
  assert.equal(o.exit, 0, `Shape exited ${o.exit}, err=${o.err || ''}\nstderr:\n${o.stderr || ''}\noutputs:\n${(o.outputs || []).join('\n---\n')}`);
  assert.equal(o.err || '', '', `Shape returned error: ${o.err}`);
});

Then(P + 'protected-changes.json is byte for byte equal to whole-content submission', function () {
  const o = this[KEY].obs;
  assert.ok(o.protected_changes && o.protected_changes.length > 0, 'protected-changes.json was not written');
  assert.equal(o.protected_changes, o.whole_protected_changes, 'protected-changes.json differs from whole-content submission');
});

Then(P + 'the step file of find-things in the checkout is unchanged after Shape', function () {
  const o = this[KEY].obs;
  assert.equal(o.checkout_after, o.checkout_before, 'the earlier step file in the checkout was modified during Shape');
});

Then(P + 'the first submission is refused naming {string} and a reason', function (filePath) {
  const o = this[KEY].obs;
  const first = firstSubmitOutput(o);
  assert.ok(first.includes(filePath), `first refusal did not name ${filePath}:\n${first}`);
  assert.ok(first.includes('invalid submission'), `first output was not a refusal:\n${first}`);
  const line = first.split('\n').find((l) => l.includes(filePath)) || '';
  assert.ok(line.replace(filePath, '').trim().length > 2, `refusal line gave no reason:\n${line}`);
});

Then(P + 'the second round publishes the Intent with exit 0 using the retained files', function () {
  const o = this[KEY].obs;
  assert.equal(o.exit, 0, `Shape exited ${o.exit}, err=${o.err || ''}\noutputs:\n${(o.outputs || []).join('\n---\n')}`);
  assert.equal(o.protected_changes, o.whole_protected_changes, 'protected-changes.json after retry differs from whole-content submission');
});

Then(P + 'the submission is refused naming {string} and retains no files', function (filePath) {
  const o = this[KEY].obs;
  const first = firstSubmitOutput(o);
  assert.ok(first.includes('invalid submission'), `expected invalid submission refusal:\n${first}`);
  assert.ok(first.includes(filePath), `refusal did not name ${filePath}:\n${first}`);
  assert.equal(o.retained_feature || '', '', 'invalid submission retained acceptance.feature');
  assert.equal(o.retained_steps || '', '', 'invalid submission retained step file');
});

Then(P + 'the submission is refused with {string}', function (want) {
  const o = this[KEY].obs;
  const first = firstSubmitOutput(o);
  assert.ok(first.includes(want), `refusal did not contain ${JSON.stringify(want)}:\n${first}`);
  assert.equal(o.retained_feature || '', '', 'oversize patch submission retained acceptance.feature');
});

Then(P + 'the external submission schema offers content and patch, requires only path, and uses no alternative forms', function () {
  const o = this[KEY].obs;
  const schema = JSON.parse(o.schema);
  const files = schema.properties && schema.properties.files;
  assert.ok(files && files.items, `schema missing files.items: ${o.schema}`);
  const item = files.items;
  assert.ok(item.properties && item.properties.path && item.properties.content && item.properties.patch,
    `files.items.properties must offer path, content and patch; got ${JSON.stringify(item.properties)}`);
  assert.deepEqual(item.required, ['path'], `files.items.required = ${JSON.stringify(item.required)}, want ["path"]`);
  assert.equal(item.oneOf, undefined, 'files.items must not use oneOf');
  assert.equal(item.anyOf, undefined, 'files.items must not use anyOf');
  assert.equal(files.oneOf, undefined, 'files must not use oneOf');
  assert.equal(files.anyOf, undefined, 'files must not use anyOf');
});

Then(P + 'the path-only item is refused with {string}', function (want) {
  const o = this[KEY].obs;
  const all = (o.refusal_problems || []).join('\n');
  assert.ok(all.includes(want), `path-only refusal did not contain ${JSON.stringify(want)}; got:\n${all}`);
});

Then(P + 'Shape publishes the Intent in one round with {int} replacements in protected-changes.json', function (count) {
  const o = this[KEY].obs;
  assert.equal(o.exit, 0, `Shape exited ${o.exit}, err=${o.err || ''}\nstderr:\n${o.stderr || ''}\noutputs:\n${(o.outputs || []).join('\n---\n')}`);
  assert.equal(o.refusals, 0, `expected 0 submission_refused events, got ${o.refusals}\noutputs:\n${(o.outputs || []).join('\n---\n')}`);
  assert.equal(o.row_count, count, `expected ${count} rows in protected-changes.json, got ${o.row_count}`);
});

Then(P + 'the submission schema, shaper prompt and protection text state the patch guidance', function () {
  const o = this[KEY].obs;
  checkPatchGuidance(o.schema, 'submission schema');
  checkPatchGuidance(o.prompt, 'shaper prompt');
  checkPatchGuidance(o.protection, 'protection text');
});

Then(P + 'the submit description states the patch-failure retention exception', function () {
  const o = this[KEY].obs;
  const d = o.submit_description || '';
  assert.ok(/patch.*does not apply|patch.*changes nothing/i.test(d), `submit description does not name the patch-failure exception:\n${d}`);
  assert.ok(/other well-formed files.*retained/i.test(d), `submit description does not state that other well-formed files stay retained:\n${d}`);
});
