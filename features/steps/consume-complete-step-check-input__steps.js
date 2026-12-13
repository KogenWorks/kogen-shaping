'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');

const PREFIX = 'consume-complete-step-check-input: ';
const VERIFICATION = 'github.com/KogenAI/kogen-verification';
const STEPCHECK = 'verify/stepcheck.go';
const FEASIBILITY = 'verify/feasibility.go';

const MUTATIONS = {
  'the invocation marker is empty': [STEPCHECK, 'resultPrefix := "KOGEN_SELFCHECK_RESULT:" + rand.Text() + ":"', 'resultPrefix := rand.Text()[:0]'],
  'the texts are missing from the input': [STEPCHECK, '"texts": texts,', '"texts": []string{},'],
  'a result line with the fixed old prefix is accepted': [STEPCHECK, 'strings.CutPrefix(line, resultPrefix)', 'strings.CutPrefix(line, "KOGEN_SELFCHECK_RESULT:")'],
  'the noise before the result line is not skipped': [STEPCHECK, 'strings.Split(out.String(), "\\n")', 'strings.Split(out.String(), "\\n")[:1]'],
  'the loads of the result are dropped': [STEPCHECK, 'return raw, true, nil', 'raw.Loads = nil\n\t\t\t\treturn raw, true, nil'],
  'the step matches of the result are dropped': [STEPCHECK, 'return raw, true, nil', 'raw.Steps = nil\n\t\t\t\treturn raw, true, nil'],
  'a missing executable gives no load error': [STEPCHECK, 'StepLoad{File: f, Error: text}', 'StepLoad{File: f}'],
  'the cancellation of the caller is not returned': [STEPCHECK, 'if ctx.Err() != nil {', 'if false {'],
  'the mismatch line does not lead with the actual outcome': [FEASIBILITY, 'actualSummary(actual.Exit, actual.Output, expected.Exit) + " " + d.ID + "/"', 'd.ID + "/"'],
  'the mismatch line leaves out the actual output': [FEASIBILITY, '"; actual " + encode(got)', '"; actual " + encode(got)[:0]'],
  'the mismatch is refused in another class': [FEASIBILITY, '"intent", "not_ready", "declared feasibility evidence failed"', '"intent", "lint", "declared feasibility evidence failed"'],
};

const scratch = [];
let build;

function run(command, args, options = {}) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { cwd: options.cwd || process.cwd(), env: process.env });
    let stdout = '', stderr = '';
    child.stdout.on('data', d => { stdout += d; });
    child.stderr.on('data', d => { stderr += d; });
    child.on('error', reject);
    child.on('close', code => resolve({ code, stdout, stderr }));
    child.stdin.end(options.input || '');
  });
}

async function succeed(command, args, options) {
  const r = await run(command, args, options);
  if (r.code !== 0) throw new Error(`${command} ${args.join(' ')} exited ${r.code}: ${r.stderr}\n${r.stdout}`);
  return r.stdout;
}

async function temp(name) {
  const dir = await fs.mkdtemp(path.join(os.tmpdir(), name));
  scratch.push(dir);
  return dir;
}

function driver() {
  if (!build) build = (async () => {
    const binary = path.join(await temp('consume-step-packet-driver-'), 'driver');
    await succeed('go', ['build', '-o', binary, './features/steps/consume-complete-step-check-input__driver']);
    return binary;
  })();
  return build;
}

function checkResult(result, expected, delivery) {
  assert.equal(result.error, '', 'RunStepScript must not return an error');
  assert.equal(result.loaded, true, `RunStepScript must return loaded true for a ${delivery} packet; loads: ${JSON.stringify(result.raw.loads)}`);
  const observed = {
    loads: result.raw.loads,
    defs: (result.raw.defs || []).map(d => ({ file: d.file, pattern: d.pattern, used: d.used })),
    steps: result.raw.steps,
  };
  assert.deepEqual(observed, expected, `RunStepScript must keep loads, definitions and step matches for a ${delivery} packet`);
  assert.ok(result.shim, 'the packet shim must report what it delivered');
  assert.equal(result.shim.delivery, delivery, 'the packet must be delivered as the scenario states');
  assert.equal(result.shim.resultLines, 1, 'the check must print exactly one line with the result prefix of the packet');
  assert.equal(result.shim.resultPrefixOK, true, 'the packet must carry a result prefix that starts with KOGEN_SELFCHECK_RESULT:');
  assert.equal(result.shim.resultPrefixHidden, true, 'the result prefix must stay out of the command line and the environment');
  if (delivery === 'split') {
    assert.equal(result.shim.splitInsideCharacter, true, 'the split must fall inside a multibyte character');
    assert.equal(result.shim.firstPartConsumed, true, 'the first part must be read before the rest is written');
  }
}

async function mutated(description) {
  const mutation = MUTATIONS[description];
  assert.ok(mutation, `no change is defined for ${description}`);
  const [file, from, to] = mutation;
  const dir = await temp('consume-step-mutant-');
  const source = (await succeed('go', ['list', '-m', '-f', '{{.Dir}}', VERIFICATION])).trim();
  const copy = path.join(dir, 'module');
  await succeed('cp', ['-r', source, copy]);
  await succeed('chmod', ['-R', 'u+w', copy]);
  const target = path.join(copy, file);
  const text = await fs.readFile(target, 'utf8');
  assert.ok(text.includes(from), `${description}: the resolved verification module has no ${JSON.stringify(from)} in ${file}`);
  await fs.writeFile(target, text.replace(from, () => to));
  const gomod = await fs.readFile('go.mod', 'utf8');
  await fs.writeFile(path.join(dir, 'changed.mod'), `${gomod}\nreplace ${VERIFICATION} => ${copy}\n`);
  await fs.copyFile('go.sum', path.join(dir, 'changed.sum'));
  return dir;
}

