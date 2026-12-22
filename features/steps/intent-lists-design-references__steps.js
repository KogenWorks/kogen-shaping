'use strict';
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const {spawn, spawnSync} = require('node:child_process');
const {After, Given, When, Then} = require('@cucumber/cucumber');

const P = 'intent-lists-design-references: ';
const KEY = 'intent-lists-design-references';
const SLUG = 'screen-demo';
const INTENT_REL = `.kogen/intents/${SLUG}/intent.md`;
const FEATURE_REL = `.kogen/intents/${SLUG}/acceptance.feature`;
const STEPS_REL = `features/steps/${SLUG}__steps.js`;

// What an Intent with a cited picture must say, and the lists of parts that each entry carries.
const PICTURE_DECIDES = 'An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.';
const PARTS = {
  shows: [{part: 'The demo screen.', now: 'missing', words: 'Render the demo screen.'}],
  removes: [],
};

const FEATURE_TEXT =
  'Feature: Screen demo\n' +
  '  Scenario: Screen check\n' +
  '    Given screen-demo: a sample value\n' +
  '    Then screen-demo: it matches\n';

const STEPS_TEXT =
  "const {Given, Then} = require('@cucumber/cucumber');\n" +
  "Given('screen-demo: a sample value', function() { this['screen-demo'] = 1; });\n" +
  "Then('screen-demo: it matches', function() { require('node:assert/strict').equal(this['screen-demo'], 1); });\n";

let binDir = null;
let builtBins = null;

process.on('exit', () => {
  if (binDir) fs.rmSync(binDir, {recursive: true, force: true});
});

function cleanEnv(extra) {
  const env = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (k.startsWith('KOGEN_ACCEPTANCE_') || k === 'KOGEN_PROVIDER_URL') continue;
    if (k.startsWith('GIT_')) continue;
    env[k] = v;
  }
  return {
    ...env,
    KOGEN_NODE: process.env.KOGEN_NODE || process.execPath,
    KOGEN_CUCUMBER: process.env.KOGEN_CUCUMBER || path.resolve('testdata/tools/cucumber/node_modules'),
    GIT_CONFIG_GLOBAL: '/dev/null',
    GIT_CONFIG_NOSYSTEM: '1',
    GIT_AUTHOR_NAME: 'Fixture',
    GIT_AUTHOR_EMAIL: 'fixture@example.invalid',
    GIT_COMMITTER_NAME: 'Fixture',
    GIT_COMMITTER_EMAIL: 'fixture@example.invalid',
    ...extra,
  };
}

function ensureBinaries() {
  if (builtBins) return builtBins;
  binDir = fs.mkdtempSync(path.join(os.tmpdir(), 'ildr-bin-'));
  const shapeBin = path.join(binDir, 'kogen-shape');
  const approveBin = path.join(binDir, 'approve-driver');
  const env = cleanEnv({});
  const r1 = spawnSync('go', ['build', '-o', shapeBin, './cmd/kogen-shape'], {env, encoding: 'utf8', timeout: 100000});
  assert.equal(r1.status, 0, `go build ./cmd/kogen-shape failed: ${r1.stdout}${r1.stderr}`);
  const r2 = spawnSync('go', ['build', '-o', approveBin, './features/steps/intent-lists-design-references__driver'], {env, encoding: 'utf8', timeout: 100000});
  assert.equal(r2.status, 0, `go build approve-driver failed: ${r2.stdout}${r2.stderr}`);
  builtBins = {shapeBin, approveBin};
  return builtBins;
}

function writeFile(root, rel, content) {
  const full = path.join(root, rel);
  fs.mkdirSync(path.dirname(full), {recursive: true});
  fs.writeFileSync(full, content);
}

function runCmd(bin, args, env) {
  return new Promise((resolve, reject) => {
    const child = spawn(bin, args, {env});
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', b => { stdout += b; });
    child.stderr.on('data', b => { stderr += b; });
    child.on('error', reject);
    child.on('close', code => resolve({code, stdout, stderr}));
    child.stdin.end();
  });
}

function makeIntent(designRefBlock) {
  const block = designRefBlock ? `\n${PICTURE_DECIDES}\n\n\`\`\`kogen-design-reference\n${designRefBlock}\n\`\`\`\n` : '';
  return (
    '# Add screen demo\n\n' +
    `Slug: ${SLUG}\n` +
    'Model: not applicable — pure display fixture without state\n' +
    'Acceptance:\n' +
    `- ${FEATURE_REL}\n` +
    `- ${STEPS_REL}\n\n` +
    'Render the demo screen.\n' +
    block +
    '\n## Decisions\n' +
    '- Render the demo screen with a sample check. (source: request)\n\n' +
    '## Source comparison\n' +
    '- addressed: the request asks for a demo screen check.\n\n' +
    '## Tests\n' +
    '- Sample screen check: acceptance scenario (scenario)\n\n' +
    '## Feasibility\n' +
    '- none\n'
  );
}

