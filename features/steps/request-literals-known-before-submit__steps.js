'use strict';
// Acceptance observer for request-literals-known-before-submit. Compiles the shape package's
// tests once with request-literals-known-before-submit__harness.js through a Go overlay to
// observe contextBlocks and check_package. Run directly with good or bad for observer controls.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');

const SLUG = 'request-literals-known-before-submit';
const TEST = 'TestRequestLiteralsKnownBeforeSubmitAcceptance';
const KEPT_NOT_CHECKED_ITEMS = [
  'whether the request supports each decision',
  'question classification',
  'contract review',
  'examples',
  'step self-check',
  'static checks',
  'readiness',
];
const CONTROLS_NOTE =
  'controls.json is not proposed: the contract review refuses with "controls.json does not exist" when the request asks for properties a step can observe (or write {"deferred":"<reason>","correct":{"files":{...}},"unproven":[{"scenario":"<exact title>","needs":"<path>"}]})';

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
  const source = path.join(dir, 'request_literals_known_before_submit_acceptance_test.go');
  fs.writeFileSync(source, require('./request-literals-known-before-submit__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({
    Replace: {[path.resolve('shape/request_literals_known_before_submit_acceptance_test.go')]: source},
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
    cwd: path.resolve('shape'), env: env({RLKBS_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024,
  });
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

function lastLineOf(text) {
  const lines = String(text || '').trimEnd().split('\n');
  return lines[lines.length - 1] || '';
}

function beforeLastLine(text) {
  const trimmed = String(text || '').trimEnd();
  const idx = trimmed.lastIndexOf('\n\nNot checked here');
  assert.ok(idx >= 0, `check_package answer missing Not checked here footer:\n${trimmed}`);
  return trimmed.slice(0, idx);
}

function gateSection(text, gate) {
  const marker = `\n\n[${gate}]\n`;
  const start = String(text || '').indexOf(marker);
  if (start < 0) return null;
  const body = String(text).slice(start + marker.length);
  const next = body.indexOf('\n\n');
  return next >= 0 ? body.slice(0, next) : body;
}

const checks = {
  firstInputHasLiteral(o, heading, value) {
    for (const [label, text] of [['contextBlocks', String(o.with_literals_context || '')], ['first shaper body', String(o.first_shaper_body || '')]]) {
      const reqIdx = text.indexOf('# Request');
      const headIdx = text.indexOf(heading);
      assert.ok(reqIdx >= 0, `${label} missing # Request`);
      assert.ok(headIdx > reqIdx, `${label} missing heading ${JSON.stringify(heading)} after # Request`);
      const after = text.slice(headIdx + heading.length);
      const blockEnd = after.indexOf('\n\n');
      const lines = (blockEnd >= 0 ? after.slice(0, blockEnd) : after).split('\n').filter(Boolean);
      assert.ok(lines.includes(value), `${label} heading block does not contain line ${JSON.stringify(value)}; lines=${JSON.stringify(lines)}`);
      assert.ok(lines.includes('width: 80'), `${label} heading block does not contain fenced literal "width: 80"; lines=${JSON.stringify(lines)}`);
    }
  },
  plainFirstInputOmits(o, heading) {
    const plain = String(o.plain_context || '');
    assert.ok(plain.includes('# Request'), 'plain context missing # Request');
    assert.ok(!plain.includes(heading), `plain request context unexpectedly contains ${JSON.stringify(heading)}`);
  },
  missingLiteralSection(o, value, statusText) {
    const ans = String(o.without_literals || '');
    const sec = gateSection(ans, 'literal_check');
    assert.ok(sec !== null, `check_package answer missing [literal_check] section:\n${ans}`);
    const matchLines = sec.split('\n').filter(l => l.includes(`literal: ${value} `) && l.includes(statusText));
    assert.equal(matchLines.length, 1, `expected 1 line for ${value} with ${statusText} in [literal_check], got ${matchLines.length}:\n${sec}`);
    for (const field of ['source: request', `source_quote: "${value}"`, 'why:']) {
      assert.ok(matchLines[0].includes(field), `literal_check line missing ${JSON.stringify(field)}:\n${matchLines[0]}`);
    }
  },
  duplicateLiteralListedOnce(o, value) {
    const ans = String(o.with_duplicate_literals || '');
    const sec = gateSection(ans, 'literal_check');
    assert.ok(sec !== null, `check_package answer with duplicate literals missing [literal_check] section:\n${ans}`);
    const matchLines = sec.split('\n').filter(l => l.includes(`literal: ${value} `));
    assert.equal(matchLines.length, 1, `expected ${value} once in [literal_check] when also passed in literals, got ${matchLines.length}:\n${sec}`);
  },
  cleanAnswer(o, want) {
    const ans = String(o.answer || '');
    assert.ok(ans.includes(want), `expected check_package answer to contain ${JSON.stringify(want)}, got:\n${ans}`);
    assert.equal(gateSection(ans, 'literal_check'), null, `clean answer unexpectedly had [literal_check]:\n${ans}`);
  },
  plainMatchesBaseline(o) {
    const cleanBody = beforeLastLine(o.clean_answer);
    const wantClean =
      'check_package: no deterministic problem found. Nothing was submitted and no model was called; this is not a submission attempt.\n\nNotes:\n' +
      CONTROLS_NOTE;
    assert.equal(cleanBody, wantClean, `plain clean body differs from baseline:\ngot:  ${cleanBody}\nwant: ${wantClean}`);
    const badBody = beforeLastLine(o.bad_answer);
    assert.ok(badBody.includes('check_package: 1 deterministic problem(s) in 1 gate(s).'), `plain bad body header unexpected:\n${badBody}`);
    assert.ok(gateSection(o.bad_answer, 'contract_review') !== null, `plain bad answer missing [contract_review]:\n${o.bad_answer}`);
    assert.equal(gateSection(o.bad_answer, 'literal_check'), null, `plain bad answer unexpectedly has [literal_check]:\n${o.bad_answer}`);
  },
  lastLineUpdated(o, forbidden) {
    const answers = [o.without_literals, o.with_duplicate_literals, o.answer, o.clean_answer, o.bad_answer].filter(Boolean);
    assert.ok(answers.length > 0, 'no check_package answer recorded to inspect last line');
    for (const ans of answers) {
      const last = lastLineOf(ans);
      assert.ok(last.startsWith('Not checked here'), `last line does not start with "Not checked here": ${last}`);
      assert.ok(!last.includes(forbidden), `last line still contains ${JSON.stringify(forbidden)}: ${last}`);
      for (const item of KEPT_NOT_CHECKED_ITEMS) {
        assert.ok(last.includes(item), `last line lost item ${JSON.stringify(item)}: ${last}`);
      }
    }
  },
  noSideEffects(o) {
    assert.equal(o.refusals, 0, `expected 0 submission_refused events, got ${o.refusals}`);
    assert.equal(o.model_calls, 0, `expected 0 model check calls, got ${o.model_calls}`);
    assert.equal(o.wrote_intent, false, 'check_package unexpectedly wrote intent.md to the checkout');
  },
};

function controls(kind) {
  const footer = 'Not checked here (needs a model or a run; submit decides): whether the request supports each decision, question classification, contract review, examples, step self-check, static checks, readiness.';
  const oldFooter = 'Not checked here (needs a model or a run; submit decides): whether the request supports each decision, question classification, request literals you did not pass in literals, contract review, examples, step self-check, static checks, readiness.';
  const litLine = 'literal: --max-width 80 | source: request | source_quote: "--max-width 80" | status: missing | why: the request writes this as code';
  const missingAns = `check_package: 2 deterministic problem(s) in 1 gate(s). Nothing was submitted and no model was called; this is not a submission attempt. Fix all of them before submit.\n\n[literal_check]\nLiteral check: 1 required literal values are not carried exactly by the package\n${litLine}\n\nNotes:\n${CONTROLS_NOTE}\n\n${footer}`;
  const cleanAns = `check_package: no deterministic problem found. Nothing was submitted and no model was called; this is not a submission attempt.\n\nNotes:\n${CONTROLS_NOTE}\n\n${footer}`;
  const badAns = `check_package: 1 deterministic problem(s) in 1 gate(s). Nothing was submitted and no model was called; this is not a submission attempt. Fix all of them before submit.\n\n[contract_review]\ninvalid JSON\n\n${footer}`;
  const goodFirst = {
    with_literals_context: '# Request\n\nFormat output with `--max-width 80`.\n\nThe package states each of these request values unchanged:\n--max-width 80\nwidth: 80\n\n# The Intent to write\n',
    first_shaper_body: '# Request\n\nFormat output with `--max-width 80`.\n\nThe package states each of these request values unchanged:\n--max-width 80\nwidth: 80\n\n# The Intent to write\n',
    plain_context: '# Request\n\nAdd calc.is_even(n).\n\n# The Intent to write\n',
  };
  const goodMissing = {without_literals: missingAns, with_duplicate_literals: missingAns, refusals: 0, model_calls: 0, wrote_intent: false};
  const goodPresent = {answer: cleanAns, refusals: 0, model_calls: 0, wrote_intent: false};
  const goodPlain = {clean_answer: cleanAns, bad_answer: badAns, refusals: 0, model_calls: 0, wrote_intent: false};

  const goodChecks = [
    () => checks.firstInputHasLiteral(goodFirst, 'The package states each of these request values unchanged:', '--max-width 80'),
    () => checks.plainFirstInputOmits(goodFirst, 'The package states each of these request values unchanged:'),
    () => checks.missingLiteralSection(goodMissing, '--max-width 80', 'status: missing'),
    () => checks.duplicateLiteralListedOnce(goodMissing, '--max-width 80'),
    () => checks.lastLineUpdated(goodMissing, 'request literals you did not pass in literals'),
    () => checks.noSideEffects(goodMissing),
    () => checks.cleanAnswer(goodPresent, 'check_package: no deterministic problem found'),
    () => checks.lastLineUpdated(goodPresent, 'request literals you did not pass in literals'),
    () => checks.noSideEffects(goodPresent),
    () => checks.plainMatchesBaseline(goodPlain),
    () => checks.lastLineUpdated(goodPlain, 'request literals you did not pass in literals'),
  ];
  const badChecks = [
    () => checks.firstInputHasLiteral({...goodFirst, with_literals_context: '# Request\n\nFormat.\n\n# The Intent to write\n'}, 'The package states each of these request values unchanged:', '--max-width 80'),
    () => checks.plainFirstInputOmits({...goodFirst, plain_context: goodFirst.with_literals_context}, 'The package states each of these request values unchanged:'),
    () => checks.missingLiteralSection({...goodMissing, without_literals: cleanAns}, '--max-width 80', 'status: missing'),
    () => checks.duplicateLiteralListedOnce({...goodMissing, with_duplicate_literals: missingAns.replace(litLine, `${litLine}\n${litLine}`)}, '--max-width 80'),
    () => checks.cleanAnswer({...goodPresent, answer: missingAns}, 'check_package: no deterministic problem found'),
    () => checks.plainMatchesBaseline({...goodPlain, clean_answer: missingAns}),
    () => checks.lastLineUpdated({...goodPlain, clean_answer: cleanAns.replace(footer, oldFooter)}, 'request literals you did not pass in literals'),
    () => checks.noSideEffects({...goodMissing, refusals: 1}),
    () => checks.noSideEffects({...goodMissing, model_calls: 1}),
    () => checks.noSideEffects({...goodMissing, wrote_intent: true}),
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
  const P = 'request-literals-known-before-submit: ';
  When(P + 'the {string} case is observed', {timeout: 110000}, function (name) {
    this.requestLiteralsKnownBeforeSubmit = caseOf(name);
  });
  Then(P + 'the first input contains {string} followed by a line holding {string}', function (heading, value) {
    checks.firstInputHasLiteral(this.requestLiteralsKnownBeforeSubmit, heading, value);
  });
  Then(P + 'the first input for a plain request omits {string}', function (heading) {
    checks.plainFirstInputOmits(this.requestLiteralsKnownBeforeSubmit, heading);
  });
  Then(P + 'the check_package answer without literals has a literal_check section naming {string} with {string}', function (value, statusText) {
    checks.missingLiteralSection(this.requestLiteralsKnownBeforeSubmit, value, statusText);
  });
  Then(P + 'passing {string} in literals lists it once in the literal_check section', function (value) {
    checks.duplicateLiteralListedOnce(this.requestLiteralsKnownBeforeSubmit, value);
  });
  Then(P + 'the check_package answer returns {string}', function (want) {
    checks.cleanAnswer(this.requestLiteralsKnownBeforeSubmit, want);
  });
  Then(P + 'the plain-request check_package answers match the baseline before the last line', function () {
    checks.plainMatchesBaseline(this.requestLiteralsKnownBeforeSubmit);
  });
  Then(P + 'the last line does not contain {string} and keeps the other items', function (forbidden) {
    checks.lastLineUpdated(this.requestLiteralsKnownBeforeSubmit, forbidden);
  });
  Then(P + 'check_package recorded 0 submission_refused events, called 0 models and wrote nothing', function () {
    checks.noSideEffects(this.requestLiteralsKnownBeforeSubmit);
  });
}
