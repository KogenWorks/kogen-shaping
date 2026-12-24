'use strict';
// Compiles package shape with the observation test of shape-removes-its-leftover-files__driver
// laid over it, runs one scripted shaping per case and asserts what it left behind.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const SLUG = 'shape-removes-its-leftover-files';
const P = SLUG + ': ';
const DRIVER = path.resolve('features/steps/' + SLUG + '__driver/observe_test.go.txt');
const TEST = 'TestSRILObserve';

let built = null;

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  }
  return {...out, ...extra};
}

function compile() {
  if (built) return;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sril-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/sril_observe_test.go')]: DRIVER}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-trimpath', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const r = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 110000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(r.status, 0, `building ${TEST} in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want 0\n${r.stdout}${r.stderr}`);
  built = {dir, bin};
}

function observe(world, name) {
  const {dir, bin} = built;
  const out = path.join(dir, name + '.json');
  fs.rmSync(out, {force: true});
  const r = spawnSync(bin, ['-test.run=^' + TEST + '$', '-test.v', '-test.count=1', '-test.timeout=80s'], {
    cwd: path.resolve('shape'),
    env: env({SRIL_CASE: name, SRIL_OUT: out}),
    encoding: 'utf8',
    timeout: 90000,
    maxBuffer: 32 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  assert.ok(
    r.status === 0 && text.includes('--- PASS: ' + TEST + ' ') && fs.existsSync(out),
    `${TEST} (${name}) in ./shape: got exit ${r.status} (${r.error || 'no spawn error'}), want a passing run\n${text}`,
  );
  const o = JSON.parse(fs.readFileSync(out, 'utf8'));
  assert.equal(o.made, true, `${TEST} (${name}): the scripted round made no repository; error=${o.error}`);
  world[SLUG] = o;
}

const summary = o => `\nexit=${o.exit} error=${o.error}\npublished=${JSON.stringify(o.published)} removed=${JSON.stringify(o.removed)}`;

// The entries of want that got lacks or holds differently.
const differing = (want, got) => Object.keys(want).filter(k => got[k] !== want[k]);

Given(P + 'the shape package is compiled with its scripted shaper', {timeout: 115000}, compile);

const cases = {
  'a round runs git init in a new folder at the checkout root and leaves it empty': 'root',
  'a round makes a repository two folders down holding a committed file and a read-only file': 'deep',
  'a round makes a new repository beside a repository that was there before': 'older-repository',
  'a round runs git init in an older folder holding an untracked file': 'notes',
  'a round runs git init in an older folder holding only an ignored file': 'cache',
  'a round runs git init in an older empty folder': 'spare',
  'the new repository of a round holds a symlink to a folder outside the checkout': 'symlink',
  'the new repository of a round holds a file in a folder without write permission': 'locked',
};
for (const [sentence, name] of Object.entries(cases)) {
  When(P + sentence, {timeout: 100000}, function () {
    observe(this, name);
  });
}

Then(P + 'the package is published', function () {
  const o = this[SLUG];
  assert.equal(o.exit, 0, 'exit: got nonzero, want 0' + summary(o));
  for (const p of ['.kogen/intents/is-even/intent.md', '.kogen/intents/is-even/acceptance.feature', 'features/steps/is-even__steps.js']) {
    assert.ok((o.published || []).includes(p), `published: got no ${p}, want it` + summary(o));
  }
});

Then(P + '{string} is gone', function (name) {
  const o = this[SLUG];
  assert.equal(o.present[name], false, `${name}: got present=${o.present[name]}, want it gone` + summary(o));
});

Then(P + 'the removal event names {string}', function (name) {
  const o = this[SLUG];
  const named = (o.removed || []).map(p => p.replace(/\/$/, ''));
  assert.ok(named.includes(name), `removal event paths: got ${JSON.stringify(o.removed)}, want ${name} among them` + summary(o));
});

Then(P + '{string} is still there with the same files', function (name) {
  const o = this[SLUG];
  const before = o.before[name];
  const after = o.after[name];
  assert.ok(before && after, `${name}: got missing, want it there` + summary(o));
  assert.deepEqual([...differing(before, after), ...differing(after, before)], [], `${name}: got changed entries, want none` + summary(o));
});

Then(P + 'the folder {string} is still there with everything it held', function (name) {
  const o = this[SLUG];
  const before = o.before[name];
  const after = o.after[name];
  assert.ok(before && after, `folder ${name}: got missing, want it there` + summary(o));
  assert.deepEqual(differing(before, after), [], `folder ${name}: got lost or changed entries, want none` + summary(o));
});

Then(P + 'the folder outside the checkout is unchanged', function () {
  const o = this[SLUG];
  const before = o.before.outside;
  const after = o.after.outside;
  assert.ok(before && after, 'outside folder: got missing, want it there' + summary(o));
  assert.deepEqual(after, before, 'outside folder: got changed, want unchanged' + summary(o));
});

Then(P + 'the round stops with {string}', function (reason) {
  const o = this[SLUG];
  assert.notEqual(o.exit, 0, 'exit: got 0, want nonzero' + summary(o));
  assert.equal(o.reason, reason, `stop reason: got ${o.reason}, want ${reason}` + summary(o));
});

Then(P + 'the stop names {string} and shows {string}', function (name, error) {
  const o = this[SLUG];
  assert.ok((o.error || '').includes(name), `stop: got no ${name}, want it` + summary(o));
  assert.ok((o.error || '').includes(error), `stop: got no ${JSON.stringify(error)}, want it` + summary(o));
});

Then(P + 'nothing is published', function () {
  const o = this[SLUG];
  assert.deepEqual(o.published || [], [], 'published: got paths, want none' + summary(o));
});
