'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'adopt-shape-prompt-token-diet-20270101: ';
const KEY = 'adoptShapePromptTokenDiet20270101';
const TEST = 'TestAdoptShapePromptTokenDiet';

const GO_SOURCE = String.raw`package shape

import (
	"encoding/json"
	"os"
	"testing"
)

func TestAdoptShapePromptTokenDiet(t *testing.T) {
	f := newShpFx(t, shpSubmit("q", map[string]any{"questions": []any{shpQuestion("Q?")}}), shpUI(1))
	exit, err := f.shape("A small change")
	if err != nil {
		t.Fatalf("shape returned error: %v", err)
	}
	reqs := shpShaperRequests(f.Prov.requests())
	if len(reqs) == 0 {
		t.Fatal("got no shaper request, want at least one")
	}
	instructions, _ := reqs[0]["instructions"].(string)
	b, err := json.Marshal(map[string]any{
		"exit":         exit,
		"instructions": instructions,
		"bytes":        len(instructions),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("ASPTD_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
`;

let sharedDir;
let sharedBin;

function childEnv(extra) {
  const e = {...process.env, ...extra};
  for (const k of Object.keys(e)) {
    if (k.startsWith('KOGEN_ACCEPTANCE_')) delete e[k];
  }
  return e;
}

function ensureBuilt() {
  if (sharedBin) return;
  sharedDir = fs.mkdtempSync(path.join(os.tmpdir(), 'asptd-'));
  process.on('exit', () => fs.rmSync(sharedDir, {recursive: true, force: true}));
  const srcPath = path.join(sharedDir, 'diet_test.go');
  fs.writeFileSync(srcPath, GO_SOURCE);
  const overlayPath = path.join(sharedDir, 'overlay.json');
  const target = path.resolve('shape/adopt_shape_prompt_token_diet_acceptance_test.go');
  fs.writeFileSync(overlayPath, JSON.stringify({Replace: {[target]: srcPath}}));
  const outBin = path.join(sharedDir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlayPath, '-o', outBin, './shape'], {
    env: childEnv(),
    encoding: 'utf8',
    timeout: 110000,
  });
  assert.equal(r.status, 0, `go test -c failed: ${r.status} ${r.error || ''}\n${r.stdout}${r.stderr}`);
  sharedBin = outBin;
}

Given(P + 'a built shape test runner', {timeout: 115000}, function () {
  ensureBuilt();
  this[KEY] = {dir: sharedDir, bin: sharedBin};
});

When(P + 'a scripted Shape run records its first provider request', {timeout: 105000}, function () {
  const state = this[KEY];
  const outFile = path.join(state.dir, 'observed.json');
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(state.bin, args, {
    cwd: path.resolve('shape'),
    env: childEnv({ASPTD_OUT: outFile}),
    encoding: 'utf8',
    timeout: 100000,
    maxBuffer: 1 << 26,
  });
  const output = (r.stdout || '') + (r.stderr || '');
  assert.equal(r.status, 0, `${TEST} exited ${r.status}: ${r.error || ''}\n${output.slice(-4000)}`);
  assert.ok(output.includes('--- PASS: ' + TEST + ' ('), `${TEST} did not report PASS\n${output.slice(-4000)}`);
  state.observed = JSON.parse(fs.readFileSync(outFile, 'utf8'));
});

Then(P + 'the first request instructions are at most {int} bytes', function (limit) {
  const got = this[KEY].observed.bytes;
  assert.ok(got <= limit, `got ${got} instruction bytes, want <= ${limit}`);
});

Then(P + 'the reduction from the {int}-byte baseline is at least {int} percent', function (baseline, pct) {
  const got = this[KEY].observed.bytes;
  const reduction = ((baseline - got) * 100) / baseline;
  assert.ok(reduction >= pct, `got ${reduction.toFixed(1)}% reduction (${got} vs ${baseline} bytes), want >= ${pct}%`);
});

Then(P + 'the Shape run completes with its scripted question result', function () {
  const got = this[KEY].observed.exit;
  assert.equal(got, 5, `got exit ${got}, want 5`);
});

Then(P + 'the first request instructions contain no unreplaced template placeholders', function () {
  const text = this[KEY].observed.instructions;
  assert.ok(!text.includes('{{'), `got unreplaced placeholder in instructions (len=${text.length})`);
});