function createCheckout(world, citedNames) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'ildr-'));
  const state = {tmp, root: path.join(tmp, 'checkout'), home: path.join(tmp, 'home'), hashes: {}, feedbacks: []};
  world[KEY] = state;
  fs.mkdirSync(state.root, {recursive: true});
  writeFile(
    state.home,
    '.kogen/credentials/chatgpt.json',
    JSON.stringify({
      access_token: 'access',
      refresh_token: 'refresh',
      client_id: 'oaiapp_fixture',
      expires_at: Math.floor(Date.now() / 1000) + 86400,
    })
  );
  writeFile(state.root, 'README.md', '# Demo\nA small demo.\n');
  writeFile(state.root, '.gitignore', '.kogen/local/\n');
  writeFile(
    state.root,
    '.kogen/project.yaml',
    'version: 1\n' +
      'commands:\n' +
      "  checks: [{name: unit, run: 'true'}]\n" +
      '  acceptance:\n' +
      '    run: \'"$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require "features/steps/*.js" --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"\'\n' +
      '    steps_dir: features/steps\n'
  );
  const env = cleanEnv({HOME: state.home});
  for (const args of [
    ['init', '-q'],
    ['config', 'user.name', 'Fixture'],
    ['config', 'user.email', 'fixture@example.invalid'],
    ['add', '.'],
    ['-c', 'commit.gpgsign=false', 'commit', '-qm', 'fixture'],
  ]) {
    const r = spawnSync('git', args, {cwd: state.root, env, encoding: 'utf8'});
    assert.equal(r.status, 0, `git ${args.join(' ')}: ${r.stderr}`);
  }
  if (citedNames) {
    for (const name of citedNames) {
      const data = Buffer.from(`\x89PNG\r\n\x1a\nfixture-${name}`, 'latin1');
      writeFile(state.root, `.kogen/local/knowledge/cited/${name}`, data);
      state.hashes[name] = crypto.createHash('sha256').update(data).digest('hex');
    }
  }
}

async function runShapeWithProposal(state, intentMD) {
  const {shapeBin} = ensureBinaries();
  const feedbacks = [];
  let calls = 0;
  const server = http.createServer((req, res) => {
    let body = '';
    req.on('data', b => { body += b; });
    req.on('end', () => {
      try {
        const payload = JSON.parse(body);
        for (const item of payload.input || []) {
          if (item && item.type === 'function_call_output' && typeof item.output === 'string') {
            feedbacks.push(item.output);
          }
        }
        const names = (payload.tools || []).map(t => t.name || (t.function || {}).name);
        let name = 'submit';
        let args;
        if (names.includes('submit_contract_review')) {
          name = 'submit_contract_review';
          args = {findings: [], environment: []};
        } else if (names.includes('submit_contract_confirmation')) {
          name = 'submit_contract_confirmation';
          args = {verdicts: []};
        } else if (names.includes('submit_decision_check')) {
          name = 'submit_decision_check';
          args = {items: []};
        } else if (names.includes('submit_literal_check')) {
          name = 'submit_literal_check';
          args = {items: []};
        } else if (names.includes('submit_example_check')) {
          name = 'submit_example_check';
          args = {items: []};
        } else {
          calls++;
          args = {
            files: [
              {path: INTENT_REL, content: intentMD},
              {path: FEATURE_REL, content: FEATURE_TEXT},
              {path: STEPS_REL, content: STEPS_TEXT},
            ],
          };
        }
        res.writeHead(200, {'Content-Type': 'text/event-stream'});
        const frame = x => res.write('data: ' + JSON.stringify(x) + '\n\n');
        if (name === 'submit' && calls === 1) {
          frame({
            type: 'response.output_item.done',
            output_index: 0,
            item: {type: 'function_call', call_id: `read-${calls}`, name: 'read_file', arguments: JSON.stringify({path: 'README.md'})},
          });
        }
        frame({
          type: 'response.output_item.done',
          output_index: name === 'submit' && calls === 1 ? 1 : 0,
          item: {type: 'function_call', call_id: `call-${calls}-${name}`, name, arguments: JSON.stringify(args)},
        });
        frame({
          type: 'response.completed',
          response: {
            id: `resp-${calls}`,
            model: 'gpt-6.1-sol',
            usage: {input_tokens: 100, input_tokens_details: {cached_tokens: 0}, output_tokens: 30, output_tokens_details: {reasoning_tokens: 10}},
          },
        });
        res.end();
      } catch (e) {
        res.writeHead(500);
        res.end(String(e));
      }
    });
  });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  try {
    const reqFile = path.join(state.tmp, 'request.txt');
    fs.writeFileSync(reqFile, 'Render the demo screen with a sample check.\n');
    const env = cleanEnv({
      HOME: state.home,
      KOGEN_PROVIDER_URL: `http://127.0.0.1:${server.address().port}`,
    });
    const res = await runCmd(shapeBin, ['--project', state.root, '--slug', SLUG, '--request', reqFile], env);
    state.result = res;
    state.feedbacks = feedbacks;
    state.doc = JSON.parse(res.stdout);
  } finally {
    await new Promise(resolve => server.close(resolve));
  }
}

After(function () {
  const state = this[KEY];
  if (state && typeof state === 'object' && typeof state.tmp === 'string') {
    fs.rmSync(state.tmp, {recursive: true, force: true});
    delete this[KEY];
  }
});

