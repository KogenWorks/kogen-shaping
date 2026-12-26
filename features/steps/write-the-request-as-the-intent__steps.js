'use strict';

// Steps of write-the-request-as-the-intent. They drive the built kogen-shape command and a small
// driver of the public Shape and Approve API against throwaway fixture projects. No step logs in
// to a provider: a run that reaches the model route stops there with exit 4 (no login).

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync, execFileSync } = require('node:child_process');
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');

const P = 'write-the-request-as-the-intent';
const ENV = 'KOGEN_SHAPE_REQUEST_INTENT';
const LONG = { timeout: 115000 };
const MODEL_LINE = 'Model: not applicable — the request is the whole contract';
const repo = process.cwd();
let built = null;

function parentEnv() {
  const env = {};
  for (const [key, value] of Object.entries(process.env)) {
    if (!/^(GIT_|KOGEN_SHAP|KOGEN_PROVIDER_URL|KOGEN_ACCEPTANCE_)/.test(key)) env[key] = value;
  }
  return env;
}

function build() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'wtra-bin-'));
  const out = spawnSync('go', ['build', '-o', dir + path.sep, './cmd/kogen-shape', `./features/steps/${P}__driver`], { cwd: repo, encoding: 'utf8' });
  assert.equal(out.status, 0, `go build: ${out.stdout}${out.stderr}`);
  built = { dir, cli: path.join(dir, 'kogen-shape'), driver: path.join(dir, `${P}__driver`) };
  return built;
}

AfterAll(function () {
  if (built) fs.rmSync(built.dir, { recursive: true, force: true });
});

function write(fx, rel, content, mode) {
  const file = path.join(fx.root, rel);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, content, mode ? { mode } : undefined);
}

function read(fx, rel) {
  return fs.readFileSync(path.join(fx.root, rel), 'utf8');
}

function exists(fx, rel) {
  return fs.existsSync(path.join(fx.root, rel));
}

function env(fx, optIn) {
  const out = parentEnv();
  out.HOME = fx.home;
  out.GIT_CONFIG_GLOBAL = '/dev/null';
  out.GIT_CONFIG_NOSYSTEM = '1';
  out.PATH = `${fx.bin}${path.delimiter}${process.env.PATH}`;
  if (optIn !== undefined) out[ENV] = optIn;
  return out;
}

function git(fx, ...args) {
  return execFileSync('git', args, { cwd: fx.root, env: { ...env(fx), PATH: process.env.PATH }, encoding: 'utf8' });
}

function commit(fx, message) {
  git(fx, 'add', '-A');
  git(fx, 'commit', '-qm', message);
}

function config(extra = '', setup = '') {
  return `version: 1\ncommands:\n${setup}  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: 'true', steps_dir: custom/steps}\n${extra}`;
}

// fixture is a committed project, an empty home (no login) and a git wrapper on PATH that records
// the opt-in variable every Git process received.
function fixture(world) {
  const top = fs.mkdtempSync(path.join(os.tmpdir(), 'wtra-'));
  const fx = { top, root: path.join(top, 'project'), home: path.join(top, 'home'), bin: path.join(top, 'bin'), gitLog: path.join(top, 'git-env.log'), setupLog: path.join(top, 'setup-env.log') };
  for (const dir of [fx.root, fx.home, fx.bin]) fs.mkdirSync(dir, { recursive: true });
  const real = execFileSync('sh', ['-c', 'command -v git'], { encoding: 'utf8' }).trim();
  fs.writeFileSync(path.join(fx.bin, 'git'), `#!/bin/sh\nprintf '%s\\n' "\${${ENV}-unset}" >> '${fx.gitLog}'\nexec '${real}' "$@"\n`, { mode: 0o755 });
  write(fx, '.gitignore', '.kogen/local/\n');
  write(fx, '.kogen/project.yaml', config());
  write(fx, 'calc.js', 'module.exports = {};\n');
  git(fx, 'init', '-q');
  git(fx, 'config', 'user.name', 'Fixture');
  git(fx, 'config', 'user.email', 'fixture@example.invalid');
  git(fx, 'config', 'commit.gpgsign', 'false');
  git(fx, 'config', 'core.hooksPath', '/dev/null');
  commit(fx, 'start');
  world[P] = fx;
  return fx;
}

After(function () {
  const fx = this[P];
  if (fx && fx.top) fs.rmSync(fx.top, { recursive: true, force: true });
});

