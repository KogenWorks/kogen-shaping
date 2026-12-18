'use strict';
// Acceptance of shape-rule-checks-before-model-checks. The When step shapes one synthetic case
// externally: on first use it compiles the shape package's tests with
// shape-rule-checks-before-model-checks__harness.js through a Go overlay, runs
// TestShapeRuleChecksBeforeModelChecksAcceptance once, and reads the recorded observations.
// Run directly with good or bad to verify the observer controls.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');

const SLUG = 'shape-rule-checks-before-model-checks';
const TEST = 'TestShapeRuleChecksBeforeModelChecksAcceptance';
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
  const source = path.join(dir, 'shape_rule_checks_before_model_checks_acceptance_test.go');
  fs.writeFileSync(source, require('./shape-rule-checks-before-model-checks__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/shape_rule_checks_before_model_checks_acceptance_test.go')]: source}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env(), encoding: 'utf8', timeout: 100000});
  if (b.status !== 0) {
    observed = {error: `${TEST}: go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`};
    return observed;
  }
  const out = path.join(dir, 'observations.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({RBM_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024});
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
  return `case ${o.case}: exit=${o.exit} err=${o.err} published=${o.published} sessions=${o.sessions} rounds=${o.rounds} refused=${o.refused} ` +
    `calls=(decision=${o.decision_calls} literal=${o.literal_calls} example=${o.example_calls} contract=${o.contract_calls})\n` +
    `feedbacks:\n${(o.feedbacks || []).map((f, i) => `--- feedback ${i + 1} ---\n${f}`).join('\n') || '(none)'}\n` +
    `stderr (tail):\n${String(o.stderr || '').slice(-2000)}`;
}

const checks = {
  allThreeInOneFeedback(o) {
    assert.equal(o.sessions, 1, `expected feedback in same conversation (1 session), got ${o.sessions}\n${shown(o)}`);
    assert.ok(Array.isArray(o.feedbacks) && o.feedbacks.length >= 1, `expected at least 1 feedback message, got ${(o.feedbacks || []).length}\n${shown(o)}`);
    const fb = o.feedbacks[0];
    assert.ok(fb.includes('no/such/file.go'), `first feedback message does not list untracked evidence path "no/such/file.go"\n${shown(o)}`);
    assert.ok(fb.includes('controls.json') && fb.includes('"wrong"'), `first feedback message does not list controls.json missing required key "wrong"\n${shown(o)}`);
    assert.ok(fb.includes('assumption confirm the type'), `first feedback message does not list malformed assumption marker "assumption confirm the type"\n${shown(o)}`);
  },
  zeroModelCalls(o) {
    assert.equal(o.decision_calls, 0, `expected 0 decision calls, got ${o.decision_calls}\n${shown(o)}`);
    assert.equal(o.literal_calls, 0, `expected 0 literal calls, got ${o.literal_calls}\n${shown(o)}`);
    assert.equal(o.example_calls, 0, `expected 0 example calls, got ${o.example_calls}\n${shown(o)}`);
    assert.equal(o.contract_calls, 0, `expected 0 contract calls, got ${o.contract_calls}\n${shown(o)}`);
  },
  eachModelCalledOnce(o) {
    assert.equal(o.decision_calls, 1, `expected 1 decision call, got ${o.decision_calls}\n${shown(o)}`);
    assert.equal(o.literal_calls, 1, `expected 1 literal call, got ${o.literal_calls}\n${shown(o)}`);
    assert.equal(o.example_calls, 1, `expected 1 example call, got ${o.example_calls}\n${shown(o)}`);
    assert.equal(o.contract_calls, 1, `expected 1 contract call, got ${o.contract_calls}\n${shown(o)}`);
  },
  cleanPublishesNoRefusal(o) {
    assert.equal(o.published, true, `expected clean Intent to publish\n${shown(o)}`);
    assert.equal(o.refused, 0, `expected 0 submission_refused events, got ${o.refused}\n${shown(o)}`);
  },
};

function controls(kind) {
  const fullFeedback = [
    'Mark an assumption with (assumption: <what the user must confirm>) before the required trailing tag.',
    '- Non-integers raise TypeError. (assumption confirm the type) (source: request)',
    '',
    'Decision evidence: 1 problem(s) with what the Decisions cite; nothing was published.',
    '- decision 2: no/such/file.go is not a file or directory tracked at HEAD',
    '',
    'invalid submission:',
    '- controls.json: it must be an object with exactly the fields "correct" and "wrong"',
  ].join('\n');
  const rulesGood = {
    case: 'rules-fail', exit: 1, err: 'no_progress', published: false, sessions: 1, rounds: 3, refused: 9,
    feedbacks: [fullFeedback], decision_calls: 0, literal_calls: 0, example_calls: 0, contract_calls: 0, stderr: '',
  };
  const cleanGood = {
    case: 'clean', exit: 0, err: '<nil>', published: true, sessions: 1, rounds: 1, refused: 0,
    feedbacks: [], decision_calls: 1, literal_calls: 1, example_calls: 1, contract_calls: 1, stderr: '',
  };
  const goodChecks = [
    () => checks.allThreeInOneFeedback(rulesGood),
    () => checks.zeroModelCalls(rulesGood),
    () => checks.eachModelCalledOnce(cleanGood),
    () => checks.cleanPublishesNoRefusal(cleanGood),
  ];
  const badChecks = [
    () => checks.allThreeInOneFeedback({...rulesGood, sessions: 2}),
    () => checks.allThreeInOneFeedback({...rulesGood, feedbacks: ['- decision 2: no/such/file.go is not tracked']}),
    () => checks.allThreeInOneFeedback({...rulesGood, feedbacks: ['- controls.json: missing "wrong"\n- assumption confirm the type']}),
    () => checks.allThreeInOneFeedback({...rulesGood, feedbacks: ['no/such/file.go\ncontrols.json missing "wrong"']}),
    () => checks.zeroModelCalls({...rulesGood, decision_calls: 1}),
    () => checks.zeroModelCalls({...rulesGood, literal_calls: 1}),
    () => checks.zeroModelCalls({...rulesGood, example_calls: 1}),
    () => checks.zeroModelCalls({...rulesGood, contract_calls: 1}),
    () => checks.eachModelCalledOnce({...cleanGood, decision_calls: 0}),
    () => checks.eachModelCalledOnce({...cleanGood, example_calls: 0}),
    () => checks.cleanPublishesNoRefusal({...cleanGood, published: false}),
    () => checks.cleanPublishesNoRefusal({...cleanGood, refused: 1}),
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
  const P = 'shape-rule-checks-before-model-checks: ';
  When(P + 'the {string} case is shaped externally', {timeout: 110000}, function (name) { this.rbm = caseOf(name); });
  Then(P + 'one feedback message in the same conversation lists the untracked evidence path, the controls.json missing key, and the malformed assumption marker', function () { checks.allThreeInOneFeedback(this.rbm); });
  Then(P + 'the scripted decision, literal, example and contract executors are called 0 times', function () { checks.zeroModelCalls(this.rbm); });
  Then(P + 'the scripted decision, literal, example and contract executors are each called 1 time', function () { checks.eachModelCalledOnce(this.rbm); });
  Then(P + 'the clean Intent publishes with no refusal', function () { checks.cleanPublishesNoRefusal(this.rbm); });
}
