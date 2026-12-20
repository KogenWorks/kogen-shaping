'use strict';
// Go source of the control-setup-failure-repair acceptance harness, compiled into package shape
// via a Go overlay as shape/control_setup_failure_repair_acceptance_test.go.
// Contains no backquotes or dollar-brace expressions so String.raw preserves it byte for byte.
module.exports = String.raw`package shape

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func csfrEvents(f *shpFx) []string {
	out := []string{}
	file, err := os.Open(filepath.Join(f.Root, ".kogen/local/shaping", shpSlug, "events.ndjson"))
	if err != nil {
		return out
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var e map[string]any
		if json.Unmarshal(sc.Bytes(), &e) == nil && e["event"] == "wrong_implementation_check" {
			r, _ := e["result"].(string)
			out = append(out, r)
		}
	}
	return out
}

func csfrRun(f *shpFx, sh *shaping, hash, setupCmd string) map[string]any {
	beforeRuns := strings.Count(f.Stderr.String(), "kogen: wrong-implementation check: run ")
	confirmed, err := sh.wrongImplementationCheck(context.Background(), hash)
	afterRuns := strings.Count(f.Stderr.String(), "kogen: wrong-implementation check: run ")
	obs := map[string]any{
		"setup_command": setupCmd,
		"error":         "",
		"refusal":       append([]string{}, confirmed.wrong...),
		"runs":          afterRuns - beforeRuns,
		"events":        csfrEvents(f),
	}
	if err != nil {
		obs["error"] = err.Error()
	}
	return obs
}

func csfrScript(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "setup.sh")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return "sh " + p
}

func csfrCountLines(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}

func TestControlSetupFailureRepairAcceptance(t *testing.T) {
	out := os.Getenv("CSFR_OUT")
	if out == "" {
		t.Fatal("CSFR_OUT must be set")
	}
	exact := "Then is-even: add of 2 and 3 is 5"
	brokenCandidate := func() controlsCandidate {
		return controlsCandidate{
			feature: controlsCalcFeature(exact),
			steps:   controlsExactDef,
			correct: map[string]string{"calc.js": controlsCalc("add", "sub"), "broken.txt": "bad\n"},
			wrong:   controlsWrongs(exact, controlsCalc("sub")),
		}
	}
	cleanCandidate := func() controlsCandidate {
		return controlsCandidate{
			feature: controlsCalcFeature(exact),
			steps:   controlsExactDef,
			correct: map[string]string{"calc.js": controlsCalc("add", "sub")},
			wrong:   controlsWrongs(exact, controlsCalc("sub")),
		}
	}
	obs := map[string]any{}

	// Case 1: correct implementation breaks setup; untouched tree passes.
	{
		f, sh := controlsReal(t, brokenCandidate())
		cmd := csfrScript(t, "if [ -f broken.txt ]; then echo 'compile error in added module'; exit 1; fi")
		sh.cfg.Setup = []string{cmd}
		obs["correct_setup"] = csfrRun(f, sh, "h-correct-setup", cmd)
	}

	// Case 2: round 1 fails setup because of broken.txt; round 2 repairs controls.json and passes cleanly.
	{
		f, sh := controlsReal(t, brokenCandidate())
		countFile := filepath.Join(t.TempDir(), "setup-count")
		cmd := csfrScript(t, "echo x >> '"+countFile+"'\nif [ -f broken.txt ]; then echo 'compile error in added module'; exit 1; fi")
		sh.cfg.Setup = []string{cmd}
		r1 := csfrRun(f, sh, "h-round1", cmd)
		if err := os.WriteFile(countFile, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		repaired, err := json.Marshal(map[string]any{
			"correct": map[string]any{"files": map[string]string{"calc.js": controlsCalc("add", "sub")}},
			"wrong":   controlsWrongs(exact, controlsCalc("sub")),
		})
		if err != nil {
			t.Fatal(err)
		}
		f.write(project.IntentDir(shpSlug)+"/controls.json", string(repaired))
		r2 := csfrRun(f, sh, "h-round2", cmd)
		obs["round2_repaired"] = map[string]any{
			"round1":             r1,
			"round2":             r2,
			"round2_setup_calls": csfrCountLines(countFile),
		}
	}

	// Case 3: setup fails on the untouched tree too (with output).
	{
		f, sh := controlsReal(t, cleanCandidate())
		cmd := csfrScript(t, "echo 'host dependency missing'\nexit 1")
		sh.cfg.Setup = []string{cmd}
		obs["untouched_setup"] = csfrRun(f, sh, "h-untouched-setup", cmd)
	}

	// Case 4: setup prints eight numbered lines and exits 1 when correct impl file is present.
	{
		f, sh := controlsReal(t, brokenCandidate())
		cmd := csfrScript(t, "if [ -f broken.txt ]; then\n  for i in 1 2 3 4 5 6 7 8; do echo \"line-$i\"; done\n  exit 1\nfi")
		sh.cfg.Setup = []string{cmd}
		obs["eight_lines"] = csfrRun(f, sh, "h-eight-lines", cmd)
	}

	// Case 5: configured check run with correct implementation breaks setup; untouched tree passes.
	{
		const loose = "Then is-even: add of 2 and 3 gives an answer"
		feature := controlsCalcFeature(loose)
		steps := controlsExactDef + controlsLooseDef
		correct := map[string]string{"calc.js": controlsCalc("add", "sub"), "broken.txt": "bad\n"}
		addWrong := map[string]any{"name": "add removed", "check": "unit", "property": "add keeps working", "files": map[string]string{"calc.js": controlsCalc("sub")}}
		subWrong := map[string]any{"name": "sub removed", "scenario": "Sub keeps working", "step": "Then is-even: sub of 5 and 3 is 2", "files": map[string]string{"calc.js": controlsCalc("add")}}
		f, sh := controlsReal(t, controlsUnitCandidate(t, feature, steps, correct, addWrong, subWrong))
		marker := filepath.Join(t.TempDir(), "seen-accept")
		cmd := csfrScript(t, "if [ ! -f '"+marker+"' ]; then touch '"+marker+"'; exit 0; fi\nif [ -f broken.txt ]; then echo 'check setup compile error'; exit 1; fi")
		sh.cfg.Setup = []string{cmd}
		obs["check_setup"] = csfrRun(f, sh, "h-check-setup", cmd)
	}

	// Case 6a: wrong implementation setup failure keeps its existing problem line.
	{
		f, sh := controlsReal(t, cleanCandidate())
		cmd := "grep -q \"'add'\" calc.js || { echo \"fetching idna 7.1.0\"; echo \"could not resolve idna 7.1.0\"; exit 1; }"
		sh.cfg.Setup = []string{cmd}
		obs["wrong_setup"] = csfrRun(f, sh, "h-wrong-setup", cmd)
	}

	// Case 6b: setup failing on every tree with no output keeps exact error text and 1 run.
	{
		f, sh := controlsReal(t, cleanCandidate())
		cmd := "exit 3"
		sh.cfg.Setup = []string{cmd}
		obs["no_output_setup"] = csfrRun(f, sh, "h-no-output", cmd)
	}

	b, err := json.MarshalIndent(obs, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
`;