function shape(fx, slug, request, optIn, revise) {
  const args = ['--project', fx.root, '--slug', slug, '--request', '-'];
  if (revise) args.push('--revise', revise);
  const out = spawnSync(build().cli, args, { input: request, env: env(fx, optIn), cwd: fx.top, encoding: 'utf8' });
  let doc;
  try {
    doc = JSON.parse(out.stdout);
  } catch {
    assert.fail(`kogen-shape stdout is not one JSON object: ${out.stdout}\nstderr: ${out.stderr}`);
  }
  return { code: out.status, doc, stderr: out.stderr, detail: `got exit ${out.status}, error ${JSON.stringify(doc.error)}\nstderr: ${out.stderr}` };
}

function driver(fx, operation, slug, argument, optIn) {
  const out = spawnSync(build().driver, [operation, fx.root, slug, argument], { env: env(fx, optIn), cwd: fx.top, encoding: 'utf8' });
  assert.equal(out.status, 0, `driver ${operation}: ${out.stdout}${out.stderr}`);
  return { ...JSON.parse(out.stdout), stderr: out.stderr };
}

const intentPath = (slug) => `.kogen/intents/${slug}/intent.md`;
const approvalPath = (slug) => `.kogen/local/approvals/${slug}.json`;

function mustShape(fx, slug, request, optIn = '1') {
  const res = shape(fx, slug, request, optIn);
  assert.equal(res.code, 0, `opted-in Shape of ${slug}: want exit 0, ${res.detail}`);
  return res;
}

function mustRefuse(res, code, reason, label) {
  assert.ok(res.code === code && String(res.doc.error).includes(reason), `${label}: want exit ${code} with ${reason}, ${res.detail}`);
}

function hashOf(fx, slug) {
  const res = driver(fx, 'hash', slug, '');
  assert.equal(res.error, '', `package hash of ${slug}`);
  return res.hash;
}

function approve(fx, slug, optIn) {
  return driver(fx, 'approve', slug, hashOf(fx, slug), optIn);
}

function mustApprove(fx, slug) {
  const res = approve(fx, slug);
  assert.ok(res.exit === 0 && exists(fx, approvalPath(slug)), `approve ${slug}: want exit 0 and an approval, got exit ${res.exit} ${res.error}\n${res.stderr}`);
}

function assertValidFacts(fx, slug) {
  const facts = JSON.parse(read(fx, `.kogen/local/packages/${slug}.json`));
  assert.equal(facts.package_state, 'valid', `package facts of ${slug}: got ${JSON.stringify(facts)}, want package_state valid`);
}

function loggedEnv(file) {
  return fs.existsSync(file) ? fs.readFileSync(file, 'utf8').split('\n').filter(Boolean) : [];
}

function namedTest(pkg, name) {
  const out = spawnSync('go', ['test', '-count=1', pkg, '-run', `^${name}$`, '-v'], { cwd: repo, env: { ...process.env, [ENV]: '1' }, encoding: 'utf8' });
  assert.ok(out.status === 0 && out.stdout.includes(`--- PASS: ${name}`), `${name} in ${pkg} with ${ENV}=1: want PASS, got exit ${out.status}\n${out.stdout.slice(-3000)}${out.stderr.slice(-2000)}`);
}

// An earlier Intent with a listed acceptance file and helpers, plus one that only HEAD still holds.
function earlierIntents(fx) {
  write(fx, '.kogen/intents/old-work/intent.md', '# Old work\n\nSlug: old-work\nModel: not applicable — old\nAcceptance:\n- .kogen/intents/old-work/acceptance.feature\n- test/old_check.sh\n- features/steps/old-work__steps.js\n');
  write(fx, '.kogen/intents/old-work/acceptance.feature', 'Feature: old\n');
  write(fx, '.kogen/intents/gone-work/intent.md', '# Gone work\n\nSlug: gone-work\nModel: not applicable — old\nAcceptance:\n');
  write(fx, 'test/old_check.sh', 'exit 0\n');
  write(fx, 'features/steps/old-work__steps.js', 'module.exports = {};\n');
  write(fx, 'features/steps/old-work__driver/main.go', 'package main\n\nfunc main() {}\n');
  write(fx, 'features/steps/old_work_helper.js', 'module.exports = 11;\n');
  write(fx, 'custom/steps/old-work__driver/main.go', 'package main\n\nfunc main() {}\n');
  commit(fx, 'earlier intents');
  fs.rmSync(path.join(fx.root, '.kogen/intents/gone-work'), { recursive: true });
}

