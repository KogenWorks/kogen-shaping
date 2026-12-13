'use strict';
// Acceptance of recognize-standalone-shell-test-suite. The steps compile the shape package's tests with a
// small harness test file (through a Go overlay) whose one test runs the static gate once per command: the
// command is configured as the check "suite" next to a failing check "privacy" naming a shaped file and
// line, and a recording command seam stands in for every command except the privacy one, so nothing else
// is ever executed. The test writes one JSON observation per command, which the Then steps compare with
// the feature. The binary is built once and reused.
const {When, Then} = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const P = 'recognize-standalone-shell-test-suite: ';
const TARGET = 'shape/recognize_standalone_shell_test_suite_acceptance_test.go';

const GO = `package shape

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

func quoted(s string) (string, error) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return "", err
	}
	return strings.TrimSuffix(b.String(), "\\n"), nil
}

func TestRsstsGate(t *testing.T) {
	var cmds []string
	if err := json.Unmarshal([]byte(os.Getenv("RSSTS_COMMANDS")), &cmds); err != nil {
		t.Fatal(err)
	}
	const step = "features/steps/fixture_steps.js"
	privacy := \`if [ -f \` + step + \` ]; then echo "\` + step + \`:3:5: bad"; fi; exit 1\`
	var mu sync.Mutex
	var seen []string
	real := staticRunCommand
	staticRunCommand = func(ctx context.Context, s *sys.Session, command, dir string, opts sys.Options) (sys.Result, error) {
		command = strings.TrimPrefix(command, "set -x\\n")
		if command == privacy {
			return real(ctx, s, command, dir, opts)
		}
		mu.Lock()
		seen = append(seen, command)
		mu.Unlock()
		return sys.Result{}, nil
	}
	t.Cleanup(func() { staticRunCommand = real })
	type chk struct {
		Status string   \`json:"status"\`
		Exit   *int     \`json:"exit"\`
		Paths  []string \`json:"paths"\`
	}
	type observation struct {
		Command  string         \`json:"command"\`
		Given    bool           \`json:"given"\`
		Checks   map[string]chk \`json:"checks"\`
		Outcome  string         \`json:"outcome"\`
		Progress []string       \`json:"progress"\`
	}
	all := []observation{}
	for _, command := range cmds {
		run, err := quoted(command)
		if err != nil {
			t.Fatal(err)
		}
		pj, err := quoted(privacy)
		if err != nil {
			t.Fatal(err)
		}
		f := staticFx(t, "    - name: suite\\n      run: "+run+"\\n    - name: privacy\\n      run: "+pj+"\\n")
		f.write(step, "// BAD\\n")
		cfg, err := project.LoadConfig(f.Root)
		if err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		seen = nil
		mu.Unlock()
		s, _, _ := f.session()
		progress := []string{}
		head := f.Repo.Head()
		tree, err := f.Repo.Tree(head, nil)
		if err != nil {
			t.Fatal(err)
		}
		g := newStaticGateRunner(s, f.Repo, &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg}, cfg, f.Root, approveSlug, func(l string) { progress = append(progress, l) })
		res, err := g.run(context.Background(), head, tree, "package")
		if err != nil {
			t.Fatal(err)
		}
		o := observation{Command: command, Checks: map[string]chk{}, Outcome: res.Outcome, Progress: progress}
		mu.Lock()
		for _, c := range seen {
			if strings.TrimSpace(c) == strings.TrimSpace(command) {
				o.Given = true
			}
		}
		mu.Unlock()
		for _, c := range res.Checks {
			o.Checks[c.Name] = chk{c.Status, c.Exit, c.Paths}
		}
		all = append(all, o)
	}
	b, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("RSSTS_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
`;

function env(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  return {...out, ...extra};
}

let built = null;

function binary() {
  if (built !== null) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rssts-'));
  const source = path.join(dir, 'harness_test.go');
  fs.writeFileSync(source, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: source}}));
  const bin = path.join(dir, 'shape.test');
  const b = spawnSync('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', bin, './shape'], {env: env({}), encoding: 'utf8', maxBuffer: 32 * 1024 * 1024});
  assert.equal(b.status, 0, `building the shape test binary with the harness exited ${b.status}:\n${b.stdout}${b.stderr}`);
  built = {dir, bin};
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  return built;
}

