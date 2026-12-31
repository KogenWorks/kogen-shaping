'use strict';
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {execFile} = require('node:child_process');
const {promisify} = require('node:util');
const assert = require('node:assert/strict');
const {Given, When, Then} = require(process.env.KOGEN_CUCUMBER + '/@cucumber/cucumber');

const run = promisify(execFile);
const TEST = 'TestShapeReadsKeptChecksAsNoBanAcceptance';
const SETTINGS = '.kogen/project.yaml';
const DECLARATION = `This change edits protected file ${SETTINGS}: add a check named spec that runs sh spec/check.sh after go-test.`;
const KEY = 'shapeReadsKeptChecksAsNoBan';
let built;

function scratch() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'srkc-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  return dir;
}

async function build() {
  const dir = scratch();
  const source = path.join(dir, 'harness_test.go');
  fs.writeFileSync(source, require('./shape-reads-kept-checks-as-no-ban__harness.js'));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/shape_reads_kept_checks_acceptance_test.go')]: source}}));
  const bin = path.join(dir, 'shape.test');
  await run('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {timeout: 150000});
  return bin;
}

async function shape(input) {
  built ||= build();
  const bin = await built;
  const out = path.join(scratch(), 'observation.json');
  await run(bin, ['-test.run', '^' + TEST + '$', '-test.count=1'], {
    cwd: path.resolve('shape'), timeout: 100000, env: {...process.env, SRKC_CASE: JSON.stringify(input), SRKC_OUT: out},
  });
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const settings = text => text.replaceAll('SETTINGS', SETTINGS);

Given('a request with the settings declaration and the sentence {string}', function (sentence) {
  this[KEY] = {Request: `Add calc.is_even(n).\n\n${DECLARATION}\n\n${settings(sentence)}\n`, Declaration: DECLARATION, Refused: false};
});

Given('a request whose words about the settings file are {string}', function (sentence) {
  this[KEY] = {Request: `Add calc.is_even(n).\n\n${settings(sentence)}\n`, Declaration: DECLARATION, Refused: true};
});

When('the person shapes the settings request', {timeout: 280000}, async function () {
  this[KEY].observed = await shape(this[KEY]);
});

Then('the Intent is ready and shows the allowed protected edit', function () {
  const o = this[KEY].observed;
  assert.ok(o.published, `not ready: ${JSON.stringify(o, null, 1)}`);
  assert.ok(o.intent.includes(DECLARATION), o.intent);
  assert.ok(o.card.includes('Allowed protected edits') && o.card.includes(`  - ${SETTINGS}: add a check named spec`), JSON.stringify(o));
});

Then('Shape refuses the edit because the request forbids changing the file', function () {
  const o = this[KEY].observed;
  assert.equal(o.published, false, JSON.stringify(o, null, 1));
  assert.ok((o.feedback || '').includes(`"${SETTINGS}" cannot be allowed because the request or answers forbid changing it`), JSON.stringify(o, null, 1));
});
