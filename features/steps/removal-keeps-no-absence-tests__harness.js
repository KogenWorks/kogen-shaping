'use strict';
// Go source of the removal-keeps-no-absence-tests acceptance harness, compiled into package shape
// via go test -c -overlay as shape/removal_keeps_no_absence_tests_acceptance_test.go.
// Contains no backquote and no dollar-brace so String.raw preserves it byte for byte.
module.exports = String.raw`package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

const (
	rkCalcJS            = "function add(a, b) { return a + b; }\nfunction legacyDouble(n) { return n * 2; }\nmodule.exports = { add, legacyDouble };\n"
	rkCalcJSRemoved     = "function add(a, b) { return a + b; }\nmodule.exports = { add };\n"
	rkCalcTestSh        = "#!/bin/sh\nnode -e \"const c = require('./calc.js'); if (c.add(2, 3) !== 5) process.exit(1); if (c.legacyDouble(4) !== 8) process.exit(1);\"\n"
	rkCalcTestShRemoved = "#!/bin/sh\nnode -e \"const c = require('./calc.js'); if (c.add(2, 3) !== 5) process.exit(1);\"\n"
	rkCalcTestShBroken  = "#!/bin/sh\nexit 1\n"
	rkAddFeature        = "Feature: Allow negative inputs in add\n  Scenario: Add accepts negative numbers\n    Given is-even: the calculator module\n    Then is-even: adding -2 and 5 returns 3\n"
	rkAddSteps          = "const {Given, Then} = require('@cucumber/cucumber');\nconst assert = require('node:assert/strict');\nGiven('is-even: the calculator module', function () { this.calc = require('../../calc.js'); });\nThen('is-even: adding -2 and 5 returns 3', function () { assert.equal(this.calc.add(-2, 5), 3); });\n"
)

func rkIntentPure(slug, title, body string) string {
	return "# " + title + "\n\n" +
		"Slug: " + slug + "\n" +
		"Model: not applicable — pure removal with no state\n" +
		"Acceptance:\n\n" +
		body + "\n\n" +
		"## Decisions\n" +
		"- Remove legacyDouble and its unit test (source: request)\n\n" +
		"## Source comparison\n" +
		"- Request: addressed by removing legacyDouble and its unit test with one-time proofs.\n\n" +
		"## One-time proofs\n" +
		"- legacyDouble function is absent: \x60! grep -q 'legacyDouble' calc.js\x60\n" +
		"- legacyDouble unit test is absent: \x60! grep -q 'legacyDouble' calc_test.sh\x60\n\n" +
		"## Tests\n" +
		"- none: pure removal verified by one-time proofs and remaining checks\n\n" +
		"## Feasibility\n" +
		"- none\n"
}

func rkIntentMixed(slug string) string {
	return "# Remove legacyDouble and allow negative add\n\n" +
		"Slug: " + slug + "\n" +
		"Model: not applicable — stateless calculator change\n" +
		"Acceptance:\n" +
		"- .kogen/intents/" + slug + "/acceptance.feature\n" +
		"- features/steps/" + slug + "__steps.js\n\n" +
		"Remove legacyDouble and its unit test, and keep add accepting negative numbers.\n\n" +
		"## Decisions\n" +
		"- Remove legacyDouble and its unit test as one-time proofs and keep add negative-number behaviour as a kept scenario (source: request)\n\n" +
		"## Source comparison\n" +
		"- Request: addressed with kept scenario for add and one-time proofs for legacyDouble.\n\n" +
		"## One-time proofs\n" +
		"- legacyDouble function is absent: \x60! grep -q 'legacyDouble' calc.js\x60\n" +
		"- legacyDouble unit test is absent: \x60! grep -q 'legacyDouble' calc_test.sh\x60\n\n" +
		"## Tests\n" +
		"- add accepts negative numbers: add negative-number scenario (scenario)\n\n" +
		"## Feasibility\n" +
		"- none\n"
}

func rkSetupRepo(t *testing.T, steps ...shpStep) *shpFx {
	t.Helper()
	f := newShpFx(t, steps...)
	f.write("calc.js", rkCalcJS)
	f.write("calc_test.sh", rkCalcTestSh)
	if err := os.Chmod(filepath.Join(f.Root, "calc_test.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: './calc_test.sh'}]\n  acceptance: {run: './accept.sh', steps_dir: features/steps}\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "add calc and legacyDouble")
	return f
}

var rkHashRe = regexp.MustCompile("SHA-256: ([0-9a-f]{64})")

func rkShapeAndApprove(t *testing.T, f *shpFx, slug, request string) map[string]any {
	t.Helper()
	f.newSession()
	shapeExit, shapeErr := Shape(context.Background(), f.S, ShapeInput{
		Project: f.Root,
		Slug:    slug,
		Request: request,
		Tools:   fixtureTools(f.S),
		Client:  f.Client,
	})
	firstInstr := ""
	if reqs := f.Prov.requests(); len(reqs) > 0 {
		if s, ok := reqs[0]["instructions"].(string); ok {
			firstInstr = s
		}
	}
	intentBytes, _ := os.ReadFile(filepath.Join(f.Root, project.IntentMDPath(slug)))
	featureBytes, featureErr := os.ReadFile(filepath.Join(f.Root, project.FeaturePath(slug)))
	featureExists := featureErr == nil
	keptScenarios := []string{}
	if featureExists {
		if scs, err := project.ParseGherkin(string(featureBytes)); err == nil {
			for _, sc := range scs {
				keptScenarios = append(keptScenarios, sc.Name)
			}
		}
	}
	stepFiles := []string{}
	if in, err := project.ReadIntent(f.Root, slug, nil); err == nil {
		stepFiles = append(stepFiles, in.StepFiles()...)
	}

	cardExit, approveExit := -1, -1
	cardOut, cardErrStr, approveErrStr := "", "", ""
	approved := false
	if shapeExit == 0 && shapeErr == nil {
		f.newSession()
		ce, err := Approve(context.Background(), f.S, ApproveInput{
			Project: f.Root,
			Slug:    slug,
			Tools:   fixtureTools(f.S),
		})
		cardExit = ce
		cardOut = f.Stdout.String()
		if err != nil {
			cardErrStr = err.Error()
		}
		if m := rkHashRe.FindStringSubmatch(cardOut); len(m) == 2 {
			f.newSession()
			ae, aerr := Approve(context.Background(), f.S, ApproveInput{
				Project: f.Root,
				Slug:    slug,
				Hash:    m[1],
				Tools:   fixtureTools(f.S),
			})
			approveExit = ae
			if aerr != nil {
				approveErrStr = aerr.Error()
			}
			approved = ae == 0 && aerr == nil
		}
	}

	return map[string]any{
		"shape_exit":     shapeExit,
		"shape_err":      fmt.Sprint(shapeErr),
		"shape_stderr":   f.Stderr.String(),
		"instructions":   firstInstr,
		"intent_text":    string(intentBytes),
		"feature_exists": featureExists,
		"kept_scenarios": keptScenarios,
		"step_files":     stepFiles,
		"card_exit":      cardExit,
		"card_out":       cardOut,
		"card_err":       cardErrStr,
		"approve_exit":   approveExit,
		"approve_err":    approveErrStr,
		"approved":       approved,
	}
}

func TestRemovalKeepsNoAbsenceTestsAcceptance(t *testing.T) {
	out := os.Getenv("RK_OUT")
	if out == "" {
		t.Fatal("removal-keeps-no-absence-tests: RK_OUT is empty")
	}

	readCalc := shpCall("r1", "read_file", map[string]any{"path": "calc.js"})

	// Case 1: pure removal + Case 2: evaluate one-time proofs before/after removal.
	pureSlug := "drop-legacy"
	pureIntent := rkIntentPure(pureSlug, "Remove legacyDouble and its unit test", "Remove legacyDouble from calc.js and its unit test from calc_test.sh.")
	pureSubmit := shpCall("c1", SubmitTool, map[string]any{"files": []any{
		map[string]any{"path": project.IntentMDPath(pureSlug), "content": pureIntent},
	}})
	fPure := rkSetupRepo(t, shpAnswer(readCalc), shpAnswer(pureSubmit), shpAnswer(pureSubmit))
	pureObs := rkShapeAndApprove(t, fPure, pureSlug, "Remove legacyDouble from calc.js and its unit test from calc_test.sh.")

	// Ensure intent.md is on disk for CheckOneTimeProofs evaluation even when Shape refused on unchanged tree.
	if pureObs["shape_exit"] != 0 {
		fPure.write(project.IntentMDPath(pureSlug), pureIntent)
	}
	fPure.newSession()
	errPresent := CheckOneTimeProofs(context.Background(), fPure.S, fPure.Root, pureSlug)
	fPure.write("calc.js", rkCalcJSRemoved)
	fPure.write("calc_test.sh", rkCalcTestShRemoved)
	fPure.newSession()
	errGone := CheckOneTimeProofs(context.Background(), fPure.S, fPure.Root, pureSlug)
	fPure.write("calc_test.sh", rkCalcTestShBroken)
	fPure.newSession()
	errCheckFail := CheckOneTimeProofs(context.Background(), fPure.S, fPure.Root, pureSlug)

	evalObs := map[string]any{
		"present_failed": errPresent != nil,
		"present_err":    fmt.Sprint(errPresent),
		"gone_ok":        errGone == nil,
		"gone_err":       fmt.Sprint(errGone),
		"check_failed":   errCheckFail != nil,
		"check_err":      fmt.Sprint(errCheckFail),
	}

	// Case 3: mixed request (removes legacyDouble, changes add to accept negative numbers).
	mixSlug := shpSlug
	mixSubmit := shpCall("c1", SubmitTool, map[string]any{"files": []any{
		map[string]any{"path": project.IntentMDPath(mixSlug), "content": rkIntentMixed(mixSlug)},
		map[string]any{"path": project.FeaturePath(mixSlug), "content": rkAddFeature},
		map[string]any{"path": "features/steps/" + mixSlug + "__steps.js", "content": rkAddSteps},
	}})
	fMix := rkSetupRepo(t, shpAnswer(readCalc), shpAnswer(mixSubmit), shpAnswer(mixSubmit))
	fMix.setFeatureReport("report", rkAddFeature, "FAILED", 1)
	mixObs := rkShapeAndApprove(t, fMix, mixSlug, "Remove legacyDouble and its unit test, and change add to accept negative numbers.")

	// Case 4: wording-independent pure removal (request never uses remove/delete/drop/retire).
	wordSlug := "keep-only-add"
	wordIntent := rkIntentPure(wordSlug, "Keep only add in calc", "Leave calc.js with only add; calc_test.sh should cover only add.")
	wordSubmit := shpCall("c1", SubmitTool, map[string]any{"files": []any{
		map[string]any{"path": project.IntentMDPath(wordSlug), "content": wordIntent},
	}})
	fWord := rkSetupRepo(t, shpAnswer(readCalc), shpAnswer(wordSubmit), shpAnswer(wordSubmit))
	wordObs := rkShapeAndApprove(t, fWord, wordSlug, "Leave calc.js with only add; calc_test.sh should cover only add.")

	seen := map[string]any{
		"pure":    pureObs,
		"eval":    evalObs,
		"mixed":   mixObs,
		"wording": wordObs,
	}
	b, err := json.MarshalIndent(seen, "", "  ")
	if err == nil {
		err = os.WriteFile(out, b, 0o644)
	}
	if err != nil {
		t.Fatalf("removal-keeps-no-absence-tests: writing observations to %s: %v", out, err)
	}
}
`;
