'use strict';
// Acceptance steps of shaper-regenerates-pinned-goldens: one test of package shape, compiled in with
// a Go overlay, records ShaperInstructions() and the instructions of the first shaper request of a
// scripted Shape. The same compiled binary runs the existing golden tests without -update.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'shaper-regenerates-pinned-goldens: ';
const TEST = 'TestShaperRegeneratesPinnedGoldensAcceptance';
const GO = String.raw`package shape

import (
	"encoding/json"
	"os"
	"testing"
)

func TestShaperRegeneratesPinnedGoldensAcceptance(t *testing.T) {
	f := newShpFx(t, shpSubmit("q", map[string]any{"questions": []any{shpQuestion("Q?")}}), shpUI(1))
	if exit, err := f.shape("A small change"); err != nil || exit != 5 {
		t.Fatalf("got exit %d: %v, want exit 5", exit, err)
	}
	reqs := shpShaperRequests(f.Prov.requests())
	if len(reqs) == 0 {
		t.Fatal("got no shaper request, want at least one")
	}
	b, err := json.Marshal(map[string]any{"rendered": ShaperInstructions(), "requested": reqs[0]["instructions"]})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SRPG_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
`;

function env(extra) {
  const e = {...process.env, ...extra};
  for (const k of Object.keys(e)) if (k.startsWith('KOGEN_ACCEPTANCE_')) delete e[k];
  return e;
}

// The binary and the recorded instructions are made once and shared by the scenarios.
let dir, bin, recorded;

function runTests(names, extra) {
  const args = ['-test.run', '^(' + names.join('|') + ')$', '-test.count=1', '-test.v', '-test.timeout=90s'];
  const r = spawnSync(bin, args, {cwd: path.resolve('shape'), env: env(extra), encoding: 'utf8', timeout: 100000, maxBuffer: 1 << 26});
  const output = (r.stdout || '') + (r.stderr || '');
  const missing = names.filter(n => !output.includes('--- PASS: ' + n + ' ('));
  assert.ok(r.status === 0 && missing.length === 0,
    `shape.test ${args.join(' ')} exit=${r.status} error=${r.error || ''}; failed, absent or skipped: ${missing.join(', ') || 'none'}\n${output.slice(-6000)}`);
}

function hasBullet(text, bullet, where) {
  assert.ok(text.split('\n').includes(bullet), `${where} has no line that is exactly the golden files bullet`);
}

Given(P + 'the compiled tests of package shape', {timeout: 115000}, function () {
  if (bin) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'srpg-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const source = path.join(dir, 'acceptance_test.go');
  fs.writeFileSync(source, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve('shape/shaper_regenerates_pinned_goldens_acceptance_test.go')]: source}}));
  const out = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, './shape'], {env: env(), encoding: 'utf8', timeout: 110000});
  assert.equal(r.status, 0, `${TEST}: go test -c ./shape exit=${r.status} error=${r.error || ''}\n${r.stdout}${r.stderr}`);
  bin = out;
});

Given(P + 'the golden files bullet', function (bullet) {
  this.shaperRegeneratesPinnedGoldensBullet = bullet;
});

When(P + 'a Shape with a scripted provider has run', {timeout: 105000}, function () {
  if (recorded) return;
  const out = path.join(dir, 'instructions.json');
  runTests([TEST], {SRPG_OUT: out});
  recorded = JSON.parse(fs.readFileSync(out, 'utf8'));
});

Then(P + 'the text returned by ShaperInstructions\\() contains the bullet word for word exactly once', function () {
  const bullet = this.shaperRegeneratesPinnedGoldensBullet;
  hasBullet(recorded.rendered, bullet, 'ShaperInstructions()');
  assert.equal(recorded.rendered.split(bullet).length - 1, 1, 'times ShaperInstructions() contains the golden files bullet');
});

Then(P + 'in that text the line directly after the bullet starts with {string}', function (start) {
  const lines = recorded.rendered.split('\n');
  const at = lines.findIndex(l => l.startsWith('- Golden files.'));
  assert.notEqual(at, -1, 'ShaperInstructions() has no line that starts with "- Golden files."');
  assert.ok(lines[at + 1].startsWith(start), `the line after the golden files bullet is ${JSON.stringify(lines[at + 1].slice(0, 120))}, want it to start with ${JSON.stringify(start)}`);
});

Then(P + 'the instructions of the first shaper request contain the bullet', function () {
  hasBullet(recorded.requested, this.shaperRegeneratesPinnedGoldensBullet, 'the first shaper request');
});

Then(P + 'the prompt recorded in {string} contains the bullet', function (file) {
  hasBullet(JSON.parse(fs.readFileSync(file, 'utf8')).prompt, this.shaperRegeneratesPinnedGoldensBullet, `the prompt recorded in ${file}`);
});

Then(P + 'these tests of package shape pass without -update', {timeout: 105000}, function (table) {
  runTests(table.raw().map(row => row[0]), {});
});
