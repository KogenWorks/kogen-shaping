'use strict';
// Runs a Go journey against this module's real Shape command with a scripted shaper on the made-up
// Intent add-garden-map. The Go source is written to a temporary file and compiled into the shape
// test binary with a go -overlay; it is never written into the checkout.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const assert = require('node:assert/strict');
const {Given, When, Then} = require('@cucumber/cucumber');

const P = 'shape-names-controls-limit-on-own-controls: ';
const TEST = 'TestSNCLAcceptanceJourney';
const CONTROLS = '.kogen/intents/add-garden-map/controls.json';
const PROTECTED_NEXT = 'Next: revise the request so it needs no edit to the files listed above, or review and commit those files outside Build, then shape again; preserve checks and actual check configuration. There is no protected-edit override.';
const GO = String.raw`package shape

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestSNCLAcceptanceJourney(t *testing.T) {
	var in struct {
		Paths, Early     []string
		Reason, Protect  string
		Draft            bool
	}
	if err := json.Unmarshal([]byte(os.Getenv("SNCL_INPUT")), &in); err != nil {
		t.Fatal(err)
	}
	const slug = "add-garden-map"
	dir := ".kogen/intents/" + slug + "/"
	step := "features/steps/" + slug + "__steps.js"
	feature := "Feature: Garden map\n  Scenario: The map page shows the plants\n    Given add-garden-map: ten plant pictures\n    Then add-garden-map: the map page shows ten pictures\n"
	steps := "const { Given, Then } = require('@cucumber/cucumber');\nGiven('add-garden-map: ten plant pictures', function () {});\nThen('add-garden-map: the map page shows ten pictures', function () {});\n"
	intent := "# Add a garden map\n\nSlug: " + slug + "\nModel: not applicable — a static page without state\nAcceptance:\n- " + dir + "acceptance.feature\n- " + step + "\n\nA map page shows ten plant pictures.\n\n## Decisions\n- The map page shows ten plant pictures. (source: request)\n\n## Source comparison\n- The request asks for a map page with ten plant pictures; the feature covers it.\n\n## Tests\n- The map page shows ten pictures: add a page test (scenario)\n\n## Feasibility\n- none\n"
	draft := map[string]any{"files": []any{
		map[string]any{"path": dir + "intent.md", "content": intent},
		map[string]any{"path": dir + "acceptance.feature", "content": feature},
		map[string]any{"path": step, "content": steps},
		map[string]any{"path": dir + "controls.json", "content": "{}\n"},
	}}
	block := func(id string, paths []string) shpStep {
		list := make([]any, len(paths))
		for i, p := range paths {
			list[i] = p
		}
		return shpSubmit(id, map[string]any{"blocked": map[string]any{"paths": list, "reason": in.Reason}})
	}
	var seq []shpStep
	if len(in.Early) > 0 {
		seq = append(seq, block("early", in.Early))
	}
	if in.Draft {
		seq = append(seq, shpSubmit("draft", draft))
	}
	seq = append(seq, block("report", in.Paths))
	f := newShpFx(t, seq...)
	f.write("settings/check.cfg", "strict=true\n")
	if in.Protect != "" {
		f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\nprotect: ['"+in.Protect+"']\n")
	}
	f.git("add", "-A")
	f.git("commit", "-qm", "Configure the garden project")
	exit, err := f.shapeAs(slug, "Add a garden map page with ten plant pictures.")
	out := map[string]any{"exit": exit, "error": "", "stdout": f.Stdout.String(), "stderr": f.Stderr.String(),
		"controlsOnDisk": f.exists(dir + "controls.json"), "approved": f.exists(".kogen/local/approvals/" + slug + ".json"), "requests": len(f.Prov.requests())}
	if err != nil {
		out["error"] = err.Error()
	}
	feedback := map[string]string{}
	for _, req := range shpShaperRequests(f.Prov.requests()) {
		for id, text := range shpOutputs(req) {
			if id == "early" || id == "draft" {
				feedback[id] = strings.TrimSpace(text)
			}
		}
	}
	out["feedback"] = feedback
	b, _ := json.Marshal(out)
	fmt.Println("SNCL-OBSERVED " + string(b))
}
`;

let built = null;
function envFor(extra) {
  const e = {...process.env, ...extra};
  for (const k of Object.keys(e)) if (k.startsWith('KOGEN_ACCEPTANCE_')) delete e[k];
  return e;
}
function build() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sncl-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const src = path.join(dir, 'journey_test.go');
  fs.writeFileSync(src, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.join(process.cwd(), 'shape/zz_sncl_acceptance_test.go')]: src}}));
  const bin = path.join(dir, 'shape.test');
  const r = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: envFor({}), encoding: 'utf8', timeout: 100000});
  built = {bin, error: r.error || r.status !== 0 ? `${TEST}: go test -c -vet=off -overlay ./shape failed (exit ${r.status}): ${r.error || ''}\n${r.stdout}${r.stderr}` : ''};
  return built;
}
function runJourney(input) {
  const b = build();
  assert.equal(b.error, '', b.error);
  const args = ['-test.run', '^' + TEST + '$', '-test.count=1', '-test.v', '-test.timeout=60s'];
  const r = spawnSync(b.bin, args, {cwd: path.join(process.cwd(), 'shape'), env: envFor({SNCL_INPUT: JSON.stringify(input)}), encoding: 'utf8', timeout: 70000, maxBuffer: 8 * 1024 * 1024});
  const text = (r.stdout || '') + (r.stderr || '');
  const line = text.split('\n').find((l) => l.startsWith('SNCL-OBSERVED '));
  assert.ok(!r.error && r.status === 0 && text.includes('--- PASS: ' + TEST + ' ') && line, `${TEST} of ./shape did not run to a pass: exit=${r.status}; error=${r.error || ''}\n${text}`);
  return JSON.parse(line.slice('SNCL-OBSERVED '.length));
}

