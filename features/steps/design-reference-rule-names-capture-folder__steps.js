'use strict';
// Acceptance steps of design-reference-rule-names-capture-folder: compile a small Go test harness
// into package shape via go test -overlay, run it once and assert on the JSON observations.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, Then} = require('@cucumber/cucumber');

const P = 'design-reference-rule-names-capture-folder: ';
const TARGET = 'shape/design_reference_rule_names_capture_folder_acceptance_test.go';

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

const GO = String.raw`package shape

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDesignReferenceRuleNamesCaptureFolderAcceptance(t *testing.T) {
	const imgName = "listening.png"
	const fence = "\x60\x60\x60"
	imgBytes := []byte("PNGDATA")
	sumBytes := sha256.Sum256(imgBytes)
	wantHash := hex.EncodeToString(sumBytes[:])

	root := t.TempDir()
	dir := filepath.Join(root, citedDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, imgName), imgBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	entry := func(f, h, g, c string) string {
		return "{\"file\":\"" + f + "\",\"sha256\":\"" + h + "\",\"governs\":\"" + g + "\",\"capture\":\"" + c + "\"}"
	}
	block := func(entries string) string {
		return "x\n" + fence + "kogen-design-reference\n[" + entries + "]\n" + fence + "\n"
	}
	valid := block(entry(imgName, wantHash, "Listening screen layout.", imgName))

	cases := map[string]string{
		"missing_block": "x\n",
		"valid":         valid,
		"missing_entry": block(""),
		"wrong_sha256":  block(entry(imgName, "0", "Listening screen layout.", imgName)),
		"blank_governs": block(entry(imgName, wantHash, "   ", imgName)),
		"capture_path":  block(entry(imgName, wantHash, "Listening screen layout.", "dir/"+imgName)),
		"two_blocks":    valid + valid,
		"unclosed":      "x\n" + fence + "kogen-design-reference\n[" + entry(imgName, wantHash, "Listening screen layout.", imgName) + "]\n",
	}

	results := map[string][]string{}
	for name, text := range cases {
		lines, err := designReferenceProblems(root, text)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		results[name] = lines
	}

	f := newShpFx(t, shpSubmit("c1", shpFiles()))
	f.write(citedDir+"/"+imgName, string(imgBytes))
	_, _ = f.shape("Render the listening screen.")

	obs := map[string]any{
		"want_hash":      wantHash,
		"results":        results,
		"shape_feedback": f.allToolOutputs(),
	}
	b, err := json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("DRRNCF_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
`;

function cleanEnv(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  }
  return {...out, ...extra};
}

let cache = null;
function observe() {
  if (cache) return cache;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'drrncf-'));
  owned.push(dir);
  const src = path.join(dir, 'h_test.go');
  fs.writeFileSync(src, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: src}}));
  const out = path.join(dir, 'obs.json');
  const r = spawnSync('go', ['test', '-count=1', '-vet=off', '-overlay', overlay, '-run', '^TestDesignReferenceRuleNamesCaptureFolderAcceptance$', './shape'], {
    env: cleanEnv({DRRNCF_OUT: out}),
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 1 << 26,
  });
  assert.equal(r.status, 0, 'go test TestDesignReferenceRuleNamesCaptureFolderAcceptance exited ' + r.status + ':\n' + r.stdout + r.stderr);
  assert.ok(fs.existsSync(out), 'TestDesignReferenceRuleNamesCaptureFolderAcceptance wrote no observation file');
  cache = JSON.parse(fs.readFileSync(out, 'utf8'));
  return cache;
}

Given(P + 'the design-reference harness has run', {timeout: 115000}, function () {
  observe();
});

Then(P + 'for a package citing {string} with no kogen-design-reference block, the first line returned by designReferenceProblems contains {string}, {string} and {string} and states the capture PNG contract', function (imgName, envVar, word1, word2) {
  const obs = observe();
  const lines = obs.results.missing_block || [];
  assert.ok(lines.length >= 2, 'expected rule line and missing-block detail for ' + imgName + ', got ' + JSON.stringify(lines));
  const rule = String(lines[0]);
  assert.ok(rule.includes(envVar), 'first rule line must contain ' + envVar + ': ' + rule);
  assert.ok(rule.includes(word1), 'first rule line must contain ' + word1 + ': ' + rule);
  assert.ok(rule.includes(word2), 'first rule line must contain ' + word2 + ': ' + rule);
  assert.match(rule, /\bPNG\b/i, 'first rule line must state that capture names a PNG: ' + rule);
  assert.equal(lines[1], '- ' + imgName + ': no entry (the block is missing)');
});

Then(P + 'Shape returns that same rule line in its refusal feedback to the shaper', function () {
  const obs = observe();
  const lines = obs.results.missing_block || [];
  assert.ok(lines.length >= 1, 'expected missing_block rule line, got ' + JSON.stringify(lines));
  const rule = String(lines[0]);
  const outputs = obs.shape_feedback || [];
  assert.ok(outputs.some(s => String(s).includes(rule)), 'Shape refusal feedback did not contain the rule line:\nwant: ' + rule + '\ngot: ' + JSON.stringify(outputs));
});

Then(P + 'for a package citing {string} with a valid kogen-design-reference block, designReferenceProblems returns no lines', function (imgName) {
  const obs = observe();
  const lines = obs.results.valid;
  assert.ok(!lines || lines.length === 0, 'expected no lines for valid block citing ' + imgName + ', got ' + JSON.stringify(lines));
});

Then(P + 'for missing entry, wrong sha256, blank governs, capture with a path, two blocks and unclosed block, every refusal line after the first rule line matches the existing line verbatim', function () {
  const obs = observe();
  const h = obs.want_hash;
  const expected = {
    missing_entry: ['- listening.png: no entry'],
    wrong_sha256: ['- listening.png: sha256 is wrong; the SHA-256 of the file bytes is ' + h],
    blank_governs: ['- listening.png: governs is blank'],
    capture_path: ['- listening.png: capture must be a file name without a path'],
    two_blocks: ['- 2 kogen-design-reference blocks found; keep exactly one'],
    unclosed: ['- kogen-design-reference block is not closed', '- listening.png: no entry (the block is not closed)'],
  };
  for (const [name, wantTail] of Object.entries(expected)) {
    const got = obs.results[name] || [];
    assert.ok(got.length >= 2, name + ': expected rule line plus detail lines, got ' + JSON.stringify(got));
    assert.deepEqual(got.slice(1), wantTail, name + ': refusal lines after the first rule line changed');
  }
});

Then(P + 'every refusal case shares that same first rule line', function () {
  const obs = observe();
  const base = (obs.results.missing_block || [])[0];
  assert.ok(typeof base === 'string' && base.length > 0, 'missing_block must have a non-empty first rule line');
  for (const name of ['missing_entry', 'wrong_sha256', 'blank_governs', 'capture_path', 'two_blocks', 'unclosed']) {
    const got = obs.results[name] || [];
    assert.equal(got[0], base, name + ': first rule line differs from missing_block rule line');
  }
});
