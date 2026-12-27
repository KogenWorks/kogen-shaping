'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {execFile, spawnSync} = require('node:child_process');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const SLUG = 'shape-carries-comment-permission';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestSCCPObserve';
const COMMENT_RULE =
  'Write no code comments, doc comments or TODOs unless the request asks for them. ' +
  'Only when the request asks to add or update code comments or doc comments ' +
  '(such as `#`, `//`, `///`, `/*`, `@doc` or `@typedoc`), put one standalone line ' +
  '`This change adds comments in <exact repository-relative path>: <reason>.` in `intent.md` ' +
  'for each affected file (copy any such line from the request verbatim); ' +
  'never add one when the request does not ask for comments or docs.';

let dir;
let bin;

function compile() {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sccp-'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/sccp_observe_test.go')]: DRIVER}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {
    encoding: 'utf8',
    timeout: 280000,
  });
  assert.equal(
    r.status,
    0,
    `compiling ${TEST} into ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`,
  );
  bin = out;
}

function observe(mode) {
  const out = path.join(dir, mode + '.json');
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.timeout=100s'], {
    cwd: path.resolve('shape'),
    env: {...process.env, SCCP_MODE: mode, SCCP_OUT: out},
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(
    r.status === 0 && text.includes('--- PASS: ' + TEST + ' '),
    `${TEST} (${mode}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`,
  );
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const summary = (o) =>
  `\nexit=${o.exit} err=${JSON.stringify(o.error)} err_class=${JSON.stringify(o.error_class)} ` +
  `feedback=${JSON.stringify(o.feedback)} card_exit=${o.card_exit} card=${JSON.stringify(o.card)}`;

Given(P + 'the shape package is compiled with its scripted shaper', {timeout: 300000}, compile);

Given(P + 'the repository checkout is ready', function () {
  this[SLUG] = {cwd: process.cwd()};
});

When(P + 'the {string} journey runs', {timeout: 115000}, function (mode) {
  this[SLUG] = observe(mode);
});

Then(P + 'shaping, refine and revise instructions each contain the comment permission rule', function () {
  const o = this[SLUG];
  for (const [name, text] of [
    ['shape', o.shaper_prompt || ''],
    ['refine', o.refine_prompt || ''],
    ['revise', o.revise_prompt || ''],
  ]) {
    const count = text.split(COMMENT_RULE).length - 1;
    assert.equal(count, 1, `${name} instructions: got ${count} copies of comment permission rule, want 1`);
  }
});

Then(P + 'the shaping publishes with exit {int}', function (wantExit) {
  const o = this[SLUG];
  assert.equal(o.exit, wantExit, `exit: got ${o.exit}, want ${wantExit}` + summary(o));
});

Then(P + 'the approval card shows {string} with {string}', function (heading, line) {
  const o = this[SLUG];
  assert.equal(o.card_exit, 5, `card exit: got ${o.card_exit}, want 5` + summary(o));
  const expected = `${heading}\n  - ${line}`;
  assert.ok(
    (o.card || '').includes(expected),
    `approval card missing ${JSON.stringify(expected)}:\n${o.card}`,
  );
});

Then(P + 'the approval card does not contain {string}', function (needle) {
  const o = this[SLUG];
  assert.ok(
    !(o.card || '').includes(needle),
    `approval card must not contain ${JSON.stringify(needle)}:\n${o.card}`,
  );
});

Then(P + 'round 1 feedback contains {string}', function (want) {
  const o = this[SLUG];
  const got = (o.feedback || [])[0] || '';
  assert.ok(
    got.includes(want),
    `round 1 feedback: got ${JSON.stringify(got)}, want ${JSON.stringify(want)} in it` + summary(o),
  );
});

Then(P + 'the request refusal contains {string} and {string}', function (first, second) {
  const o = this[SLUG];
  assert.equal(o.exit, 1, `request refusal exit: got ${o.exit}, want 1` + summary(o));
  assert.equal(o.error_class, 'request/needs_rewrite', `error class: got ${o.error_class}, want request/needs_rewrite` + summary(o));
  const rendered = o.error || '';
  assert.ok(rendered.includes(first), `request refusal missing ${JSON.stringify(first)}: ${JSON.stringify(rendered)}`);
  assert.ok(rendered.includes(second), `request refusal missing ${JSON.stringify(second)}: ${JSON.stringify(rendered)}`);
});

Then(P + 'approval fails with class {string} and message containing {string}', function (wantClass, wantText) {
  const o = this[SLUG];
  assert.equal(o.approve_exit, 1, `approve exit: got ${o.approve_exit}, want 1` + summary(o));
  assert.equal(o.approve_class, wantClass, `approve class: got ${o.approve_class}, want ${wantClass}` + summary(o));
  const rendered = o.approve_error || '';
  assert.ok(rendered.includes(wantText), `approve error missing ${JSON.stringify(wantText)}: ${JSON.stringify(rendered)}`);
});

Then(P + 'the living spec defines {string} in prose and feature files', function (tag) {
  const cwd = (this[SLUG] && this[SLUG].cwd) || process.cwd();
  const prose = fs.readFileSync(path.join(cwd, 'spec/prose/02-shaping.md'), 'utf8');
  const feature = fs.readFileSync(path.join(cwd, 'spec/features/02-shaping.feature'), 'utf8');
  assert.ok(prose.includes(tag), `spec/prose/02-shaping.md missing ${tag}`);
  assert.ok(feature.includes(tag), `spec/features/02-shaping.feature missing ${tag}`);
});

Then(P + 'the living spec script succeeds', {timeout: 115000}, function () {
  const cwd = (this[SLUG] && this[SLUG].cwd) || process.cwd();
  return new Promise((resolve, reject) => {
    execFile(
      '/bin/sh',
      ['spec/check.sh'],
      {cwd, maxBuffer: 10 * 1024 * 1024},
      (err, stdout, stderr) => {
        if (!err) {
          resolve();
          return;
        }
        const code = typeof err.code === 'number' ? err.code : String(err.code);
        reject(new Error(`sh spec/check.sh failed (exit ${code})\nstdout:\n${stdout}\nstderr:\n${stderr}`));
      },
    );
  });
});

AfterAll(function () {
  if (dir) {
    fs.rmSync(dir, {recursive: true, force: true});
    dir = null;
    bin = null;
  }
});
