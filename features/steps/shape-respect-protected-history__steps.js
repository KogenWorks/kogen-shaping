'use strict';
// Acceptance of shape-respect-protected-history. Runs offline Shape and Approve fixtures
// through a Go-overlay test binary in package shape and judges the recorded observations.
// Run directly with good or bad to verify the observer controls.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');

const SLUG = 'shape-respect-protected-history';
const TEST = 'TestShapeRespectProtectedHistoryAcceptance';
const GOLDEN_TESTS = ['TestPromptsAreByteEqualToTheElixirFunctions'];
let observed;

function env(extra) {
  const e = {...process.env, ...extra};
  for (const k of Object.keys(e)) if (k.startsWith('KOGEN_ACCEPTANCE_')) delete e[k];
  return e;
}

function observe() {
  if (observed) return observed;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), SLUG + '-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const source = path.join(dir, 'shape_respect_protected_history_acceptance_test.go');
  fs.writeFileSync(source, require('./shape-respect-protected-history__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/shape_respect_protected_history_acceptance_test.go')]: source}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env(), encoding: 'utf8', timeout: 100000});
  if (b.status !== 0) {
    observed = {error: `${TEST}: go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`};
    return observed;
  }
  const out = path.join(dir, 'observations.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({SRPH_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024});
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + TEST + ' ') || !fs.existsSync(out)) {
    observed = {error: `${TEST}: shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}\n${text.slice(-20000)}`};
    return observed;
  }
  observed = {cases: JSON.parse(fs.readFileSync(out, 'utf8'))};
  return observed;
}

function caseOf(name) {
  const o = observe();
  if (o.error) throw new Error(o.error);
  assert.ok(o.cases[name], `${TEST} recorded no case ${JSON.stringify(name)}; recorded: ${Object.keys(o.cases).join(', ')}`);
  return o.cases[name];
}

function shown(o) {
  return `case ${o.case}: shape_exit=${o.shape_exit} shape_err=${o.shape_err} published=${o.published} approve_exit=${o.approve_exit} approve_err=${o.approve_err} approved=${o.approved}\n` +
    `shape_feedback: ${o.shape_feedback || '(none)'}\n` +
    `shape_stdout: ${o.shape_stdout || '(none)'}`;
}