Given(P + 'a fixture checkout with cited images {string} and {string}', function (first, second) {
  createCheckout(this, [first, second]);
});

Given(P + 'a fixture checkout with no cited folder', function () {
  createCheckout(this, null);
});

When(P + 'standalone Shape runs with a proposal without a design-reference block', {timeout: 110000}, async function () {
  await runShapeWithProposal(this[KEY], makeIntent(null));
});

When(P + 'standalone Shape runs with a proposal carrying valid design references for {string} and {string}', {timeout: 110000}, async function (first, second) {
  const state = this[KEY];
  const entries = [
    {file: first, sha256: state.hashes[first], governs: 'Decides the first screen layout; leaves out footer copy.', capture: 'screen-a.png', ...PARTS},
    {file: second, sha256: state.hashes[second], governs: 'Decides the second screen layout; leaves out modal state.', capture: 'screen-b.png', ...PARTS},
  ];
  await runShapeWithProposal(state, makeIntent(JSON.stringify(entries, null, 2)));
});

When(P + 'standalone Shape runs with a proposal whose hash for {string} is wrong and {string} is right', {timeout: 110000}, async function (wrongFile, rightFile) {
  const state = this[KEY];
  const entries = [
    {file: wrongFile, sha256: '0'.repeat(64), governs: 'Decides the first screen layout; leaves out footer copy.', capture: 'screen-a.png', ...PARTS},
    {file: rightFile, sha256: state.hashes[rightFile], governs: 'Decides the second screen layout; leaves out modal state.', capture: 'screen-b.png', ...PARTS},
  ];
  await runShapeWithProposal(state, makeIntent(JSON.stringify(entries, null, 2)));
});

When(P + 'the approval card is rendered for the accepted Intent', {timeout: 110000}, async function () {
  const state = this[KEY];
  assert.equal(state.result.code, 0, `expected accepted Shape before card, got exit ${state.result.code}: ${state.result.stdout}\n${state.result.stderr}`);
  const {approveBin} = ensureBinaries();
  const env = cleanEnv({HOME: state.home});
  state.card = await runCmd(approveBin, ['--project', state.root, '--slug', SLUG], env);
});

Then(P + 'standalone Shape refuses and the feedback names {string} and {string}', function (first, second) {
  const state = this[KEY];
  assert.notEqual(state.result.code, 0, `expected refusal, got exit 0: ${state.result.stdout}`);
  assert.equal(state.doc.intent, null, `expected no published intent, got: ${state.result.stdout}`);
  const combined = state.feedbacks.join('\n');
  assert.ok(combined.includes(first), `expected refusal feedback to name ${first}, got:\n${combined}`);
  assert.ok(combined.includes(second), `expected refusal feedback to name ${second}, got:\n${combined}`);
});

Then(P + 'standalone Shape accepts and intent.md contains both file names and both hashes', function () {
  const state = this[KEY];
  assert.equal(state.result.code, 0, `expected acceptance, got exit ${state.result.code}: ${state.result.stdout}\n${state.result.stderr}`);
  assert.equal(state.doc.error, null);
  assert.ok(state.doc.intent && typeof state.doc.intent.content === 'string');
  const content = fs.readFileSync(path.join(state.root, INTENT_REL), 'utf8');
  for (const [name, hash] of Object.entries(state.hashes)) {
    assert.ok(content.includes(name), `expected intent.md to contain ${name}`);
    assert.ok(content.includes(hash), `expected intent.md to contain hash ${hash} for ${name}`);
  }
});

Then(P + 'standalone Shape refuses and the feedback names {string} and not {string}', function (named, omitted) {
  const state = this[KEY];
  assert.notEqual(state.result.code, 0, `expected refusal, got exit 0: ${state.result.stdout}`);
  assert.equal(state.doc.intent, null, `expected no published intent, got: ${state.result.stdout}`);
  const combined = state.feedbacks.join('\n');
  assert.ok(combined.includes(named), `expected refusal feedback to name ${named}, got:\n${combined}`);
  assert.ok(!combined.includes(omitted), `expected refusal feedback not to name ${omitted}, got:\n${combined}`);
});

Then(P + 'standalone Shape accepts the proposal without a design-reference block', function () {
  const state = this[KEY];
  assert.equal(state.result.code, 0, `expected acceptance, got exit ${state.result.code}: ${state.result.stdout}\n${state.result.stderr}`);
  assert.equal(state.doc.error, null);
  assert.ok(state.doc.intent && typeof state.doc.intent.content === 'string');
});

Then(P + 'the approval card lists {string} and {string}', function (first, second) {
  const state = this[KEY];
  assert.equal(state.card.code, 5, `expected approval card exit 5, got ${state.card.code}: ${state.card.stdout}\n${state.card.stderr}`);
  assert.ok(state.card.stdout.includes(first), `expected approval card to list ${first}, got:\n${state.card.stdout}`);
  assert.ok(state.card.stdout.includes(second), `expected approval card to list ${second}, got:\n${state.card.stdout}`);
});
