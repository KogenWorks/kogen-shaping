'use strict';
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');

const SLUG = 'shape-reuse-unchanged-model-checks';
const TEST = 'TestShapeReuseUnchangedModelChecksAcceptance';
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
  const source = path.join(dir, 'shape_reuse_unchanged_model_checks_acceptance_test.go');
  fs.writeFileSync(source, require('./shape-reuse-unchanged-model-checks__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/shape_reuse_unchanged_model_checks_acceptance_test.go')]: source}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env(), encoding: 'utf8', timeout: 100000});
  if (b.status !== 0) {
    observed = {error: `${TEST}: go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`};
    return observed;
  }
  const out = path.join(dir, 'observations.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({RUC_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024});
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
  return `case ${o.case}: exit=${o.exit} err=${o.err} published=${o.published} rounds=${o.rounds} refused=${o.refused} ` +
    `calls=(decision=${o.decision_calls} literal=${o.literal_calls} contract=${o.contract_calls}) wrong_impl=${JSON.stringify(o.wrong_impl_checks)}\n` +
    `feedbacks:\n${(o.feedbacks || []).map((f, i) => `--- feedback ${i + 1} ---\n${f}`).join('\n') || '(none)'}\n` +
    `stderr (tail):\n${String(o.stderr || '').slice(-2000)}`;
}

function hasSkipOrReuseLine(stderr, checkPattern, reasonPattern) {
  const lines = String(stderr || '').split(/\r?\n/);
  return lines.some(line =>
    checkPattern.test(line) &&
    /\b(skip\w*|reus\w*|not run|omitted|bypass\w*)\b/i.test(line) &&
    reasonPattern.test(line)
  );
}

const checks = {
  literalPresentSkipped(o) {
    assert.equal(o.literal_calls, 0, `expected 0 literal model calls when all request code literals are present, got ${o.literal_calls}\n${shown(o)}`);
    assert.equal(o.published, true, `expected Intent to publish\n${shown(o)}`);
    assert.equal(o.refused, 0, `expected 0 refusals, got ${o.refused}\n${shown(o)}`);
  },
  literalSkipLine(o) {
    assert.ok(
      hasSkipOrReuseLine(o.stderr, /\bliteral/i, /\b(present|all|no\b|unchanged|match\w*|carri\w*|found)\b/i),
      `expected one line in Shape output stating literal check was not run and why\n${shown(o)}`
    );
  },
  literalMissingRefuses(o) {
    assert.equal(o.literal_calls, 1, `expected 1 literal model call (round 1 missing, round 2 present), got ${o.literal_calls}\n${shown(o)}`);
    assert.ok(Array.isArray(o.feedbacks) && o.feedbacks.length >= 1, `expected refusal feedback on round 1\n${shown(o)}`);
    assert.ok(o.feedbacks[0].includes('Literal check:') && o.feedbacks[0].includes('ZeroDivisionError'),
      `expected round 1 feedback to name missing literal ZeroDivisionError\n${shown(o)}`);
    assert.equal(o.published, true, `expected Intent to publish after adding missing literal\n${shown(o)}`);
  },
  contractReusedControlsRunsTwice(o) {
    assert.equal(o.contract_calls, 1, `expected 1 contract review model call when only controls.json changes, got ${o.contract_calls}\n${shown(o)}`);
    assert.ok(Array.isArray(o.wrong_impl_checks) && o.wrong_impl_checks.length === 2,
      `expected wrong-implementation check to run twice, got ${JSON.stringify(o.wrong_impl_checks)}\n${shown(o)}`);
    assert.equal(o.wrong_impl_checks[0], 'refused', `expected first wrong-implementation check to refuse\n${shown(o)}`);
    assert.equal(o.published, true, `expected Intent to publish after fixing controls.json\n${shown(o)}`);
  },
  contractReuseLine(o) {
    assert.ok(
      hasSkipOrReuseLine(o.stderr, /\bcontract/i, /\b(unchanged|identical|same|cached|previous|earlier|prior)\b/i),
      `expected one line in Shape output stating contract review was not run and why\n${shown(o)}`
    );
  },
  contractRerunsOnEdits(intentObs, featureObs, stepsObs) {
    for (const [label, o] of [['intent.md', intentObs], ['acceptance.feature', featureObs], ['step code', stepsObs]]) {
      assert.equal(o.contract_calls, 2, `expected 2 contract review model calls after editing ${label}, got ${o.contract_calls}\n${shown(o)}`);
      assert.equal(o.published, true, `expected Intent to publish after editing ${label}\n${shown(o)}`);
    }
  },
  contradictionNeverReused(o) {
    assert.equal(o.contract_calls, 3, `expected 3 contract calls (round 1 review + confirmation, round 2 fresh review), got ${o.contract_calls}\n${shown(o)}`);
    assert.ok(Array.isArray(o.feedbacks) && o.feedbacks.length >= 1 && o.feedbacks[0].includes('contradicts'),
      `expected round 1 feedback to report the contradiction\n${shown(o)}`);
    assert.equal(o.published, true, `expected Intent to publish after clean round 2 review\n${shown(o)}`);
  },
};

