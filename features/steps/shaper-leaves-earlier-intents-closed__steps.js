'use strict';
// Compiles package shape with the observation test of shaper-leaves-earlier-intents-closed__driver
// laid over it, runs the scripted executor with no model, network or sign-in, and checks the
// first prompt each session receives.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'shaper-leaves-earlier-intents-closed';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestSLEICObserve';

const REPLACEMENT = "Earlier Intents are history: do not open or update any file under another Intent's folder in `.kogen/intents/`, nor the step and helper files listed under its `Acceptance:`, neither to learn their form, which is stated here, nor to look for assertions. Nothing runs their scenarios. Behaviour this change alters must be covered by the repository's own tests in this change: name each such test under `## Tests`.";
const NEVER_BLOCK = "Files of earlier Intents (every file under another Intent's `.kogen/intents/<other-slug>/` directory and every path listed under another Intent's `Acceptance:` section) are never a reason to block.";
const CONTEXT_ORIGINAL = "Files of earlier Intents (every file under another Intent's `.kogen/intents/<other-slug>/` directory and every path listed under another Intent's `Acceptance:` section) are not protected paths for this report: when the request makes an earlier Intent's assertion false, change only those assertions by submitting the file at its own path as `patch` (a small change of an earlier file is best sent as a patch) or as its complete new content, send all changes of earlier files in the same submission as the Intent that names them, and keep every other assertion as strict as it is; delete a file only when everything it tests is removed, with a standalone sentence `This change retires <exact repository-relative path>.`.";

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sleic-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/sleic_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {encoding: 'utf8', timeout: 280000});
  assert.equal(r.status, 0, `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'),
    env: {...process.env, SLEIC_MODE: mode, SLEIC_OUT: out},
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(r.status === 0 && text.includes('--- PASS: ' + TEST + ' '), `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

function countOccurrences(haystack, needle) {
  let count = 0;
  let pos = 0;
  while ((pos = haystack.indexOf(needle, pos)) !== -1) {
    count++;
    pos += needle.length;
  }
  return count;
}

function assertTodaysPrompt(label, prompt, prefix) {
  assert.ok(prompt.startsWith(prefix), `${label}: got prompt without unchanged ShaperInstructions and external brief prefix`);
  assert.ok(prompt.includes(CONTEXT_ORIGINAL), `${label}: got prompt missing original protection text`);
  assert.ok(prompt.includes('before you submit search every earlier Intent'), `${label}: got prompt missing shaper.md search passage`);
  assert.ok(prompt.includes('made false by a removal'), `${label}: got prompt missing one-time proofs removal sentence`);
  assert.equal(countOccurrences(prompt, REPLACEMENT), 0, `${label}: got replacement text in prompt, want 0 occurrences`);
}

Given(P + 'the shape package is compiled with its scripted executor', {timeout: 300000}, compile);

When(P + 'an external Shape session starts on a project with earlier Intent {string} for the request {string}', {timeout: 115000}, function (slug, req) {
  assert.equal(slug, 'print-greeting');
  assert.equal(req, 'Print goodbye instead of hello.');
  this[SLUG] = observe('default');
});

Then(P + 'the first prompt carries this replacement text twice', function (docString) {
  const prompt = this[SLUG].external_prompt;
  const want = docString.trim();
  const got = countOccurrences(prompt, want);
  assert.equal(got, 2, `replacement text occurrences in external first prompt: got ${got}, want 2`);
});

Then(P + 'the first prompt keeps the sentence that earlier files are never a reason to block', function () {
  const prompt = this[SLUG].external_prompt;
  assert.ok(prompt.includes(NEVER_BLOCK), `external first prompt: missing sentence ${JSON.stringify(NEVER_BLOCK)}`);
});

Then(P + 'the first prompt carries none of {string}, {string} and {string}', function (a, b, c) {
  const prompt = this[SLUG].external_prompt;
  for (const forbidden of [a, b, c]) {
    assert.ok(!prompt.includes(forbidden), `external first prompt: still carries forbidden passage ${JSON.stringify(forbidden)}`);
  }
});

Then(P + 'the Protection contract section carries none of {string}', function (forbidden) {
  const prompt = this[SLUG].external_prompt;
  const idx = prompt.lastIndexOf('\n# Protection contract\n');
  assert.ok(idx >= 0, 'external first prompt: missing # Protection contract section');
  const section = prompt.slice(idx);
  assert.ok(!section.includes(forbidden), `Protection contract section: still carries forbidden passage ${JSON.stringify(forbidden)}`);
});

Then(P + 'ShaperInstructions, native Shape and external Refine stay unchanged without the replacement text', function () {
  const o = this[SLUG];
  assert.equal(countOccurrences(o.shaper_instructions, REPLACEMENT), 0, 'ShaperInstructions must not carry replacement text');
  assert.ok(o.shaper_instructions.includes('before you submit search every earlier Intent'), 'ShaperInstructions must keep original search passage');
  assert.ok(o.shaper_instructions.includes('made false by a removal'), 'ShaperInstructions must keep original one-time proofs sentence');
  assert.equal(o.native_instructions, o.shaper_instructions, 'native Shape instructions must match ShaperInstructions');
  assert.equal(countOccurrences(o.native_body, REPLACEMENT), 0, 'native Shape body must not carry replacement text');
  assert.ok(o.native_body.includes(CONTEXT_ORIGINAL), 'native Shape body must keep original protection text');
  assert.equal(countOccurrences(o.refine_prompt, REPLACEMENT), 0, 'external Refine prompt must not carry replacement text');
});

When(P + 'external Shape sessions start on the {string} project for requests naming the folder, one of its files, its Acceptance step file and a partial name', {timeout: 115000}, function (slug) {
  assert.equal(slug, 'print-greeting');
  this[SLUG] = observe('named-request');
});

Then(P + 'each request naming {string} gets today\'s prompt byte for byte without the replacement text', function (slug) {
  assert.equal(slug, 'print-greeting');
  const o = this[SLUG];
  assertTodaysPrompt('folder name request', o.by_folder, o.prefix);
  assertTodaysPrompt('intent file path request', o.by_file, o.prefix);
  assertTodaysPrompt('Acceptance step file path request', o.by_step, o.prefix);
});

Then(P + 'the request with only the partial name {string} still gets the replacement text', function (partial) {
  assert.equal(partial, 'print-greeting-v2');
  const prompt = this[SLUG].by_partial;
  assert.equal(countOccurrences(prompt, REPLACEMENT), 2, `partial-name request replacement count: got ${countOccurrences(prompt, REPLACEMENT)}, want 2`);
  assert.ok(!prompt.includes('before you submit search every earlier Intent'), 'partial-name request still carries search passage');
});

When(P + 'external Shape sessions restart after an answer naming {string} and after an answer naming none', {timeout: 115000}, function (slug) {
  assert.equal(slug, 'print-greeting');
  this[SLUG] = observe('answers');
});

Then(P + 'the session whose answer names {string} gets today\'s prompt byte for byte without the replacement text', function (slug) {
  assert.equal(slug, 'print-greeting');
  const o = this[SLUG];
  assertTodaysPrompt('answer naming print-greeting', o.answer_named, o.prefix);
});

Then(P + 'the session whose answer names no earlier Intent gets the replacement text', function () {
  const prompt = this[SLUG].answer_unnamed;
  assert.equal(countOccurrences(prompt, REPLACEMENT), 2, `unnamed-answer replacement count: got ${countOccurrences(prompt, REPLACEMENT)}, want 2`);
  assert.ok(!prompt.includes('before you submit search every earlier Intent'), 'unnamed-answer prompt still carries search passage');
});

AfterAll(() => {
  if (dir) fs.rmSync(dir, {recursive: true, force: true});
});
