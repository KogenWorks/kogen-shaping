'use strict';
// Acceptance steps and observer controls for control-setup-failure-repair.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const TEST = 'TestControlSetupFailureRepairAcceptance';
const TARGET = 'shape/control_setup_failure_repair_acceptance_test.go';
const P = 'control-setup-failure-repair: ';

const owned = [];
process.on('exit', () => {
  for (const d of owned) fs.rmSync(d, {recursive: true, force: true});
});

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  }
  return {...out, ...extra};
}

function judge(r) {
  const shown = `${TEST} (${r.command}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error : ''}:\n${r.output}`;
  assert.equal(r.error, null, shown);
  assert.equal(r.status, 0, shown);
  const passes = r.output.split('\n').filter(l => l.startsWith('--- PASS: ' + TEST + ' ')).length;
  assert.equal(passes, 1, `${TEST} did not pass exactly once (${passes} PASS lines): ${shown}`);
  assert.ok(r.json !== null, `${TEST} wrote no observation file: ${shown}`);
  return JSON.parse(r.json);
}

let built = null;
function binary() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'csfr-'));
  owned.push(dir);
  const source = path.join(dir, 'harness_test.go');
  fs.writeFileSync(source, require('./control-setup-failure-repair__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: source}}));
  const bin = path.join(dir, 'shape.test');
  const build = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', build, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  if (b.status !== 0) {
    throw new Error(`building ${TEST}: go ${build.join(' ')} exited ${b.status}${b.signal ? ' (' + b.signal + ')' : ''}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  }
  built = {dir, bin};
  return built;
}

function harness() {
  const {dir, bin} = binary();
  const out = path.join(dir, 'observation.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({CSFR_OUT: out}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  return judge({
    status: r.status,
    signal: r.signal,
    error: r.error ? r.error.message : null,
    output: (r.stdout || '') + (r.stderr || ''),
    json: fs.existsSync(out) ? fs.readFileSync(out, 'utf8') : null,
    command: `CSFR_OUT=${out} shape.test ${args.join(' ')}`,
  });
}

function getCase(obs, name) {
  assert.ok(obs && Object.hasOwn(obs, name), `missing observation case "${name}"`);
  return obs[name];
}

function checkNoError(obs, name) {
  const c = getCase(obs, name);
  assert.equal(c.error, '', `case "${name}": expected no error, got ${JSON.stringify(c.error)}`);
}

function checkCorrectProblemLine(obs, name, status, printed) {
  const c = getCase(obs, name);
  assert.equal(Array.isArray(c.refusal) ? c.refusal.length : -1, 1, `case "${name}": expected 1 problem line, got ${JSON.stringify(c.refusal)}`);
  const line = c.refusal[0];
  assert.ok(!line.includes('\n'), `case "${name}": problem line must be one line, got ${JSON.stringify(line)}`);
  assert.ok(line.toLowerCase().includes('correct implementation'), `case "${name}": problem line must name the correct implementation, got ${JSON.stringify(line)}`);
  assert.ok(line.includes(c.setup_command), `case "${name}": problem line must contain setup command ${JSON.stringify(c.setup_command)}, got ${JSON.stringify(line)}`);
  assert.ok(line.includes(`exited with status ${status}`), `case "${name}": problem line must contain status ${status}, got ${JSON.stringify(line)}`);
  assert.ok(line.includes(printed), `case "${name}": problem line must contain ${JSON.stringify(printed)}, got ${JSON.stringify(line)}`);
}

function checkRuns(obs, name, want) {
  const c = getCase(obs, name);
  assert.equal(c.runs, want, `case "${name}": expected ${want} control run(s), got ${c.runs}`);
}

function checkRound1(obs, name) {
  const pair = getCase(obs, name);
  assert.equal(pair.round1.error, '', `case "${name}" round1: expected no error, got ${JSON.stringify(pair.round1.error)}`);
  assert.equal(Array.isArray(pair.round1.refusal) ? pair.round1.refusal.length : -1, 1, `case "${name}" round1: expected 1 problem line, got ${JSON.stringify(pair.round1.refusal)}`);
}

function checkRound2(obs, name) {
  const pair = getCase(obs, name);
  assert.equal(pair.round2.error, '', `case "${name}" round2: expected no error, got ${JSON.stringify(pair.round2.error)}`);
  assert.deepEqual(pair.round2.refusal, [], `case "${name}" round2: expected no problem line, got ${JSON.stringify(pair.round2.refusal)}`);
  assert.equal(pair.round2_setup_calls, pair.round2.runs, `case "${name}" round2: expected no extra setup run (setup_calls=${pair.round2_setup_calls}, runs=${pair.round2.runs})`);
}

function checkUntouchedError(obs, name, printed) {
  const c = getCase(obs, name);
  assert.ok(typeof c.error === 'string' && c.error !== '', `case "${name}": expected an error, got empty`);
  assert.ok(!c.error.includes('\n'), `case "${name}": error must be one line, got ${JSON.stringify(c.error)}`);
  const prefix = `setup command ${JSON.stringify(c.setup_command)} exited with status 1`;
  assert.ok(c.error.startsWith(prefix), `case "${name}": error ${JSON.stringify(c.error)} does not start with ${JSON.stringify(prefix)}`);
  assert.ok(c.error.includes(printed), `case "${name}": error ${JSON.stringify(c.error)} does not contain ${JSON.stringify(printed)}`);
}

function checkUntouchedNoProblem(obs, name, runs) {
  const c = getCase(obs, name);
  assert.deepEqual(c.refusal, [], `case "${name}": expected no problem line, got ${JSON.stringify(c.refusal)}`);
  assert.equal(c.runs, runs, `case "${name}": expected ${runs} control run, got ${c.runs}`);
  assert.deepEqual(c.events, [], `case "${name}": expected no wrong_implementation_check event, got ${JSON.stringify(c.events)}`);
}

function checkEightLines(obs, name) {
  const c = getCase(obs, name);
  assert.equal(c.error, '', `case "${name}": expected no error, got ${JSON.stringify(c.error)}`);
  assert.equal(Array.isArray(c.refusal) ? c.refusal.length : -1, 1, `case "${name}": expected 1 problem line, got ${JSON.stringify(c.refusal)}`);
  const line = c.refusal[0];
  assert.ok(!line.includes('\n'), `case "${name}": problem line must be one line, got ${JSON.stringify(line)}`);
  const statusIdx = line.indexOf('exited with status 1');
  assert.ok(statusIdx >= 0, `case "${name}": problem line must contain status 1, got ${JSON.stringify(line)}`);
  const afterStatus = line.slice(statusIdx);
  for (const kept of ['line-4', 'line-5', 'line-6', 'line-7', 'line-8']) {
    assert.ok(afterStatus.includes(kept), `case "${name}": expected ${kept} in ${JSON.stringify(line)}`);
  }
  for (const dropped of ['line-1', 'line-2', 'line-3']) {
    assert.ok(!afterStatus.includes(dropped), `case "${name}": unexpected ${dropped} in ${JSON.stringify(line)}`);
  }
}

function checkWrongSetupUnchanged(obs, name) {
  const c = getCase(obs, name);
  assert.equal(c.error, '', `case "${name}": expected no error, got ${JSON.stringify(c.error)}`);
  const want = `- controls.json: wrong implementation "add removed" could not be set up: setup command ${JSON.stringify(c.setup_command)} exited with status 1 (fetching idna 7.1.0 / could not resolve idna 7.1.0); choose a wrong implementation that installs and runs, so the acceptance itself rejects it`;
  assert.deepEqual(c.refusal, [want], `case "${name}": wrong-implementation setup problem line changed`);
}

function checkNoOutputError(obs, name, exactError, runs) {
  const c = getCase(obs, name);
  assert.equal(c.error, exactError, `case "${name}": error ${JSON.stringify(c.error)} !== ${JSON.stringify(exactError)}`);
  assert.deepEqual(c.refusal, [], `case "${name}": expected no problem line, got ${JSON.stringify(c.refusal)}`);
  assert.equal(c.runs, runs, `case "${name}": expected ${runs} control run, got ${c.runs}`);
  assert.deepEqual(c.events, [], `case "${name}": expected no wrong_implementation_check event, got ${JSON.stringify(c.events)}`);
}

// ---- observer controls: node features/steps/control-setup-failure-repair__steps.js --control good|bad ----

const SAMPLE_RUN = `=== RUN   ${TEST}\n--- PASS: ${TEST} (1.20s)\nPASS\n`;

function goodObs() {
  const cmd1 = 'sh /tmp/csfr-1/setup.sh';
  const cmd3 = 'sh /tmp/csfr-3/setup.sh';
  const cmd4 = 'sh /tmp/csfr-4/setup.sh';
  const cmd5 = 'sh /tmp/csfr-5/setup.sh';
  const cmd6a = "grep -q \"'add'\" calc.js || { echo \"fetching idna 7.1.0\"; echo \"could not resolve idna 7.1.0\"; exit 1; }";
  return {
    correct_setup: {
      setup_command: cmd1,
      error: '',
      refusal: [`- controls.json: the correct implementation could not be set up: setup command ${JSON.stringify(cmd1)} exited with status 1 (compile error in added module); fix the correct implementation so that setup passes`],
      runs: 1,
      events: ['refused'],
    },
    round2_repaired: {
      round1: {setup_command: cmd1, error: '', refusal: ['- controls.json: the correct implementation could not be set up: x'], runs: 1, events: ['refused']},
      round2: {setup_command: cmd1, error: '', refusal: [], runs: 3, events: ['refused', 'clean']},
      round2_setup_calls: 3,
    },
    untouched_setup: {
      setup_command: cmd3,
      error: `setup command ${JSON.stringify(cmd3)} exited with status 1 (host dependency missing)`,
      refusal: [],
      runs: 1,
      events: [],
    },
    eight_lines: {
      setup_command: cmd4,
      error: '',
      refusal: [`- controls.json: the correct implementation could not be set up: setup command ${JSON.stringify(cmd4)} exited with status 1 (line-4 / line-5 / line-6 / line-7 / line-8); fix the correct implementation so that setup passes`],
      runs: 1,
      events: ['refused'],
    },
    check_setup: {
      setup_command: cmd5,
      error: '',
      refusal: [`- controls.json: the correct implementation could not be set up: setup command ${JSON.stringify(cmd5)} exited with status 1 (check setup compile error); fix the correct implementation so that setup passes`],
      runs: 2,
      events: ['refused'],
    },
    wrong_setup: {
      setup_command: cmd6a,
      error: '',
      refusal: [`- controls.json: wrong implementation "add removed" could not be set up: setup command ${JSON.stringify(cmd6a)} exited with status 1 (fetching idna 7.1.0 / could not resolve idna 7.1.0); choose a wrong implementation that installs and runs, so the acceptance itself rejects it`],
      runs: 2,
      events: ['refused'],
    },
    no_output_setup: {
      setup_command: 'exit 3',
      error: 'setup command "exit 3" exited with status 3',
      refusal: [],
      runs: 1,
      events: [],
    },
  };
}

function checkAll(obs) {
  checkNoError(obs, 'correct_setup');
  checkCorrectProblemLine(obs, 'correct_setup', 1, 'compile error in added module');
  checkRuns(obs, 'correct_setup', 1);
  checkRound1(obs, 'round2_repaired');
  checkRound2(obs, 'round2_repaired');
  checkUntouchedError(obs, 'untouched_setup', 'host dependency missing');
  checkUntouchedNoProblem(obs, 'untouched_setup', 1);
  checkEightLines(obs, 'eight_lines');
  checkNoError(obs, 'check_setup');
  checkCorrectProblemLine(obs, 'check_setup', 1, 'check setup compile error');
  checkRuns(obs, 'check_setup', 2);
  checkWrongSetupUnchanged(obs, 'wrong_setup');
  checkNoOutputError(obs, 'no_output_setup', 'setup command "exit 3" exited with status 3', 1);
}

function rejects(fn, label) {
  let threw = false;
  try { fn(); } catch (_) { threw = true; }
  assert.ok(threw, 'observer accepted ' + label);
}

function runControl(which) {
  const good = goodObs();
  const run = extra => ({status: 0, signal: null, error: null, output: SAMPLE_RUN, json: JSON.stringify(good), command: 'recorded', ...extra});
  if (which === 'good') {
    checkAll(judge(run()));
    return 'accepted';
  }
  rejects(() => judge(run({status: 1})), 'failed harness run');
  rejects(() => judge(run({output: 'PASS\n'})), 'zero harness tests');
  rejects(() => judge(run({json: null})), 'missing observation file');
  const bad1 = goodObs(); bad1.correct_setup.error = 'setup command failed';
  rejects(() => checkAll(bad1), 'correct_setup returning error');
  const bad2 = goodObs(); bad2.correct_setup.runs = 2;
  rejects(() => checkAll(bad2), 'extra untouched setup counted as control run');
  const bad3 = goodObs(); bad3.round2_repaired.round2_setup_calls = 4;
  rejects(() => checkAll(bad3), 'round 2 running extra setup on pass');
  const bad4 = goodObs(); bad4.untouched_setup.error = `setup command ${JSON.stringify(bad4.untouched_setup.setup_command)} exited with status 1`;
  rejects(() => checkAll(bad4), 'untouched_setup error missing output');
  const bad5 = goodObs(); bad5.eight_lines.refusal[0] = bad5.eight_lines.refusal[0].replace('line-4', 'line-1 / line-4');
  rejects(() => checkAll(bad5), 'eight_lines keeping line-1');
  const bad6 = goodObs(); bad6.check_setup.error = 'setup command failed';
  rejects(() => checkAll(bad6), 'check_setup returning error');
  const bad7 = goodObs(); bad7.wrong_setup.refusal = ['- controls.json: wrong implementation "add removed" failed setup'];
  rejects(() => checkAll(bad7), 'changed wrong_setup problem line');
  const bad8 = goodObs(); bad8.no_output_setup.error = 'setup command "exit 3" exited with status 3 ()';
  rejects(() => checkAll(bad8), 'no_output_setup appending empty parens');
  return 'rejected';
}

if (require.main === module) {
  const which = process.argv[2] === '--control' ? process.argv[3] : '';
  assert.ok(which === 'good' || which === 'bad', 'usage: --control good|bad');
  const outcome = runControl(which);
  console.log(outcome);
  process.exitCode = outcome === 'accepted' ? 0 : 1;
} else {
  const {Given, Then} = require('@cucumber/cucumber');
  let cached = null;
  Given(P + 'the control setup failure harness has run', {timeout: 110000}, function () {
    if (cached === null) cached = harness();
    this.controlSetupFailureRepair = cached;
  });
  Then(P + 'the {string} run returns no error', function (name) {
    checkNoError(this.controlSetupFailureRepair, name);
  });
  Then(P + 'the {string} problem line is one line naming the correct implementation, the setup command, status {int} and {string}', function (name, status, printed) {
    checkCorrectProblemLine(this.controlSetupFailureRepair, name, status, printed);
  });
  Then(P + 'the {string} run reports {int} control run(s)', function (name, count) {
    checkRuns(this.controlSetupFailureRepair, name, count);
  });
  Then(P + 'round 1 of {string} returns a problem line and no error', function (name) {
    checkRound1(this.controlSetupFailureRepair, name);
  });
  Then(P + 'round 2 of {string} completes with no problem line, no error and no extra setup run', function (name) {
    checkRound2(this.controlSetupFailureRepair, name);
  });
  Then(P + 'the {string} error is one line starting with the setup command and status and containing {string}', function (name, printed) {
    checkUntouchedError(this.controlSetupFailureRepair, name, printed);
  });
  Then(P + 'the {string} run returns no problem line and reports {int} control run', function (name, count) {
    checkUntouchedNoProblem(this.controlSetupFailureRepair, name, count);
  });
  Then(P + 'the {string} problem line is one line with only the last five lines', function (name) {
    checkEightLines(this.controlSetupFailureRepair, name);
  });
  Then(P + 'the {string} run keeps the existing wrong-implementation setup problem line', function (name) {
    checkWrongSetupUnchanged(this.controlSetupFailureRepair, name);
  });
  Then(P + 'the {string} error is exactly {string} with {int} control run', function (name, exactError, count) {
    checkNoOutputError(this.controlSetupFailureRepair, name, exactError, count);
  });
}
