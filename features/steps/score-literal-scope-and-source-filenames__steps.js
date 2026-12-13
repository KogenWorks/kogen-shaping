'use strict';
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawn} = require('node:child_process');
const assert = require('node:assert/strict');
const {Given, When, Then, AfterAll} = require('@cucumber/cucumber');

const PREFIX = 'score-literal-scope-and-source-filenames: ';
const REPO = path.resolve(__dirname, '../..');
let built;

function findExecutable(name) {
  for (const dir of (process.env.PATH || '').split(path.delimiter).filter(Boolean)) {
    const candidate = path.join(dir, name);
    try {
      fs.accessSync(candidate, fs.constants.X_OK);
      if (fs.statSync(candidate).isFile()) return candidate;
    } catch (error) {
      continue;
    }
  }
  assert.fail(`${PREFIX}no ${name} executable on the acceptance PATH`);
}

function execute(command, args, options) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, options);
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', chunk => { stdout += chunk; });
    child.stderr.on('data', chunk => { stderr += chunk; });
    child.on('error', reject);
    child.on('close', code => resolve({code, stdout, stderr}));
  });
}

function scorer() {
  if (!built) {
    built = (async () => {
      const dir = await fs.promises.mkdtemp(path.join(os.tmpdir(), 'intentscore-cli-'));
      const bin = path.join(dir, 'kogen-intent-score');
      const result = await execute(findExecutable('go'), ['build', '-o', bin, './cmd/kogen-intent-score'], {cwd: REPO});
      assert.strictEqual(result.code, 0, `${PREFIX}go build ./cmd/kogen-intent-score exited ${result.code}: ${result.stderr.slice(0, 2000)}`);
      return {dir, bin};
    })();
  }
  return built;
}

async function score(intent) {
  const {bin} = await scorer();
  const root = await fs.promises.mkdtemp(path.join(os.tmpdir(), 'intentscore-checkout-'));
  try {
    const dir = path.join(root, '.kogen', 'intents', 'demo');
    await fs.promises.mkdir(dir, {recursive: true});
    const tags = [...intent.matchAll(/^- (R[0-9]+):/gm)].map(match => `@${match[1]}`).join(' ');
    await fs.promises.writeFile(path.join(root, '.kogen', 'project.yaml'), 'version: 1\n');
    await fs.promises.writeFile(path.join(dir, 'intent.md'), intent);
    await fs.promises.writeFile(path.join(dir, 'acceptance.feature'), `Feature: Demo\n  ${tags}\n  Scenario: Test\n    Then result is 0\n`);
    const result = await execute(bin, ['--project', root, '--slug', 'demo'], {cwd: root});
    assert.ok(result.code === 0 || result.code === 1, `${PREFIX}kogen-intent-score exited ${result.code} on ${JSON.stringify(intent)}: ${result.stderr.slice(0, 2000)}`);
    const parsed = JSON.parse(result.stdout);
    assert.ok(Array.isArray(parsed.misses), `${PREFIX}no misses array in ${result.stdout}`);
    return parsed.misses;
  } finally {
    await fs.promises.rm(root, {recursive: true, force: true});
  }
}

Given(PREFIX + 'an Intent that excludes the area {string}', function (area) {
  this.area = area;
});

When(PREFIX + 'the Score function runs once for each of these requirements', {timeout: -1}, async function (table) {
  this.runs = [];
  for (const [requirement] of table.raw()) {
    const misses = await score(`## Requirements\n- R1: ${requirement}\n## Out of scope\n- ${this.area}\n`);
    this.runs.push({input: requirement, misses});
  }
});

When(PREFIX + 'the Score function runs once for each of these items in the {string} section', {timeout: -1}, async function (section, table) {
  this.runs = [];
  for (const [item] of table.raw()) {
    const misses = await score(`## Requirements\n- R1: Print output.\n## ${section}\n- ${item}\n`);
    this.runs.push({input: item, misses});
  }
});

When(PREFIX + 'the Score function runs on this Intent', {timeout: -1}, async function (text) {
  this.runs = [{input: 'the Intent text', misses: await score(text + '\n')}];
});

Then(PREFIX + 'no run reported a miss', function () {
  for (const run of this.runs) {
    assert.deepStrictEqual(run.misses, [], `${PREFIX}${JSON.stringify(run.input)} reported misses`);
  }
});

Then(PREFIX + 'every run reported exactly one miss with rule {string} and detail {string}', function (rule, detail) {
  for (const run of this.runs) {
    assert.deepStrictEqual(run.misses, [{rule, detail}], `${PREFIX}${JSON.stringify(run.input)} reported other misses`);
  }
});

Then(PREFIX + 'each run reported exactly the miss in its row', function (table) {
  const rows = table.hashes();
  assert.strictEqual(this.runs.length, rows.length, `${PREFIX}${this.runs.length} runs for ${rows.length} rows`);
  rows.forEach((row, index) => {
    assert.strictEqual(this.runs[index].input, row.item, `${PREFIX}row ${index} is for another input`);
    assert.deepStrictEqual(this.runs[index].misses, [{rule: row.rule, detail: row.detail}], `${PREFIX}${JSON.stringify(row.item)} reported other misses`);
  });
});

Then(PREFIX + 'the misses are exactly these in order', function (table) {
  const expected = table.hashes().map(row => ({rule: row.rule, detail: row.detail}));
  assert.deepStrictEqual(this.runs[0].misses, expected, `${PREFIX}reported misses differ`);
});

AfterAll({timeout: -1}, async function () {
  if (built) {
    const {dir} = await built;
    await fs.promises.rm(dir, {recursive: true, force: true});
  }
});
