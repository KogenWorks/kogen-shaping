'use strict';
// Acceptance of request-check-no-word-list. Compiles the shape package's tests once with
// request-check-no-word-list__harness.js through a Go overlay to observe requestFindings,
// checkRequest/Shape and contextBlocks, and separately compiles and runs the retained
// shape request-check tests. Run directly with good or bad to verify the observer controls.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');

const SLUG = 'request-check-no-word-list';
const TEST = 'TestRequestCheckNoWordListAcceptance';
const RETAINED_TESTS = [
  'TestRequestFindingsOutcomes',
  'TestRequestNamingAFileNotInTheCheckoutIsNotRefused',
  'TestRepairProtectedDemands',
  'TestExplicitBoundaryProblems',
  'TestRequestFindingsUnlandedPrerequisite',
  'TestRequestParagraphAfterBlankLineEndsTheList',
  'TestRequestLazyLineAfterIndentedContinuation',
  'TestRequestScenarioNamesAreWhatTheBoundaryCheckRequires',
  'TestContextBlocksTellTheShaperTheScenarioNames',
];
const RETAINED_SOURCE_MARKERS = [
  '"long name"',
  'Depends-on: product-index',
  '"same words"',
  '"wrapped item line"',
  'func TestRequestParagraphAfterBlankLineEndsTheList(',
];
const ALL_OUTCOMES_REQUEST =
  'Add it to `calc.js`.\n\n## Acceptance\n1. Evenness. Outcome: is_even(4) returns true.\n2. Oddness. Outcome: is_even(3) returns false.\n';
const NO_OUTCOME_REQUEST =
  'Update the CLI.\n\n## Acceptance\n1. Existing behavior. Outcome: the command exits 0.\n2. The flag.\n';

let observed;
let retainedObserved;

function env(extra) {
  const e = {...process.env, ...extra};
  for (const k of Object.keys(e)) if (k.startsWith('KOGEN_ACCEPTANCE_')) delete e[k];
  return e;
}

function observe() {
  if (observed) return observed;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), SLUG + '-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const source = path.join(dir, 'request_check_no_word_list_acceptance_test.go');
  fs.writeFileSync(source, require('./request-check-no-word-list__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({
    Replace: {[path.resolve('shape/request_check_no_word_list_acceptance_test.go')]: source},
  }));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {
    env: env(), encoding: 'utf8', timeout: 100000,
  });
  if (b.status !== 0) {
    observed = {error: `${TEST}: go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`};
    return observed;
  }
  const out = path.join(dir, 'observations.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {
    cwd: path.resolve('shape'), env: env({RCNW_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024,
  });
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + TEST + ' ') || !fs.existsSync(out)) {
    observed = {error: `${TEST}: shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}\n${text.slice(-20000)}`};
    return observed;
  }
  observed = {cases: JSON.parse(fs.readFileSync(out, 'utf8'))};
  return observed;
}

function observeRetained() {
  if (retainedObserved) return retainedObserved;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), SLUG + '-retained-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-o', bin, './shape'], {
    env: env(), encoding: 'utf8', timeout: 100000,
  });
  const sourcePath = path.resolve('shape/request_check_test.go');
  const source = fs.existsSync(sourcePath) ? fs.readFileSync(sourcePath, 'utf8') : '';
  if (b.status !== 0) {
    retainedObserved = {
      command: 'go test -c -vet=off ./shape',
      exit: b.status,
      output: (b.stdout || '') + (b.stderr || ''),
      source,
    };
    return retainedObserved;
  }
  const pattern = '^(' + RETAINED_TESTS.join('|') + ')$';
  const args = ['-test.run', pattern, '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {
    cwd: path.resolve('shape'), env: env(), encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024,
  });
  retainedObserved = {
    command: `shape.test ${args.join(' ')} (package ./shape)`,
    exit: r.status,
    output: (r.stdout || '') + (r.stderr || ''),
    source,
  };
  return retainedObserved;
}

