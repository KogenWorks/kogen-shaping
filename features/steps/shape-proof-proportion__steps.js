'use strict';
// Acceptance of shape-proof-proportion. The When step shapes one synthetic case externally: on
// first use it compiles the shape package's tests with shape-proof-proportion__harness.js through
// a Go overlay, runs TestShapeProofProportionAcceptance once, and reads the recorded observations.
// The Then steps judge those observations, the prompt goldens and shaper_policy_golden.json.
// Run directly with good or bad to verify the observer controls.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');

const SLUG = 'shape-proof-proportion';
const TEST = 'TestShapeProofProportionAcceptance';
const POLICY_GOLDEN = 'shape/testdata/shaper_policy_golden.json';
const GOLDEN_TESTS = ['TestShaperPolicyGolden', 'TestPromptsAreByteEqualToTheElixirFunctions'];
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
  const source = path.join(dir, 'shape_proof_proportion_acceptance_test.go');
  fs.writeFileSync(source, require('./shape-proof-proportion__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/shape_proof_proportion_acceptance_test.go')]: source}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env(), encoding: 'utf8', timeout: 100000});
  if (b.status !== 0) {
    observed = {error: `${TEST}: go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`};
    return observed;
  }
  const out = path.join(dir, 'observations.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({SPP_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024});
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
  return `case ${o.case}: exit=${o.exit} err=${o.err} published=${o.published} sessions=${o.sessions} rounds=${o.rounds} refused=${o.refused} package_lines=${o.package_lines}\n` +
    `feedbacks:\n${(o.feedbacks || []).map((f, i) => `--- feedback ${i + 1} ---\n${f}`).join('\n') || '(none)'}\n` +
    `stderr (tail):\n${String(o.stderr || '').slice(-2000)}`;
}

