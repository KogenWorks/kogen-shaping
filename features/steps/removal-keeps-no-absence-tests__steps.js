'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const P = 'removal-keeps-no-absence-tests: ';
const TEST = 'TestRemovalKeepsNoAbsenceTestsAcceptance';
const TARGET = 'shape/removal_keeps_no_absence_tests_acceptance_test.go';
const STUB_TARGET = 'shape/removal_keeps_no_absence_tests_stub_test.go';
const ONE_TIME_RE = /one-time\s+proof/i;

const owned = [];
process.on('exit', () => { for (const dir of owned) fs.rmSync(dir, {recursive: true, force: true}); });

function cleanEnv(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

function hasCheckOneTimeProofs() {
  const shapeDir = path.resolve('shape');
  for (const entry of fs.readdirSync(shapeDir)) {
    if (!entry.endsWith('.go') || entry.endsWith('_test.go')) continue;
    if (fs.readFileSync(path.join(shapeDir, entry), 'utf8').includes('func CheckOneTimeProofs(')) return true;
  }
  return false;
}

let cached = null;
function observations() {
  if (cached) return cached;
  const harnessSource = require('./removal-keeps-no-absence-tests__harness.js');
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rk-acceptance-'));
  owned.push(dir);
  const src = path.join(dir, 'acceptance_test.go');
  fs.writeFileSync(src, harnessSource);
  const replace = {[path.resolve(TARGET)]: src};
  if (!hasCheckOneTimeProofs()) {
    const stub = path.join(dir, 'stub_test.go');
    fs.writeFileSync(stub, 'package shape\nimport (\n\t"context"\n\t"github.com/KogenAI/kogen-loop/sys"\n)\nfunc CheckOneTimeProofs(context.Context, *sys.Session, string, string) error { return nil }\n');
    replace[path.resolve(STUB_TARGET)] = stub;
  }
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: replace}));
  const bin = path.join(dir, 'shape.test');
  const buildArgs = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const built = spawnSync('go', buildArgs, {env: cleanEnv({}), encoding: 'utf8', timeout: 110000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(built.status, 0, `go ${buildArgs.join(' ')} failed (${built.status}):\n${built.stdout || ''}${built.stderr || ''}`);
  const outPath = path.join(dir, 'observations.json');
  const runArgs = ['-test.run', '^' + TEST + '$', '-test.v'];
  const r = spawnSync(bin, runArgs, {env: cleanEnv({RK_OUT: outPath}), encoding: 'utf8', timeout: 110000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${bin} ${runArgs.join(' ')} exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok((r.stdout || '').split('\n').some(l => l.startsWith('--- PASS: ' + TEST + ' ')), `${TEST} did not pass: ${shown}`);
  assert.ok(fs.existsSync(outPath), `${TEST} wrote no observations: ${shown}`);
  cached = JSON.parse(fs.readFileSync(outPath, 'utf8'));
  return cached;
}

const checks = {
  promptGuidance(obs) {
    const text = (obs.instructions || '').toLowerCase();
    assert.ok(text.includes('one-time proof'), 'shaper instructions must describe one-time proofs');
    assert.ok(text.includes('absence'), 'shaper instructions must distinguish absence-only scenarios');
    assert.ok(text.includes('word') || text.includes('wording'), 'shaper instructions must forbid deciding by matching words');
  },
  pureApproved(obs) {
    assert.equal(obs.shape_exit, 0, `pure removal Shape failed (exit ${obs.shape_exit}): ${obs.shape_err}\n${obs.shape_stderr}`);
    assert.equal(obs.card_exit, 5, `pure removal review card exit=${obs.card_exit}, err=${obs.card_err}`);
    assert.equal(obs.approved, true, `pure removal Approve failed (exit ${obs.approve_exit}): ${obs.approve_err}`);
    assert.equal((obs.kept_scenarios || []).length, 0, `expected 0 kept scenarios, got ${JSON.stringify(obs.kept_scenarios)}`);
    assert.equal((obs.step_files || []).length, 0, `expected 0 step files, got ${JSON.stringify(obs.step_files)}`);
    assert.ok(ONE_TIME_RE.test(obs.intent_text || '') && (obs.intent_text || '').includes('legacyDouble function is absent'), 'intent.md must list the removal proofs as one-time');
    assert.ok(ONE_TIME_RE.test(obs.card_out || '') && (obs.card_out || '').includes('legacyDouble function is absent'), `review card must show the one-time proofs:\n${obs.card_out}`);
  },
  proofsEvaluated(ev) {
    assert.equal(ev.present_failed, true, `expected evaluation to fail while legacyDouble is present, got err=${ev.present_err}`);
    assert.ok((ev.present_err || '').includes('legacyDouble function is absent'), `failure must name the failed proof, got: ${ev.present_err}`);
    assert.equal(ev.gone_ok, true, `expected evaluation to succeed once legacyDouble is gone and checks pass, got err=${ev.gone_err}`);
    assert.equal(ev.check_failed, true, `expected evaluation to fail when remaining checks fail, got err=${ev.check_err}`);
  },
  mixedKeptAndOneTime(obs) {
    assert.equal(obs.shape_exit, 0, `mixed Shape failed (exit ${obs.shape_exit}): ${obs.shape_err}\n${obs.shape_stderr}`);
    assert.equal(obs.approved, true, `mixed Approve failed (exit ${obs.approve_exit}): ${obs.approve_err}`);
    assert.deepEqual(obs.kept_scenarios, ['Add accepts negative numbers'], `expected only kept behaviour scenario, got ${JSON.stringify(obs.kept_scenarios)}`);
    assert.equal((obs.step_files || []).length, 1, `expected 1 step file for kept behaviour, got ${JSON.stringify(obs.step_files)}`);
    assert.ok(ONE_TIME_RE.test(obs.intent_text || '') && (obs.intent_text || '').includes('legacyDouble function is absent'), 'mixed intent.md must list the removal proofs as one-time');
    assert.ok(ONE_TIME_RE.test(obs.card_out || '') && (obs.card_out || '').includes('legacyDouble function is absent'), `mixed review card must show the one-time proofs:\n${obs.card_out}`);
  },
  wordingIndependent(pureObs, wordObs) {
    checks.promptGuidance(pureObs);
    checks.pureApproved(pureObs);
    checks.pureApproved(wordObs);
  },
};

function controls(kind) {
  const goodPrompt = 'Decide per scenario from the request and code, never by matching words in the request or scenario names, whether it pins kept behaviour or only asserts absence. State absence-only checks as one-time proofs.';
  const oldPrompt = 'Every scenario needs a Then step.';
  const pureGood = {
    shape_exit: 0, shape_err: '<nil>', shape_stderr: '', instructions: goodPrompt,
    intent_text: 'One-time proofs\n- legacyDouble function is absent: `! grep -q legacyDouble calc.js`\n',
    feature_exists: false, kept_scenarios: [], step_files: [],
    card_exit: 5, card_out: 'One-time proofs\n  - legacyDouble function is absent (fails now)\n', card_err: '',
    approve_exit: 0, approve_err: '', approved: true,
  };
  const evalGood = {
    present_failed: true, present_err: 'one-time proof failed: legacyDouble function is absent',
    gone_ok: true, gone_err: '<nil>', check_failed: true, check_err: 'configured check failed: unit',
  };
  const mixedGood = {
    ...pureGood, feature_exists: true, kept_scenarios: ['Add accepts negative numbers'],
    step_files: ['features/steps/is-even__steps.js'],
  };
  const goodChecks = [
    () => checks.promptGuidance(pureGood),
    () => checks.pureApproved(pureGood),
    () => checks.proofsEvaluated(evalGood),
    () => checks.mixedKeptAndOneTime(mixedGood),
    () => checks.wordingIndependent(pureGood, pureGood),
  ];
  const badChecks = [
    () => checks.promptGuidance({...pureGood, instructions: oldPrompt}),
    () => checks.pureApproved({...pureGood, kept_scenarios: ['legacyDouble is gone']}),
    () => checks.pureApproved({...pureGood, step_files: ['features/steps/drop-legacy__steps.js']}),
    () => checks.pureApproved({...pureGood, card_out: 'Acceptance\nFiles\n'}),
    () => checks.proofsEvaluated({...evalGood, present_failed: false, present_err: '<nil>'}),
    () => checks.proofsEvaluated({...evalGood, present_err: 'failed without naming proof'}),
    () => checks.proofsEvaluated({...evalGood, gone_ok: false, gone_err: 'still failed'}),
    () => checks.proofsEvaluated({...evalGood, check_failed: false, check_err: '<nil>'}),
    () => checks.mixedKeptAndOneTime({...mixedGood, kept_scenarios: ['Add accepts negative numbers', 'legacyDouble is absent']}),
    () => checks.wordingIndependent(pureGood, {...pureGood, shape_exit: 1, approved: false}),
  ];
  const passes = fn => { try { fn(); return true; } catch { return false; } };
  const accepted = kind === 'good' ? goodChecks.every(passes) : badChecks.some(passes);
  console.log(accepted ? 'accepted' : 'rejected');
  process.exitCode = accepted ? 0 : 1;
}

if (require.main === module) {
  controls(process.argv[2]);
} else {
  const {When, Then} = require('@cucumber/cucumber');
  When(P + 'a pure removal request is shaped and approved', {timeout: 110000}, function () { this.rk = observations(); });
  Then(P + 'the approved package has zero kept scenarios and zero step files and lists one-time proofs', function () {
    checks.promptGuidance(this.rk.pure);
    checks.pureApproved(this.rk.pure);
  });
  When(P + 'the pure removal one-time proofs are evaluated before and after removal', {timeout: 110000}, function () { this.rk = observations(); });
  Then(P + 'evaluation fails naming the proof while present and succeeds once removed with passing checks', function () {
    checks.proofsEvaluated(this.rk.eval);
  });
  When(P + 'a mixed removal and behaviour-change request is shaped and approved', {timeout: 110000}, function () { this.rk = observations(); });
  Then(P + 'the approved package keeps scenarios only for the changed behaviour and lists one-time proofs for the removal', function () {
    checks.mixedKeptAndOneTime(this.rk.mixed);
  });
  When(P + 'two differently worded requests for the same pure removal are shaped and approved', {timeout: 110000}, function () { this.rk = observations(); });
  Then(P + 'both produce approved packages with zero kept absence scenarios', function () {
    checks.wordingIndependent(this.rk.pure, this.rk.wording);
  });
}