function caseOf(name) {
  const o = observe();
  if (o.error) throw new Error(o.error);
  assert.ok(o.cases[name], `${TEST} recorded no case ${JSON.stringify(name)}; recorded: ${Object.keys(o.cases).join(', ')}`);
  return o.cases[name];
}

function extractBetweenRequestAndIntent(contextText) {
  const startMarker = '# Request\n\n';
  const endMarker = '\n# The Intent to write\n\n';
  const start = contextText.indexOf(startMarker);
  const end = contextText.indexOf(endMarker);
  assert.ok(start >= 0, 'shaper context missing "# Request\\n\\n" marker');
  assert.ok(end > start, 'shaper context missing "\\n# The Intent to write\\n\\n" marker');
  return contextText.slice(start, end + endMarker.length);
}

const checks = {
  findingCount(o, want) {
    const got = Array.isArray(o.findings) ? o.findings.length : -1;
    assert.equal(got, want, `expected ${want} findings from requestFindings, got ${got}: ${JSON.stringify(o.findings)}`);
  },
  findingContains(o, substr) {
    const list = Array.isArray(o.findings) ? o.findings : [];
    assert.ok(
      list.some(f => f.includes(substr)),
      `expected a finding containing ${JSON.stringify(substr)}, got ${JSON.stringify(list)}`,
    );
  },
  callCount(o, want) {
    assert.equal(o.calls, want, `expected fake shaper client to record ${want} call(s), got ${o.calls}; output:\n${String(o.output || '').slice(-1500)}`);
  },
  noRefusal(o, marker) {
    assert.equal(o.refused, false, `expected no ${marker} refusal, but got output:\n${String(o.output || '').slice(-1500)}`);
    assert.ok(!String(o.output || '').includes(marker), `expected output not to contain ${marker}`);
  },
  contextHasNoOutcomeNote(o, itemNum, itemText) {
    const section = extractBetweenRequestAndIntent(String(o.context_text || ''));
    const prefix = '# Request\n\n' + NO_OUTCOME_REQUEST + '\n\n' +
      'acceptance.feature declares one Scenario for each of these names, copied exactly:\n"Existing behavior"\n\n';
    const suffix = '\n# The Intent to write\n\n';
    assert.ok(section.startsWith(prefix), 'shaper context missing expected request and scenario-names prefix');
    assert.ok(section.endsWith(suffix), 'shaper context missing expected Intent section suffix');
    const note = section.slice(prefix.length, section.length - suffix.length).trim();
    assert.ok(note.length > 0, 'shaper context added no note for the missing-outcome item');
    assert.ok(note.includes(itemNum), `missing-outcome note does not name item ${JSON.stringify(itemNum)}:\n${note}`);
    assert.ok(note.includes(itemText), `missing-outcome note does not include item text ${JSON.stringify(itemText)}:\n${note}`);
    assert.ok(!note.includes('Existing behavior'), `missing-outcome note unexpectedly lists an item that already has Outcome:\n${note}`);
    assert.ok(/outcome/i.test(note), `missing-outcome note does not instruct the shaper to state the item's outcome:\n${note}`);
    assert.ok(/question/i.test(note), `missing-outcome note does not instruct the shaper to ask a question if none is stated:\n${note}`);
    assert.ok(String(o.shaper_body || '').includes(itemText) && String(o.shaper_body || '').includes(note),
      'actual request body sent to fake shaper client does not include the missing-outcome note');
  },
  contextMatchesBaseline(o) {
    const section = extractBetweenRequestAndIntent(String(o.context_text || ''));
    const expected = '# Request\n\n' + ALL_OUTCOMES_REQUEST + '\n\n' +
      'acceptance.feature declares one Scenario for each of these names, copied exactly:\n"Evenness"\n"Oddness"\n\n' +
      'The package states each of these request values unchanged:\ncalc.js\n\n' +
      '\n# The Intent to write\n\n';
    assert.equal(section, expected, `shaper context with all Outcome items differs from baseline:\ngot:\n${section}\nwant:\n${expected}`);
  },
  retainedTestsPass(r) {
    assert.equal(r.exit, 0, `retained shape tests failed (${r.command}, exit=${r.exit}):\n${String(r.output || '').slice(-4000)}`);
    const out = String(r.output || '');
    for (const name of RETAINED_TESTS) {
      const passed = out.includes(`--- PASS: ${name} `);
      const skipped = out.includes(`--- SKIP: ${name} `);
      const failed = out.includes(`--- FAIL: ${name} `);
      const outcome = failed ? 'failed' : skipped ? 'skipped' : 'absent or ran zero times';
      assert.ok(passed, `required retained test ${name} did not pass (${outcome}) when running ${r.command}`);
    }
    const src = String(r.source || '');
    for (const marker of RETAINED_SOURCE_MARKERS) {
      assert.ok(src.includes(marker), `shape/request_check_test.go is missing retained test marker ${JSON.stringify(marker)}`);
    }
    assert.ok(!src.includes('states no observable outcome'),
      'shape/request_check_test.go still asserts the removed "states no observable outcome" refusal');
  },
};

