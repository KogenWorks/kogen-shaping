'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'removed-screen-parts-name-older-scenarios: ';
const KEY = 'removedScreenPartsNameOlderScenarios';
const TEST = 'TestRemovedScreenPartsNameOlderScenariosObservation';
const TARGET = 'shape/removed_screen_parts_name_older_scenarios_observation_test.go';
const SOURCE = path.join(__dirname, 'removed-screen-parts-name-older-scenarios__driver', 'observe_test.go.txt');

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

let built = null;

function build() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rspos-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: SOURCE}}));
  const bin = path.join(dir, 'shape.test');
  const args = ['test', '-c', '-trimpath', '-vet=off', '-overlay', overlay, '-o', bin, './shape'];
  const b = spawnSync('go', args, {env: env({}), encoding: 'utf8', timeout: 100000, maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building ${TEST} in ./shape: go ${args.join(' ')} exited ${b.status}${b.error ? ' ' + b.error.message : ''}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin, runs: 0};
  return built;
}

function observe(input) {
  const {dir, bin} = build();
  const out = path.join(dir, `observation-${++built.runs}.json`);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({RSPOS_IN: JSON.stringify(input), RSPOS_OUT: out}), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const show = (o) => JSON.stringify(o, null, 2);

function designRefLines(obs) {
  assert.equal(obs.published, false, `got a published Intent, want the package refused: ${show(obs)}`);
  const lines = obs.feedback.split('\n');
  const start = lines.findIndex((l) => l.startsWith('design references: '));
  assert.ok(start >= 0, `got no design-reference refusal in the answer:\n${obs.feedback}`);
  let end = start + 1;
  while (end < lines.length && lines[end].startsWith('- ')) end++;
  return lines.slice(start + 1, end);
}

function gateLines(obs, gate) {
  const lines = obs.feedback.split('\n');
  const idx = lines.indexOf(`[${gate}]`);
  if (idx >= 0) {
    let end = idx + 1;
    while (end < lines.length && !/^\[[a-z_]+\]$/.test(lines[end])) end++;
    return lines.slice(idx + 1, end).filter((l) => l.trim() !== '');
  }
  if (obs.gate === gate) {
    return lines.filter((l) => l.trim() !== '');
  }
  return [];
}

Given(P + 'a project with the cited picture {string} and tracked app file {string} containing {string}', function (picture, appFile, appContent) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {
    input: {
      picture,
      app_file: appFile,
      app_content: appContent,
      earlier_slug: '',
      earlier_feature: '',
      earlier_step_path: '',
      earlier_step_content: '',
      earlier_controls: '',
      removes: null,
      replace_path: '',
      replace_content: '',
      no_block: false,
    },
  };
});

Given(P + 'an earlier Intent {string} with scenario {string} referencing {string} in its acceptance feature', function (slug, scenario, ref) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  inp.earlier_feature = `Feature: Find things\n  Scenario: ${scenario}\n    Then ${slug}: "${ref}" is shown\n`;
  inp.earlier_step_path = `features/steps/${slug}__steps.js`;
  inp.earlier_step_content = `// ${slug} steps\n`;
  inp.earlier_controls = '';
});

Given(P + 'the earlier Intent {string} only mentions {string} in its step file {string}', function (slug, ref, stepPath) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  inp.earlier_feature = `Feature: Find things\n  Scenario: Open search\n    Then ${slug}: search opens\n`;
  inp.earlier_step_path = stepPath;
  inp.earlier_step_content = `// uses ${ref}\n`;
  inp.earlier_controls = '';
});

Given(P + 'the earlier Intent {string} only mentions {string} in its acceptance feature', function (slug, ref) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  inp.earlier_feature = `Feature: Find things\n  Scenario: Open search\n    Then ${slug}: "${ref}" is shown\n`;
  inp.earlier_step_path = `features/steps/${slug}__steps.js`;
  inp.earlier_step_content = `// ${slug} steps\n`;
  inp.earlier_controls = '';
});

Given(P + 'the earlier Intent {string} only mentions {string} in its controls.json', function (slug, ref) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  inp.earlier_feature = `Feature: Find things\n  Scenario: Open search\n    Then ${slug}: search opens\n`;
  inp.earlier_step_path = `features/steps/${slug}__steps.js`;
  inp.earlier_step_content = `// ${slug} steps\n`;
  inp.earlier_controls = JSON.stringify({correct: {files: {'home.txt': ref + '\n'}}});
});

