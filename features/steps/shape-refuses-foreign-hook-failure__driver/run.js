'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const slug = 'shape-refuses-foreign-hook-failure';
const harness = path.join(__dirname, 'observe_test.go.txt');
const test = 'TestForeignHookCollisionObservation';

function run(implementations = []) {
  const root = process.cwd();
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'foreign-hook-'));
  try {
    const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !k.startsWith('KOGEN_ACCEPTANCE_')));
    const replacement = {[path.join(root, 'shape/foreign_hook_observation_test.go')]: harness};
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
      env: {...env, FOREIGN_HOOK_OUT: output},
      encoding: 'utf8',
      timeout: 65000,
      maxBuffer: 8 * 1024 * 1024,
    });
    assert.equal(result.status, 0, `${test}: ${binary} -test.run ^${test}$ failed: ${result.error || ''}\n${result.stdout || ''}${result.stderr || ''}`);
    assert.ok(fs.existsSync(output), `${test}: ${binary} -test.run ^${test}$ absent, skipped or ran zero times; no observation file: ${result.stdout || ''}${result.stderr || ''}`);
    const data = JSON.parse(fs.readFileSync(output, 'utf8'));
    assert.deepStrictEqual(Object.keys(data).sort(), ['after-collision', 'before-all', 'before-hook', 'listed-hook', 'own-hook', 'reused-step'], `${test}: missing scripted cases`);
    return data;
  } finally {
    fs.rmSync(dir, {recursive: true, force: true});
  }
}

const checks = {
  refusal(data, name, prefix, file, line, errText) {
    const out = data[name].output1;
    assert.ok(out.startsWith(prefix), `${name}: refusal does not start with ${JSON.stringify(prefix)}: ${JSON.stringify(out.slice(0, 300))}`);
    assert.ok(out.includes(file), `${name}: refusal does not contain file ${JSON.stringify(file)}: ${JSON.stringify(out.slice(0, 300))}`);
    assert.ok(out.includes(String(line)), `${name}: refusal does not contain line ${line}: ${JSON.stringify(out.slice(0, 300))}`);
    assert.ok(out.includes(errText), `${name}: refusal does not contain ${JSON.stringify(errText)}: ${JSON.stringify(out.slice(0, 300))}`);
  },
  accepted(data, name, exit, scenarios) {
    assert.equal(data[name].exit, exit, `${name}: exit = ${data[name].exit}, want ${exit}\nstdout: ${data[name].stdout}`);
    assert.ok(data[name].stdout.includes(scenarios), `${name}: stdout does not include ${JSON.stringify(scenarios)}: ${JSON.stringify(data[name].stdout)}`);
  },
  namedOnce(data, name, file, line) {
    const out = data[name].output1;
    assert.ok(out.startsWith('step file collision:'), `${name}: not a step file collision refusal: ${JSON.stringify(out.slice(0, 300))}`);
    const fileCount = out.split(file).length - 1;
    const locCount = out.split(file + ':' + line).length - 1;
    assert.equal(fileCount, 1, `${name}: expected ${file} once, got ${fileCount} in ${JSON.stringify(out)}`);
    assert.equal(locCount, 1, `${name}: expected ${file}:${line} once, got ${locCount} in ${JSON.stringify(out)}`);
  },
  noCollision(data, names, exit, forbidden) {
    for (const name of names) {
      assert.equal(data[name].exit, exit, `${name}: exit = ${data[name].exit}, want ${exit}\noutput1: ${data[name].output1}`);
      assert.ok(!data[name].output1.includes(forbidden), `${name}: unexpected ${JSON.stringify(forbidden)} in ${JSON.stringify(data[name].output1)}`);
    }
  },
  reusedAccepted(data, name, failed, passed, forbidden) {
    assert.equal(data[name].exit, 0, `${name}: exit = ${data[name].exit}, err = ${data[name].err}\noutput1: ${data[name].output1}`);
    assert.deepStrictEqual([data[name].failed, data[name].passed], [failed, passed], `${name}: scenario counts differ`);
    assert.ok(!data[name].output1.includes(forbidden), `${name}: unexpected ${JSON.stringify(forbidden)} in ${JSON.stringify(data[name].output1)}`);
  },
};

function qualify(mode) {
  assert.ok(['good', 'bad'].includes(mode), 'qualification requires good or bad');
  const controls = JSON.parse(fs.readFileSync(`.kogen/intents/${slug}/controls.json`, 'utf8'));
  const feature = fs.readFileSync(`.kogen/intents/${slug}/acceptance.feature`, 'utf8');
  const P = slug + ': ';
  const list = [];
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" refusal starts with "([^"]+)" and names "([^"]+)", line (\\d+), and "([^"]+)"', 'g'))) {
    list.push(['refusal:' + m[1], d => checks.refusal(d, m[1], m[2], m[3], +m[4], m[5])]);
  }
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" case accepts the renamed World key with exit (\\d+) and "([^"]+)"', 'g'))) {
    list.push(['accepted:' + m[1], d => checks.accepted(d, m[1], +m[2], m[3])]);
  }
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" refusal names "([^"]+)" and line (\\d+) once', 'g'))) {
    list.push(['once:' + m[1], d => checks.namedOnce(d, m[1], m[2], +m[3])]);
  }
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" and "([^"]+)" cases finish with exit (\\d+) and no "([^"]+)" text', 'g'))) {
    list.push(['nocollision:' + m[1] + ',' + m[2], d => checks.noCollision(d, [m[1], m[2]], +m[3], m[4])]);
  }
  for (const m of feature.matchAll(new RegExp('(?:Then|And) ' + P + 'the "([^"]+)" case is accepted as ordinary red with (\\d+) failed scenarios, (\\d+) passed, and no "([^"]+)" text', 'g'))) {
    list.push(['reused:' + m[1], d => checks.reusedAccepted(d, m[1], +m[2], +m[3], m[4])]);
  }
  assert.deepStrictEqual(list.map(x => x[0]).sort(), [
    'accepted:after-collision',
    'nocollision:own-hook,listed-hook',
    'once:after-collision',
    'refusal:after-collision',
    'refusal:before-all',
    'refusal:before-hook',
    'reused:reused-step',
  ], 'qualification must consume every feature expectation');
  const rejects = data => list.filter(([, f]) => { try { f(data); return false; } catch (e) { return true; } }).map(x => x[0]);
  if (mode === 'good') {
    const data = run([controls.correct]);
    assert.deepStrictEqual(rejects(data), [], 'the correct implementation must satisfy every expectation');
    console.log('observer accepted the correct implementation');
    return;
  }
  const expected = {
    'No collision check': 'refusal:after-collision',
    'Duplicate file and line per scenario': 'once:after-collision',
    'Skip Before hooks': 'refusal:before-hook',
    'Skip BeforeAll run hooks': 'refusal:before-all',
    'Refuse own and listed hooks too': 'nocollision:own-hook,listed-hook',
    'Refuse reused older steps too': 'reused:reused-step',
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
