'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const slug = 'shape-refuses-unloadable-replacement';
const harness = path.join(__dirname, 'observe_test.go.txt');
const test = 'TestReplacementLoadObservation';

function run(implementations = []) {
  const root = process.cwd();
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'repl-load-'));
  try {
    const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !k.startsWith('KOGEN_ACCEPTANCE_')));
    const replacement = {[path.join(root, 'shape/replacement_load_observation_test.go')]: harness};
    for (const impl of implementations) {
      for (const [p, v] of Object.entries(impl.files)) {
        const dest = path.join(dir, p);
        fs.mkdirSync(path.dirname(dest), {recursive: true});
        if (typeof v === 'string') fs.writeFileSync(dest, v);
        else {
          if (!fs.existsSync(dest)) fs.copyFileSync(path.join(root, p), dest);
          cp.execFileSync('git', ['apply', '-'], {cwd: dir, input: v.patch, env, stdio: ['pipe', 'pipe', 'pipe']});
        }
        replacement[path.join(root, p)] = dest;
      }
    }
    const overlay = path.join(dir, 'overlay.json');
    const binary = path.join(dir, 'shape.test');
    const output = path.join(dir, 'observation.json');
    fs.writeFileSync(overlay, JSON.stringify({Replace: replacement}));
    const args = ['test', '-c', '-vet=off', '-overlay', overlay, '-o', binary, './shape'];
    const built = cp.spawnSync('go', args, {env, encoding: 'utf8', timeout: 70000, maxBuffer: 8 * 1024 * 1024});
    assert.equal(built.status, 0, `${test}: go ${args.join(' ')} failed: ${built.error || ''}\n${built.stdout || ''}${built.stderr || ''}`);
    const result = cp.spawnSync(binary, ['-test.run', '^' + test + '$', '-test.timeout=60s'], {
      cwd: path.join(root, 'shape'),
      env: {...env, REPL_LOAD_OUT: output},
      encoding: 'utf8',
      timeout: 65000,
      maxBuffer: 8 * 1024 * 1024,
    });
    assert.equal(result.status, 0, `${test}: ${binary} -test.run ^${test}$ failed: ${result.error || ''}\n${result.stdout || ''}${result.stderr || ''}`);
    assert.ok(fs.existsSync(output), `${test}: ${binary} -test.run ^${test}$ absent, skipped or ran zero times; no observation file: ${result.stdout || ''}${result.stderr || ''}`);
    const data = JSON.parse(fs.readFileSync(output, 'utf8'));
    assert.deepStrictEqual(Object.keys(data).sort(), ['coupled-helper', 'non-step-replacement', 'syntax-and-fix', 'throws-on-load', 'unavailable-tools'], `${test}: missing scripted cases`);
    return data;
  } finally {
    fs.rmSync(dir, {recursive: true, force: true});
  }
}

const checks = {
  refusal(data, name, prefix, file, line, errText) {
    const out = data[name].output1;
    assert.ok(out.startsWith(prefix), `${name}: refusal does not start with ${JSON.stringify(prefix)}: ${JSON.stringify(out.slice(0, 300))}`);
    assert.ok(out.includes('nothing was published'), `${name}: refusal does not say nothing was published: ${JSON.stringify(out.slice(0, 300))}`);
    assert.ok(out.includes(`${file}:${line}`), `${name}: refusal does not name ${JSON.stringify(`${file}:${line}`)}: ${JSON.stringify(out.slice(0, 300))}`);
    assert.ok(out.includes(errText), `${name}: refusal does not contain ${JSON.stringify(errText)}: ${JSON.stringify(out.slice(0, 300))}`);
  },
  resubmissionReady(data, name, exit, forbidden) {
    assert.equal(data[name].exit, exit, `${name}: exit = ${data[name].exit}, want ${exit}, err = ${data[name].err}\noutput2: ${data[name].output2}`);
    assert.equal(data[name].published, true, `${name}: expected published package`);
    assert.equal(data[name].disk_unchanged, true, `${name}: earlier step file on disk was modified`);
    assert.ok(!data[name].output2.includes(forbidden), `${name}: unexpected ${JSON.stringify(forbidden)} in ${JSON.stringify(data[name].output2)}`);
  },
  notPublished(data, name) {
    assert.equal(data[name].published, false, `${name}: refused package must not be published`);
    assert.equal(data[name].disk_unchanged, true, `${name}: earlier step file on disk was modified`);
  },
  ready(data, name, exit, forbidden) {
    assert.equal(data[name].exit, exit, `${name}: exit = ${data[name].exit}, want ${exit}, err = ${data[name].err}\noutput1: ${data[name].output1}`);
    assert.equal(data[name].published, true, `${name}: expected published package`);
    assert.ok(!data[name].output1.includes(forbidden), `${name}: unexpected ${JSON.stringify(forbidden)} in ${JSON.stringify(data[name].output1)}`);
  },
};

