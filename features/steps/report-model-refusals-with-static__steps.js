'use strict';
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assert = require('node:assert/strict');
const {spawnSync} = require('node:child_process');
const P = 'report-model-refusals-with-static: ';
const DRIVER = 'features/steps/report-model-refusals-with-static__driver/observe_test.go';
const TEST = 'TestReportModelRefusalsWithStaticObservation';
let built;
function environment(extra = {}) {
  const env = {...process.env, ...extra};
  for (const k of Object.keys(env)) if (k.startsWith('KOGEN_ACCEPTANCE_')) delete env[k];
  return env;
}
function build() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rmrws-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const source = path.join(dir, 'observe_test.go');
  fs.writeFileSync(source, fs.readFileSync(DRIVER, 'utf8').replace('//go:build ignore\n\n', ''));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/rmrws_acceptance_test.go')]: source}}));
  const bin = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: environment(), encoding: 'utf8', timeout: 75000});
  assert.equal(r.status, 0, `${TEST}: go test -c -overlay ./shape: exit=${r.status} ${r.error || ''}\n${r.stdout}${r.stderr}`);
  return built = {dir, bin};
}
function run(mode) {
  const {dir, bin} = build();
  const out = path.join(dir, mode + '.json');
  fs.rmSync(out, {force: true});
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=20s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: environment({RMRWS_MODE: mode, RMRWS_OUT: out}), encoding: 'utf8', timeout: 25000});
  assert.ok(r.status === 0 && fs.existsSync(out) && r.stdout.includes('--- PASS: ' + TEST + ' '), `${TEST}: shape.test ${args.join(' ')}: exit=${r.status}; absent, skipped, zero runs or failed: ${r.error || ''}\n${r.stdout}${r.stderr}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}
function observe(report, expected) {
  for (const [key, value] of Object.entries(expected)) {
    assert.deepEqual(report[key], value, key + ': ' + JSON.stringify(report));
  }
}
module.exports = {run, observe};
if (require.main === module) {
  const cases = JSON.parse(fs.readFileSync(process.argv[3], 'utf8'));
  if (process.argv[2] === 'good') {
    for (const c of cases) observe(c.report, c.expected);
    console.log('observer accepted');
  } else {
    let rejected = 0;
    for (const c of cases) { try { observe(c.report, c.expected); } catch (_) { rejected++; } }
    if (rejected !== cases.length || rejected === 0) { console.log('observer control failed'); process.exitCode = 2; }
    else { console.log('observer rejected'); process.exitCode = 1; }
  }
} else {
  const {Given, When, Then} = require('@cucumber/cucumber');
  Given(P + 'the local scripted fixture is available', function () { assert.ok(fs.existsSync(DRIVER)); });
  When(P + 'one {string} submission runs through postSubmitChecks', {timeout: 115000}, function (mode) { this.reportModelRefusalsWithStatic = run(mode); });
  Then(P + 'the submission refusal matches', function (text) { observe(this.reportModelRefusalsWithStatic, JSON.parse(text)); });
}