When(P + 'the shaper submits the picture with removal identifier {string}', {timeout: 115000}, function (identifier) {
  const world = this[KEY];
  world.input.removes = [{part: 'Search button', words: 'The Search button goes away.', identifiers: [identifier]}];
  world.obs = observe(world.input);
});

When(P + 'the shaper submits the picture with removal identifier {string} and a replacement of {string} that still contains {string}', {timeout: 115000}, function (identifier, replacePath, kept) {
  const world = this[KEY];
  world.input.removes = [{part: 'Search button', words: 'The Search button goes away.', identifiers: [identifier]}];
  world.input.replace_path = replacePath;
  world.input.replace_content = `Feature: Find things\n  Scenario: Open search\n    Then find-things: "${kept}" is absent\n`;
  world.obs = observe(world.input);
});

When(P + 'the shaper submits the picture with these removes', {timeout: 115000}, function (json) {
  const world = this[KEY];
  world.input.removes = JSON.parse(json);
  world.obs = observe(world.input);
});

When(P + 'designReferenceProblems judges a package without a block', {timeout: 115000}, function () {
  const world = this[KEY];
  world.input.no_block = true;
  world.obs = observe(world.input);
});

Then(P + 'the package is refused in gate {string}', function (gate) {
  const {obs} = this[KEY];
  assert.equal(obs.published, false, `got a published Intent, want refusal in gate ${gate}: ${show(obs)}`);
  const hasGate = obs.gate === gate || obs.feedback.split('\n').includes(`[${gate}]`);
  assert.ok(hasGate, `got gate ${JSON.stringify(obs.gate)}, want ${JSON.stringify(gate)}; feedback:\n${obs.feedback}`);
});

Then(P + 'the protected_history refusal line names {string}, {string}, line {int} and scenario {string}', function (id, filePath, lineNum, scenario) {
  const {obs} = this[KEY];
  const lines = gateLines(obs, 'protected_history');
  const lineRe = new RegExp(`\\b${lineNum}\\b`);
  const match = lines.find((l) => l.includes(id) && l.includes(filePath) && lineRe.test(l) && l.includes(scenario));
  assert.ok(match, `got protected_history lines ${show(lines)}, want one naming ${id}, ${filePath}, line ${lineNum} and ${scenario}; feedback:\n${obs.feedback}`);
});

Then(P + 'the protected_history refusal explains how to replace, retire or list as an accepted difference', function () {
  const {obs} = this[KEY];
  const text = gateLines(obs, 'protected_history').join('\n').toLowerCase();
  assert.ok(text.includes('complete new content') || text.includes('replace'), `missing replace guidance in:\n${text}`);
  assert.ok(text.includes('retire'), `missing retire guidance in:\n${text}`);
  assert.ok(text.includes('accepted difference'), `missing accepted difference guidance in:\n${text}`);
});

Then(P + 'the protected_history refusal line names {string} and {string}', function (id, filePath) {
  const {obs} = this[KEY];
  const lines = gateLines(obs, 'protected_history');
  const match = lines.find((l) => l.includes(id) && l.includes(filePath));
  assert.ok(match, `got protected_history lines ${show(lines)}, want one naming ${id} and ${filePath}; feedback:\n${obs.feedback}`);
});

Then(P + 'the package passes and the Intent is published', function () {
  const {obs} = this[KEY];
  assert.equal(obs.published, true, `got exit ${obs.exit} and no published Intent, want it published: ${show(obs)}`);
});

Then(P + 'the design-reference refusal has a line that starts with {string}', function (start) {
  const {obs} = this[KEY];
  const list = designRefLines(obs);
  assert.ok(list.some((l) => l.startsWith(start)), `got design-reference lines ${show(list)}, want one starting with ${JSON.stringify(start)}; feedback:\n${obs.feedback}`);
});

Then(P + 'the refusal has a line that names {string}', function (needle) {
  const {obs} = this[KEY];
  assert.equal(obs.published, false, `got a published Intent, want refusal naming ${needle}: ${show(obs)}`);
  const lines = obs.feedback.split('\n');
  assert.ok(lines.some((l) => l.includes(needle)), `got refusal lines without ${JSON.stringify(needle)}:\n${obs.feedback}`);
});

Then(P + 'the first line ends with this text', function (text) {
  const {obs} = this[KEY];
  const first = (obs.problems || [])[0] || '';
  assert.ok(first.endsWith(text), `got first line ${JSON.stringify(first)}, want it to end with ${JSON.stringify(text)}`);
});
