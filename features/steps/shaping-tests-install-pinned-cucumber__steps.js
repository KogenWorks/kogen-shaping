'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawn, spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const slug = 'shaping-tests-install-pinned-cucumber';
const prefix = slug + ': ';
const entry = '@cucumber/cucumber/bin/cucumber.js';
const probeTest = 'TestShapingTestsInstallPinnedCucumberProbe';
const built = {};
const temporary = [];

process.on('exit', () => {
  for (const dir of temporary) fs.rmSync(dir, {recursive: true, force: true});
});

function temp(name) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), name + '-'));
  temporary.push(dir);
  return fs.realpathSync(dir);
}

function build(pkg) {
  if (built[pkg]) return built[pkg];
  const dir = temp('install-pinned-cucumber-build');
  const probe = path.join(dir, 'probe_test.go');
  const source = fs.readFileSync('features/steps/' + slug + '__driver/probe_test.go', 'utf8');
  fs.writeFileSync(probe, source.replace('//go:build ignore\n\n', '').replace('package probe', 'package ' + pkg));
  const empty = path.join(dir, 'empty_test.go');
  fs.writeFileSync(empty, 'package ' + pkg + '\n');
  const replace = {[path.resolve(pkg, 'zz_cucumber_probe_test.go')]: probe};
  for (const name of fs.readdirSync(pkg)) {
    if (name.endsWith('_test.go') && name !== 'main_test.go') replace[path.resolve(pkg, name)] = empty;
  }
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: replace}));
  const bin = path.join(dir, pkg + '.test');
  const args = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './' + pkg];
  const env = {...process.env};
  for (const key of Object.keys(env)) if (key.startsWith('KOGEN_ACCEPTANCE_')) delete env[key];
  const r = spawnSync('go', args, {encoding: 'utf8', env, timeout: 100000});
  assert.equal(r.status, 0, 'go ' + args.join(' ') + ' for the ' + pkg + ' test setup: ' + (r.error || '') + '\n' + r.stdout + r.stderr);
  return built[pkg] = bin;
}

function fakeRoot(world, mode, sleep) {
  const root = temp('install-pinned-cucumber-root');
  fs.mkdirSync(path.join(root, 'shape'));
  fs.mkdirSync(path.join(root, 'contract'));
  fs.mkdirSync(path.join(root, 'testdata/tools/cucumber'), {recursive: true});
  const bin = path.join(root, 'fakebin');
  fs.mkdirSync(bin);
  const log = path.join(root, 'npm.log');
  const script = [
    '#!/bin/sh',
    'printf \'%s|%s\\n\' "$(pwd -P)" "$*" >> "$FAKE_NPM_LOG"',
    'case "$FAKE_NPM_MODE" in',
    '  fail) echo "fake npm: registry unreachable" >&2; exit 1;;',
    '  nothing) exit 0;;',
    'esac',
    'sleep "$FAKE_NPM_SLEEP"',
    'mkdir -p "$3/node_modules/@cucumber/cucumber/bin"',
    ': > "$3/node_modules/@cucumber/cucumber/bin/cucumber.js"',
    ''
  ].join('\n');
  fs.writeFileSync(path.join(bin, 'npm'), script, {mode: 0o755});
  world.root = root;
  world.fake = {bin, log, mode, sleep: String(sleep)};
  world.results = [];
}

function plant(file) {
  fs.mkdirSync(path.dirname(file), {recursive: true});
  fs.writeFileSync(file, '');
}

