'use strict';
const assert = require('assert/strict');
const cp = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

const root = process.cwd();
const driver = path.join(root, 'features/steps/shape-writes-run-record__driver/observe_test.go');
let directory;
let binary;
const cache = {};

function build() {
  directory = fs.mkdtempSync(path.join(os.tmpdir(), 'swrr-'));
  const target = path.join(directory, 'observe_test.go');
  fs.writeFileSync(target, fs.readFileSync(driver, 'utf8').replace('//go:build ignore\n\n', ''));
  const overlay = path.join(directory, 'overlay.json');
  fs.writeFileSync(
    overlay,
    JSON.stringify({
      Replace: {
        [path.join(root, 'shape/shape_writes_run_record_observation_test.go')]: target,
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
  const r = cp.spawnSync(binary, ['-test.run=^TestShapeWritesRunRecordObservation$'], {
    cwd: path.join(root, 'shape'),
    env: { ...process.env, SWRR_MODE: mode, SWRR_OUT: output },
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

function eventsNamed(rec, name) {
  return (rec.events || []).filter((e) => e.event === name);
}

function assertSingleRecord(records, label) {
  assert.ok(
    Array.isArray(records) && records.length === 1,
    label + ': expected 1 record file under .kogen/local/records, got ' + (Array.isArray(records) ? records.length : typeof records)
  );
  return records[0];
}

function assertStartAndEnd(rec, wantCommand, wantOutcome) {
  const starts = eventsNamed(rec, 'run_start');
  assert.equal(starts.length, 1, 'expected 1 run_start event, got ' + starts.length);
  assert.equal(starts[0].command, wantCommand, 'run_start command');
  const ends = eventsNamed(rec, 'run_end');
  assert.equal(ends.length, 1, 'expected 1 run_end event, got ' + ends.length);
  assert.equal(ends[0].outcome, wantOutcome, 'run_end outcome');
}

function assertRoundCount(rec, wantCount) {
  const rounds = eventsNamed(rec, 'round');
  assert.equal(rounds.length, wantCount, 'expected ' + wantCount + ' round events, got ' + rounds.length);
}

function assertRound2Gates(rec) {
  const rounds = eventsNamed(rec, 'round');
  assert.ok(rounds.length >= 2, 'expected at least 2 round events, got ' + rounds.length);
  const gates = rounds[1].gates;
  assert.ok(Array.isArray(gates) && gates.length >= 3, 'round 2 gates must be an ordered list with at least 3 entries, got ' + JSON.stringify(gates));
  const validResults = new Set(['passed', 'refused', 'skipped', 'reused']);
  let refIdx = -1;
  for (let i = 0; i < gates.length; i++) {
    const g = gates[i];
    const res = g && (g.result !== undefined ? g.result : g.status);
    assert.ok(validResults.has(res), 'round 2 gate ' + i + ' has invalid result: ' + JSON.stringify(g));
    const ms = g && (g.wall_ms !== undefined ? g.wall_ms : g.ms !== undefined ? g.ms : g.elapsed_ms);
    assert.ok(typeof ms === 'number' && Number.isFinite(ms) && ms >= 0, 'round 2 gate ' + i + ' missing non-negative milliseconds: ' + JSON.stringify(g));
    if (res === 'refused') {
      assert.equal(refIdx, -1, 'round 2 gates has multiple refused entries: ' + JSON.stringify(gates));
      refIdx = i;
    }
  }
  assert.ok(refIdx > 0, 'round 2 refusing gate must have at least one gate before it: ' + JSON.stringify(gates));
  assert.ok(refIdx < gates.length - 1, 'round 2 refusing gate must not be the last gate: ' + JSON.stringify(gates));
  for (let i = 0; i < refIdx; i++) {
    const res = gates[i].result !== undefined ? gates[i].result : gates[i].status;
    assert.equal(res, 'passed', 'round 2 gate ' + i + ' before refusing gate must be passed, got ' + JSON.stringify(gates[i]));
  }
  for (let i = refIdx + 1; i < gates.length; i++) {
    const res = gates[i].result !== undefined ? gates[i].result : gates[i].status;
    assert.equal(res, 'skipped', 'round 2 gate ' + i + ' after refusing gate must be skipped, got ' + JSON.stringify(gates[i]));
  }
}

function assertRound3Feedback(rec, expectedFeedback) {
  assert.ok(typeof expectedFeedback === 'string' && expectedFeedback.split('\n').length > 6, 'expected round 3 feedback to have more than 6 lines');
  const rounds = eventsNamed(rec, 'round');
  assert.ok(rounds.length >= 3, 'expected at least 3 round events, got ' + rounds.length);
  const fbPath = rounds[2].feedback;
  const prefix = '.kogen/local/records/' + rec.id + '/';
  assert.ok(typeof fbPath === 'string' && fbPath.startsWith(prefix), 'round 3 feedback must name a file under ' + prefix + ', got ' + JSON.stringify(fbPath));
  const sidecars = rec.sidecar_bytes || {};
  assert.ok(Object.prototype.hasOwnProperty.call(sidecars, fbPath), 'sidecar file missing for ' + fbPath);
  assert.equal(sidecars[fbPath], expectedFeedback, 'round 3 feedback sidecar bytes differ from shaper feedback');
}

function assertCheckPackage(withRecords, withoutRecords) {
  const recWith = assertSingleRecord(withRecords, 'with check_package');
  const callsWith = eventsNamed(recWith, 'tool_use').filter((e) => e.name === 'check_package');
  assert.equal(callsWith.length, 1, 'expected 1 check_package tool_use event, got ' + callsWith.length);
  const endWith = eventsNamed(recWith, 'run_end')[0];
  assert.ok(endWith, 'missing run_end for with_call');
  const countWith = endWith.tool_calls && endWith.tool_calls.shape && endWith.tool_calls.shape.check_package && endWith.tool_calls.shape.check_package.count;
  assert.equal(countWith, 1, 'run_end tool_calls.shape.check_package.count');

  const recWithout = assertSingleRecord(withoutRecords, 'without check_package');
  const callsWithout = eventsNamed(recWithout, 'tool_use').filter((e) => e.name === 'check_package');
  assert.equal(callsWithout.length, 0, 'expected 0 check_package tool_use events, got ' + callsWithout.length);
  const endWithout = eventsNamed(recWithout, 'run_end')[0];
  assert.ok(endWithout, 'missing run_end for without_call');
  const entryWithout = endWithout.tool_calls && endWithout.tool_calls.shape && endWithout.tool_calls.shape.check_package;
  assert.ok(!entryWithout || entryWithout.count === 0, 'expected no check_package count under role shape, got ' + JSON.stringify(entryWithout));
}

function assertUsageSumsModelTurns(records, label) {
  const rec = assertSingleRecord(records, label);
  const turns = eventsNamed(rec, 'model_turn').filter((e) => e.role === 'shape');
  assert.ok(turns.length >= 1, label + ': expected at least 1 shape model_turn event');
  const keys = ['input', 'cached', 'write', 'output', 'reasoning'];
  const sums = { input: 0, cached: 0, write: 0, output: 0, reasoning: 0 };
  for (const t of turns) {
    assert.ok(t.usage && typeof t.usage === 'object', label + ': model_turn missing usage');
    for (const k of keys) {
      if (typeof t.usage[k] === 'number') sums[k] += t.usage[k];
    }
  }
  assert.ok(sums.write > 0, label + ': expected positive cache write sum across model_turn events');
  const end = eventsNamed(rec, 'run_end')[0];
  assert.ok(end && end.usage && end.usage.shape, label + ': run_end missing usage.shape');
  for (const k of keys) {
    assert.equal(end.usage.shape[k], sums[k], label + ': run_end usage.shape.' + k + ' mismatch');
  }
}

function assertQuestionsAndWait(firstRecords, secondRecords) {
  const first = assertSingleRecord(firstRecords, 'questions run');
  assertStartAndEnd(first, 'shape', 'questions');
  const second = assertSingleRecord(secondRecords, 'answers run');
  const waits = eventsNamed(second, 'wait').filter((e) => e.kind === 'person');
  assert.ok(waits.length >= 1, 'expected at least 1 wait event of kind person');
  assert.ok(typeof waits[0].wall_ms === 'number' && waits[0].wall_ms >= 0, 'expected non-negative wall_ms on person wait');
}

if (require.main === module) {
  const [, , mode, filePath] = process.argv;
  const data = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  let passed = true;
  try {
    const rec = assertSingleRecord(data.four_round.records, 'four_round');
    assertStartAndEnd(rec, 'shape', 'ready');
    assertRoundCount(rec, 4);
    assertRound2Gates(rec);
    assertRound3Feedback(rec, data.four_round.round3_feedback);
    assertCheckPackage(data.check_package.with_call.records, data.check_package.without_call.records);
    assertUsageSumsModelTurns(data.usage_totals.native.records, 'native');
    assertUsageSumsModelTurns(data.usage_totals.external.records, 'external');
    assertQuestionsAndWait(data.questions_wait.first_records, data.questions_wait.second_records);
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

  Given('shape-writes-run-record: the local scripted Shape fixture is available', function () {
    assert.ok(fs.existsSync(driver), 'missing driver: ' + driver);
  });

  When('shape-writes-run-record: a four-round Shape run is observed', function () {
    this.swrrFourRound = observe('four-round');
  });

  Then('shape-writes-run-record: one run record exists with run_start command {string} and run_end outcome {string}', function (cmd, outcome) {
    const rec = assertSingleRecord(this.swrrFourRound.records, 'four-round');
    assertStartAndEnd(rec, cmd, outcome);
  });

  Then('shape-writes-run-record: the run record has {int} round events', function (n) {
    const rec = assertSingleRecord(this.swrrFourRound.records, 'four-round');
    assertRoundCount(rec, n);
  });

  Then('shape-writes-run-record: round 2 gates show every gate before the refusing gate passed, the refusing gate refused and every gate after it skipped', function () {
    const rec = assertSingleRecord(this.swrrFourRound.records, 'four-round');
    assertRound2Gates(rec);
  });

  Then('shape-writes-run-record: round 3 feedback names a sidecar file whose bytes equal the multi-line feedback received by the shaper', function () {
    const rec = assertSingleRecord(this.swrrFourRound.records, 'four-round');
    assertRound3Feedback(rec, this.swrrFourRound.round3_feedback);
  });

  Then('shape-writes-run-record: the existing events.ndjson file is still written', function () {
    assert.equal(this.swrrFourRound.events_ndjson_exists, true, 'events.ndjson missing');
  });

  When('shape-writes-run-record: a Shape run with one check_package call and a run without it are observed', function () {
    this.swrrCheckPkg = observe('check-package');
  });

  Then('shape-writes-run-record: the run with check_package records 1 tool_use named {string} and run_end counts it once under role {string}', function (toolName, role) {
    const rec = assertSingleRecord(this.swrrCheckPkg.with_call.records, 'with check_package');
    const calls = eventsNamed(rec, 'tool_use').filter((e) => e.name === toolName);
    assert.equal(calls.length, 1, 'expected 1 ' + toolName + ' tool_use event, got ' + calls.length);
    const end = eventsNamed(rec, 'run_end')[0];
    assert.ok(end, 'missing run_end');
    const count = end.tool_calls && end.tool_calls[role] && end.tool_calls[role][toolName] && end.tool_calls[role][toolName].count;
    assert.equal(count, 1, 'run_end tool_calls.' + role + '.' + toolName + '.count');
  });

  Then('shape-writes-run-record: the run without check_package records 0 tool_use events named {string} and run_end has no count for it under role {string}', function (toolName, role) {
    const rec = assertSingleRecord(this.swrrCheckPkg.without_call.records, 'without check_package');
    const calls = eventsNamed(rec, 'tool_use').filter((e) => e.name === toolName);
    assert.equal(calls.length, 0, 'expected 0 ' + toolName + ' tool_use events, got ' + calls.length);
    const end = eventsNamed(rec, 'run_end')[0];
    assert.ok(end, 'missing run_end');
    const entry = end.tool_calls && end.tool_calls[role] && end.tool_calls[role][toolName];
    assert.ok(!entry || entry.count === 0, 'expected no count for ' + toolName + ' under role ' + role);
  });

  When('shape-writes-run-record: a native Shape run and an external Shape run with cache writes are observed', function () {
    this.swrrUsage = observe('usage-totals');
  });

  Then('shape-writes-run-record: for the native run, run_end usage for role {string} equals the sum of its model_turn figures including write', function (role) {
    assert.equal(role, 'shape');
    assertUsageSumsModelTurns(this.swrrUsage.native.records, 'native');
  });

  Then('shape-writes-run-record: for the external run, run_end usage for role {string} equals the sum of its model_turn figures including write', function (role) {
    assert.equal(role, 'shape');
    assertUsageSumsModelTurns(this.swrrUsage.external.records, 'external');
  });

  When('shape-writes-run-record: a Shape run stops on questions and a second run continues from answers', function () {
    this.swrrQuestions = observe('questions-wait');
  });

  Then('shape-writes-run-record: the first run record closes with run_end outcome {string}', function (outcome) {
    const rec = assertSingleRecord(this.swrrQuestions.first_records, 'questions run');
    assertStartAndEnd(rec, 'shape', outcome);
  });

  Then('shape-writes-run-record: the second run record has a wait event of kind {string}', function (kind) {
    assert.equal(kind, 'person');
    assertQuestionsAndWait(this.swrrQuestions.first_records, this.swrrQuestions.second_records);
  });

  AfterAll(cleanup);
}