// State of one scenario, under a World key that carries this feature's slug.
function state(world) {
  const key = 'shape-names-controls-limit-on-own-controls';
  world[key] ??= {early: [], protect: '', draft: false, seen: null};
  return world[key];
}

Given(P + 'the project protects {string}', function (pattern) {
  state(this).protect = pattern;
});
Given(P + 'the shaper first reports {string} blocked before any file is submitted', function (paths) {
  state(this).early = paths.split(', ');
});
Given(P + 'an earlier submission of the run writes the add-garden-map draft to disk', function () {
  state(this).draft = true;
});
When(P + 'the shaper reports {string} blocked because {string}', {timeout: 115000}, function (paths, reason) {
  const {early, protect, draft} = state(this);
  const seen = runJourney({early, protect, draft, paths: paths.split(', '), reason});
  assert.equal(seen.approved, false, 'a blocked report must approve nothing');
  state(this).seen = seen;
});

function lines(world) {
  const s = state(world).seen;
  assert.equal(s.error, '', `got error ${s.error}, want none\n${s.stdout}`);
  assert.equal(s.exit, 1, `got exit ${s.exit}, want 1\n${s.stdout}`);
  assert.equal(s.controlsOnDisk, state(world).draft, `got ${CONTROLS} on disk ${s.controlsOnDisk}, want ${state(world).draft}; feedback on the draft: ${s.feedback.draft}`);
  assert.ok(s.stdout.endsWith('\n'), `stdout does not end with a newline: ${JSON.stringify(s.stdout)}`);
  return s.stdout.slice(0, -1).split('\n');
}
// The three lines of the controls limit answer. Its first and third lines are checked for what
// they must name, not for one exact sentence.
function assertControlsLimit(got, reason, stdout) {
  assert.equal(got.length, 3, `got ${JSON.stringify(got)}, want the three lines of the controls limit answer\n${stdout}`);
  assert.ok(got[0].startsWith('shape/controls_limit:'), `got first line ${JSON.stringify(got[0])}, want shape/controls_limit:\n${stdout}`);
  for (const want of ['8 files', '65,536', 'text only']) assert.ok(got[0].includes(want), `the controls limit line does not name ${want}: ${got[0]}`);
  assert.equal(got[1], reason, `got second line ${JSON.stringify(got[1])}, want the shaper's reason`);
  assert.ok(got[2].startsWith('Next: '), `got third line ${JSON.stringify(got[2])}, want a Next: line`);
  for (const want of ['split the request', 'smaller', 'commit', 'large or binary', 'repository', 'shape again']) {
    assert.ok(got[2].includes(want), `the Next line does not say ${want}: ${got[2]}`);
  }
  assert.ok(!stdout.includes('shape/protected_conflict'), `got shape/protected_conflict, want none\n${stdout}`);
}

Then(P + 'the report made before any file was submitted was refused as not protected', function () {
  const got = state(this).seen.feedback.early || '';
  for (const p of state(this).early) {
    const want = `blocked path ${p} is not protected by the current contract`;
    assert.ok(got.includes(want), `got feedback ${JSON.stringify(got)}, want ${want}`);
  }
});
Then(P + 'Shape exits 1 with the controls limit answer for the reason {string}', function (reason) {
  assertControlsLimit(lines(this), reason, state(this).seen.stdout);
});
Then(P + 'Shape exits 1 with a protected conflict naming only {string} for the reason {string}', function (files, reason) {
  const got = lines(this);
  assert.deepEqual(got, ['shape/protected_conflict: required edits touch protected files: ' + files, reason, PROTECTED_NEXT]);
});
Then(P + 'Shape exits 1 with the outside checkout answer for {string} and then the controls limit answer for the reason {string}', function (file, reason) {
  const got = lines(this);
  assert.deepEqual(got.slice(0, 3), [
    `shape/outside_checkout: the request makes the content of ${file} the requirement, but that file is outside the checkout and the Review reads only the checkout; the request must carry the content itself.`,
    reason,
    'Next: revise the request to state what must be true afterwards, or to include the content itself, then shape again.',
  ]);
  assertControlsLimit(got.slice(3), reason, state(this).seen.stdout);
});
Then(P + 'Shape exits 1 with the silencing permission answer for {string} and then the controls limit answer for the reason {string}', function (file, reason) {
  const got = lines(this);
  assert.deepEqual(got.slice(0, 3), [
    `shape/silencing_permission_required: the request needs a silencing permission line for ${file}:`,
    '  ' + reason,
    'Next: add the permission line to the request if you approve silencing that check, then shape again.',
  ]);
  assertControlsLimit(got.slice(3), reason, state(this).seen.stdout);
});