function run(world, pkg) {
  assert.ok(['shape', 'contract'].includes(pkg), 'the package must be shape or contract, got ' + pkg);
  const bin = build(pkg);
  const out = path.join(world.root, 'probe-' + pkg + '-' + world.results.length + '.json');
  const env = {...process.env};
  for (const key of Object.keys(env)) if (key.startsWith('KOGEN_ACCEPTANCE_') || key === 'KOGEN_CUCUMBER' || key === 'KOGEN_QUINT') delete env[key];
  if (world.cucumberEnv) env.KOGEN_CUCUMBER = world.cucumberEnv;
  Object.assign(env, {
    PATH: world.fake.bin + path.delimiter + process.env.PATH,
    FAKE_NPM_LOG: world.fake.log,
    FAKE_NPM_MODE: world.fake.mode,
    FAKE_NPM_SLEEP: world.fake.sleep,
    CUCUMBER_PROBE_OUT: out
  });
  return new Promise(resolve => {
    const child = spawn(bin, ['-test.run=^' + probeTest + '$', '-test.count=1'], {cwd: path.join(world.root, pkg), env});
    let output = '';
    child.stdout.on('data', d => output += d);
    child.stderr.on('data', d => output += d);
    const timer = setTimeout(() => child.kill('SIGKILL'), 60000);
    child.on('close', code => {
      clearTimeout(timer);
      const report = fs.existsSync(out) ? JSON.parse(fs.readFileSync(out, 'utf8')) : null;
      resolve({pkg, code, output, report});
    });
  });
}

function npmRuns(world) {
  if (!fs.existsSync(world.fake.log)) return [];
  return fs.readFileSync(world.fake.log, 'utf8').split('\n').filter(Boolean);
}

function last(world) {
  assert.ok(world.latest && world.latest.length, 'no test setup has run');
  return world.latest;
}

Given(prefix + 'a fresh repository root whose npm installs Cucumber', function () {
  fakeRoot(this, 'install', 0);
});

Given(prefix + 'a fresh repository root whose npm installs Cucumber slowly', function () {
  fakeRoot(this, 'install', 2);
});

Given(prefix + 'a fresh repository root whose npm fails with {string}', function (message) {
  assert.equal(message, 'registry unreachable');
  fakeRoot(this, 'fail', 0);
});

Given(prefix + 'a fresh repository root whose npm succeeds without installing anything', function () {
  fakeRoot(this, 'nothing', 0);
});

Given(prefix + 'the repository root already holds the Cucumber entrypoint as a regular file', function () {
  plant(path.join(this.root, 'testdata/tools/cucumber/node_modules', entry));
});

Given(prefix + 'the repository root holds a node_modules directory without the Cucumber entrypoint', function () {
  plant(path.join(this.root, 'testdata/tools/cucumber/node_modules/.package-lock.json'));
});

Given(prefix + 'the repository root holds the Quint entrypoint', function () {
  plant(path.join(this.root, 'testdata/tools/quint/node_modules/@informalsystems/quint/dist/src/cli.js'));
});

Given(prefix + 'KOGEN_CUCUMBER names a directory holding the regular file {string}', function (file) {
  assert.equal(file, entry);
  const dir = temp('install-pinned-cucumber-given');
  plant(path.join(dir, file));
  this.cucumberEnv = dir;
});

When(prefix + 'the {word} test setup runs', async function (pkg) {
  this.latest = [await run(this, pkg)];
  this.results.push(...this.latest);
});

When(prefix + 'the {word} test setup runs again', async function (pkg) {
  this.latest = [await run(this, pkg)];
  this.results.push(...this.latest);
});

When(prefix + 'the shape and contract test setups run at the same time', async function () {
  this.latest = await Promise.all([run(this, 'shape'), run(this, 'contract')]);
  this.results.push(...this.latest);
});

Then(prefix + 'the setup succeeds', function () {
  for (const r of last(this)) {
    assert.equal(r.code, 0, r.pkg + ' test setup should succeed, exit ' + r.code + ':\n' + r.output);
    assert.ok(r.report, r.pkg + ' test setup ran no test after setup:\n' + r.output);
  }
});

Then(prefix + 'KOGEN_CUCUMBER is that directory', function () {
  for (const r of last(this)) {
    assert.ok(r.report, r.pkg + ' reported no KOGEN_CUCUMBER:\n' + r.output);
    assert.equal(r.report.cucumber, this.cucumberEnv, r.pkg + ' KOGEN_CUCUMBER');
  }
});

