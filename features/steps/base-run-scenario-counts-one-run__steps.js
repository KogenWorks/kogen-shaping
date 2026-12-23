'use strict';
// Acceptance of base-run-scenario-counts-one-run. The When steps run the scenario of an earlier
// Intent in its own Cucumber process, with the project's acceptance command; the Then steps judge
// the messages that Cucumber wrote. For a given observed count, a stand-in `go` earlier in PATH
// "compiles" a program that reports that count instead of running the shape package.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');
const {When, Then} = require('@cucumber/cucumber');

const P = 'base-run-scenario-counts-one-run: ';
const COMMAND = 'NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require \'features/steps/*.js\'';

const FAKE_GO = `#!/bin/sh
while [ $# -gt 0 ]; do
  if [ "$1" = -o ]; then cp "$BRSC_FAKE/observer" "$2"; exit; fi
  shift
done
echo "stand-in go: no -o argument" >&2
exit 1
`;
const FAKE_OBSERVER = `#!/bin/sh
cp "$BRSC_FAKE/observed.json" "$SBRO_OUT" && echo "--- PASS: TestSBROObserve (0.00s)"
`;

function runScenario(slug, count) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'base-run-scenario-counts-one-run-'));
  try {
    const messages = path.join(dir, 'messages.ndjson');
    const env = {...process.env, BRSC_MESSAGES: messages};
    for (const k of Object.keys(env)) if (k.startsWith('KOGEN_ACCEPTANCE_')) delete env[k];
    if (count !== undefined) {
      fs.writeFileSync(path.join(dir, 'go'), FAKE_GO, {mode: 0o755});
      fs.writeFileSync(path.join(dir, 'observer'), FAKE_OBSERVER, {mode: 0o755});
      fs.writeFileSync(path.join(dir, 'observed.json'), JSON.stringify({
        exit: 0, error: '', published: true, baseRuns: 2, otherBaseRuns: 1, otherShapedRuns: count, stderr: '', stdout: '',
      }));
      env.BRSC_FAKE = dir;
      env.PATH = dir + path.delimiter + env.PATH;
    }
    const command = `${COMMAND} --format "message:$BRSC_MESSAGES" .kogen/intents/${slug}/acceptance.feature`;
    const r = spawnSync('sh', ['-c', command], {env, encoding: 'utf8', timeout: 280000, maxBuffer: 64 * 1024 * 1024});
    const output = `${command}\nexit ${r.status} error ${r.error || ''}\n${r.stdout}${r.stderr}`;
    const steps = fs.existsSync(messages) ? readSteps(fs.readFileSync(messages, 'utf8')) : [];
    return {status: r.status, stdout: r.stdout, output, steps};
  } finally {
    fs.rmSync(dir, {recursive: true, force: true});
  }
}

// readSteps pairs the text of every Gherkin step that finished with its reported status.
function readSteps(ndjson) {
  const text = new Map();
  const pickleStep = new Map();
  const steps = [];
  for (const line of ndjson.split('\n').filter(Boolean)) {
    const m = JSON.parse(line);
    if (m.pickle) for (const s of m.pickle.steps) text.set(s.id, s.text);
    if (m.testCase) for (const s of m.testCase.testSteps) if (s.pickleStepId) pickleStep.set(s.id, s.pickleStepId);
    if (m.testStepFinished && pickleStep.has(m.testStepFinished.testStepId)) {
      steps.push({text: text.get(pickleStep.get(m.testStepFinished.testStepId)), status: m.testStepFinished.testStepResult.status});
    }
  }
  return steps;
}

When(P + 'the scenario of Intent {string} is run on the repository\'s code', {timeout: 300000}, function (slug) {
  this.baseRunScenarioCountsOneRun = runScenario(slug);
});

When(P + 'the scenario of Intent {string} is run with an observed count of {int} runs with the shaped files', {timeout: 300000}, function (slug, count) {
  this.baseRunScenarioCountsOneRun = runScenario(slug, count);
});

Then(P + 'its step ending with {string} is reported as {string}', function (ending, status) {
  const {steps, output} = this.baseRunScenarioCountsOneRun;
  const got = steps.filter(s => s.text.endsWith(ending));
  assert.equal(got.length, 1, `got ${got.length} step(s) ending with ${JSON.stringify(ending)}, want 1; the steps that ran: ${JSON.stringify(steps, null, 2)}\n${output}`);
  assert.equal(got[0].status, status, `got status ${got[0].status}, want ${status}: ${got[0].text}\n${output}`);
});

Then(P + 'the run reports {string} and ends with exit {int}', function (summary, exit) {
  const {status, stdout, output} = this.baseRunScenarioCountsOneRun;
  assert.ok(stdout.split('\n').includes(summary), `got no summary line ${JSON.stringify(summary)}, want it\n${output}`);
  assert.equal(status, exit, `got exit ${status}, want ${exit}\n${output}`);
});