function gate(commands) {
  const {dir, bin} = binary();
  const out = path.join(dir, 'observation.json');
  fs.rmSync(out, {force: true});
  const r = spawnSync(bin, ['-test.run', '^TestRsstsGate$', '-test.count=1', '-test.v'], {cwd: path.resolve('shape'), env: env({RSSTS_COMMANDS: JSON.stringify(commands), RSSTS_OUT: out}), encoding: 'utf8', maxBuffer: 32 * 1024 * 1024});
  const shown = (r.stdout || '') + (r.stderr || '');
  assert.equal(r.status, 0, `the static gate harness exited ${r.status}:\n${shown}`);
  assert.ok(fs.existsSync(out), `the static gate harness wrote no observation:\n${shown}`);
  return JSON.parse(fs.readFileSync(out, 'utf8'));
}

When(P + 'the static gate runs each of these commands as the check "suite" next to a failing check "privacy":', {timeout: -1}, function (doc) {
  const cmds = doc.split('\n').filter((l) => l.trim() !== '');
  assert.ok(cmds.length > 0, 'the step lists no command');
  this.rssts = gate(cmds);
});

When(P + 'the static gate runs the command {string} as the check "suite" next to a failing check "privacy"', {timeout: -1}, function (command) {
  this.rssts = gate([command]);
});

Then(P + 'no command was given to the command seam', {timeout: -1}, function () {
  const bad = this.rssts.filter((o) => o.given).map((o) => o.command);
  assert.deepEqual(bad, [], `commands the static gate ran although they are a test suite: ${JSON.stringify(bad)}`);
});

Then(P + 'every command was given to the command seam', {timeout: -1}, function () {
  const bad = this.rssts.filter((o) => !o.given).map((o) => o.command);
  assert.deepEqual(bad, [], `commands the static gate skipped although they are not a test suite: ${JSON.stringify(bad)}`);
});

Then(P + 'the check "suite" is reported not_run with no exit and the progress line {string} for every command', {timeout: -1}, function (line) {
  for (const o of this.rssts) {
    const c = o.checks.suite;
    assert.ok(c, `no check suite for ${JSON.stringify(o.command)} in ${JSON.stringify(o.checks)}`);
    assert.equal(c.status, 'not_run', `check suite for ${JSON.stringify(o.command)}: ${JSON.stringify(c)}`);
    assert.equal(c.exit, null, `check suite for ${JSON.stringify(o.command)} has an exit: ${JSON.stringify(c)}`);
    assert.ok(o.progress.includes(line), `no progress line ${JSON.stringify(line)} for ${JSON.stringify(o.command)} in ${JSON.stringify(o.progress)}`);
  }
});

Then(P + 'the check "suite" is not reported not_run for any command', {timeout: -1}, function () {
  const bad = this.rssts.filter((o) => !o.checks.suite || o.checks.suite.status === 'not_run').map((o) => o.command);
  assert.deepEqual(bad, [], `commands reported not_run although they are not a test suite: ${JSON.stringify(bad)}`);
});

Then(P + 'the check "privacy" is attributable to {string} and the gate outcome is {string} for every command', {timeout: -1}, function (location, outcome) {
  for (const o of this.rssts) {
    const c = o.checks.privacy;
    assert.ok(c, `no check privacy for ${JSON.stringify(o.command)} in ${JSON.stringify(o.checks)}`);
    assert.equal(c.status, 'attributable', `check privacy for ${JSON.stringify(o.command)}: ${JSON.stringify(c)}`);
    assert.ok(c.paths.includes(location), `check privacy for ${JSON.stringify(o.command)} has paths ${JSON.stringify(c.paths)}, want ${location}`);
    assert.equal(o.outcome, outcome, `gate outcome for ${JSON.stringify(o.command)}`);
  }
});
