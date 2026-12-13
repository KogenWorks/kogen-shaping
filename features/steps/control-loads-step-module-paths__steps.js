'use strict';
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawn} = require('node:child_process');
const assert = require('node:assert/strict');
const {When, Then, After} = require('@cucumber/cucumber');

const PREFIX = 'control-loads-step-module-paths: ';
const REPO = path.resolve(__dirname, '../..');
const STATIC_NAME = 'no-such/static@1.2+x~y!z (q)';
const DYNAMIC_NAME = 'no-such/dynamic@1.2+x~y!z (q)';

const FIXTURE_SCENARIOS = {
  literal: 'the literal holds',
  throws: 'the step throws',
  called: 'the outside module is called',
  'root child': 'the root child path is real',
  cwd: 'the working directory lookup is real',
  'other path': 'the other path lookup is a string',
  options: 'the lookup with options is a string',
  'scenario lookup': 'a lookup in the scenario is a string',
  'static named': 'the static named module is called',
  'dynamic named': 'the dynamic named module is called',
  'dynamic file': 'the dynamic outside file is called',
};

function withoutFrames(text) {
  return text.split('\n').filter(line => !/^\s*at /.test(line)).join('\n');
}

function fixtureFiles(root, marker) {
  const realRoot = fs.realpathSync(root);
  const header = "const {Then} = require('@cucumber/cucumber');\nconst assert = require('node:assert/strict');\nconst fs = require('node:fs');\nconst path = require('node:path');\n";
  const feature = 'Feature: Fixture\n' + Object.entries(FIXTURE_SCENARIOS).map(([name, text]) => `  Scenario: ${name}\n    Then ${text}\n`).join('');
  return {
    'calc.js': `require('node:fs').writeFileSync(${JSON.stringify(marker)}, 'loaded');\nexports.add = (a, b) => a + b;\n`,
    'fixture.feature': feature,
    'features/steps/sibling_steps.js': header +
      "const {createRequire} = require('node:module');\n" +
      "const outside = createRequire(require.resolve('../../calc'));\n" +
      "Then('the literal holds', function () { assert.strictEqual(1 + 1, 2); });\n" +
      "Then('the step throws', function () { throw new Error('unconditional stub'); });\n" +
      "Then('the outside module is called', function () { require('../../calc').add(1, 1); });\n",
    'features/steps/owned_steps.js': header +
      "const CHILD = path.join(fs.realpathSync(path.resolve(__dirname, '../..')), 'child');\n" +
      'const WORKING = fs.realpathSync(process.cwd());\n' +
      'const OTHER = fs.realpathSync(__dirname);\n' +
      "const OPTIONS = fs.realpathSync(process.cwd(), 'utf8');\n" +
      `Then('the root child path is real', function () { assert.strictEqual(CHILD, ${JSON.stringify(path.join(realRoot, 'child'))}); });\n` +
      `Then('the working directory lookup is real', function () { assert.strictEqual(WORKING, ${JSON.stringify(realRoot)}); });\n` +
      "Then('the other path lookup is a string', function () { assert.strictEqual(typeof OTHER, 'string'); });\n" +
      "Then('the lookup with options is a string', function () { assert.strictEqual(typeof OPTIONS, 'string'); });\n" +
      "Then('a lookup in the scenario is a string', function () { assert.strictEqual(typeof fs.realpathSync(process.cwd()), 'string'); });\n",
    'features/steps/dynamic_steps.js': header +
      "Then('the dynamic named module is called', async function () { const loaded = await import(" + JSON.stringify(DYNAMIC_NAME) + '); loaded.default.run(); });\n' +
      "Then('the dynamic outside file is called', async function () { const loaded = await import('../../calc.js'); loaded.default.add(1, 1); });\n",
    'features/steps/static_steps.mjs':
      "import {createRequire} from 'node:module';\n" +
      'import external from ' + JSON.stringify(STATIC_NAME) + ';\n' +
      "const {Then} = createRequire(import.meta.url)('@cucumber/cucumber');\n" +
      "Then('the static named module is called', function () { external.run(); });\n",
  };
}

function observe(report, log) {
  const names = new Map(), cases = new Map(), started = new Map(), scenarios = {};
  const used = new Set(log.split('\n').filter(Boolean).map(line => JSON.parse(line)).filter(r => r.k === 'use').map(r => r.pickle));
  for (const line of report.split('\n').filter(Boolean)) {
    const m = JSON.parse(line);
    if (m.pickle) names.set(m.pickle.id, m.pickle.name);
    if (m.testCase) cases.set(m.testCase.id, m.testCase.pickleId);
    if (m.testCaseStarted) {
      const pickle = cases.get(m.testCaseStarted.testCaseId);
      started.set(m.testCaseStarted.id, pickle);
      scenarios[names.get(pickle)] = {status: 'PASSED', message: '', used: used.has(pickle)};
    }
    if (m.testStepFinished) {
      const result = m.testStepFinished.testStepResult;
      const scenario = scenarios[names.get(started.get(m.testStepFinished.testCaseStartedId))];
      if (result.status === 'FAILED' && scenario.status !== 'FAILED') {
        scenario.status = 'FAILED';
        scenario.message = withoutFrames(result.message || '');
      }
    }
  }
  return scenarios;
}

