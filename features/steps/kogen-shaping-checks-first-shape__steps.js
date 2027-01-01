'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {After, Given, When, Then} = require('@cucumber/cucumber');

const WORLD_KEY = 'kogenShapingChecksFirstShape';
const SLUG = 'checks-first-sample';

let cachedBinary = null;

function ensureBinary() {
  if (cachedBinary !== null) return cachedBinary;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kscfs-bin-'));
  const binary = path.join(dir, 'kogen-shape');
  const build = spawnSync('go', ['build', '-o', binary, './cmd/kogen-shape'], {encoding: 'utf8', timeout: 120000});
  assert.equal(build.status, 0, `go build failed: ${build.stdout}\n${build.stderr}`);
  cachedBinary = {dir, binary};
  return cachedBinary;
}

process.on('exit', () => {
  if (cachedBinary !== null) {
    fs.rmSync(cachedBinary.dir, {recursive: true, force: true});
  }
});

function git(dir, args) {
  const env = {
    ...process.env,
    GIT_CONFIG_GLOBAL: '/dev/null',
    GIT_CONFIG_NOSYSTEM: '1',
    GIT_AUTHOR_NAME: 'test',
    GIT_AUTHOR_EMAIL: 'test@example.invalid',
    GIT_COMMITTER_NAME: 'test',
    GIT_COMMITTER_EMAIL: 'test@example.invalid',
  };
  const r = spawnSync('git', ['-C', dir, ...args], {env, encoding: 'utf8'});
  assert.equal(r.status, 0, `git ${args.join(' ')} failed: ${r.stdout}\n${r.stderr}`);
}

function runShape(state, requestText) {
  const {binary} = ensureBinary();
  const reqPath = path.join(state.dir, 'request.md');
  fs.writeFileSync(reqPath, requestText, 'utf8');
  const r = spawnSync(binary, ['--project', state.root, '--slug', SLUG, '--request', reqPath], {
    encoding: 'utf8',
    timeout: 60000,
    env: {...process.env},
  });
  state.status = r.status;
  state.stdout = r.stdout || '';
  state.stderr = r.stderr || '';
  state.parsed = JSON.parse(state.stdout.trim());
}

After(function () {
  const state = this[WORLD_KEY];
  if (state && typeof state === 'object' && typeof state.dir === 'string') {
    fs.rmSync(state.dir, {recursive: true, force: true});
  }
});

Given('a kogen-shaping-checks-first-shape project checkout', function () {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kscfs-'));
  const root = path.join(dir, 'repo');
  fs.mkdirSync(path.join(root, '.kogen'), {recursive: true});
  fs.writeFileSync(
    path.join(root, '.kogen', 'project.yaml'),
    'version: 1\ncommands:\n  checks: [{name: unit, run: "true"}]\n  acceptance: {run: "true", steps_dir: features/steps}\n',
    'utf8'
  );
  git(root, ['init', '-q']);
  git(root, ['add', '-A']);
  git(root, ['commit', '-qm', 'init']);
  this[WORLD_KEY] = {dir, root, status: null, stdout: '', stderr: '', parsed: null};
});

When('I run kogen-shape with a shaped request containing checkable acceptance criteria', function () {
  const request = [
    '# Add an is-even helper',
    '',
    '## Problem',
    '',
    'The helper is missing.',
    '',
    '## Need',
    '',
    'Add the helper.',
    '',
    '## Acceptance',
    '',
    '- `calc.is_even(4)` returns true for four.',
    '',
  ].join('\n');
  runShape(this[WORLD_KEY], request);
});

When('I run kogen-shape with a structured request missing the Acceptance section', function () {
  const request = [
    '# Add an export helper',
    '',
    '## Problem',
    '',
    'Export is missing.',
    '',
    '## Need',
    '',
    'Add the export helper.',
    '',
  ].join('\n');
  runShape(this[WORLD_KEY], request);
});