function qualify(mode) {
  assert.ok(['good', 'bad'].includes(mode), 'qualification requires good or bad');
  const controls = JSON.parse(fs.readFileSync(`.kogen/intents/${slug}/controls.json`, 'utf8'));
  const feature = fs.readFileSync(`.kogen/intents/${slug}/acceptance.feature`, 'utf8');
  const P = slug + ': ';
  const list = [];
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" refusal starts with "([^"]+)", says nothing was published, and names "([^"]+)", line (\\d+), and "([^"]+)"', 'g'))) {
    list.push(['refusal:' + m[1], d => checks.refusal(d, m[1], m[2], m[3], +m[4], m[5])]);
  }
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" case reaches the shaper and accepts a loadable resubmission with exit (\\d+) and no "([^"]+)" text', 'g'))) {
    list.push(['resubmission:' + m[1], d => checks.resubmissionReady(d, m[1], +m[2], m[3])]);
  }
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" case does not publish the package', 'g'))) {
    list.push(['notpublished:' + m[1], d => checks.notPublished(d, m[1])]);
  }
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" case ends ready with exit (\\d+) and no "([^"]+)" text', 'g'))) {
    list.push(['ready:' + m[1], d => checks.ready(d, m[1], +m[2], m[3])]);
  }
  assert.deepStrictEqual(list.map(x => x[0]).sort(), [
    'notpublished:throws-on-load',
    'ready:coupled-helper',
    'ready:non-step-replacement',
    'ready:unavailable-tools',
    'refusal:syntax-and-fix',
    'refusal:throws-on-load',
    'resubmission:syntax-and-fix',
  ], 'qualification must consume every feature expectation');
  const rejects = data => list.filter(([, f]) => { try { f(data); return false; } catch (e) { return true; } }).map(x => x[0]);
  if (mode === 'good') {
    const data = run([controls.correct]);
    assert.deepStrictEqual(rejects(data), [], 'the correct implementation must satisfy every expectation');
    console.log('observer accepted the correct implementation');
    return;
  }
  const expected = {
    'No replacement load check': 'refusal:syntax-and-fix',
    'Omit line number from refusal': 'refusal:syntax-and-fix',
    'Skip runtime throws on load': 'refusal:throws-on-load',
    'Load without applying non-step replacements in scratch': 'ready:coupled-helper',
    'Load non-step replacements too': 'ready:non-step-replacement',
    'Refuse when step library is unavailable': 'ready:unavailable-tools',
  };
  assert.equal(controls.wrong.length, 6);
  for (const w of controls.wrong) {
    const got = rejects(run([controls.correct, w]));
    assert.ok(got.includes(expected[w.name]), `${w.name}: expected rejection by ${expected[w.name]}, got ${JSON.stringify(got)}`);
  }
  console.log('observer rejected all 6 wrong implementations');
  process.exitCode = 1;
}
module.exports = {run, checks, harness};
if (require.main === module) qualify(process.argv[2]);
