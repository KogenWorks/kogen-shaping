package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-verification/verify"
)

const (
	parcelPostcode = "Then parcel-label: the label shows the postcode 10115"
	parcelName     = "Then parcel-label: the label names Ada Lovelace"
	parcelTown     = "Then parcel-label: the label shows the town Berlin"
	parcelPrinter  = "Given parcel-label: the label printer is free"
)

// parcelSteps take a lock kept outside the run's copy. Marker files beside it fix the order:
// drops-postcode keeps the lock until every run listed in "waiters" has given up, and a waiter
// asks for the lock only once drops-postcode holds it.
const parcelSteps = `const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const {Given, When, Then, Before, After} = require('@cucumber/cucumber');
const at = name => path.join(AUX, name);
const printer = () => require('../../label');
const waiters = () => fs.readFileSync(at('waiters'), 'utf8').split(',').filter(Boolean);
async function until(ok, ms) {
  const end = Date.now() + ms;
  while (!ok()) {
    if (Date.now() > end) return false;
    await new Promise(resolve => setTimeout(resolve, 20));
  }
  return true;
}
function take() {
  try { fs.writeFileSync(at('lock'), '', {flag: 'wx'}); return true; } catch (e) { if (e.code !== 'EEXIST') throw e; return false; }
}
Before(function () { if (printer().variant === 'never-boots') throw new Error('no firmware'); });
After(function () { if (this.parcelLock) fs.rmSync(at('lock')); });
Given('parcel-label: the label printer is free', {timeout: 90000}, async function () {
  const variant = printer().variant;
  if (waiters().includes(variant)) assert.ok(await until(() => fs.existsSync(at('held')), 30000), 'the lock was never held');
  if (!await until(() => (this.parcelLock = take()), 1000)) {
    fs.writeFileSync(at('gave-up-' + variant), '');
    throw new Error('the label printer is busy');
  }
  if (variant === 'drops-postcode') {
    fs.writeFileSync(at('held'), '');
    assert.ok(await until(() => waiters().every(w => fs.existsSync(at('gave-up-' + w))), 30000), 'a waiter never gave up');
  }
});
When('parcel-label: a parcel is labelled', function () { this.parcelText = printer().label; });
Then('parcel-label: the label shows the postcode 10115', function () { assert.match(this.parcelText, /10115/); });
Then('parcel-label: the label names Ada Lovelace', function () { assert.match(this.parcelText, /Ada Lovelace/); });
Then('parcel-label: the label shows the town Berlin', function () { assert.match(this.parcelText, /Berlin/); });
`

func parcelLabel(variant string) string {
	label := "Ada Lovelace, 10115 Berlin"
	switch variant {
	case "drops-postcode":
		label = "Ada Lovelace, Berlin"
	case "swaps-name":
		label = "Berlin, 10115 Berlin"
	case "drops-country":
		label = "Ada Lovelace, Berlin DE"
	}
	return "// variant: " + variant + "\nexports.variant = '" + variant + "';\nexports.label = '" + label + "';\n"
}

