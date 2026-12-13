'use strict';
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawn} = require('node:child_process');
const assert = require('node:assert/strict');
const {Given, When, Then, After} = require('@cucumber/cucumber');

const PREFIX = 'locate-intentscore-model-stubs-on-path: ';
const REPO = path.resolve(__dirname, '../..');
const SUBTESTS = ['coverage', 'out_of_scope', 'model_failure', 'model_success'];

function findExecutable(name) {
  for (const dir of (process.env.PATH || '').split(path.delimiter).filter(Boolean)) {
    const candidate = path.join(dir, name);
    try {
      fs.accessSync(candidate, fs.constants.X_OK);
      if (fs.statSync(candidate).isFile()) return candidate;
    } catch (error) {
      continue;
    }
  }
  assert.fail(`${PREFIX}no ${name} executable on the acceptance PATH`);
}

function execute(command, args, options) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, options);
    let output = '';
    child.stdout.on('data', chunk => { output += chunk; });
    child.stderr.on('data', chunk => { output += chunk; });
    child.on('error', reject);
    child.on('close', code => resolve({code, output}));
  });
}

async function scratch(world) {
  if (!world.scratch) {
    const dir = await fs.promises.mkdtemp(path.join(os.tmpdir(), 'intentscore-stubs-'));
    world.scratch = {dir, bin: path.join(dir, 'bin'), marks: path.join(dir, 'marks')};
    await fs.promises.mkdir(world.scratch.bin);
    await fs.promises.mkdir(world.scratch.marks);
  }
  return world.scratch;
}

Given(PREFIX + 'a PATH directory with a {string} stub that exits {int}', {timeout: -1}, async function (name, code) {
  const s = await scratch(this);
  const file = path.join(s.bin, name);
  await fs.promises.writeFile(file, `#!/bin/sh\necho ran >> '${path.join(s.marks, name)}'\nexit ${code}\n`);
  await fs.promises.chmod(file, 0o755);
});

When(PREFIX + 'TestCoverageAndModel runs with that directory as its only PATH', {timeout: -1}, async function () {
  const s = await scratch(this);
  const go = findExecutable('go');
  const args = ['test', '-count=1', '-v', '-run', '^TestCoverageAndModel$', './intentscore'];
  this.run = await execute(go, args, {cwd: REPO, env: {...process.env, PATH: s.bin, GOTOOLCHAIN: 'local', GOPROXY: 'off'}});
  this.detail = `go ${args.join(' ')} exited ${this.run.code} and printed: ${this.run.output.slice(0, 2000)}`;
});

After({timeout: -1}, async function () {
  if (this.scratch) await fs.promises.rm(this.scratch.dir, {recursive: true, force: true});
});

Then(PREFIX + 'the test passed with its four subtests passing', function () {
  assert.strictEqual(this.run.code, 0, this.detail);
  for (const name of SUBTESTS) {
    assert.ok(this.run.output.includes(`--- PASS: TestCoverageAndModel/${name} `), `${PREFIX}subtest ${name} did not pass; ${this.detail}`);
  }
});

Then(PREFIX + 'the {string} stub was executed', function (name) {
  const s = this.scratch;
  assert.ok(fs.existsSync(path.join(s.marks, name)), `${PREFIX}the ${name} stub on PATH never ran; ${this.detail}`);
});

Then(PREFIX + 'the test failed in the subtest {string}', function (name) {
  assert.notStrictEqual(this.run.code, 0, this.detail);
  assert.ok(this.run.output.includes(`--- FAIL: TestCoverageAndModel/${name} `), `${PREFIX}subtest ${name} did not fail; ${this.detail}`);
});

Then(PREFIX + 'the test failed during setup naming the missing {string} executable', function (name) {
  assert.notStrictEqual(this.run.code, 0, this.detail);
  assert.ok(this.run.output.includes('--- FAIL: TestCoverageAndModel '), `${PREFIX}the test did not fail; ${this.detail}`);
  assert.ok(!this.run.output.includes('--- FAIL: TestCoverageAndModel/'), `${PREFIX}a model check subtest failed instead of setup; ${this.detail}`);
  const named = this.run.output.split('\n').some(line => /more_test\.go:\d+:/.test(line) && new RegExp(`\\b${name}\\b`).test(line));
  assert.ok(named, `${PREFIX}no setup failure line names ${name}; ${this.detail}`);
});

Then(PREFIX + 'the test source names no hardcoded bin directory path and no operating system branch', function () {
  const source = fs.readFileSync(path.join(REPO, 'intentscore/more_test.go'), 'utf8');
  assert.ok(!source.includes('/bin/'), `${PREFIX}intentscore/more_test.go still names a /bin path`);
  assert.ok(!/GOOS|runtime\./.test(source), `${PREFIX}intentscore/more_test.go branches on the operating system`);
});