function execute(command, args, options) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, options);
    let output = '';
    child.stdout.on('data', chunk => { output += chunk; });
    child.stderr.on('data', chunk => { output += chunk; });
    child.on('error', reject);
    child.on('close', code => resolve({code, output}));
  });
}

async function runControl() {
  const node = process.env.KOGEN_NODE, cucumber = process.env.KOGEN_CUCUMBER;
  assert.ok(node && cucumber, `${PREFIX}KOGEN_NODE and KOGEN_CUCUMBER must name Node and Cucumber`);
  const dir = await fs.promises.mkdtemp(path.join(os.tmpdir(), 'control-paths-'));
  const tree = path.join(dir, 'tree'), kit = path.join(dir, 'kit');
  const marker = path.join(dir, 'external-module-ran');
  await fs.promises.mkdir(kit, {recursive: true});
  await fs.promises.mkdir(tree, {recursive: true});
  const files = fixtureFiles(tree, marker);
  for (const [name, text] of Object.entries(files)) {
    await fs.promises.mkdir(path.dirname(path.join(tree, name)), {recursive: true});
    await fs.promises.writeFile(path.join(tree, name), text);
  }
  const support = path.join(kit, 'support.js'), preload = path.join(kit, 'preload.js');
  const log = path.join(kit, 'uses.ndjson'), report = path.join(kit, 'report.ndjson');
  await fs.promises.copyFile(path.join(REPO, 'shape/unpassable_support.js'), support);
  await fs.promises.copyFile(path.join(REPO, 'shape/unpassable_preload.js'), preload);
  const steps = Object.keys(files).filter(name => name.startsWith('features/steps/'));
  const args = ['-r', preload, path.join(cucumber, '@cucumber/cucumber/bin/cucumber.js'), '--strict', '--require', support];
  for (const step of steps) args.push('--require', step);
  args.push('--format', 'message:' + report, 'fixture.feature');
  const env = {...process.env, NODE_PATH: cucumber, KOGEN_UNPASSABLE_LOG: log, KOGEN_UNPASSABLE_STEPS_DIR: 'features/steps'};
  const result = await execute(node, args, {cwd: tree, env});
  const reported = fs.existsSync(report);
  return {
    dir,
    detail: `the control run (exit ${result.code}, report written: ${reported}) printed: ${withoutFrames(result.output).slice(0, 1500)}`,
    scenarios: reported ? observe(fs.readFileSync(report, 'utf8'), fs.existsSync(log) ? fs.readFileSync(log, 'utf8') : '') : {},
    externalRan: fs.existsSync(marker),
  };
}

function reported(world, name) {
  const scenario = world.control.scenarios[name];
  assert.ok(scenario, `${PREFIX}fixture scenario ${name} was not reported; ${world.control.detail}`);
  return scenario;
}

When(PREFIX + 'the control runs the fixture step files', {timeout: -1}, async function () {
  this.control = await runControl();
});

After({timeout: -1}, async function () {
  if (this.control) await fs.promises.rm(this.control.dir, {recursive: true, force: true});
});

Then(PREFIX + 'the control reported every fixture scenario', function () {
  assert.deepStrictEqual(Object.keys(this.control.scenarios).sort(), Object.keys(FIXTURE_SCENARIOS).sort(), this.control.detail);
});

Then(PREFIX + 'scenario {string} passed without using a stand-in', function (name) {
  const scenario = reported(this, name);
  assert.deepStrictEqual({status: scenario.status, used: scenario.used}, {status: 'PASSED', used: false}, `${scenario.message} ${this.control.detail}`);
});

Then(PREFIX + 'scenario {string} failed with {string} without using a stand-in', function (name, text) {
  const scenario = reported(this, name);
  assert.deepStrictEqual({status: scenario.status, used: scenario.used}, {status: 'FAILED', used: false}, this.control.detail);
  assert.ok(scenario.message.includes(text), `${PREFIX}scenario ${name} failed with ${scenario.message}, not with ${text}`);
});

Then(PREFIX + 'scenario {string} failed on a stand-in for the module {string}', function (name, module) {
  const scenario = reported(this, name);
  assert.deepStrictEqual({status: scenario.status, used: scenario.used}, {status: 'FAILED', used: true}, this.control.detail);
  assert.ok(scenario.message.includes(`module ${module} is outside acceptance code and was used`), `${PREFIX}scenario ${name} failed with ${scenario.message}, not on module ${module}`);
});

Then(PREFIX + 'no external module implementation was run', function () {
  reported(this, 'dynamic file');
  assert.strictEqual(this.control.externalRan, false, `${PREFIX}the external module wrote its marker; ${this.control.detail}`);
});