// parcelShaping is a shaping whose candidate has the named wrong implementations, run on procs
// processors. Every acceptance run adds "start <variant>" and "end <variant>" to Aux/trace.
func parcelShaping(t *testing.T, procs int, names ...string) (*shpFx, *shaping) {
	t.Helper()
	modules := os.Getenv("KOGEN_CUCUMBER")
	if modules == "" {
		t.Skip("KOGEN_CUCUMBER is unset")
	}
	node := os.Getenv("KOGEN_NODE")
	if node == "" {
		node = "node"
	}
	previous := runtime.GOMAXPROCS(procs)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	f := newShpFx(t)
	var waiters []string
	for _, n := range names {
		if procs > 1 && n != "drops-postcode" && n != "never-boots" {
			waiters = append(waiters, n)
		}
	}
	if err := os.WriteFile(filepath.Join(f.Aux, "waiters"), []byte(strings.Join(waiters, ",")), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := ShellQuote(filepath.Join(f.Aux, "trace"))
	f.write("label.js", parcelLabel("correct"))
	f.write("features/steps/calc_steps.js", "// existing steps\n")
	f.write("accept.sh", fmt.Sprintf("#!/bin/sh\nv=$(sed -n 's/^\\/\\/ variant: //p' label.js)\necho \"start $v\" >> %s\nNODE_PATH=%s %s %s --strict --require 'features/steps/*.js' --format \"message:$KOGEN_ACCEPTANCE_REPORT\" \"$KOGEN_ACCEPTANCE_FEATURES\"\ns=$?\necho \"end $v\" >> %s\nexit $s\n",
		trace, ShellQuote(modules), ShellQuote(node), ShellQuote(filepath.Join(modules, "@cucumber/cucumber/bin/cucumber.js")), trace))
	f.git("add", "-A")
	f.git("commit", "-qm", "label printer")

	const slug = "parcel-label"
	scenarios := []struct{ name, then string }{
		{"Label shows the postcode", parcelPostcode}, {"Label shows the recipient name", parcelName}, {"Label shows the town", parcelTown}}
	targets := map[string]int{"drops-postcode": 0, "drops-country": 0, "swaps-name": 1, "never-boots": 2}
	feature := "Feature: Parcel label\n"
	for i, sc := range scenarios {
		if i == 2 && !slices.Contains(names, "never-boots") {
			continue
		}
		feature += "  Scenario: " + sc.name + "\n    " + parcelPrinter + "\n    When parcel-label: a parcel is labelled\n    " + sc.then + "\n"
	}
	var wrong []controlsWrong
	for _, n := range names {
		target := scenarios[targets[n]]
		wrong = append(wrong, controlsWrong{n, target.name, target.then, map[string]string{"label.js": parcelLabel(n)}})
	}
	controls, err := json.Marshal(map[string]any{"correct": map[string]any{"files": map[string]string{"label.js": parcelLabel("correct")}}, "wrong": wrong})
	if err != nil {
		t.Fatal(err)
	}
	aux, err := json.Marshal(f.Aux)
	if err != nil {
		t.Fatal(err)
	}
	f.write(project.IntentMDPath(slug), "# Print a parcel label\n\nSlug: parcel-label\nModel: not applicable — a synthetic change without state\nAcceptance:\n- .kogen/intents/parcel-label/acceptance.feature\n- features/steps/parcel-label__steps.js\n\n"+
		"A synthetic change.\n\n## Decisions\n- The label is one line. (source: request)\n\n## Source comparison\n- The request is covered by the feature.\n\n## Tests\n- The requested behaviour: the acceptance scenarios (scenario)\n\n## Feasibility\n- none\n")
	f.write(project.FeaturePath(slug), feature)
	f.write("features/steps/parcel-label__steps.js", "const AUX = "+string(aux)+";\n"+parcelSteps)
	f.write(project.IntentDir(slug)+"/controls.json", string(controls))
	intent, _, err := project.CheckIntent(f.Root, slug, nil)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := f.Repo.Tree(f.Repo.Head(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sh := f.shaping()
	sh.slug = slug
	sh.rd = &verify.Readiness{}
	sh.ready = &verify.Ready{Intent: intent, CandidateTree: tree}
	sh.request = "Keep the postcode, the recipient name and the town on the label."
	for i, property := range []string{"postcode", "name", "town"} {
		sh.reviewProps = append(sh.reviewProps, propertyReport{property: property, request: property, kind: "kept", observable: true, scenarios: []string{scenarios[i].name}})
	}
	// Runs of one batch write their debug output at the same time.
	sh.s.Stderr = io.Discard
	sh.ev, err = NewEvidence(filepath.Join(f.Root, ".kogen/local/shaping", slug), slug)
	if err != nil {
		t.Fatal(err)
	}
	return f, sh
}

// parcelClock fakes the time of the check: the correct run takes 50 seconds, the batch of wrong
// implementations 200 and each second run of one of them repeat seconds.
func parcelClock(t *testing.T, f *shpFx, sh *shaping, repeat int) {
	t.Helper()
	base := time.Unix(1_800_000_000, 0)
	ev, err := NewEvidenceWithClock(filepath.Join(f.Root, ".kogen/local/shaping", sh.slug), sh.slug, func() time.Time {
		raw, _ := os.ReadFile(filepath.Join(f.Aux, "trace"))
		ends := map[string]int{}
		for _, line := range strings.Split(string(raw), "\n") {
			if v, ok := strings.CutPrefix(line, "end "); ok {
				ends[v]++
			}
		}
		seconds, batched := 0, 0
		for v, n := range ends {
			if v == "correct" {
				seconds += 50
				continue
			}
			batched = 200
			seconds += repeat * (n - 1)
		}
		return base.Add(time.Duration(seconds+batched) * time.Second)
	})
	if err != nil {
		t.Fatal(err)
	}
	sh.ev = ev
}

func TestStarvedControlIsRepeatedAlone(t *testing.T) {
	// The cases set GOMAXPROCS, which the whole process shares.
	if !isolatedTmp(t) {
		return
	}
	hook := `- town (kept) | request: town | problem: wrong implementation "never-boots" fails scenario "Label shows the town" at "a hook", not at "` + parcelTown + `"`
	all := []string{"drops-postcode", "swaps-name", "never-boots"}
	covered := []string{"drops-postcode", "swaps-name", "drops-country"}
	missing := func(name string) string {
		return `- wrong implementation "` + name + `": no completed result before the deadline`
	}
	tests := []struct {
		name     string
		procs    int
		wrong    []string
		required []requiredControl
		repeat   int    // above 0: the clock is faked and a second run takes this many seconds
		setup    string // a setup command added to the project's
		want     []string
		starts   map[string]int // the acceptance runs of each implementation
		runs     int
		// evidence is, for each control with recorded evidence, its failed step and, after
		// a "<", that of the batch run it replaced.
		evidence map[string]string
	}{
		{name: "only the solo result counts", procs: 8, wrong: all, want: []string{hook},
			starts: map[string]int{"drops-postcode": 1, "swaps-name": 2, "never-boots": 2}, runs: 6,
			evidence: map[string]string{"drops-postcode": parcelPostcode, "swaps-name": parcelName + "<" + parcelPrinter, "never-boots": "a hook<a hook"}},
		{name: "a batch of one is not repeated", procs: 1, wrong: all, want: []string{hook},
			starts: map[string]int{"drops-postcode": 1, "swaps-name": 1, "never-boots": 1}, runs: 4,
			evidence: map[string]string{"drops-postcode": parcelPostcode, "swaps-name": parcelName, "never-boots": "a hook"}},
		{name: "a covered run is not repeated", procs: 8, wrong: covered,
			starts: map[string]int{"swaps-name": 2, "drops-country": 1}, runs: 5,
			evidence: map[string]string{"drops-postcode": parcelPostcode, "swaps-name": parcelName + "<" + parcelPrinter, "drops-country": parcelPrinter}},
		{name: "a requirement without names that another control meets", procs: 8, wrong: covered, required: []requiredControl{{}},
			starts: map[string]int{"swaps-name": 2, "drops-country": 1}, runs: 5,
			evidence: map[string]string{"drops-postcode": parcelPostcode, "swaps-name": parcelName + "<" + parcelPrinter, "drops-country": parcelPrinter}},
		{name: "a required control of a covered property is repeated", procs: 8, wrong: covered, required: []requiredControl{{names: []string{"drops-country"}}},
			starts: map[string]int{"swaps-name": 2, "drops-country": 2}, runs: 6,
			evidence: map[string]string{"drops-postcode": parcelPostcode, "swaps-name": parcelName + "<" + parcelPrinter, "drops-country": parcelPostcode + "<" + parcelPrinter}},
		{name: "repeats have the batch time on top of the deadline", procs: 8, wrong: all, repeat: 100, want: []string{hook},
			starts: map[string]int{"swaps-name": 2, "never-boots": 2}, runs: 6,
			evidence: map[string]string{"drops-postcode": parcelPostcode, "swaps-name": parcelName + "<" + parcelPrinter, "never-boots": "a hook<a hook"}},
		{name: "a cut-off repeat ends on the time cap", procs: 8, wrong: all, repeat: 1000,
			want: []string{
				"- time cap: the runs exceeded the total time cap of 350 seconds per candidate (4 planned runs; the correct implementation's run took 50 seconds, giving an allowance of 350 seconds) after 2 of 4 runs completed; the check stopped.",
				missing("swaps-name"), missing("never-boots")},
			starts: map[string]int{"swaps-name": 2, "never-boots": 1}, runs: 5,
			evidence: map[string]string{"drops-postcode": parcelPostcode}},
		{name: "a solo run whose setup fails", procs: 8, wrong: all,
			// The marker exists only once the batch run of swaps-name has given up.
			setup: "! { grep -q 'variant: swaps-name' label.js && test -e AUX/gave-up-swaps-name; }",
			want: []string{`- controls.json: wrong implementation "swaps-name" could not be set up: setup command "SETUP" exited with status 1; ` +
				`choose a wrong implementation that installs and runs, so the acceptance itself rejects it`, hook},
			starts: map[string]int{"swaps-name": 1, "never-boots": 2}, runs: 6,
			evidence: map[string]string{"drops-postcode": parcelPostcode, "never-boots": "a hook<a hook"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, sh := parcelShaping(t, tt.procs, tt.wrong...)
			sh.requiredControls = tt.required
			want := slices.Clone(tt.want)
			if tt.setup != "" {
				setup := strings.ReplaceAll(tt.setup, "AUX", ShellQuote(f.Aux))
				sh.cfg.Setup = append(sh.cfg.Setup, setup)
				quoted := fmt.Sprintf("%q", setup)
				want[0] = strings.Replace(want[0], `"SETUP"`, quoted, 1)
			}
			if tt.repeat > 0 {
				parcelClock(t, f, sh, tt.repeat)
			}
			confirmed, err := sh.wrongImplementationCheck(context.Background(), "h")
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(confirmed.wrong, "\n"); got != strings.Join(want, "\n") {
				t.Errorf("refusal:\ngot:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
			}

			raw, err := os.ReadFile(filepath.Join(f.Aux, "trace"))
			if err != nil {
				t.Fatal(err)
			}
			trace := strings.Split(strings.TrimSpace(string(raw)), "\n")
			for name, n := range tt.starts {
				got := 0
				for _, line := range trace {
					if line == "start "+name {
						got++
					}
				}
				if got != n {
					t.Errorf("%s: got %d runs, want %d; trace %q", name, got, n, trace)
				}
			}
			// The repeats are the last lines of the trace, so each started after every
			// run of the batch had ended and no two of them overlapped.
			repeats := tt.runs - 1 - len(tt.wrong)
			if tt.setup != "" {
				repeats = 1
			}
			tail := trace[len(trace)-2*repeats:]
			for i := 0; i < len(tail); i += 2 {
				if tail[i] != strings.Replace(tail[i+1], "end ", "start ", 1) || !slices.Contains(trace[:len(trace)-2*repeats], tail[i+1]) {
					t.Errorf("repeats are not alone at the end of the trace: %q", trace)
				}
			}

			var event struct {
				Runs     int                `json:"runs"`
				Controls []controlsEvidence `json:"controls"`
			}
			for _, e := range readEvents(t, filepath.Join(f.Root, ".kogen/local/shaping", sh.slug)) {
				if e["event"] == "wrong_implementation_check" {
					encoded, err := json.Marshal(e)
					if err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal(encoded, &event); err != nil {
						t.Fatal(err)
					}
				}
			}
			if event.Runs != tt.runs {
				t.Errorf("event runs: got %d, want %d", event.Runs, tt.runs)
			}
			evidence := map[string]string{}
			for _, e := range event.Controls {
				evidence[e.Name] = e.FailedStep
				if e.Batch != nil {
					evidence[e.Name] += "<" + e.Batch.FailedStep
				}
			}
			if fmt.Sprint(evidence) != fmt.Sprint(tt.evidence) {
				t.Errorf("evidence:\ngot  %v\nwant %v", evidence, tt.evidence)
			}
		})
	}
}

func TestControlsStarvedRule(t *testing.T) {
	const text = "Feature: F\n  Scenario: S\n    Given a printer\n    When it prints\n    Then it shows\n  Scenario: S\n    Given a printer\n    When it prints\n    Then it shows\n  Scenario: Twice\n    Then it shows\n    When it prints\n    Then it shows\n"
	scenarios, err := project.ParseGherkin(text)
	if err != nil {
		t.Fatal(err)
	}
	feature := strings.Split(text, "\n")
	// run is a report of cases by scenario line; each case is "<line>:<status>" steps, where
	// line 0 is a hook.
	run := func(cases map[int]string) controlsRunResult {
		out := controlsRunResult{cases: map[int]*controlsCase{}}
		for line, steps := range cases {
			c := &controlsCase{}
			for _, s := range strings.Fields(steps) {
				var st controlsStep
				number, status, _ := strings.Cut(s, ":")
				if _, err := fmt.Sscan(number, &st.line); err != nil {
					t.Fatal(err)
				}
				st.status = status
				c.steps = append(c.steps, st)
			}
			out.cases[line] = c
		}
		return out
	}
	const passed = "0:PASSED 3:PASSED 4:PASSED 5:PASSED"
	const hook = "0:FAILED 3:SKIPPED 4:SKIPPED 5:SKIPPED"
	tests := []struct {
		name  string
		w     controlsImpl
		cases map[int]string
		want  bool
	}{
		{name: "passes", cases: map[int]string{2: passed, 6: passed}},
		{name: "a Before hook fails", cases: map[int]string{2: hook}, want: true},
		{name: "an earlier step fails or times out", cases: map[int]string{2: "3:FAILED 4:SKIPPED 5:SKIPPED"}, want: true},
		{name: "the target step fails", cases: map[int]string{2: "3:PASSED 4:PASSED 5:FAILED"}},
		{name: "a step after the passed target fails", w: controlsImpl{step: "When it prints"}, cases: map[int]string{2: "3:PASSED 4:PASSED 5:FAILED"}},
		{name: "an After hook fails", cases: map[int]string{2: passed + " 0:FAILED"}},
		{name: "an earlier step is undefined", cases: map[int]string{2: "3:UNDEFINED 4:SKIPPED 5:SKIPPED"}},
		{name: "no scenario was reported", cases: map[int]string{}},
		{name: "one witness is starved and another passes", cases: map[int]string{2: hook, 6: passed}, want: true},
		{name: "one witness is starved and another fails at its target", cases: map[int]string{2: hook, 6: "7:PASSED 8:PASSED 9:FAILED"}},
		{name: "the second writing of the target step fails", w: controlsImpl{scenario: "Twice"}, cases: map[int]string{10: "11:PASSED 12:PASSED 13:FAILED"}},
		{name: "a configured check witnesses", w: controlsImpl{check: "unit"}, cases: map[int]string{2: hook}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tt.w
			if w.scenario == "" {
				w.scenario = "S"
			}
			if w.step == "" {
				w.step = "Then it shows"
			}
			if got := controlsStarved(w, scenarios, feature, run(tt.cases)); got != tt.want {
				t.Errorf("starved: got %v, want %v", got, tt.want)
			}
		})
	}
}
