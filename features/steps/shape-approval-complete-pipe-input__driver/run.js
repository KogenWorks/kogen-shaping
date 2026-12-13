'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const slug = 'shape-approval-complete-pipe-input';
const test = 'TestShapeApprovalCompletePipeInputAcceptance';
const source = 'shape/stepownership.go';
const existingTests = [
  'TestScopedStepPath',
  'TestScopedStepPathHelperDir',
  'TestSharedStepApprovalAndPreflight',
  'TestBindingCollisionStartsOneLoaderForAllStepFilePairs',
  'TestBindingCollisionRefusesTheFirstCollidingPairInIntentOrder',
  'TestBindingCollisionNeedsOneTextMatchedOnBothSides',
  'TestBindingCollisionLoadFailuresAndMissingResultsDoNotRefuse',
  'TestBindingCollisionOwnFileIsLoadedAgainForEveryPair',
  'TestBindingCollisionProcessExitLosesOnlyItsPair',
];
const built = new Map();
const reports = new Map();
function env(extra = {}) {
  const result = {...process.env, ...extra};
  for (const key of Object.keys(result)) if (key.startsWith('KOGEN_ACCEPTANCE_')) delete result[key];
  return result;
}
function build(replacement) {
  const key = replacement || 'candidate';
  if (built.has(key)) return built.get(key);
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'pipe-input-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const helper = path.join(dir, 'pipe_input_acceptance_test.go');
  fs.writeFileSync(helper, fs.readFileSync(path.join(__dirname, 'probe_test.go'), 'utf8').replace('//go:build ignore\n\n', ''));
  const replace = {[path.resolve('shape/pipe_input_acceptance_test.go')]: helper};
  if (replacement) {
    const file = path.join(dir, 'stepownership.go');
    fs.writeFileSync(file, replacement);
    replace[path.resolve(source)] = file;
  }
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: replace}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const r = spawnSync('go', args, {encoding: 'utf8', env: env(), timeout: 100000});
  assert.equal(r.status, 0, test + ': go ' + args.join(' ') + ': ' + (r.error || '') + '\n' + r.stdout + r.stderr);
  const result = {dir, bin};
  built.set(key, result);
  return result;
}
function execute(replacement, mode, filter, extra) {
  const {dir, bin} = build(replacement);
  const report = path.join(dir, mode + '.json');
  fs.rmSync(report, {force: true});
  const r = spawnSync(bin, ['-test.run=' + filter, '-test.count=1', '-test.v', '-test.timeout=90s'], {
    cwd: path.resolve('shape'), encoding: 'utf8', timeout: 100000,
    env: env({PIPE_ACC_CASE: mode, PIPE_ACC_REPORT: report, PIPE_ACC_RELAY: path.join(__dirname, 'relay.js'), ...extra})
  });
  return {r, report};
}
function run(mode, replacement) {
  const key = (replacement || 'candidate') + '\0' + mode;
  if (reports.has(key)) return reports.get(key);
  const {r, report} = execute(replacement, mode, '^' + test + '$');
  const context = test + ' via built ./shape test binary, case ' + mode + ', outcome ' + r.status;
  assert.equal(r.status, 0, context + ': ' + (r.error || '') + '\n' + r.stdout.slice(-3000) + r.stderr.slice(-3000));
  assert.ok(fs.existsSync(report), context + ': absent, skipped or zero runs; missing report\n' + r.stdout.slice(-3000));
  const parsed = JSON.parse(fs.readFileSync(report, 'utf8'));
  reports.set(key, parsed);
  return parsed;
}
function existing(replacement) {
  const names = existingTests.map(n => n).join('|');
  const {r} = execute(replacement, 'matches', '^(' + names + ')$');
  const text = r.stdout + r.stderr;
  return {status: r.status, text, passed: existingTests.filter(n => text.includes('--- PASS: ' + n + ' '))};
}
function observeMatches(report) {
  assert.ok(report.inputBytes > 65536, 'the batch must exceed the 65536-byte pipe buffer: ' + report.inputBytes);
  assert.equal(report.direct.length, report.slugs.length, 'every pair must have a result with the whole input available');
  assert.equal(report.chunked.length, report.slugs.length, 'every pair must have a result with input delivered in separate writes');
  report.chunked.forEach((result, i) => {
    assert.ok(result.loaded, 'pair ' + report.slugs[i] + ' must be loaded when the input arrives in separate writes');
    assert.ok(report.direct[i].loaded, 'pair ' + report.slugs[i] + ' must be loaded when the whole input is available');
  });
  assert.deepEqual(report.chunked, report.direct, 'separate writes must give the same ordered matches as the whole input');
  const other = i => 'features/steps/' + report.slugs[i] + '_steps.js';
  report.direct.forEach((result, i) => {
    const collides = result.matches.some(files => files.includes(report.ownFile) && files.includes(other(i)));
    assert.equal(collides, i === 2 || i === 39, 'pair ' + report.slugs[i] + ' must match the planted collisions exactly');
  });
}
function observeRefusal(report, expected) {
  const refusal = report.refusal;
  assert.equal(refusal.loaders, 1, 'a normal batch must start one loader; started ' + refusal.loaders);
  if (!expected) {
    assert.equal(refusal.reason, '', 'a clean batch must pass; got ' + refusal.reason + ': ' + refusal.detail);
    return;
  }
  const ownFile = 'features/steps/fixture_steps.js';
  assert.equal(refusal.reason, 'step_ownership_collision', 'the collision diagnostic must be reported; got ' + JSON.stringify(refusal));
  assert.equal(refusal.detail, 'Intents fixture and ' + expected + ' have overlapping step bindings in ' + ownFile + ' and features/steps/' + expected + '_steps.js', 'the first pair in Intent order must be identified');
  assert.deepEqual(refusal.lines, [ownFile, 'features/steps/' + expected + '_steps.js']);
}
function observeIsolation(report, expected) {
  const refusal = report.refusal;
  assert.equal(refusal.reason, 'step_ownership_collision', 'a collision after a throwing and an exiting module must stay visible; got ' + JSON.stringify(refusal));
  assert.ok(refusal.detail.startsWith('Intents fixture and ' + expected + ' '), 'the first collision in Intent order must be identified: ' + refusal.detail);
}
function observeExisting(result) {
  assert.deepEqual(result.passed, existingTests, 'existing step ownership tests must run and pass (go test ./shape built binary, status ' + result.status + '): ' + result.text.slice(-2000));
}
function patched(base, patch) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'pipe-patch-'));
  fs.mkdirSync(path.join(dir, 'shape'));
  fs.writeFileSync(path.join(dir, source), base);
  fs.writeFileSync(path.join(dir, 'wrong.patch'), patch);
  const r = spawnSync('git', ['apply', 'wrong.patch'], {cwd: dir, encoding: 'utf8'});
  assert.equal(r.status, 0, 'wrong implementation patch must apply: ' + r.stderr);
  const result = fs.readFileSync(path.join(dir, source), 'utf8');
  fs.rmSync(dir, {recursive: true, force: true});
  return result;
}
function qualify(mode) {
  const controls = JSON.parse(fs.readFileSync('.kogen/intents/' + slug + '/controls.json', 'utf8'));
  const correct = controls.correct.files[source];
  const wrong = name => patched(correct, controls.wrong.find(w => w.name === name).files[source].patch);
  observeMatches(run('matches', correct));
  observeRefusal(run('collision', correct), 'p03');
  observeRefusal(run('clean', correct));
  observeIsolation(run('isolation', correct), 'p03');
  if (mode === 'good') {
    console.log('observer accepted complete pipe input, first collision, clean batch and isolation');
    return;
  }
  assert.equal(mode, 'bad');
  assert.throws(() => observeMatches(run('matches', wrong('read the pipe synchronously'))), /pipe pair|separate writes|every pair|pipe buffer/);
  assert.throws(() => observeMatches(run('matches', wrong('decode each chunk separately'))), /same ordered matches|planted collisions/);
  assert.throws(() => observeRefusal(run('clean', wrong('start a probe loader before the batch'))), /one loader/);
  assert.throws(() => observeIsolation(run('isolation', wrong('abandon the batch after an exit')), 'p03'), /stay visible/);
  assert.throws(() => observeRefusal(run('collision', wrong('refuse the last collision')), 'p03'), /first pair/);
  console.log('observer rejected truncated reads, split characters, extra loaders, lost isolation and wrong order');
  process.exitCode = 1;
}
module.exports = {run, existing, observeMatches, observeRefusal, observeIsolation, observeExisting};
if (require.main === module) qualify(process.argv[2]);
