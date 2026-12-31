const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const key = 'shaping-spec-only-ignore-runs';
const driver = './features/steps/shaping-spec-only-ignore-runs__driver';

function run(command, args, cwd) {
  return execFileSync(command, args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'], timeout: 110000 });
}

function write(root, file, content) {
  fs.mkdirSync(path.dirname(path.join(root, file)), { recursive: true });
  fs.writeFileSync(path.join(root, file), content);
}

function state(world) {
  if (!world[key]) {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'sso-'));
    world[key] = { root };
    write(root, '.kogen/project.yaml', 'version: 1\ncommands:\n  checks: [{name: unit, run: "true"}]\n  acceptance: {run: "true", steps_dir: features/steps}\n');
    write(root, '.kogen/intents/fixture/intent.md', '# Add a fixture\n\nSlug: fixture\nModel: not applicable — no state\nAcceptance:\n- .kogen/intents/fixture/acceptance.feature\n\nA fixture.\n');
    write(root, '.gitignore', '.kogen/local/\n');
    run('git', ['init', '-q'], root);
    run('git', ['add', '-A'], root);
    run('git', ['-c', 'user.name=Fixture', '-c', 'user.email=fixture@example.invalid', '-c', 'commit.gpgsign=false', 'commit', '-qm', 'fixture'], root);
  }
  return world[key];
}

Given('shaping-spec-only-ignore-runs: a checkout with an uncommitted file {string}', function (file) {
  write(state(this).root, file, 'draft\n');
});

Given('shaping-spec-only-ignore-runs: a checkout with a draft that Shape refused', function () {
  const { root } = state(this);
  write(root, '.kogen/local/shaping/fixture/not-ready.json', '{"gate":"decision_check","problems":["repair the draft"]}');
});

When('shaping-spec-only-ignore-runs: preflight runs', function () {
  const s = state(this);
  const report = JSON.parse(run('go', ['run', driver, s.root, 'preflight'], process.cwd()));
  s.dirty = report.data.blockers.filter(b => b.reason === 'dirty_tree').flatMap(b => b.paths);
});

When('shaping-spec-only-ignore-runs: approval of the draft is refused', function () {
  const s = state(this);
  s.lines = run('go', ['run', driver, s.root, 'approve'], process.cwd()).trimEnd().split('\n');
});

Then('shaping-spec-only-ignore-runs: preflight reports no uncommitted path', function () {
  const { dirty } = state(this);
  assert.deepEqual(dirty, [], `got dirty paths ${JSON.stringify(dirty)}, want none`);
});

Then('shaping-spec-only-ignore-runs: preflight reports exactly the uncommitted path {string}', function (file) {
  const { dirty } = state(this);
  assert.deepEqual(dirty, [file], `got dirty paths ${JSON.stringify(dirty)}, want ${JSON.stringify([file])}`);
});

Then('shaping-spec-only-ignore-runs: the recovery advice is {string}', function (advice) {
  const { lines } = state(this);
  assert.ok(lines.includes(advice), `got ${JSON.stringify(lines)}, want a line ${JSON.stringify(advice)}`);
});

Then('shaping-spec-only-ignore-runs: the repository\'s {string} ignores {string}', function (rules, file) {
  let got = '';
  try {
    got = run('git', ['-c', 'core.excludesFile=/dev/null', 'check-ignore', '--no-index', '-v', file], process.cwd());
  } catch (error) {
    got = String(error.stdout);
  }
  assert.ok(got.startsWith(`${rules}:`), `got ${JSON.stringify(got)}, want ${file} ignored by ${rules}`);
});

Then('shaping-spec-only-ignore-runs: the command {string} succeeds', function (command) {
  const [name, ...args] = command.split(' ');
  run(name, args, process.cwd());
});

After(function () {
  if (this && this[key]) fs.rmSync(this[key].root, { recursive: true, force: true });
});
