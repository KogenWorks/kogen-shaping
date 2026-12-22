'use strict';
// Acceptance of invalid-question-check-is-asked-again. Compiles the shape package tests with the
// Go overlay harness invalid-question-check-is-asked-again__driver/harness_test.go.txt, runs one
// named harness test per scenario, and checks the JSON observation written to IQCA_OUT.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {When, Then} = require('@cucumber/cucumber');

const SLUG = 'invalid-question-check-is-asked-again';
const P = SLUG + ': ';
const HARNESS = path.resolve('features/steps/invalid-question-check-is-asked-again__driver/harness_test.go.txt');
const TESTS = {
  'external-recover': 'TestIQCAExternalRecover',
  'native-recover': 'TestIQCANativeRecover',
  'external-both-invalid': 'TestIQCAExternalBothInvalid',
  'native-both-invalid': 'TestIQCANativeBothInvalid',
  'external-valid-first': 'TestIQCAExternalValidFirst',
  'native-valid-first': 'TestIQCANativeValidFirst',
};

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

let built;
function build() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'iqca-'));
  owned.push(dir);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/iqca_acceptance_test.go')]: HARNESS}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env({}), encoding: 'utf8', timeout: 280000});
  if (b.status !== 0) throw new Error(`go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`);
  built = {dir, bin};
  return built;
}

const ran = {};
function observe(key) {
  const test = TESTS[key];
  assert.ok(test, `unknown harness scenario ${key}`);
  if (ran[key]) return ran[key];
  const b = build();
  const out = path.join(b.dir, test + '.json');
  const args = ['-test.run', '^' + test + '$', '-test.count=1', '-test.v', '-test.timeout=100s'];
  const r = spawnSync(b.bin, args, {cwd: path.resolve('shape'), env: env({IQCA_OUT: out}), encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024});
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + test + ' ')) {
    throw new Error(`${test}: shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}\n${text}`);
  }
  ran[key] = JSON.parse(fs.readFileSync(out, 'utf8'));
  return ran[key];
}

function invalidEvents(o) {
  return (o.events || []).filter(e => {
    if (!e || typeof e.event !== 'string') return false;
    return e.event.includes('question') && e.event !== 'question_check';
  });
}

function shown(o) {
  return `exit=${o.exit}, error=${JSON.stringify(o.error)}, qc_calls=${o.qc_calls}, questions_pending=${o.questions_pending}, invalid_events=${JSON.stringify(invalidEvents(o))}`;
}

function eventAttempt(ev) {
  for (const k of ['attempt', 'attempt_number', 'try']) {
    if (typeof ev[k] === 'number') return ev[k];
  }
  for (const [k, v] of Object.entries(ev)) {
    if (k !== 'event' && typeof v === 'number') return v;
  }
  return undefined;
}

function eventStrings(ev) {
  return Object.entries(ev)
    .filter(([k, v]) => k !== 'event' && typeof v === 'string')
    .map(([k, v]) => ({key: k, value: v}));
}

function eventAnswer(ev) {
  for (const k of ['answer', 'raw', 'payload', 'response', 'output', 'body', 'text']) {
    if (typeof ev[k] === 'string') return ev[k];
  }
  const strs = eventStrings(ev).filter(({key}) => !['reason', 'why', 'error', 'message'].includes(key));
  return strs.length > 0 ? strs[0].value : undefined;
}

When(P + 'the {word} case is shaped', {timeout: 300000}, function (key) {
  this[SLUG] = observe(key);
});

Then(P + 'the question reaches the user', function () {
  const o = this[SLUG];
  assert.equal(o.exit, 5, `expected exit 5 so the question reaches the user\n` + shown(o));
  assert.equal(o.error, '', `expected no error\n` + shown(o));
  assert.equal(o.questions_pending, true, `expected questions.json to be written\n` + shown(o));
  assert.ok(String(o.stdout || '').includes('1. Which wording?'), `expected stdout to contain the question\nstdout=${JSON.stringify(o.stdout)}\n` + shown(o));
});