Given(`${P}: the built Shape command`, LONG, function () {
  build();
});

Given(`${P}: a fixture project without a provider login`, function () {
  fixture(this);
});

Given(`${P}: the project protects {string}`, function (entries) {
  const fx = this[P];
  const list = entries.split(' ').map((e) => `'${e}'`).join(', ');
  write(fx, '.kogen/project.yaml', config(`protect: [${list}]\n`));
  commit(fx, 'protect');
});

Given(`${P}: earlier Intents are committed`, function () {
  earlierIntents(this[P]);
});

When(`${P}: Shape runs with opt-in {string} for slug {string} and the request:`, LONG, function (optIn, slug, request) {
  const fx = this[P];
  fx.slug = slug;
  fx.result = shape(fx, slug, request + '\n', optIn);
});

Then(`${P}: the request is the Intent, written without a model, ending in:`, function (expected) {
  const fx = this[P];
  const res = fx.result;
  assert.equal(res.code, 0, `want exit 0 without a login, ${res.detail}`);
  const text = read(fx, intentPath(fx.slug));
  assert.equal(res.doc.intent.content, text, 'the command reports the written intent.md');
  assert.match(text, /^# \S.*\n/, `intent.md starts with a title, got:\n${text}`);
  assert.ok(text.includes(`\nSlug: ${fx.slug}\n`), `got:\n${text}\nwant the Slug line`);
  assert.ok(text.includes(`\n${MODEL_LINE}\n`), `got:\n${text}\nwant the line ${MODEL_LINE}`);
  assert.match(text, /\nAcceptance:\n\s*\n## /, `want an empty Acceptance: list, got:\n${text}`);
  const at = text.indexOf('\n## Request\n');
  assert.ok(at >= 0, `want a ## Request section, got:\n${text}`);
  assert.equal(text.slice(at + '\n## Request\n'.length).trim(), expected.trim(), 'the request under ## Request: got, want');
});

Then(`${P}: the package facts of slug {string} say valid`, function (slug) {
  assertValidFacts(this[P], slug);
});

Then(`${P}: Shape itself starts no Git process with the opt-in variable`, LONG, function () {
  const fx = this[P];
  fs.rmSync(fx.gitLog, { force: true });
  const res = driver(fx, 'shape', 'git-req', 'Add an is-odd helper.', '1');
  assert.ok(res.exit === 0 && res.error === '', `opted-in Shape through the API: got exit ${res.exit} ${res.error}\n${res.stderr}`);
  const seen = loggedEnv(fx.gitLog);
  assert.ok(seen.length > 0, 'the Git wrapper saw no Git process');
  assert.deepEqual([...new Set(seen)], ['unset'], `values of ${ENV} that Git processes received: got, want`);
});

Then(`${P}: the file {string} contains {string}`, function (file, text) {
  assert.ok(fs.readFileSync(path.join(repo, file), 'utf8').includes(text), `${file} does not contain ${text}`);
});

Then(`${P}: the existing test {string} of package {string} passes with the opt-in set`, LONG, function (name, pkg) {
  namedTest(pkg, name);
});

Then(`${P}: these settings still shape with a model and write no Intent:`, LONG, function (table) {
  const fx = this[P];
  mustShape(fx, 'control-req', 'Add an is-even helper.\n');
  table.hashes().forEach((row, i) => {
    const slug = `model-${i}`;
    const optIn = row.value === 'unset' ? undefined : row.value === 'empty' ? '' : row.value;
    const script = path.join(fx.root, 'scripts/screen');
    fs.rmSync(script, { force: true });
    if (row.project === 'screen script') write(fx, 'scripts/screen', '#!/bin/sh\nexit 0\n', 0o755);
    const res = shape(fx, slug, 'Add an is-even helper.\n', optIn);
    assert.equal(res.code, 4, `${row.value}, ${row.project}: want the model route (exit 4 without a login), ${res.detail}`);
    assert.ok(!exists(fx, intentPath(slug)), `${row.value}, ${row.project}: an Intent was written`);
  });
});

Then(`${P}: a pending question checkpoint keeps the model route and stays as it was`, function () {
  const fx = this[P];
  fs.rmSync(path.join(fx.root, 'scripts/screen'), { force: true });
  const state = '{"slug":"asked-req","rounds":[{}]}';
  write(fx, '.kogen/local/shaping/asked-req/state.json', state, 0o600);
  const res = shape(fx, 'asked-req', '1: a\n', '1');
  assert.ok(res.code !== 0 && !String(res.doc.error).includes('request/answers_file'), `pending questions: want the model route, ${res.detail}`);
  assert.ok(!exists(fx, intentPath('asked-req')), 'pending questions: an Intent was written');
  assert.equal(read(fx, '.kogen/local/shaping/asked-req/state.json'), state, 'the saved checkpoint: got, want');
});

Then(`${P}: no Git process of the command received the opt-in variable`, LONG, function () {
  const fx = this[P];
  fs.rmSync(fx.gitLog, { force: true });
  const res = shape(fx, 'git-env', 'Add a race check to .kogen/project.yaml.\n', '1');
  assert.equal(res.code, 4, `want the model route (exit 4 without a login), ${res.detail}`);
  const seen = loggedEnv(fx.gitLog);
  assert.ok(seen.length > 0, 'the Git wrapper saw no Git process');
  assert.deepEqual([...new Set(seen)], ['unset'], `values of ${ENV} that Git processes received: got, want`);
});

Then(`${P}: every other opt-in value is refused before a model or a write:`, LONG, function (table) {
  const fx = this[P];
  table.hashes().forEach((row) => {
    const res = shape(fx, 'bad-value', 'Add an is-even helper.\n', JSON.parse(row.value));
    mustRefuse(res, 3, 'environment/shape_request_intent', row.value);
    assert.ok(!exists(fx, '.kogen/intents') && !exists(fx, '.kogen/local'), `${row.value}: files were written`);
  });
});

Then(`${P}: an invalid value is refused with --revise and leaves the Intent unchanged`, function () {
  const fx = this[P];
  mustShape(fx, 'demo-req', 'Add an is-even helper.\n');
  const before = read(fx, intentPath('demo-req'));
  const res = shape(fx, 'demo-req', 'Accept zero.\n', 'yes', hashOf(fx, 'demo-req'));
  mustRefuse(res, 3, 'environment/shape_request_intent', '--revise with yes');
  assert.equal(read(fx, intentPath('demo-req')), before, 'intent.md after the refusal: got, want');
});

Then(`${P}: each request falls through to the model, naming the path:`, LONG, function (table) {
  const fx = this[P];
  table.hashes().forEach((row, i) => {
    const slug = `path-${i}`;
    const res = shape(fx, slug, row.request + '\n', '1');
    assert.equal(res.code, 4, `${row.request}: want the model route (exit 4 without a login), ${res.detail}`);
    const notice = res.stderr.split('\n').find((line) => line.includes('shaping with model'));
    assert.ok(notice && notice.includes(row.path), `${row.request}: want a stderr notice with "shaping with model" naming ${row.path}, got:\n${res.stderr}`);
    assert.ok(!exists(fx, intentPath(slug)), `${row.request}: an Intent was written`);
  });
});

Then(`${P}: the request is written as the Intent with no notice`, function () {
  const fx = this[P];
  const res = fx.result;
  assert.equal(res.code, 0, `want exit 0, ${res.detail}`);
  assert.ok(!res.stderr.includes('shaping with model'), `unexpected notice:\n${res.stderr}`);
  assert.ok(read(fx, intentPath(fx.slug)).includes(`\n${MODEL_LINE}\n`), 'want a request Intent');
});

Then(`${P}: answers, contradictions and a blank request are refused without an Intent`, LONG, function () {
  const fx = this[P];
  for (const answers of ['1: a\n2: keep the old name\n', 'all: recommended\n']) {
    mustRefuse(shape(fx, 'answers', answers, '1'), 2, 'request/answers_file', JSON.stringify(answers));
  }
  const contradiction = 'Add a helper.\n\n## Acceptance\n1. First case. Outcome: is_even(4) returns true.\n2. Second case. Outcome: is_even(4) returns true.\n';
  mustRefuse(shape(fx, 'contradiction', contradiction, '1'), 1, 'request/needs_rewrite', 'contradiction');
  const blank = driver(fx, 'shape', 'blank', '  \n\t ', '1');
  assert.ok(blank.exit === 2 && blank.error.includes('request/empty'), `blank request: want exit 2 request/empty, got exit ${blank.exit} ${blank.error}`);
  for (const slug of ['answers', 'contradiction', 'blank']) assert.ok(!exists(fx, intentPath(slug)), `${slug}: an Intent was written`);
});

Then(`${P}: a fresh request replaces an uncommitted request Intent, its stale state and approval`, LONG, function () {
  const fx = this[P];
  mustShape(fx, 'demo-req', 'First version.\n');
  mustApprove(fx, 'demo-req');
  assertValidFacts(fx, 'demo-req');
  write(fx, '.kogen/local/shaping/demo-req/passed.json', '{"sha256":"deadbeef"}');
  write(fx, '.kogen/local/shaping/demo-req/questions.json', '[{"question":"old?"}]');
  mustShape(fx, 'demo-req', 'Second version.\n');
  const text = read(fx, intentPath('demo-req'));
  assert.ok(text.includes('Second version.') && !text.includes('First version.'), `the Intent was not replaced:\n${text}`);
  assert.ok(!exists(fx, approvalPath('demo-req')), 'the stale approval was kept');
  assert.ok(!exists(fx, '.kogen/local/shaping/demo-req'), 'the stale shaping state was kept');
  assertValidFacts(fx, 'demo-req');
});

Then(`${P}: a tracked or model-written Intent under the slug is kept`, function () {
  const fx = this[P];
  const modelIntent = '# Kept\n\nSlug: model-made\nModel: not applicable — a pure function\nAcceptance:\n';
  write(fx, intentPath('model-made'), modelIntent);
  mustRefuse(shape(fx, 'model-made', 'Add a helper.\n', '1'), 5, 'intent/exists', 'model-written Intent');
  assert.equal(read(fx, intentPath('model-made')), modelIntent, 'model-written intent.md: got, want');
  git(fx, 'add', intentPath('demo-req'));
  git(fx, 'commit', '-qm', 'land the request Intent');
  const before = read(fx, intentPath('demo-req'));
  mustRefuse(shape(fx, 'demo-req', 'Third version.\n', '1'), 5, 'intent/exists', 'tracked Intent');
  assert.equal(read(fx, intentPath('demo-req')), before, 'tracked intent.md: got, want');
});

Then(`${P}: a correction of an approved request Intent needs the current hash and no protected path`, LONG, function () {
  const fx = this[P];
  mustShape(fx, 'demo-req', 'Add an is-even helper.\n');
  mustApprove(fx, 'demo-req');
  const before = read(fx, intentPath('demo-req'));
  const hash = hashOf(fx, 'demo-req');
  const wrong = hash === '0'.repeat(64) ? '1'.repeat(64) : '0'.repeat(64);
  const stale = shape(fx, 'demo-req', 'Accept zero.\n', '1', wrong);
  assert.notEqual(stale.code, 0, `a wrong hash was accepted, ${stale.detail}`);
  for (const request of ['Also lengthen the timeout in **.kogen/project.yaml**.\n', 'Also features/steps/old-work__driver/main.go should print 12.\n']) {
    mustRefuse(shape(fx, 'demo-req', request, '1', hash), 1, 'request/protected_file', request);
  }
  assert.equal(read(fx, intentPath('demo-req')), before, 'intent.md after the refusals: got, want');
});

Then(`${P}: the correction {string} heading {string} is appended and the approval kept`, function (first, heading) {
  const fx = this[P];
  const before = read(fx, intentPath('demo-req'));
  const approval = read(fx, approvalPath('demo-req'));
  const request = `${first}\n\n## ${heading}\n\n\`\`\`sh\n# keep this comment\n\`\`\`\n`;
  const res = shape(fx, 'demo-req', request, undefined, hashOf(fx, 'demo-req'));
  assert.equal(res.code, 0, `revise: want exit 0 without a login, ${res.detail}`);
  const want = `${before.replace(/\n+$/, '')}\n\n### Correction\n\n${first}\n\n### ${heading}\n\n\`\`\`sh\n# keep this comment\n\`\`\`\n`;
  assert.equal(read(fx, intentPath('demo-req')), want, 'revised intent.md: got, want');
  assert.equal(read(fx, approvalPath('demo-req')), approval, 'the approval: got, want');
});

Then(`${P}: a correction of a model-written Intent goes to the model even when opted in`, function () {
  const fx = this[P];
  const modelIntent = '# Kept\n\nSlug: model-made\nModel: not applicable — a pure function\nAcceptance:\n';
  write(fx, intentPath('model-made'), modelIntent);
  const res = shape(fx, 'model-made', 'Accept zero.\n', '1', hashOf(fx, 'model-made'));
  assert.notEqual(res.code, 0, `want the model route, which has no login, ${res.detail}`);
  assert.equal(read(fx, intentPath('model-made')), modelIntent, 'model-written intent.md: got, want');
});

Then(`${P}: the request Intent {string} is approved without scenarios or proofs`, LONG, function (slug) {
  const fx = this[P];
  assert.ok(!exists(fx, `.kogen/intents/${slug}/acceptance.feature`), 'a request Intent has no scenarios');
  fs.rmSync(path.join(fx.root, `.kogen/local/packages/${slug}.json`), { force: true });
  mustApprove(fx, slug);
  assertValidFacts(fx, slug);
});

const MODEL_INTENT = (extra) => `# Add an is-even check\n\nSlug: is-even\nModel: not applicable — a pure function without state\nAcceptance:\n- .kogen/intents/is-even/acceptance.feature\n- features/steps/is-even__steps.js\n\n${extra}\n\n## Decisions\n- Non-integers raise TypeError. (source: request)\n\n## Source comparison\n- The request asks for is_even; the feature covers it.\n\n## Tests\n- is_even returns True for even integers: add test_is_even (unit)\n\n## Feasibility\n- none\n`;

function modelPackage(fx, prose) {
  write(fx, intentPath('is-even'), MODEL_INTENT(prose));
  write(fx, '.kogen/intents/is-even/acceptance.feature', 'Feature: Is even\n  Scenario: Even numbers\n    Given is-even: the number 4\n    Then is-even: it is even\n');
  write(fx, 'features/steps/is-even__steps.js', "const { Given, Then } = require('@cucumber/cucumber');\nGiven('is-even: the number {int}', function () {});\nThen('is-even: it is even', function () {});\n");
}

Then(`${P}: approving a model-written Intent that edits an earlier step file is still refused`, LONG, function () {
  const fx = this[P];
  modelPackage(fx, 'Change features/steps/old-work__steps.js directly.');
  const res = driver(fx, 'approve', 'is-even', '', '1');
  assert.ok(res.exit === 1 && res.error.includes('intent/protected_changes') && res.error.includes('features/steps/old-work__steps.js'), `want intent/protected_changes, got exit ${res.exit} ${res.error}`);
});

Then(`${P}: approve runs setup and Git without the opt-in variable`, LONG, function () {
  const fx = this[P];
  write(fx, '.kogen/project.yaml', config('', `  setup: ['echo "\${${ENV}-unset}" >> ${fx.setupLog}']\n`));
  commit(fx, 'record the setup environment');
  modelPackage(fx, 'A pure function.');
  fs.rmSync(fx.gitLog, { force: true });
  const res = driver(fx, 'approve', 'is-even', '', '1');
  const setup = loggedEnv(fx.setupLog);
  assert.ok(setup.length > 0, `approve ran no setup command, got exit ${res.exit} ${res.error}\n${res.stderr}`);
  assert.deepEqual([...new Set(setup)], ['unset'], `values of ${ENV} that setup received: got, want`);
  const seen = loggedEnv(fx.gitLog);
  assert.deepEqual([...new Set(seen)], ['unset'], `values of ${ENV} that Git processes received: got, want`);
});

Then(`${P}: go.mod requires these modules directly, at these versions or later:`, function (table) {
  const out = spawnSync('go', ['mod', 'edit', '-json'], { cwd: repo, encoding: 'utf8' });
  assert.equal(out.status, 0, out.stderr);
  const required = JSON.parse(out.stdout).Require;
  const stamp = (version) => version.match(/(\d{14})-[0-9a-f]{12}$/)?.[1] ?? '';
  for (const row of table.hashes()) {
    const found = required.find((r) => r.Path === `github.com/KogenAI/${row.module}`);
    assert.ok(found && !found.Indirect, `go.mod: want a direct requirement of ${row.module}, got ${JSON.stringify(found)}`);
    assert.ok(stamp(found.Version) >= stamp(row.version), `go.mod: ${row.module} got ${found.Version}, want ${row.version} or later`);
  }
});
