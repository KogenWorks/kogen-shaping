'use strict';
// Acceptance of skip-readiness-repeat-when-refused. The Then steps compile the shape package's
// tests with the Go test below (through a Go overlay) and run it once per case. Each case drives
// the package's real checkSubmission (with a real configured static check and scripted provider)
// using the existing readinessObserver seam, and writes what happened as JSON.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'skip-readiness-repeat-when-refused: ';
const TEST = 'TestSRRWRAcceptance';
const CASES = ['static_refuses', 'literal_refuses'];
const PROGRESS = 'kogen: readiness timed out while other checks ran; repeating it alone';
let ran;
let current;

const GO = [
  'package shape',
  '',
  'import (',
  '\t"context"',
  '\t"encoding/json"',
  '\t"os"',
  '\t"path/filepath"',
  '\t"strings"',
  '\t"sync/atomic"',
  '\t"testing"',
  '\t"time"',
  '',
  '\t"github.com/KogenAI/kogen-loop/sys"',
  '\t"github.com/KogenAI/kogen-verification/verify"',
  ')',
  '',
  'func srrwrTimeout() error {',
  '\te := sys.Fail("intent", "not_ready", "acceptance timed out", 1)',
  '\te.Lines = []string{"acceptance timed out: command exceeds the 120-second limit", "Acceptance ran for 120.2s before it was stopped with its process group.", "It wrote no output before it was stopped.", "host load at start: 1-minute 9.50, 5-minute 7.46; load alone does not establish the cause."}',
  '\treturn e',
  '}',
  '',
  'func TestSRRWRAcceptance(t *testing.T) {',
  '\tout := os.Getenv("SRRWR_OUT")',
  '\tfor _, name := range strings.Split(os.Getenv("SRRWR_CASES"), ",") {',
  '\t\tname := name',
  '\t\tt.Run(name, func(t *testing.T) { srrwrCase(t, name, out) })',
  '\t}',
  '}',
  '',
  'func srrwrCase(t *testing.T, name, out string) {',
  '\tf := newShpFx(t)',
  '\tstarted, done := filepath.Join(f.Aux, "static-started"), filepath.Join(f.Aux, "static-done")',
  '\tcommand := "touch " + started + "; sleep 0.4; touch " + done',
  '\tif name == "static_refuses" {',
  '\t\tcommand += "; ! grep -q BAD features/steps/is-even__steps.js"',
  '\t}',
  '\tf.write(".kogen/project.yaml", "version: 1\\ncommands:\\n  checks:\\n    - name: slow\\n      run: \'"+command+"\'\\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\\n")',
  '\tf.git("add", "-A")',
  '\tf.git("commit", "-qm", "sleeping check")',
  '\tsh := f.shaping()',
  '\tsh.request = "Add calc.is_even(n). Non-integers raise TypeError."',
  '\tif name == "literal_refuses" {',
  '\t\tsh.request = orderCodeRequest',
  '\t}',
  '\tsh.role = sh.cfg.Models["shape"]',
  '\tsh.started = time.Now()',
  '\tsh.submissions = 1',
  '\tsh.contractSessions = map[string]int{}',
  '\tsh.contractChecked = map[string]bool{}',
  '\tsh.contractRefused = map[string]contractConfirmed{}',
  '\tsh.rd = &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: sh.cfg, Tools: fixtureTools(f.S), Evidence: sh.ev}',
  '\tvar files []string',
  '\tfor _, file := range shpFiles()["files"].([]any) {',
  '\t\tm := file.(map[string]any)',
  '\t\tp := m["path"].(string)',
  '\t\tcontent := m["content"].(string)',
  '\t\tif name == "static_refuses" && strings.HasSuffix(p, ".js") {',
  '\t\t\tcontent += "\\n// BAD\\n"',
  '\t\t}',
  '\t\tsh.proposed[p] = content',
  '\t\tfiles = append(files, p)',
  '\t}',
  '\tif name == "literal_refuses" {',
  '\t\tliteral := orderLiteralRefusal()',
  '\t\tf.Prov.route = func(req map[string]any) *shpStep {',
  '\t\t\tif literalRequest(req) {',
  '\t\t\t\treturn &literal',
  '\t\t\t}',
  '\t\t\treturn nil',
  '\t\t}',
  '\t}',
  '\tvar calls atomic.Int32',
  '\tsh.readinessObserver = func(ctx context.Context, files []string) (certification, error) {',
  '\t\tn := calls.Add(1)',
  '\t\tif n == 1 {',
  '\t\t\tfor i := 0; i < 6000; i++ {',
  '\t\t\t\tif _, err := os.Stat(started); err == nil {',
  '\t\t\t\t\tbreak',
  '\t\t\t\t}',
  '\t\t\t\ttime.Sleep(5 * time.Millisecond)',
  '\t\t\t}',
  '\t\t\ttime.Sleep(30 * time.Millisecond)',
  '\t\t\treturn certification{}, srrwrTimeout()',
  '\t\t}',
  '\t\treturn certification{text: "accepted: the Intent is ready", out: outcome{kind: outReady}}, nil',
  '\t}',
  '\ttext, outRes, err := sh.checkSubmission(context.Background(), files)',
  '\tif err != nil {',
  '\t\tt.Fatal(err)',
  '\t}',
  '\tvar gates []string',
  '\tvar refusalTotal float64',
  '\tfor _, e := range shpNamed(f.events(), "submission_refused") {',
  '\t\tgates = append(gates, e["gate"].(string))',
  '\t\tif refusalTotal == 0 {',
  '\t\t\tif v, ok := e["total"].(float64); ok {',
  '\t\t\t\trefusalTotal = v',
  '\t\t\t}',
  '\t\t}',
  '\t}',
  '\tres := map[string]any{',
  '\t\t"case":          name,',
  '\t\t"calls":         calls.Load(),',
  '\t\t"invalid":       outRes.kind == outInvalid,',
  '\t\t"feedback":      text,',
  '\t\t"gates":         gates,',
  '\t\t"refusal_total": refusalTotal,',
  '\t\t"stderr":        f.Stderr.String(),',
  '\t\t"events":        f.events(),',
  '\t}',
  '\tb, _ := json.Marshal(res)',
  '\tif err := os.WriteFile(filepath.Join(out, name+".json"), b, 0o644); err != nil {',
  '\t\tt.Fatal(err)',
  '\t}',
  '}',
  ''
].join('\n');