Then(P + 'Shape fails with {string} and nothing is asked', function (code) {
  const o = this[SLUG];
  assert.equal(o.exit, 1, `expected exit 1\n` + shown(o));
  assert.equal(`${o.error_class}/${o.error_reason}`, code, `expected error ${code}\n` + shown(o));
  assert.equal(o.questions_pending, false, `expected nothing to be asked\n` + shown(o));
  assert.equal(o.stdout, '', `expected empty stdout when nothing is asked\n` + shown(o));
});

Then(P + 'the error message says two answers were invalid', function () {
  const o = this[SLUG];
  const msg = String(o.error || '').toLowerCase();
  assert.ok(
    (msg.includes('two') || msg.includes('2')) && msg.includes('invalid'),
    `expected error message to say two answers were invalid, got: ${JSON.stringify(o.error)}\n` + shown(o)
  );
});

Then(P + 'exactly {int} question-check call(s) was/were made', function (n) {
  const o = this[SLUG];
  assert.equal(o.qc_calls, n, `expected ${n} question-check call(s), got ${o.qc_calls}\n` + shown(o));
});

Then(P + 'the second question-check call includes the question text {string}', function (text) {
  const o = this[SLUG];
  assert.ok(
    String(o.qc_second_prompt || '').includes(text),
    `expected second question-check call to include ${JSON.stringify(text)}, got: ${JSON.stringify(o.qc_second_prompt)}\n` + shown(o)
  );
});

Then(P + 'the second question-check call quotes the questionInvalid reason for {int} question', function (count) {
  const o = this[SLUG];
  const expected = `the question check answer is not a valid submit_question_check payload (expected one item for each question 1 to ${count}); nothing was asked`;
  assert.ok(
    String(o.qc_second_prompt || '').includes(expected),
    `expected second question-check call to quote ${JSON.stringify(expected)}, got: ${JSON.stringify(o.qc_second_prompt)}\n` + shown(o)
  );
});

Then(P + 'events.ndjson has {int} invalid question-check event(s)', function (n) {
  const o = this[SLUG];
  const evs = invalidEvents(o);
  assert.equal(evs.length, n, `expected ${n} invalid question-check event(s) in events.ndjson, got ${evs.length}\n` + shown(o));
});

Then(P + 'invalid question-check event {int} has attempt {int} and reason containing {string}', function (index, attempt, substr) {
  const o = this[SLUG];
  const evs = invalidEvents(o);
  const ev = evs[index - 1];
  assert.ok(ev, `missing invalid question-check event ${index}\n` + shown(o));
  assert.equal(eventAttempt(ev), attempt, `event ${index} attempt mismatch: ${JSON.stringify(ev)}\n` + shown(o));
  const strs = eventStrings(ev).map(s => s.value);
  assert.ok(
    strs.some(v => v.includes(substr)),
    `event ${index} has no string field containing ${JSON.stringify(substr)}: ${JSON.stringify(ev)}\n` + shown(o)
  );
});

Then(P + 'invalid question-check event {int} has the answer cut to at most {int} bytes and credentials redacted', function (index, limit) {
  const o = this[SLUG];
  const evs = invalidEvents(o);
  const ev = evs[index - 1];
  assert.ok(ev, `missing invalid question-check event ${index}\n` + shown(o));
  const ans = eventAnswer(ev);
  assert.ok(typeof ans === 'string' && ans.length > 0, `event ${index} missing recorded answer string: ${JSON.stringify(ev)}\n` + shown(o));
  const bytes = Buffer.byteLength(ans, 'utf8');
  assert.ok(bytes <= limit, `event ${index} recorded answer is ${bytes} bytes, want at most ${limit}\n` + shown(o));
  assert.ok(!ans.includes('qc-secret-token-987654'), `event ${index} leaked TOKEN secret in recorded answer\n` + shown(o));
  assert.ok(!ans.includes('qc-inline-secret-12345'), `event ${index} leaked api_key secret in recorded answer\n` + shown(o));
});
