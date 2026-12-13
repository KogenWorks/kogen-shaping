'use strict';
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawn} = require('node:child_process');
const slug = 'isolate-linux-evidence-read-counter';
const prefix = slug + ': ';
const testName = 'TestVerifyEvidenceManifestLeavesExcessUnread';
const testFile = 'shape/evidence_manifest_reads_linux_test.go';
const driverFile = 'features/steps/' + slug + '__driver/driver_test.go';
const fixtureDir = '.kogen/intents/' + slug + '/fixtures/';
const allowedComments = [
  '// evidenceReadCounter observes bytes returned by reads, including cache hits.',
  '// A sparse regular file supplies excess input without allocating its body.'
];
let root;
const builds = new Map();

function environment(extra = {}) {
  const env = {...process.env, ...extra};
  for (const key of Object.keys(env)) if (key.startsWith('KOGEN_ACCEPTANCE_')) delete env[key];
  return env;
}
function scratch() {
  if (!root) {
    root = fs.mkdtempSync(path.join(os.tmpdir(), 'isolate-read-counter-'));
    process.on('exit', cleanup);
  }
  return root;
}
function cleanup() {
  if (root) fs.rmSync(root, {recursive: true, force: true});
  root = undefined;
  builds.clear();
}
function exec(command, args, extra) {
  return new Promise(resolve => {
    const child = spawn(command, args, {env: environment(extra), stdio: ['ignore', 'pipe', 'pipe']});
    let output = '';
    child.stdout.on('data', d => { output += d; });
    child.stderr.on('data', d => { output += d; });
    child.on('error', error => resolve({status: null, output: output + String(error)}));
    child.on('close', (status, signal) => resolve({status, signal, output}));
  });
}
function build(fixture) {
  const key = fixture || 'actual';
  if (!builds.has(key)) builds.set(key, compile(fixture));
  return builds.get(key);
}
async function compile(fixture) {
  const dir = fs.mkdtempSync(path.join(scratch(), 'build-'));
  const empty = path.join(dir, 'empty_test.go');
  fs.writeFileSync(empty, 'package shape\n');
  const production = fs.readFileSync('shape/evidence_manifest.go', 'utf8');
  const renamed = production.replace('func verifyEvidenceManifest(', 'func verifyEvidenceManifestUnderlying(');
  assert.notEqual(renamed, production, 'shape/evidence_manifest.go must declare verifyEvidenceManifest');
  const productionCopy = path.join(dir, 'evidence_manifest.go');
  fs.writeFileSync(productionCopy, renamed);
  const driver = path.join(dir, 'driver_test.go');
  fs.writeFileSync(driver, fs.readFileSync(driverFile, 'utf8').replace('//go:build ignore\n\n', ''));
  const replace = {
    [path.resolve('shape/evidence_manifest.go')]: productionCopy,
    [path.resolve('shape/isolate_driver_test.go')]: driver
  };
  for (const name of fs.readdirSync('shape')) {
    if (name.endsWith('_test.go') && name !== 'evidence_manifest_test.go' && name !== path.basename(testFile)) replace[path.resolve('shape', name)] = empty;
  }
  if (fixture) replace[path.resolve(testFile)] = path.resolve(fixtureDir + fixture);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: replace}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const r = await exec('go', args);
  assert.equal(r.status, 0, 'go ' + args.join(' ') + ' for ' + (fixture || testFile) + ' failed with ' + r.status + '\n' + r.output);
  return {dir, bin};
}
async function runMode(fixture, mode) {
  const {dir, bin} = await build(fixture);
  const report = path.join(dir, mode + '-report.json');
  fs.rmSync(report, {force: true});
  const args = ['-test.run=^' + testName + '$', '-test.count=1', '-test.v'];
  const r = await exec(bin, args, {ISOLATE_MODE: mode, ISOLATE_REPORT: report});
  const results = {};
  for (const m of r.output.matchAll(new RegExp('^\\s*--- (PASS|FAIL): ' + testName + '/(manifest|file) ', 'gm'))) results[m[2]] = m[1];
  const sizes = fs.existsSync(report) ? JSON.parse(fs.readFileSync(report, 'utf8')) : [];
  return {status: r.status, output: r.output, results, sizes, context: bin + ' ' + args.join(' ') + ' with mode ' + mode + ' (outcome ' + r.status + ')'};
}
function expectPass(r) {
  assert.equal(r.status, 0, testName + ' must pass: ' + r.context + '\n' + r.output);
  assert.deepEqual(r.results, {manifest: 'PASS', file: 'PASS'}, testName + ' subtests absent or not passed: ' + r.context + '\n' + r.output);
}
function expectReject(r) {
  assert.notEqual(r.status, 0, testName + ' must fail: ' + r.context + '\n' + r.output);
  assert.deepEqual(r.results, {manifest: 'FAIL', file: 'FAIL'}, testName + ' subtests must both fail: ' + r.context + '\n' + r.output);
}
async function checkCompetitor(fixture) {
  expectPass(await runMode(fixture, 'sizes'));
  expectPass(await runMode(fixture, 'competitor'));
}
async function checkExtra(fixture) {
  expectPass(await runMode(fixture, 'sizes'));
  expectReject(await runMode(fixture, 'extra'));
}
async function checkExisting(fixture, manifestSize, fileSize) {
  const plain = await runMode(fixture, 'sizes');
  expectPass(plain);
  assert.equal(plain.sizes.length, 2, 'two measurements expected: ' + plain.context);
  assert.deepEqual(plain.sizes[0], {manifest: manifestSize, file: 1}, 'manifest case sparse input: ' + plain.context);
  assert.equal(plain.sizes[1].file, fileSize, 'file case sparse input: ' + plain.context);
  assert.ok(plain.sizes[1].manifest > 0 && plain.sizes[1].manifest < manifestSize, 'file case keeps a small valid manifest: ' + plain.context);
  expectReject(await runMode(fixture, 'reason'));
}
function lockedAcrossSnapshots(source) {
  assert.ok(source.includes('/proc/thread-self/io'), testFile + ' must read /proc/thread-self/io');
  assert.ok(!source.includes('/proc/self/io'), testFile + ' must not read process-wide /proc/self/io');
  const locks = source.split('runtime.LockOSThread()').length - 1;
  assert.ok(locks >= 1, testFile + ' must call runtime.LockOSThread()');
  const paired = (source.match(/runtime\.LockOSThread\(\)\n\s*defer runtime\.UnlockOSThread\(\)/g) || []).length;
  assert.equal(paired, locks, testFile + ' must defer runtime.UnlockOSThread() right after each lock');
  const lock = source.indexOf('runtime.LockOSThread()');
  const snapshot = source.indexOf('evidenceReadCounter(t)');
  const verify = source.indexOf('verifyEvidenceManifest(root');
  assert.ok(snapshot >= 0 && verify >= 0, testFile + ' must snapshot around verifyEvidenceManifest');
  assert.ok(lock < snapshot && lock < verify, testFile + ' must lock the OS thread before the first snapshot and verification');
}
function sha256(file) {
  return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}