When('I run kogen-shape with a structured request containing uncheckable acceptance criteria', function () {
  const request = [
    '# Make dashboard faster',
    '',
    '## Problem',
    '',
    'The dashboard is slow.',
    '',
    '## Need',
    '',
    'Make the dashboard faster.',
    '',
    '## Acceptance',
    '',
    'It feels fast.',
    '',
  ].join('\n');
  runShape(this[WORLD_KEY], request);
});

Then('kogen-shape exits 0 and writes intent.md', function () {
  const state = this[WORLD_KEY];
  assert.equal(state.status, 0, `got status ${state.status}, stderr: ${state.stderr}, stdout: ${state.stdout}`);
  assert.equal(state.parsed.exit_code, 0);
  const intentPath = path.join(state.root, '.kogen', 'intents', SLUG, 'intent.md');
  assert.equal(fs.existsSync(intentPath), true, `expected ${intentPath} to exist`);
});

Then('the validated checks-first record exists before intent.md and lists the derived checks', function () {
  const state = this[WORLD_KEY];
  const checksPath = path.join(state.root, '.kogen', 'local', 'checks-first', `${SLUG}.json`);
  const intentPath = path.join(state.root, '.kogen', 'intents', SLUG, 'intent.md');
  assert.equal(fs.existsSync(checksPath), true, `expected ${checksPath} to exist`);
  const record = JSON.parse(fs.readFileSync(checksPath, 'utf8'));
  assert.equal(record.phase, 'checks_validated');
  assert.equal(record.slug, SLUG);
  assert.equal(Array.isArray(record.checks), true);
  assert.equal(record.checks.length, 1);
  assert.equal(record.checks[0].kind, 'criterion');
  const checksStat = fs.statSync(checksPath);
  const intentStat = fs.statSync(intentPath);
  assert.ok(checksStat.mtimeMs <= intentStat.mtimeMs, `got checks mtime ${checksStat.mtimeMs} > intent mtime ${intentStat.mtimeMs}`);
});

Then('stderr reports that checks-first validated the acceptance checks', function () {
  const state = this[WORLD_KEY];
  assert.match(state.stderr, /checks-first validated 1 acceptance check\(s\)/);
});

Then('kogen-shape exits 1 with checks_first_invalid and mentions {word}', function (needle) {
  const state = this[WORLD_KEY];
  assert.equal(state.status, 1, `got status ${state.status}, stdout: ${state.stdout}, stderr: ${state.stderr}`);
  assert.equal(state.parsed.exit_code, 1);
  assert.ok(typeof state.parsed.error === 'string' && state.parsed.error.includes('checks_first_invalid'), `got error ${state.parsed.error}`);
  assert.ok(state.parsed.error.includes(needle), `got error ${state.parsed.error}, want ${needle}`);
});

Then('kogen-shape exits 1 with checks_first_invalid and mentions missing Acceptance section', function () {
  const state = this[WORLD_KEY];
  assert.equal(state.status, 1, `got status ${state.status}, stdout: ${state.stdout}, stderr: ${state.stderr}`);
  assert.equal(state.parsed.exit_code, 1);
  assert.ok(typeof state.parsed.error === 'string' && state.parsed.error.includes('checks_first_invalid'), `got error ${state.parsed.error}`);
  assert.ok(state.parsed.error.includes('missing Acceptance section'), `got error ${state.parsed.error}`);
});

Then('no intent.md or checks-first record is written', function () {
  const state = this[WORLD_KEY];
  const intentPath = path.join(state.root, '.kogen', 'intents', SLUG, 'intent.md');
  const checksPath = path.join(state.root, '.kogen', 'local', 'checks-first', `${SLUG}.json`);
  assert.equal(fs.existsSync(intentPath), false, `unexpected ${intentPath}`);
  assert.equal(fs.existsSync(checksPath), false, `unexpected ${checksPath}`);
});
