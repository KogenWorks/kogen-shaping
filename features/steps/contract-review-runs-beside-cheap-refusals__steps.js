'use strict';
const assert = require('assert/strict');
const cp = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

const root = process.cwd();
const driver = path.join(root, 'features/steps/contract-review-runs-beside-cheap-refusals__driver/observe_test.go');
let directory;
let binary;
const cache = {};

function build() {
  directory = fs.mkdtempSync(path.join(os.tmpdir(), 'crbcr-'));
  const target = path.join(directory, 'observe_test.go');
  fs.writeFileSync(target, fs.readFileSync(driver, 'utf8').replace('//go:build ignore\n\n', ''));
  const overlay = path.join(directory, 'overlay.json');
  fs.writeFileSync(
    overlay,
    JSON.stringify({
      Replace: {
        [path.join(root, 'shape/contract_review_runs_beside_cheap_refusals_observation_test.go')]: target,
      },
    })
  );
  binary = path.join(directory, 'observe');
  const r = cp.spawnSync('go', ['test', '-overlay', overlay, '-c', '-o', binary, './shape'], {
    cwd: root,
    encoding: 'utf8',
    timeout: 240000,
  });
  assert.equal(r.status, 0, 'observation driver compilation failed: ' + r.stdout + r.stderr);
}

function observe(mode) {
  if (cache[mode]) return cache[mode];
  if (!binary) build();
  const output = path.join(directory, mode + '.json');
  const r = cp.spawnSync(binary, ['-test.run=^TestContractReviewRunsBesideCheapRefusalsObservation$'], {
    cwd: path.join(root, 'shape'),
    env: { ...process.env, CRBCR_MODE: mode, CRBCR_OUT: output },
    encoding: 'utf8',
    timeout: 120000,
  });
  assert.equal(r.status, 0, 'driver execution failed for ' + mode + ': ' + r.stdout + r.stderr);
  assert.ok(fs.existsSync(output), 'observation driver produced no result for ' + mode);
  cache[mode] = JSON.parse(fs.readFileSync(output, 'utf8'));
  return cache[mode];
}

function cleanup() {
  if (directory) {
    fs.rmSync(directory, { recursive: true, force: true });
  }
  directory = undefined;
  binary = undefined;
}

function assertOrderedFeedback(result, firstText, secondText) {
  const fed = result.first_feedback || '';
  const i = fed.indexOf(firstText);
  const j = fed.indexOf(secondText);
  assert.ok(i >= 0, 'first feedback lacks ' + JSON.stringify(firstText) + ':\n' + fed);
  assert.ok(j >= 0, 'first feedback lacks ' + JSON.stringify(secondText) + ':\n' + fed);
  assert.ok(i < j, 'expected ' + JSON.stringify(firstText) + ' before ' + JSON.stringify(secondText) + ':\n' + fed);
}

function assertRound1Counts(result, wantReviews, wantWrong) {
  assert.equal(result.round1_contract_reviews, wantReviews, 'round 1 contract_review events');
  assert.equal(result.round1_wrong_impl_checks, wantWrong, 'round 1 wrong_implementation_check events');
}

function assertSharedRound1Total(result) {
  const totals = result.round1_refusal_totals || [];
  assert.equal(totals.length, 2, 'expected 2 submission_refused events in round 1, got ' + JSON.stringify(totals));
  assert.equal(totals[0], totals[1], 'expected both submission_refused events in round 1 to share total: ' + JSON.stringify(totals));
}

if (require.main === module) {
  const [, , mode, filePath] = process.argv;
  const data = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  let passed = true;
  try {
    assertOrderedFeedback(data, 'Literal check: ', 'Contract check: ');
    assertRound1Counts(data, 1, 0);
    assertSharedRound1Total(data);
    assert.equal(data.total_contract_reviews, 1, 'total contract_review events');
  } catch (err) {
    passed = false;
  }
  if (mode === 'good') {
    if (!passed) {
      process.stderr.write('observer unexpectedly rejected good fixture\n');
      process.exit(1);
    }
    process.stdout.write('observer accepted\n');
    process.exit(0);
  }
  if (mode === 'bad') {
    if (passed) {
      process.stderr.write('observer unexpectedly accepted bad fixture\n');
      process.exit(0);
    }
    process.stdout.write('observer rejected\n');
    process.exit(1);
  }
  process.stderr.write('usage: node steps.js <good|bad> <fixture.json>\n');
  process.exit(2);
} else {
  const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');

  Given('contract-review-runs-beside-cheap-refusals: the local scripted fixture is available', function () {
    assert.ok(fs.existsSync(driver), 'missing driver: ' + driver);
  });

  When('contract-review-runs-beside-cheap-refusals: the {string} draft is checked', function (mode) {
    this.crbcrMode = mode;
    this.crbcrResult = observe(mode);
  });

  Then(
    'contract-review-runs-beside-cheap-refusals: the first feedback contains {string} before {string}',
    function (firstText, secondText) {
      assertOrderedFeedback(this.crbcrResult, firstText, secondText);
    }
  );

  Then(
    'contract-review-runs-beside-cheap-refusals: round 1 records {int} contract_review event and {int} wrong_implementation_check events',
    function (wantReviews, wantWrong) {
      assertRound1Counts(this.crbcrResult, wantReviews, wantWrong);
    }
  );

  Then(
    'contract-review-runs-beside-cheap-refusals: round 1 records {int} contract_review event and {int} wrong_implementation_check event',
    function (wantReviews, wantWrong) {
      assertRound1Counts(this.crbcrResult, wantReviews, wantWrong);
    }
  );

  Then(
    'contract-review-runs-beside-cheap-refusals: both submission_refused events of round 1 share the same total',
    function () {
      assertSharedRound1Total(this.crbcrResult);
    }
  );

  Then(
    'contract-review-runs-beside-cheap-refusals: resubmitting the same package records no second contract_review event',
    function () {
      assert.equal(this.crbcrResult.total_contract_reviews, 1, 'total contract_review events across resubmission');
    }
  );

  Then(
    'contract-review-runs-beside-cheap-refusals: the second round with unchanged review input reuses the cached review',
    function () {
      assert.equal(this.crbcrResult.total_contract_reviews, 1, 'total contract_review events across rounds');
      assert.ok(
        (this.crbcrResult.stderr || '').includes('kogen: contract review reused: review input unchanged'),
        'stderr lacked cache reuse progress line:\n' + (this.crbcrResult.stderr || '')
      );
    }
  );

  Then('contract-review-runs-beside-cheap-refusals: no contract_review event is recorded', function () {
    assert.equal(this.crbcrResult.total_contract_reviews, 0, 'expected 0 contract_review events');
  });

  Then(
    'contract-review-runs-beside-cheap-refusals: the first feedback contains {string} and {string}',
    function (firstText, secondText) {
      const fed = this.crbcrResult.first_feedback || '';
      assert.ok(fed.includes(firstText), 'first feedback lacks ' + JSON.stringify(firstText) + ':\n' + fed);
      assert.ok(fed.includes(secondText), 'first feedback lacks ' + JSON.stringify(secondText) + ':\n' + fed);
    }
  );

  AfterAll(cleanup);
}
