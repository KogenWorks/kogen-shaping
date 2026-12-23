'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'removed-part-match-needs-a-requirement: ';
const KEY = 'removedPartMatchNeedsARequirement';
const TEST = 'TestRemovedPartMatchNeedsARequirementObservation';
const TARGET = 'shape/removed_part_match_needs_a_requirement_observation_test.go';
const SOURCE = path.join(__dirname, 'removed-part-match-needs-a-requirement__driver', 'observe_test.go.txt');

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
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rpmnar-'));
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
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({RPMNAR_IN: JSON.stringify(input), RPMNAR_OUT: out}), encoding: 'utf8', timeout: 70000, maxBuffer: 32 * 1024 * 1024});
  const shown = `${TEST} (./shape: ${bin} ${args.join(' ')}) exited ${r.status}${r.signal ? ' (' + r.signal + ')' : ''}${r.error ? ' ' + r.error.message : ''}:\n${r.stdout || ''}${r.stderr || ''}`;
  assert.equal(r.status, 0, shown);
  assert.ok(fs.existsSync(out), `${TEST} was absent, skipped or wrote no observation: ${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

const show = (o) => JSON.stringify(o, null, 2);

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

function hasGate(obs, gate) {
  return obs.gate === gate || obs.feedback.split('\n').includes(`[${gate}]`);
}

Given(P + 'a project with the cited picture {string} and an earlier Intent {string}', function (picture, slug) {
  assert.ok(fs.existsSync(SOURCE), `missing driver source at ${SOURCE}`);
  this[KEY] = {
    input: {
      picture,
      app_file: 'app.txt',
      app_content: '',
      earlier_slug: slug,
      earlier_feature: `Feature: Find things\n  Scenario: Open search\n    Then ${slug}: search opens\n`,
      earlier_step_path: `features/steps/${slug}__steps.js`,
      earlier_step_content: `// ${slug} steps\n`,
      removes: null,
    },
  };
});

Given(P + 'the tracked app file contains {string}', function (content) {
  this[KEY].input.app_content = content;
});

Given(P + 'the step file of {string} contains only', function (slug, docString) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  inp.earlier_step_path = `features/steps/${slug}__steps.js`;
  inp.earlier_step_content = docString + '\n';
});

Given(P + 'the acceptance feature of {string} is', function (slug, docString) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  inp.earlier_feature = docString + '\n';
});

Given(P + 'the acceptance feature of {string} places {string} only in {string}', function (slug, word, place) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  switch (place) {
    case 'a scenario name':
      inp.earlier_feature = `Feature: Find things\n  Scenario: ${word} items\n    Then ${slug}: search opens\n`;
      break;
    case 'a description':
      inp.earlier_feature = `Feature: Find things\n  This feature checks ${word} items.\n  Scenario: Open search\n    Checks ${word} state.\n    Then ${slug}: search opens\n`;
      break;
    case 'a comment':
      inp.earlier_feature = `Feature: Find things\n  # ${word} in comment\n  Scenario: Open search\n    # ${word} in scenario comment\n    Then ${slug}: search opens\n`;
      break;
    default:
      assert.fail(`unexpected non-runnable place ${JSON.stringify(place)}`);
  }
});

Given(P + 'the acceptance feature of {string} places {string} in {string} of scenario {string}', function (slug, word, place, scenario) {
  const inp = this[KEY].input;
  inp.earlier_slug = slug;
  switch (place) {
    case 'a step':
      inp.earlier_feature = `Feature: Find things\n  Scenario: ${scenario}\n    Then ${slug}: "${word}" is shown\n`;
      break;
    case 'a table row of a step':
      inp.earlier_feature = `Feature: Find things\n  Scenario: ${scenario}\n    Then ${slug}: statuses are shown\n      | status |\n      | ${word} |\n`;
      break;
    case 'a text block of a step':
      inp.earlier_feature = `Feature: Find things\n  Scenario: ${scenario}\n    Then ${slug}: body is shown\n      """\n      ${word}\n      """\n`;
      break;
    case 'an Examples row':
      inp.earlier_feature = `Feature: Find things\n  Scenario Outline: ${scenario}\n    Then ${slug}: "<status>" is shown\n    Examples:\n      | status |\n      | ${word} |\n`;
      break;
    default:
      assert.fail(`unexpected runnable place ${JSON.stringify(place)}`);
  }
});

When(P + 'the shaper submits the picture with removal identifier {string}', {timeout: 115000}, function (identifier) {
  const world = this[KEY];
  world.input.removes = [{part: 'Search part', words: 'The Search part goes away.', identifiers: [identifier]}];
  world.obs = observe(world.input);
});

Then(P + 'the package is not refused in gate {string}', function (gate) {
  const {obs} = this[KEY];
  assert.equal(hasGate(obs, gate), false, `got refusal in gate ${gate}, want no refusal: ${show(obs)}`);
  assert.equal(obs.published, true, `got exit ${obs.exit} and no published Intent, want it published: ${show(obs)}`);
});

Then(P + 'the package is refused in gate {string}', function (gate) {
  const {obs} = this[KEY];
  assert.equal(obs.published, false, `got a published Intent, want refusal in gate ${gate}: ${show(obs)}`);
  assert.ok(hasGate(obs, gate), `got gate ${JSON.stringify(obs.gate)}, want ${JSON.stringify(gate)}; feedback:\n${obs.feedback}`);
});

Then(P + 'the protected_history refusal line names {string}, {string} and line {int}', function (filePath, id, lineNum) {
  const {obs} = this[KEY];
  const lines = gateLines(obs, 'protected_history');
  const lineRe = new RegExp(`\\b${lineNum}\\b`);
  const match = lines.find((l) => l.includes(filePath) && l.includes(id) && lineRe.test(l));
  assert.ok(match, `got protected_history lines ${show(lines)}, want one naming ${filePath}, ${id} and line ${lineNum}; feedback:\n${obs.feedback}`);
});

Then(P + 'the protected_history refusal line names {string}, {string} and scenario {string}', function (filePath, id, scenario) {
  const {obs} = this[KEY];
  const lines = gateLines(obs, 'protected_history');
  const match = lines.find((l) => l.includes(filePath) && l.includes(id) && l.includes(scenario));
  assert.ok(match, `got protected_history lines ${show(lines)}, want one naming ${filePath}, ${id} and scenario ${scenario}; feedback:\n${obs.feedback}`);
});
