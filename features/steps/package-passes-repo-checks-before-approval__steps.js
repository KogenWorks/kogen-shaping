'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {When, Then} = require('@cucumber/cucumber');

const P = 'package-passes-repo-checks-before-approval: ';
const HARNESS = path.resolve('features/steps/package-passes-repo-checks-before-approval__driver/harness_test.go.txt');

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

let built;
function build() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ppr-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/ppr_acceptance_test.go')]: HARNESS}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {
    env: env({}),
    encoding: 'utf8',
    timeout: 110000,
  });
  if (b.status !== 0) {
    throw new Error(`go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`);
  }
  built = {dir, bin};
  return built;
}

const ran = {};
function observe(testName) {
  if (ran[testName]) return ran[testName];
  const b = build();
  const out = path.join(b.dir, testName + '.json');
  const args = ['-test.run', '^' + testName + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(b.bin, args, {
    cwd: path.resolve('shape'),
    env: env({PPR_OUT: out}),
    encoding: 'utf8',
    timeout: 100000,
    maxBuffer: 32 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + testName + ' ')) {
    throw new Error(`required test ${testName} did not pass (command: shape.test ${args.join(' ')}, exit=${r.status}, error=${r.error || ''}):\n${text}`);
  }
  ran[testName] = JSON.parse(fs.readFileSync(out, 'utf8'));
  return ran[testName];
}

function shown(o) {
  return JSON.stringify({
    case: o.case,
    exit: o.exit,
    error: o.error,
    published: o.published,
    check_exit_after: o.check_exit_after,
    check_runs: o.check_runs,
    shaper_requests: o.shaper_requests,
  }) + `\nstderr:\n${String(o.stderr).slice(-2000)}`;
}

When(P + 'the sample repo is shaped with a shaper that writes the rejected marker in round 1 and leaves it out in round 2', {timeout: 115000}, function () {
  this.obs = observe('TestPPRRepair');
});

When(P + 'the sample repo is shaped with a shaper that writes the rejected marker in every round', {timeout: 115000}, function () {
  this.obs = observe('TestPPRKeepsFailing');
});

When(P + 'the sample repo whose check fails on the untouched tree is shaped', {timeout: 115000}, function () {
  this.obs = observe('TestPPRPreexisting');
});

When(P + 'the sample repo with a passing check is shaped', {timeout: 115000}, function () {
  this.obs = observe('TestPPRPasses');
});

Then(P + 'Shape ends with a package to approve', function () {
  assert.equal(this.obs.published, true, `expected a package to approve\n${shown(this.obs)}`);
  assert.equal(this.obs.exit, 0, `expected exit 0\n${shown(this.obs)}`);
  assert.equal(this.obs.error, '', `expected no error\n${shown(this.obs)}`);
});

Then(P + 'Shape ends with no package to approve', function () {
  assert.equal(this.obs.published, false, `expected no package to approve\n${shown(this.obs)}`);
  assert.notEqual(this.obs.error, '', `expected an error when rounds run out\n${shown(this.obs)}`);
});

Then(P + 'the repo check passes on the resulting package', function () {
  assert.equal(this.obs.check_exit_after, 0, `expected repo check exit 0 on resulting package, got ${this.obs.check_exit_after}\n${shown(this.obs)}`);
});

Then(P + 'the round record shows the check output was given to the shaper', function () {
  const fb = String((this.obs.feedback && this.obs.feedback.c1) || '');
  assert.ok(fb.includes('repo-check: forbidden marker detected'), `expected round 1 feedback to contain check output, got:\n${fb}\n${shown(this.obs)}`);
});

Then(P + 'Shape output names the failing check and the package file', function () {
  const combined = String(this.obs.error || '') + '\n' + String(this.obs.stderr || '');
  assert.ok(combined.includes('repo-check'), `expected output to name failing check "repo-check"\n${combined}`);
  assert.ok(combined.includes(this.obs.step_file), `expected output to name package file "${this.obs.step_file}"\n${combined}`);
});

Then(P + 'Shape output says the check was failing before the package', function () {
  const stderr = String(this.obs.stderr || '');
  assert.ok(
    stderr.includes('without the shaped files too') && stderr.includes('pre-existing failure'),
    `expected output to say check was failing before the package\n${shown(this.obs)}`
  );
});

Then(P + 'Shape offered the package with no extra round', function () {
  assert.equal(this.obs.shaper_requests, 2, `expected 2 shaper rounds (submit + ack) with no extra round, got ${this.obs.shaper_requests}\n${shown(this.obs)}`);
});

Then(P + 'the check ran once for that package', function () {
  assert.equal(this.obs.check_runs, 1, `expected check to run 1 time for the package, got ${this.obs.check_runs}\n${shown(this.obs)}`);
});