function env(extra) {
  const e = {...process.env, ...extra};
  for (const k of Object.keys(e)) if (k.startsWith('KOGEN_ACCEPTANCE_')) delete e[k];
  return e;
}

function runAll() {
  if (ran) return ran;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'srrwr-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const source = path.join(dir, 'srrwr_acceptance_test.go');
  fs.writeFileSync(source, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/srrwr_acceptance_test.go')]: source}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env(), encoding: 'utf8', timeout: 100000});
  if (b.status !== 0) {
    ran = {error: `${TEST}: go test -c -vet=off -overlay ./shape failed: exit=${b.status} error=${b.error || ''}\n${b.stdout}${b.stderr}`};
    return ran;
  }
  const out = path.join(dir, 'out');
  fs.mkdirSync(out);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env({SRRWR_CASES: CASES.join(','), SRRWR_OUT: out}), encoding: 'utf8', timeout: 95000, maxBuffer: 64 * 1024 * 1024});
  const text = (r.stdout || '') + (r.stderr || '');
  if (r.error || r.status !== 0 || !text.includes('--- PASS: ' + TEST + ' ')) {
    ran = {error: `${TEST}: shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}\n${text}`};
    return ran;
  }
  ran = {seen: {}};
  for (const name of CASES) ran.seen[name] = JSON.parse(fs.readFileSync(path.join(out, name + '.json'), 'utf8'));
  return ran;
}

function seen() {
  assert.ok(current, 'no scripted case was chosen by a Given step');
  const r = runAll();
  if (r.error) throw new Error(r.error);
  return r.seen[current];
}

function describe(o) {
  return `case ${o.case}: calls=${o.calls} invalid=${o.invalid} gates=${JSON.stringify(o.gates)} events=${JSON.stringify(o.events.map(e => e.event))}`;
}

function repeatEvents(o) {
  return o.events.filter(e => e.event === 'readiness_repeated');
}

Given(P + 'a scripted readiness that times out on its first call, with a static check beside it that refuses', () => { current = 'static_refuses'; });
Given(P + 'a scripted readiness that times out on its first call, with a scripted literal check beside it that refuses and a static check that passes', () => { current = 'literal_refuses'; });

When(P + 'the submission is checked', () => { assert.ok(current); });

Then(P + 'the scripted readiness was called {int} time', n => {
  const o = seen();
  assert.equal(o.calls, n, `the scripted readiness was called ${o.calls} times, want ${n}; ` + describe(o));
});

Then(P + 'no repeat event or progress line was written', () => {
  const o = seen();
  assert.equal(repeatEvents(o).length, 0, 'a readiness_repeated event was recorded; ' + describe(o));
  assert.ok(!o.stderr.includes(PROGRESS), 'the repeat progress line was written: ' + JSON.stringify(o.stderr));
});

Then(P + 'the feedback contains only the held refusal and no readiness refusal', () => {
  const o = seen();
  assert.equal(o.invalid, true, 'expected submission refusal; ' + describe(o));
  assert.equal(o.refusal_total, 1, `expected retry total 1, got ${o.refusal_total}; ` + describe(o));
  assert.ok(!o.gates.includes('readiness'), 'readiness gate must not be reported; ' + describe(o));
  assert.ok(!o.feedback.includes('acceptance timed out'), 'timeout text must not appear in feedback: ' + JSON.stringify(o.feedback));
  if (o.case === 'static_refuses') {
    assert.deepEqual(o.gates, ['static_checks'], 'expected only static_checks gate; ' + describe(o));
    assert.ok(o.feedback.includes('Static checks:'), 'feedback missing static refusal: ' + JSON.stringify(o.feedback));
  } else {
    assert.deepEqual(o.gates, ['literal_check'], 'expected only literal_check gate; ' + describe(o));
    assert.ok(o.feedback.includes('Literal check:'), 'feedback missing literal refusal: ' + JSON.stringify(o.feedback));
  }
});