function goldenRun(names) {
  const args = ['test', '-run', '^(' + names.join('|') + ')$', '-count=1', '-v', './shape'];
  const r = spawnSync('go', args, {env: env(), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  return {command: 'go ' + args.join(' '), status: r.status, error: String(r.error || ''), output: (r.stdout || '') + (r.stderr || '')};
}

function countOccurrences(haystack, needle) {
  let n = 0;
  for (let i = 0; (i = haystack.indexOf(needle, i)) !== -1; i += needle.length) n++;
  return n;
}

function hasApproxLineCount(text, expected) {
  const nums = String(text).match(/\b\d+\b/g) || [];
  return nums.some(s => {
    const v = Number(s);
    return v >= expected - 10 && v <= expected + 10;
  });
}

function checkPromptGuidance(text, label) {
  assert.ok(typeof text === 'string' && text.length > 0, `${label} is empty`);
  assert.ok(/fewest\s+scenarios|size\s+the\s+proof/i.test(text) && /signal\s+to\s+cut|proportion\s+to\s+the\s+change/i.test(text),
    `${label} lacks proof sizing guidance (fewest scenarios / signal to cut)`);
  assert.ok(/driver\s+program/i.test(text) && /##\s*Proof\s+size/i.test(text),
    `${label} lacks driver program justification and ## Proof size guidance`);
  assert.ok(/copy\b[^\n]*intent\.md|duplicate\b[^\n]*intent\.md|already\s+hold/i.test(text),
    `${label} lacks intent.md non-duplication guidance`);
}

const checks = {
  promptGuidance(o) {
    checkPromptGuidance(o.instructions, 'first shaper request instructions');
  },
  goldensAndPolicy(run, policyText) {
    const missing = GOLDEN_TESTS.filter(n => !run.output.includes('--- PASS: ' + n + ' ('));
    assert.ok(run.status === 0 && missing.length === 0 && !run.output.includes('--- FAIL'),
      `${run.command} exit=${run.status} error=${run.error}; missing PASS lines: ${missing.join(', ') || 'none'}\n${run.output.slice(-6000)}`);
    let parsed;
    try { parsed = JSON.parse(policyText); } catch (e) { assert.fail(`${POLICY_GOLDEN} is not JSON: ${e.message}`); }
    checkPromptGuidance(parsed.prompt, `${POLICY_GOLDEN} prompt`);
  },
  noFindingFirstPublishes(o) {
    assert.equal(o.published, true, `expected Intent to publish on first submission\n${shown(o)}`);
    assert.equal(o.rounds, 1, `expected 1 round with no finding, got ${o.rounds}\n${shown(o)}`);
    assert.equal(o.feedbacks.length, 0, `expected no feedback, got ${o.feedbacks.length}\n${shown(o)}`);
    assert.equal(o.refused, 0, `expected 0 submission_refused events, got ${o.refused}\n${shown(o)}`);
  },
  oneFindingNaming(o, filePath, section) {
    assert.equal(o.sessions, 1, `expected finding in same conversation (1 session), got ${o.sessions}\n${shown(o)}`);
    assert.ok(o.feedbacks.length >= 1, `expected finding feedback for the first submission, got ${o.feedbacks.length}\n${shown(o)}`);
    const fb = o.feedbacks[0];
    assert.ok(fb.includes(filePath), `finding does not name ${JSON.stringify(filePath)}\n${shown(o)}`);
    assert.ok(fb.includes(section), `finding does not mention ${JSON.stringify(section)}\n${shown(o)}`);
  },
  oneFindingLineCount(o, section) {
    assert.equal(o.sessions, 1, `expected finding in same conversation (1 session), got ${o.sessions}\n${shown(o)}`);
    assert.ok(o.feedbacks.length >= 1, `expected finding feedback for the first submission, got ${o.feedbacks.length}\n${shown(o)}`);
    const fb = o.feedbacks[0];
    assert.ok(hasApproxLineCount(fb, o.package_lines), `finding does not report package line count (~${o.package_lines})\n${shown(o)}`);
    assert.ok(fb.includes(section), `finding does not mention ${JSON.stringify(section)}\n${shown(o)}`);
  },
  oneCombinedFinding(o, filePath, section) {
    assert.equal(o.sessions, 1, `expected finding in same conversation (1 session), got ${o.sessions}\n${shown(o)}`);
    assert.equal(o.feedbacks.length, 1, `expected 1 combined finding feedback, got ${o.feedbacks.length}\n${shown(o)}`);
    const fb = o.feedbacks[0];
    assert.ok(fb.includes(filePath), `combined finding does not name ${JSON.stringify(filePath)}\n${shown(o)}`);
    assert.ok(hasApproxLineCount(fb, o.package_lines), `combined finding does not report package line count (~${o.package_lines})\n${shown(o)}`);
    assert.equal(countOccurrences(fb, section), 1, `expected ${JSON.stringify(section)} once in combined finding, got ${countOccurrences(fb, section)}\n${shown(o)}`);
  },
  noRefusalAndResubmitPublishes(o) {
    assert.equal(o.refused, 0, `expected 0 submission_refused events, got ${o.refused}\n${shown(o)}`);
    assert.equal(o.published, true, `expected identical resubmission to publish\n${shown(o)}`);
    assert.equal(o.rounds, 2, `expected 2 rounds (finding then identical resubmission), got ${o.rounds}\n${shown(o)}`);
    assert.equal(o.feedbacks.length, 1, `expected exactly 1 finding before identical resubmission published, got ${o.feedbacks.length}\n${shown(o)}`);
  },
};

function controls(kind) {
  const goodPrompt = 'Size the proof to the change. Write the fewest scenarios that decide each requested behavior; a package far larger than the change is a signal to cut. A hand-written driver program is justified only when no existing step can observe the behavior, stated in ## Proof size. Do not copy into intent.md what the request already hold.';
  const oldPrompt = 'Add only what the request needs: no extra features, settings, abstractions or defensive behavior.';
  const base = (name, extra) => ({case: name, exit: 0, err: '<nil>', published: true, sessions: 1, rounds: 1, feedbacks: [], instructions: goodPrompt, refused: 0, package_lines: 150, stderr: '', ...extra});
  const driverPath = 'features/steps/is-even__driver/main.go';
  const driverObs = base('driver', {rounds: 2, feedbacks: [`Proof proportion finding: ${driverPath}. State the reason in ## Proof size.`], package_lines: 40});
  const largeObs = base('large', {rounds: 2, feedbacks: ['Proof proportion finding: 900 lines. State the reason in ## Proof size.'], package_lines: 900});
  const bothObs = base('driver-and-large', {rounds: 2, feedbacks: [`Proof proportion finding: ${driverPath}; 902 lines. State the reason in ## Proof size.`], package_lines: 902});
  const goldenOut = '=== RUN   TestPromptsAreByteEqualToTheElixirFunctions\n--- PASS: TestPromptsAreByteEqualToTheElixirFunctions (0.00s)\n=== RUN   TestShaperPolicyGolden\n--- PASS: TestShaperPolicyGolden (0.00s)\nPASS\nok  \tgithub.com/KogenAI/kogen-shaping/shape\t0.500s\n';
  const goldenGood = {command: 'go test', status: 0, error: '', output: goldenOut};
  const policyGood = JSON.stringify({prompt: goodPrompt, tools: {}});

  const goodChecks = [
    () => checks.promptGuidance(base('small')),
    () => checks.goldensAndPolicy(goldenGood, policyGood),
    () => checks.noFindingFirstPublishes(base('small')),
    () => checks.oneFindingNaming(driverObs, driverPath, '## Proof size'),
    () => checks.noRefusalAndResubmitPublishes(driverObs),
    () => checks.noFindingFirstPublishes(base('driver-with-reason')),
    () => checks.oneFindingLineCount(largeObs, '## Proof size'),
    () => checks.noRefusalAndResubmitPublishes(largeObs),
    () => checks.noFindingFirstPublishes(base('large-with-reason')),
    () => checks.oneCombinedFinding(bothObs, driverPath, '## Proof size'),
    () => checks.noRefusalAndResubmitPublishes(bothObs),
  ];
  const badChecks = [
    () => checks.promptGuidance(base('small', {instructions: oldPrompt})),
    () => checks.goldensAndPolicy({...goldenGood, status: 1, output: goldenOut.replace('--- PASS: TestShaperPolicyGolden', '--- FAIL: TestShaperPolicyGolden')}, policyGood),
    () => checks.goldensAndPolicy(goldenGood, JSON.stringify({prompt: oldPrompt, tools: {}})),
    () => checks.noFindingFirstPublishes(driverObs),
    () => checks.oneFindingNaming(base('driver'), driverPath, '## Proof size'),
    () => checks.noRefusalAndResubmitPublishes({...driverObs, refused: 1}),
    () => checks.noRefusalAndResubmitPublishes({...driverObs, published: false}),
    () => checks.oneFindingLineCount({...largeObs, feedbacks: ['Proof proportion finding: too big. State in ## Proof size.']}, '## Proof size'),
    () => checks.oneCombinedFinding({...bothObs, rounds: 3, feedbacks: [bothObs.feedbacks[0], bothObs.feedbacks[0]]}, driverPath, '## Proof size'),
    () => checks.oneCombinedFinding({...bothObs, feedbacks: [`Finding 1: ${driverPath} ## Proof size\nFinding 2: 902 lines ## Proof size`]}, driverPath, '## Proof size'),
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
  When('shape-proof-proportion: the {string} case is shaped externally', {timeout: 110000}, function (name) { this.spp = caseOf(name); });
  Then('shape-proof-proportion: the first shaper request instructions include the sizing, driver and non-duplication guidance', function () { checks.promptGuidance(this.spp); });
  Then('shape-proof-proportion: the prompt golden tests pass and shaper_policy_golden.json records the guidance', {timeout: 110000}, function () { checks.goldensAndPolicy(goldenRun(GOLDEN_TESTS), fs.readFileSync(POLICY_GOLDEN, 'utf8')); });
  Then('shape-proof-proportion: no finding is sent and the first submission publishes with no refusal', function () { checks.noFindingFirstPublishes(this.spp); });
  Then('shape-proof-proportion: the first submission gets one finding naming {string} and {string}', function (filePath, section) { checks.oneFindingNaming(this.spp, filePath, section); });
  Then('shape-proof-proportion: the first submission gets one finding naming the package line count and {string}', function (section) { checks.oneFindingLineCount(this.spp, section); });
  Then('shape-proof-proportion: the first submission gets one combined finding naming {string}, the package line count and {string} once', function (filePath, section) { checks.oneCombinedFinding(this.spp, filePath, section); });
  Then('shape-proof-proportion: no refusal is recorded and the identical resubmission publishes', function () { checks.noRefusalAndResubmitPublishes(this.spp); });
}