function untouched(text) {
  const expected = JSON.parse(text);
  for (const [file, digest] of Object.entries(expected)) assert.equal(sha256(file), digest, file + ' must stay byte for byte unchanged');
  assert.ok(fs.existsSync(testFile), testFile + ' must remain in its Linux-only file');
  for (const name of fs.readdirSync('shape')) {
    if (!name.endsWith('_test.go') || name === path.basename(testFile)) continue;
    assert.ok(!fs.readFileSync(path.join('shape', name), 'utf8').includes('/proc/'), 'shape/' + name + ' must not read procfs');
  }
}
function noNewComments(source) {
  for (const line of source.split('\n')) {
    if (line.includes('//')) assert.ok(allowedComments.includes(line.trim()), testFile + ' adds a comment: ' + line.trim());
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  assert.ok(mode === 'good' || mode === 'bad', 'expected good or bad');
  (async () => {
    if (mode === 'good') {
      await checkCompetitor('good_test.go.txt');
      await checkExtra('good_test.go.txt');
      await checkExisting('good_test.go.txt', 524288, 8388608);
      console.log('observer accepted isolated measurement');
    } else {
      let rejected = 0;
      for (const [fixture, check] of [['process_wide_test.go.txt', checkCompetitor], ['loose_test.go.txt', checkExtra]]) {
        try { await check(fixture); } catch (e) { rejected++; }
      }
      assert.equal(rejected, 2, 'observer must reject the process-wide and the loose measurement');
      console.log('observer rejected process-wide and loose measurements');
      process.exitCode = 1;
    }
    cleanup();
  })().catch(e => { console.error(e); cleanup(); process.exit(2); });
} else {
  const {AfterAll, Given, Then} = require('@cucumber/cucumber');
  AfterAll({timeout: -1}, async function () { cleanup(); });
  Given(prefix + 'Linux per-thread read counters are available', {timeout: -1}, async function () {
    assert.ok(fs.readFileSync('/proc/thread-self/io', 'utf8').includes('rchar:'), 'Linux /proc/thread-self/io rchar is required');
  });
  Then(prefix + 'the measurement test passes while another OS thread keeps reading eight bytes', {timeout: -1}, async function () {
    await checkCompetitor();
  });
  Then(prefix + 'the measurement test rejects an extra eight-byte read on its own thread', {timeout: -1}, async function () {
    await checkExtra();
  });
  Then(prefix + 'the measurement test keeps its sparse inputs of {int} and {int} bytes and its refusal reasons', {timeout: -1}, async function (manifest, file) {
    await checkExisting(undefined, manifest, file);
  });
  Then(prefix + 'the measurement test locks its OS thread across both snapshots and unlocks it by defer', {timeout: -1}, async function () {
    lockedAcrossSnapshots(fs.readFileSync(testFile, 'utf8'));
  });
  Then(prefix + 'production verification, limits and approved drivers are unchanged', {timeout: -1}, async function (text) {
    untouched(text);
  });
  Then(prefix + 'the measurement test adds no comment', {timeout: -1}, async function () {
    noNewComments(fs.readFileSync(testFile, 'utf8'));
  });
}