if (require.main === module) {
  (async () => {
    const mode = process.argv[2];
    assert.ok(mode === 'good' || mode === 'bad');
    const fixture = JSON.parse(await fs.readFile('.kogen/intents/consume-complete-step-check-input/observer-' + mode + '.json', 'utf8'));
    checkResult(fixture.result, fixture.expected, fixture.delivery);
    process.stdout.write('observer accepted\n');
  })().catch(() => { process.stdout.write('observer rejected\n'); process.exitCode = 1; });
} else {
  const { Given, Then, AfterAll } = require('@cucumber/cucumber');
  Given(PREFIX + 'a step file with source', { timeout: -1 }, function (source) {
    this.packetSource = source;
  });
  Given(PREFIX + 'the step texts', { timeout: -1 }, function (texts) {
    this.packetTexts = JSON.parse(texts);
  });
  Given(PREFIX + 'the packet is delivered {word}', { timeout: -1 }, function (delivery) {
    this.packetDelivery = delivery;
  });
  AfterAll({ timeout: -1 }, async function () {
    if (build) await build.catch(() => {});
    for (const dir of scratch) await fs.rm(dir, { recursive: true, force: true });
  });
  Then(PREFIX + 'RunStepScript from the resolved module returns loaded true and one result', { timeout: -1 }, async function (expected) {
    const output = await succeed(await driver(), [], { input: JSON.stringify({ source: this.packetSource, texts: this.packetTexts, delivery: this.packetDelivery }) });
    checkResult(JSON.parse(output), JSON.parse(expected), this.packetDelivery);
  });
  Then(PREFIX + 'go.mod requires exactly these modules and no replace', { timeout: -1 }, async function (table) {
    const text = await fs.readFile('go.mod', 'utf8');
    assert.ok(!/^\s*(replace|exclude|retract)\b/m.test(text), 'go.mod must not carry a replace, exclude or retract directive');
    const got = {};
    for (const m of text.matchAll(/^\s*(?:require\s+)?(\S+\/\S+)\s+(v\S+)(?:\s+\/\/ indirect)?\s*$/gm)) got[m[1]] = m[2];
    const want = Object.fromEntries(table.raw().slice(1).map(r => [r[0], r[1]]));
    assert.deepEqual(got, want, 'go.mod must require exactly the listed module versions');
  });
  Then(PREFIX + 'go.sum holds the checksums of {string} at {string}', { timeout: -1 }, async function (module, version) {
    const lines = (await fs.readFile('go.sum', 'utf8')).split('\n');
    assert.ok(lines.some(l => l.startsWith(`${module} ${version} h1:`)), `go.sum must hold the module checksum of ${module} ${version}`);
    assert.ok(lines.some(l => l.startsWith(`${module} ${version}/go.mod h1:`)), `go.sum must hold the go.mod checksum of ${module} ${version}`);
    await succeed('go', ['list', '-mod=readonly', '-m', 'all']);
  });
  Then(PREFIX + 'the consumer tests {string} and {string} pass with {string} resolved at {string}', { timeout: -1 }, async function (first, second, module, version) {
    const r = await run('go', ['test', '-count=1', '-v', '-run', `^(${first}|${second})$`, './consumes/kogen-verification']);
    const shown = `go test -v -run ^(${first}|${second})$ ./consumes/kogen-verification exited ${r.code}:\n${r.stdout}${r.stderr}`;
    assert.equal(r.code, 0, `${first} and ${second} must pass: ${shown}`);
    for (const name of [first, second]) assert.ok(r.stdout.includes(`--- PASS: ${name} `), `${name} must run and pass: ${shown}`);
    const resolved = (await succeed('go', ['list', '-m', '-f', '{{.Version}}', module])).trim();
    assert.equal(resolved, version, `${module} must resolve at ${version}, got ${resolved}; the tests ran as follows: ${shown}`);
  });
  Then(PREFIX + 'the consumer test {string} fails for each changed verification module', { timeout: -1 }, async function (name, table) {
    const own = await run('go', ['test', '-count=1', '-v', '-run', `^${name}$`, './consumes/kogen-verification']);
    const shown = `go test -v -run ^${name}$ ./consumes/kogen-verification exited ${own.code}:\n${own.stdout}${own.stderr}`;
    assert.ok(own.code === 0 && own.stdout.includes(`--- PASS: ${name} `), `${name} must run and pass before any change: ${shown}`);
    const descriptions = table.raw().slice(1).map(r => r[0]);
    const outcomes = await Promise.all(descriptions.map(async description => {
      try {
        const dir = await mutated(description);
        const r = await run('go', ['test', '-count=1', '-v', '-modfile', path.join(dir, 'changed.mod'), '-run', `^${name}$`, './consumes/kogen-verification']);
        return r.code !== 0 && r.stdout.includes(`--- FAIL: ${name} `) ? '' : `${description}: ${name} must fail, got exit ${r.code}:\n${r.stdout}${r.stderr}`;
      } catch (error) {
        return `${description}: ${error.message}`;
      }
    }));
    const missed = outcomes.filter(Boolean);
    assert.deepEqual(missed, [], `${name} must fail for every changed verification module; unchanged run: ${shown}`);
  });
}