Then(prefix + 'KOGEN_CUCUMBER is the installed node_modules directory of the repository root', function () {
  const expected = path.join(this.root, 'testdata/tools/cucumber/node_modules');
  for (const r of last(this)) {
    assert.ok(r.report, r.pkg + ' reported no KOGEN_CUCUMBER:\n' + r.output);
    assert.equal(r.report.cucumber, expected, r.pkg + ' KOGEN_CUCUMBER');
  }
  assert.ok(fs.statSync(path.join(expected, entry)).isFile(), 'the entrypoint is a regular file under ' + expected);
});

Then(prefix + 'KOGEN_QUINT is the installed Quint entrypoint of the repository root', function () {
  const expected = path.join(this.root, 'testdata/tools/quint/node_modules/@informalsystems/quint/dist/src/cli.js');
  for (const r of last(this)) {
    assert.ok(r.report, r.pkg + ' reported no KOGEN_QUINT:\n' + r.output);
    assert.equal(r.report.quint, expected, r.pkg + ' KOGEN_QUINT');
  }
});

Then(prefix + 'npm was never run', function () {
  assert.deepEqual(npmRuns(this), [], 'npm invocations (cwd|arguments)');
});

Then(prefix + 'npm ran exactly once, from the repository root, as {string}', function (args) {
  assert.deepEqual(npmRuns(this), [this.root + '|' + args.replace(/^npm /, '')], 'npm invocations (cwd|arguments)');
});

Then(prefix + 'the setup fails', function () {
  for (const r of last(this)) {
    assert.notEqual(r.code, 0, r.pkg + ' test setup should fail, but exited 0:\n' + r.output);
    assert.equal(r.report, null, r.pkg + ' ran tests after a failed setup');
  }
});

Then(prefix + 'the setup error names {string}', function (text) {
  for (const r of last(this)) assert.ok(r.output.includes(text), r.pkg + ' setup error should name ' + JSON.stringify(text) + ':\n' + r.output);
});

Then(prefix + 'the setup error names the npm failure', function () {
  for (const r of last(this)) assert.match(r.output, /registry unreachable|exit status 1/, r.pkg + ' setup error should name the npm failure:\n' + r.output);
});

function tracked(args) {
  const r = spawnSync('git', args, {encoding: 'utf8'});
  assert.equal(r.status, 0, 'git ' + args.join(' ') + ': ' + r.stderr);
  return r.stdout;
}

Then(prefix + 'both test main files import one internal package of the module and neither runs npm', function () {
  const internal = /"github\.com\/KogenAI\/kogen-shaping\/internal\/[^"]+"/;
  const imports = ['shape', 'contract'].map(pkg => {
    const text = fs.readFileSync(pkg + '/main_test.go', 'utf8');
    assert.ok(!/"npm"/.test(text), pkg + '/main_test.go must not run npm itself');
    const match = text.match(internal);
    assert.ok(match, pkg + '/main_test.go imports no internal package of the module');
    return match[0];
  });
  assert.equal(imports[0], imports[1], 'both main_test.go files call the same internal helper package');
});

Then(prefix + 'go.mod, go.sum and the project configuration are unchanged and no production Go file changed', function () {
  assert.equal(tracked(['diff', 'HEAD', '--name-only', '--', 'go.mod', 'go.sum', '.kogen/project.yaml']), '', 'go.mod, go.sum and .kogen/project.yaml differ from HEAD');
  const changed = tracked(['status', '--porcelain', '--untracked-files=all']).split('\n').filter(Boolean).map(l => l.slice(3));
  const production = changed.filter(f => f.endsWith('.go') && !f.endsWith('_test.go') && !f.startsWith('internal/') && !f.startsWith('features/'));
  assert.deepEqual(production, [], 'production Go files changed');
});