function goldenRun(names) {
  const args = ['test', '-run', '^(' + names.join('|') + ')$', '-count=1', '-v', './shape'];
  const r = spawnSync('go', args, {env: env(), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  return {command: 'go ' + args.join(' '), status: r.status, error: String(r.error || ''), output: (r.stdout || '') + (r.stderr || '')};
}

function checkHistoryGuidance(text, label) {
  assert.ok(typeof text === 'string' && text.length > 0, `${label} is empty`);
  assert.ok(/This change retires\s+<exact repository-relative path>\./.test(text), `${label} lacks standalone retirement sentence form`);
  assert.ok(/unrelated or valid coverage|retained coverage/i.test(text), `${label} lacks preservation of unrelated or valid coverage`);
  assert.ok(/blocked/i.test(text) && /protected historical|historical/i.test(text), `${label} lacks protected historical conflict guidance`);
}

const checks = {
  promptGuidance(o) {
    checkHistoryGuidance(o.instructions, 'first shaper request instructions');
    checkHistoryGuidance(o.contract, 'protection contract');
  },
  goldensPass(run) {
    const missing = GOLDEN_TESTS.filter(n => !run.output.includes('--- PASS: ' + n + ' ('));
    assert.ok(run.status === 0 && missing.length === 0 && !run.output.includes('--- FAIL'),
      `${run.command} exit=${run.status} error=${run.error}; missing PASS lines: ${missing.join(', ') || 'none'}\n${run.output.slice(-6000)}`);
  },
  unexpressedDeletionRefused(o, filePath) {
    assert.equal(o.published, false, `expected Shape to refuse unexpressed deletion\n${shown(o)}`);
    assert.ok(String(o.shape_feedback).includes(filePath) && String(o.shape_feedback).includes('This change retires'),
      `Shape feedback must name ${filePath} and standalone retirement sentence\n${shown(o)}`);
    assert.equal(o.approved, false, `expected Approve to refuse unexpressed deletion\n${shown(o)}`);
    assert.ok(o.approve_exit !== 0 && String(o.approve_err).includes(filePath) && String(o.approve_err).includes('This change retires'),
      `Approve error must name ${filePath} and standalone retirement sentence\n${shown(o)}`);
  },
  authorizedDeletionApproved(o) {
    assert.equal(o.shape_exit, 0, `expected Shape exit 0\n${shown(o)}`);
    assert.equal(o.published, true, `expected Intent to publish\n${shown(o)}`);
    assert.equal(o.card_exit, 5, `expected Approve card exit 5\n${shown(o)}`);
    assert.equal(o.approve_exit, 0, `expected exact-hash Approve exit 0\n${shown(o)}`);
    assert.equal(o.approved, true, `expected approval file to exist\n${shown(o)}`);
  },
  blockedConflictSurfaced(o, filePath, requirement) {
    assert.equal(o.shape_exit, 1, `expected Shape blocked exit 1\n${shown(o)}`);
    assert.equal(o.published, false, `expected no Intent written on blocked conflict\n${shown(o)}`);
    assert.equal(o.approved, false, `expected no approval written on blocked conflict\n${shown(o)}`);
    assert.ok(String(o.shape_stdout).includes('shape/protected_conflict: required edits touch protected files: ' + filePath),
      `expected shape/protected_conflict naming ${filePath}\n${shown(o)}`);
    assert.ok(String(o.shape_stdout).includes(requirement),
      `expected blocked output naming requirement ${JSON.stringify(requirement)}\n${shown(o)}`);
  },
  mixedRetirementRefused(o, filePath) {
    assert.equal(o.published, false, `expected Shape to refuse retiring mixed historical file\n${shown(o)}`);
    assert.ok(String(o.shape_feedback).includes(filePath), `Shape feedback must name ${filePath}\n${shown(o)}`);
    assert.equal(o.approved, false, `expected Approve to refuse retiring mixed historical file\n${shown(o)}`);
    assert.ok(o.approve_exit !== 0 && String(o.approve_err).includes(filePath),
      `Approve error must name ${filePath}\n${shown(o)}`);
  },
  forbiddenEditRefused(o, filePath) {
    assert.equal(o.published, false, `expected Shape to refuse forbidden edit\n${shown(o)}`);
    assert.ok(String(o.shape_feedback).includes(filePath), `Shape feedback must name ${filePath}\n${shown(o)}`);
    assert.equal(o.approved, false, `expected Approve to refuse forbidden edit\n${shown(o)}`);
    assert.ok(o.approve_exit !== 0 && String(o.approve_err).includes(filePath),
      `Approve error must name ${filePath}\n${shown(o)}`);
  },
  normalWorkUnaffected(o) {
    assert.equal(o.shape_exit, 0, `expected normal Shape exit 0\n${shown(o)}`);
    assert.equal(o.published, true, `expected normal Intent to publish\n${shown(o)}`);
    assert.equal(o.card_exit, 5, `expected normal Approve card exit 5\n${shown(o)}`);
    assert.equal(o.approve_exit, 0, `expected normal Approve exit 0\n${shown(o)}`);
    assert.equal(o.approved, true, `expected normal approval file\n${shown(o)}`);
    assert.equal(o.unprotected_blocked_rejected, true, `expected unprotected source path to remain rejected by validateBlocked\n${shown(o)}`);
  },
};

function runObserverControl(mode) {
  const guidance = 'Protected historical files: use "This change retires <exact repository-relative path>." for authorized whole deletions. Never infer authority to discard unrelated or valid coverage. Submit blocked naming the file and requirement.';
  const goodRun = {command: 'go test', status: 0, error: '', output: '--- PASS: TestPromptsAreByteEqualToTheElixirFunctions (0.01s)\nPASS\n'};
  const good = {
    prompt: {case: 'normal-work', instructions: guidance, contract: guidance},
    unexp: {case: 'explicit-unexpressed', published: false, shape_feedback: 'protected historical file .kogen/intents/old-context/acceptance.feature: write "This change retires .kogen/intents/old-context/acceptance.feature."', approved: false, approve_exit: 1, approve_err: 'protected historical file .kogen/intents/old-context/acceptance.feature: write "This change retires .kogen/intents/old-context/acceptance.feature."'},
    auth: {case: 'explicit-authorized', shape_exit: 0, published: true, card_exit: 5, approve_exit: 0, approved: true},
    mixedBlk: {case: 'mixed-blocked', shape_exit: 1, published: false, approved: false, shape_stdout: 'shape/protected_conflict: required edits touch protected files: .kogen/intents/mixed-canon/acceptance.feature\nremove Merge while preserving Retained Status\n'},
    mixedRef: {case: 'mixed-retire-refused', published: false, shape_feedback: 'protected historical conflict for .kogen/intents/mixed-canon/acceptance.feature', approved: false, approve_exit: 1, approve_err: 'protected historical conflict for .kogen/intents/mixed-canon/acceptance.feature'},
    editBlk: {case: 'forbidden-edit-blocked', shape_exit: 1, published: false, approved: false, shape_stdout: 'shape/protected_conflict: required edits touch protected files: features/steps/setup-merge__steps.js\nremove Merge\n'},
    editRef: {case: 'forbidden-edit-refused', published: false, shape_feedback: 'protected historical conflict for features/steps/setup-merge__steps.js', approved: false, approve_exit: 1, approve_err: 'protected historical conflict for features/steps/setup-merge__steps.js'},
    normal: {case: 'normal-work', shape_exit: 0, published: true, card_exit: 5, approve_exit: 0, approved: true, unprotected_blocked_rejected: true},
  };
  if (mode === 'good') {
    checks.promptGuidance(good.prompt);
    checks.goldensPass(goodRun);
    checks.unexpressedDeletionRefused(good.unexp, '.kogen/intents/old-context/acceptance.feature');
    checks.authorizedDeletionApproved(good.auth);
    checks.blockedConflictSurfaced(good.mixedBlk, '.kogen/intents/mixed-canon/acceptance.feature', 'remove Merge while preserving Retained Status');
    checks.mixedRetirementRefused(good.mixedRef, '.kogen/intents/mixed-canon/acceptance.feature');
    checks.blockedConflictSurfaced(good.editBlk, 'features/steps/setup-merge__steps.js', 'remove Merge');
    checks.forbiddenEditRefused(good.editRef, 'features/steps/setup-merge__steps.js');
    checks.normalWorkUnaffected(good.normal);
    process.stdout.write('accepted\n');
    return 0;
  }
  const badChecks = [
    () => checks.promptGuidance({instructions: 'old prompt', contract: 'old contract'}),
    () => checks.unexpressedDeletionRefused({...good.unexp, published: true}, '.kogen/intents/old-context/acceptance.feature'),
    () => checks.mixedRetirementRefused({...good.mixedRef, approved: true, approve_exit: 0}, '.kogen/intents/mixed-canon/acceptance.feature'),
    () => checks.blockedConflictSurfaced({...good.editBlk, shape_exit: 0, published: true}, 'features/steps/setup-merge__steps.js', 'remove Merge'),
    () => checks.forbiddenEditRefused({...good.editRef, published: true}, 'features/steps/setup-merge__steps.js'),
    () => checks.normalWorkUnaffected({...good.normal, unprotected_blocked_rejected: false}),
  ];
  for (const fn of badChecks) {
    let failed = false;
    try { fn(); } catch { failed = true; }
    if (!failed) {
      process.stdout.write('unexpectedly accepted\n');
      return 0;
    }
  }
  process.stdout.write('rejected\n');
  return 1;
}

if (require.main === module) {
  process.exit(runObserverControl(process.argv[2]));
}

const {When, Then} = require('@cucumber/cucumber');

When(SLUG + ': the {string} fixture runs', function(name) {
  this.srphCase = caseOf(name);
});

Then(SLUG + ': the first shaper request instructions include the historical retirement and conflict guidance', function() {
  checks.promptGuidance(this.srphCase);
});

Then(SLUG + ': the prompt golden test passes for the updated shaper instructions', function() {
  checks.goldensPass(goldenRun(GOLDEN_TESTS));
});

Then(SLUG + ': Shape and Approve refuse the unexpressed deletion naming the historical file and standalone retirement sentence', function() {
  checks.unexpressedDeletionRefused(this.srphCase, '.kogen/intents/old-context/acceptance.feature');
});

Then(SLUG + ': Shape publishes and Approve approves the authorized whole deletion', function() {
  checks.authorizedDeletionApproved(this.srphCase);
});

Then(SLUG + ': Shape accepts the blocked report for the mixed historical file and writes no Intent or approval', function() {
  checks.blockedConflictSurfaced(this.srphCase, '.kogen/intents/mixed-canon/acceptance.feature', 'remove Merge while preserving Retained Status');
});

Then(SLUG + ': Shape and Approve refuse retiring the mixed historical file to protect retained coverage', function() {
  checks.mixedRetirementRefused(this.srphCase, '.kogen/intents/mixed-canon/acceptance.feature');
});

Then(SLUG + ': Shape accepts the blocked report for the historical step file and writes no Intent or approval', function() {
  checks.blockedConflictSurfaced(this.srphCase, 'features/steps/setup-merge__steps.js', 'remove Merge');
});

Then(SLUG + ': Shape and Approve refuse the forbidden edit naming the historical step file', function() {
  checks.forbiddenEditRefused(this.srphCase, 'features/steps/setup-merge__steps.js');
});

Then(SLUG + ': Shape and Approve succeed normally and unprotected paths still fail blocked validation', function() {
  checks.normalWorkUnaffected(this.srphCase);
});