function controls(kind) {
  const litPresentGood = {
    case: 'literal-present', exit: 0, err: '<nil>', published: true, rounds: 1, refused: 0,
    feedbacks: [], decision_calls: 1, literal_calls: 0, contract_calls: 1, wrong_impl_checks: [],
    stderr: 'kogen: literal check skipped: all 1 request code literals present in package\n',
  };
  const litMissingGood = {
    case: 'literal-missing', exit: 0, err: '<nil>', published: true, rounds: 2, refused: 1,
    feedbacks: ['Literal check: 1 required literal values are not carried exactly by the package;\nliteral: ZeroDivisionError | status: missing'],
    decision_calls: 1, literal_calls: 1, contract_calls: 1, wrong_impl_checks: [],
    stderr: 'kogen: literal check skipped: all 1 request code literals present in package\n',
  };
  const contractReuseGood = {
    case: 'contract-reuse-controls', exit: 0, err: '<nil>', published: true, rounds: 2, refused: 1,
    feedbacks: ['controls.json refused'], decision_calls: 1, literal_calls: 0, contract_calls: 1,
    wrong_impl_checks: ['refused', 'deferred'],
    stderr: 'kogen: contract review reused: review input unchanged\n',
  };
  const rerunGood = label => ({
    case: 'contract-rerun-' + label, exit: 0, err: '<nil>', published: true, rounds: 2, refused: 1,
    feedbacks: ['controls.json refused'], decision_calls: 1, literal_calls: 0, contract_calls: 2,
    wrong_impl_checks: ['refused', 'deferred'], stderr: '',
  });
  const contradictionGood = {
    case: 'contract-contradiction', exit: 0, err: '<nil>', published: true, rounds: 2, refused: 1,
    feedbacks: ['contradicts the contract'], decision_calls: 1, literal_calls: 0, contract_calls: 3,
    wrong_impl_checks: [], stderr: '',
  };
  const goodChecks = [
    () => checks.literalPresentSkipped(litPresentGood),
    () => checks.literalSkipLine(litPresentGood),
    () => checks.literalMissingRefuses(litMissingGood),
    () => checks.contractReusedControlsRunsTwice(contractReuseGood),
    () => checks.contractReuseLine(contractReuseGood),
    () => checks.contractRerunsOnEdits(rerunGood('intent'), rerunGood('feature'), rerunGood('steps')),
    () => checks.contradictionNeverReused(contradictionGood),
  ];
  const badChecks = [
    () => checks.literalPresentSkipped({...litPresentGood, literal_calls: 1}),
    () => checks.literalPresentSkipped({...litPresentGood, published: false}),
    () => checks.literalSkipLine({...litPresentGood, stderr: ''}),
    () => checks.literalSkipLine({...litPresentGood, stderr: 'kogen: checking the required literals\n'}),
    () => checks.literalMissingRefuses({...litMissingGood, literal_calls: 0}),
    () => checks.literalMissingRefuses({...litMissingGood, literal_calls: 2}),
    () => checks.literalMissingRefuses({...litMissingGood, feedbacks: ['no literal error']}),
    () => checks.contractReusedControlsRunsTwice({...contractReuseGood, contract_calls: 2}),
    () => checks.contractReusedControlsRunsTwice({...contractReuseGood, wrong_impl_checks: ['refused']}),
    () => checks.contractReuseLine({...contractReuseGood, stderr: ''}),
    () => checks.contractRerunsOnEdits(rerunGood('intent'), rerunGood('feature'), {...rerunGood('steps'), contract_calls: 1}),
    () => checks.contractRerunsOnEdits({...rerunGood('intent'), contract_calls: 1}, rerunGood('feature'), rerunGood('steps')),
    () => checks.contradictionNeverReused({...contradictionGood, contract_calls: 2}),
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
  const P = 'shape-reuse-unchanged-model-checks: ';
  When(P + 'the {string} case is shaped externally', {timeout: 110000}, function (name) { this.ruc = caseOf(name); });
  When(P + 'the contract rerun cases are shaped externally', {timeout: 110000}, function () {
    this.rucReruns = [caseOf('contract-rerun-intent'), caseOf('contract-rerun-feature'), caseOf('contract-rerun-steps')];
  });
  Then(P + 'the literal check makes 0 model calls and the Intent publishes', function () { checks.literalPresentSkipped(this.ruc); });
  Then(P + 'the Shape output states in one line that the literal check was not run and why', function () { checks.literalSkipLine(this.ruc); });
  Then(P + 'round 1 calls the literal check model once and refuses naming the missing literal', function () { checks.literalMissingRefuses(this.ruc); });
  Then(P + 'the contract review makes 1 model call while the wrong-implementation check runs twice', function () { checks.contractReusedControlsRunsTwice(this.ruc); });
  Then(P + 'the Shape output states in one line that the contract review was not run and why', function () { checks.contractReuseLine(this.ruc); });
  Then(P + 'editing intent.md, acceptance.feature or step code each causes a second contract review model call', function () { checks.contractRerunsOnEdits(...this.rucReruns); });
  Then(P + 'the contradicting review is not reused and the next submission is reviewed again', function () { checks.contradictionNeverReused(this.ruc); });
}
