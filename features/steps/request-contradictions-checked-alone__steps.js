'use strict';
// Acceptance of request-contradictions-checked-alone. Compiles the shape package tests with the
// overlay driver observe_test.go.txt and calls the function that checks a request on its own once
// per case in a small temporary project with a scripted model. The function is found by its input,
// not by its name; while the package has none, the driver's do-nothing form is called.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const SLUG = 'request-contradictions-checked-alone';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps', SLUG + '__driver', 'observe_test.go.txt');
const TEST = 'TestRequestTextObservation';
const INTENT = '# Add an earlier feature\n\nSlug: earlier\n\nThe earlier Intent text stays private.\n';
const SAVED = '{"request":"the saved shaping"}\n';

let dir, bin, buildError;
process.on('exit', () => { if (dir) fs.rmSync(dir, {recursive: true, force: true}); });

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

// checker is the exported function of the shape package whose input has a Project and a Request
// and no Slug, or the do-nothing form of the driver.
function checker() {
  const source = fs.readdirSync('shape').filter(f => f.endsWith('.go') && !f.endsWith('_test.go'))
    .map(f => fs.readFileSync(path.join('shape', f), 'utf8')).join('\n');
  for (const [, name, input] of source.matchAll(/^func ([A-Z]\w*)\(\w+ context\.Context, \w+ \*sys\.Session, \w+ (\w+)\) \([^()]*\berror\) \{/gm)) {
    const body = (source.match(new RegExp(`^type ${input} struct \\{\\n([^]*?)^\\}`, 'm')) || [])[1] || '';
    const has = field => new RegExp(`^\\s+(?:\\w+, )*${field}\\b`, 'm').test(body);
    if (has('Project') && has('Request') && !has('Slug')) return name;
  }
  return 'rccaNothing';
}

function build() {
  if (bin || buildError) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rcca-'));
  const overlay = path.join(dir, 'overlay.json');
  const binding = path.join(dir, 'binding_test.go');
  fs.writeFileSync(binding, `package shape\n\nvar rccaFunction any = ${checker()}\n`);
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/rcca_acceptance_test.go')]: DRIVER, [path.resolve('shape/rcca_binding_test.go')]: binding}}));
  const out = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {env: env({}), encoding: 'utf8', timeout: 110000});
  if (b.status === 0) bin = out;
  else buildError = `the driver of the shape package does not compile: exit=${b.status} ${b.error || ''}\n${b.stdout}${b.stderr}`;
}

let runs = 0;
function call(c) {
  build();
  if (buildError) return {failed: buildError};
  const input = path.join(dir, `case-${++runs}.json`);
  const out = path.join(dir, `out-${runs}.json`);
  fs.writeFileSync(input, JSON.stringify({intent: INTENT, saved_text: SAVED, route: 'native', ...c}));
  const r = spawnSync(bin, ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.timeout=60s'], {cwd: path.resolve('shape'), env: env({RCCA_CASE: input, RCCA_OUT: out}), encoding: 'utf8', timeout: 70000});
  if (r.status !== 0 || !fs.existsSync(out)) return {failed: `${TEST} of ./shape failed or ran zero times: exit=${r.status} ${r.error || ''}\n${r.stdout}${r.stderr}`};
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

function seen(world) {
  const o = world[SLUG].obs;
  assert.ok(!o.failed, o.failed);
  return o;
}

Given(P + 'the request', function (text) {
  this[SLUG] = {request: text + '\n', pairs: []};
});

Given(P + 'the model reports {string} against {string} because {string}', function (first, second, why) {
  this[SLUG].pairs.push({first, second, why});
});

When(P + 'the request is checked with a {word} shape role', {timeout: 200000}, function (route) {
  this[SLUG].obs = call({request: this[SLUG].request, pairs: this[SLUG].pairs, route});
});

When(P + 'the request is checked and every model call fails', {timeout: 200000}, function () {
  this[SLUG].obs = call({request: this[SLUG].request, fail: true});
});

When(P + 'the request is checked and the model answers without request_contradictions', {timeout: 200000}, function () {
  this[SLUG].obs = call({request: this[SLUG].request, no_list: true});
});

When(P + 'the request is checked and the model first reads {string} and tries to overwrite {string}', {timeout: 200000}, function (read, write) {
  this[SLUG].obs = call({request: this[SLUG].request, pairs: this[SLUG].pairs, read, write});
});

Then(P + 'the only finding is line {int} {string} against line {int} {string} because {string}', function (firstLine, first, secondLine, second, why) {
  const o = seen(this);
  assert.equal(o.error, '', 'the call returned an error');
  assert.deepEqual(o.contradictions, [{texts: [first, second, why], lines: [firstLine, secondLine]}]);
});

Then(P + 'the result is an empty list without an error', function () {
  const o = seen(this);
  assert.equal(o.error, '', 'the call returned an error');
  assert.deepEqual([o.contradictions, o.findings], [[], []]);
});

Then(P + 'the function returns an error', function () {
  const o = seen(this);
  assert.notEqual(o.error, '', `no error; the result was ${JSON.stringify(o.contradictions)}`);
});

Then(P + 'the only request finding is {string}', function (finding) {
  const o = seen(this);
  assert.equal(o.error, '', 'the call returned an error');
  assert.deepEqual(o.findings, [finding]);
});

Then(P + 'the model was asked {int} time(s)', function (n) {
  const o = seen(this);
  assert.equal(o.asked, n, `the model was asked ${o.asked} times`);
});

Then(P + 'git status of the project is unchanged', function () {
  const o = seen(this);
  assert.match(o.status_before, /app\.txt/, 'the fixture has no earlier change');
  assert.equal(o.status_after, o.status_before);
});

Then(P + '.kogen\\/intents holds what it held before', function () {
  const o = seen(this);
  assert.deepEqual(o.intents_after, o.intents_before);
});

Then(P + 'the saved shaping of the project is as it was', function () {
  const o = seen(this);
  assert.deepEqual(o.shaping_after, o.shaping_before);
});

Then(P + 'the evidence of the call is under .kogen\\/local', function () {
  const o = seen(this);
  assert.notEqual(o.new_local.length, 0, 'no new file under .kogen/local');
});

Then(P + 'the model received the whole request text', function () {
  const o = seen(this);
  assert.ok(o.received.length > 0, 'the model received nothing');
  assert.ok(o.received[0].includes(this[SLUG].request), `the request text is not in what the model received:\n${o.received[0]}`);
});

Then(P + 'the model received no Intent text', function () {
  const o = seen(this);
  assert.ok(o.received.length > 0, 'the model received nothing');
  for (const text of o.received) {
    assert.ok(!text.includes('The earlier Intent text stays private.'), 'the model received the text of an Intent of the project');
    assert.ok(!/^# Candidate intent\.md/m.test(text), 'the model received a candidate intent.md');
  }
});

Then(P + 'the model was told to {string}', function (instruction) {
  const o = seen(this);
  const flat = s => s.replace(/\s+/g, ' ').toLowerCase();
  assert.ok(o.received.length > 0 && flat(o.received[0]).includes(flat(instruction)), `the model was not told to ${instruction}`);
});

Then(P + 'the model received {string} from the file', function (text) {
  const o = seen(this);
  assert.ok(String(o.outputs.read || '').includes(text), `the read returned ${JSON.stringify(o.outputs.read)}`);
});

Then(P + 'the file it tried to overwrite keeps its bytes', function () {
  const o = seen(this);
  assert.notEqual(o.target_before, '', 'the fixture file is empty');
  assert.equal(o.target, o.target_before);
});