function controls(kind) {
  const note = 'These numbered acceptance items have no `Outcome:` clause; state each item\'s observable outcome in acceptance.feature from its text, and submit a `questions` entry if the item truly states none:\n- item 2: The flag.\n\n';
  const noOutcomeCtx = '# Request\n\n' + NO_OUTCOME_REQUEST + '\n\n' +
    'acceptance.feature declares one Scenario for each of these names, copied exactly:\n"Existing behavior"\n\n' +
    note + '\n# The Intent to write\n\n';
  const allOutcomesCtx = '# Request\n\n' + ALL_OUTCOMES_REQUEST + '\n\n' +
    'acceptance.feature declares one Scenario for each of these names, copied exactly:\n"Evenness"\n"Oddness"\n\n' +
    'The package states each of these request values unchanged:\ncalc.js\n\n' +
    '\n# The Intent to write\n\n';
  const realGoTestOutput = [
    '=== RUN   TestRequestFindingsOutcomes',
    '--- PASS: TestRequestFindingsOutcomes (0.00s)',
    '=== RUN   TestRequestNamingAFileNotInTheCheckoutIsNotRefused',
    '--- PASS: TestRequestNamingAFileNotInTheCheckoutIsNotRefused (0.00s)',
    '=== RUN   TestRepairProtectedDemands',
    '--- PASS: TestRepairProtectedDemands (0.00s)',
    '=== RUN   TestExplicitBoundaryProblems',
    '--- PASS: TestExplicitBoundaryProblems (0.00s)',
    '=== RUN   TestRequestFindingsUnlandedPrerequisite',
    '--- PASS: TestRequestFindingsUnlandedPrerequisite (0.57s)',
    '=== RUN   TestRequestParagraphAfterBlankLineEndsTheList',
    '--- PASS: TestRequestParagraphAfterBlankLineEndsTheList (0.00s)',
    '=== RUN   TestRequestLazyLineAfterIndentedContinuation',
    '--- PASS: TestRequestLazyLineAfterIndentedContinuation (0.00s)',
    '=== RUN   TestRequestScenarioNamesAreWhatTheBoundaryCheckRequires',
    '--- PASS: TestRequestScenarioNamesAreWhatTheBoundaryCheckRequires (0.00s)',
    '=== RUN   TestContextBlocksTellTheShaperTheScenarioNames',
    '--- PASS: TestContextBlocksTellTheShaperTheScenarioNames (0.10s)',
    'PASS',
  ].join('\n');
  const goodSource = RETAINED_SOURCE_MARKERS.join('\n');
  const goodQuoted = {findings: [], calls: 1, refused: false, output: ''};
  const goodNoOutcome = {findings: [], calls: 1, refused: false, output: '', context_text: noOutcomeCtx, shaper_body: noOutcomeCtx};
  const goodAllOutcomes = {findings: [], calls: 1, refused: false, output: '', context_text: allOutcomesCtx};
  const goodLong = {findings: ['scenario 1 (request line 4) has a 249-character name: ...'], calls: 0, refused: true, output: 'request/needs_rewrite:'};
  const goodDep = {findings: ['`Depends-on: product-index` names a prerequisite that is not in this checkout\'s history'], calls: 0, refused: true, output: 'request/needs_rewrite:'};
  const goodSame = {findings: ['scenarios 1 (request line 4) and 2 (request line 5) have the same observable outcome: ...'], calls: 0, refused: true, output: 'request/needs_rewrite:'};
  const goodRetained = {command: 'shape.test -test.run ...', exit: 0, output: realGoTestOutput, source: goodSource};

  const goodChecks = [
    () => checks.findingCount(goodQuoted, 0),
    () => checks.callCount(goodQuoted, 1),
    () => checks.noRefusal(goodNoOutcome, 'request/needs_rewrite'),
    () => checks.contextHasNoOutcomeNote(goodNoOutcome, '2', 'The flag.'),
    () => checks.contextMatchesBaseline(goodAllOutcomes),
    () => checks.findingContains(goodLong, 'has a 249-character name'),
    () => checks.callCount(goodLong, 0),
    () => checks.findingContains(goodDep, '`Depends-on: product-index` names a prerequisite that is not in this checkout\'s history'),
    () => checks.findingContains(goodSame, 'have the same observable outcome'),
    () => checks.retainedTestsPass(goodRetained),
  ];
  const badChecks = [
    () => checks.findingCount({...goodQuoted, findings: ['scenario 1 states no observable outcome']}, 0),
    () => checks.callCount({...goodQuoted, calls: 0}, 1),
    () => checks.noRefusal({...goodNoOutcome, refused: true, output: 'request/needs_rewrite:'}, 'request/needs_rewrite'),
    () => checks.contextHasNoOutcomeNote({...goodNoOutcome, context_text: noOutcomeCtx.replace(note, '')}, '2', 'The flag.'),
    () => checks.contextHasNoOutcomeNote({...goodNoOutcome, shaper_body: 'missing note'}, '2', 'The flag.'),
    () => checks.contextMatchesBaseline({...goodAllOutcomes, context_text: allOutcomesCtx.replace('\n# The Intent to write', 'Extra note\n\n\n# The Intent to write')}),
    () => checks.findingContains({...goodLong, findings: []}, 'has a 249-character name'),
    () => checks.findingContains({...goodDep, findings: []}, '`Depends-on: product-index` names a prerequisite that is not in this checkout\'s history'),
    () => checks.findingContains({...goodSame, findings: []}, 'have the same observable outcome'),
    () => checks.retainedTestsPass({...goodRetained, exit: 1}),
    () => checks.retainedTestsPass({...goodRetained, output: realGoTestOutput.replace('--- PASS: TestRequestFindingsOutcomes (0.00s)', '')}),
    () => checks.retainedTestsPass({...goodRetained, source: goodSource + '\nstates no observable outcome'}),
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
  const P = 'request-check-no-word-list: ';
  When(P + 'the {string} case is observed', {timeout: 110000}, function (name) { this.rcnw = caseOf(name); });
  When(P + 'the retained shape request-check tests are run', {timeout: 110000}, function () { this.rcnwRetained = observeRetained(); });
  Then(P + 'requestFindings returns {int} findings', function (n) { checks.findingCount(this.rcnw, n); });
  Then(P + 'requestFindings returns a finding containing {string}', function (s) { checks.findingContains(this.rcnw, s); });
  Then(P + 'the fake shaper client records {int} call(s)', function (n) { checks.callCount(this.rcnw, n); });
  Then(P + 'no {string} refusal is printed', function (m) { checks.noRefusal(this.rcnw, m); });
  Then(P + 'the shaper context includes a note naming item {string} and {string} to state its outcome or ask a question', function (num, text) {
    checks.contextHasNoOutcomeNote(this.rcnw, num, text);
  });
  Then(P + 'the shaper context matches the baseline byte-for-byte with no extra note', function () {
    checks.contextMatchesBaseline(this.rcnw);
  });
  Then(P + 'the retained tests pass with long-name, Depends-on, same-outcome, wrapped and note-after-list cases intact', function () {
    checks.retainedTestsPass(this.rcnwRetained);
  });
}
