package shape

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-verification/verify"
)

func TestScopedStepPath(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"features/steps/alpha__steps.js", true},
		{"features/steps/alpha__.js", false},
		{"features/steps/steps.js", false},
		{"features/steps/beta__steps.js", false},
		{"features/steps/nested/alpha__steps.js", false},
	} {
		if got := scopedStepPath("features/steps", "alpha", tc.path); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestScopedStepPathHelperDir(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"features/steps/alpha__driver/main.go", true},
		{"features/steps/alpha__driver/sub/dir/x.txt", true},
		{"features/steps/alpha__driver/", false},
		{"features/steps/alpha__driver", false},
		{"features/steps/alpha__/main.go", false},
		{"features/steps/alpha__driver/../x.go", false},
		{"features/steps/alpha__driver//x.go", false},
		{"features/steps/alpha__driver/./x.go", false},
		{"features/steps/beta__driver/main.go", false},
		{"features/steps/driver/main.go", false},
		{"features/steps/nested/alpha__driver/main.go", false},
		{"features/other/alpha__driver/main.go", false},
		{"alpha__driver/main.go", false},
	} {
		if got := scopedStepPath("features/steps", "alpha", tc.path); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.path, got, tc.want)
		}
	}
	if scopedStepPath("", "alpha", "alpha__driver/main.go") {
		t.Error("a helper without a configured steps folder was accepted")
	}
}

func TestSharedStepApprovalAndPreflight(t *testing.T) {
	f := newApproveFx(t)
	other := strings.ReplaceAll(approveIntentMD, "fixture", "other")
	other = strings.ReplaceAll(other, "features/steps/other_steps.js", "features/steps/fixture_steps.js")
	f.write(project.IntentMDPath("other"), other)
	f.write(project.FeaturePath("other"), approveFeature)
	f.git("add", "-A")
	f.git("commit", "-qm", "shared packages")
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"fixture", "other"} {
		paths, err := project.Baseline(f.Root, slug, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := project.WriteApproval(f.Root, project.Approval{Slug: slug, SHA256: project.Hash(f.Root, paths), Base: strings.TrimSpace(f.git("rev-parse", "HEAD")), Approver: "Fixture", ApprovedAt: "2026-10-30T17:33:00Z"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := sharedStepCollision(f.Root, "fixture", cfg); err != nil {
		t.Fatalf("unchanged sharing: %v", err)
	}
	before := f.read(".kogen/local/approvals/fixture.json")
	f.write("features/steps/fixture_steps.js", "// changed\n")
	exit, _, err := f.approve(ApproveInput{Hash: f.sha(), By: "Fixture"})
	if exit == 0 || err == nil {
		t.Fatal("changed shared file approved")
	}
	for _, part := range []string{"fixture", "other", "features/steps/fixture_steps.js"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q missing %s", err, part)
		}
	}
	if f.read(".kogen/local/approvals/fixture.json") != before {
		t.Fatal("approval changed on refusal")
	}
	s, out, _ := f.session()
	exit, err = Preflight(context.Background(), s, PreflightInput{Project: f.Root, Slug: "fixture"})
	if err != nil || exit == 0 || !strings.Contains(out.String(), "step_ownership_collision") {
		t.Fatalf("preflight: %d %v %s", exit, err, out)
	}
}

// bindingFx is an approve fixture whose Intent `fixture` is checked against other Intents
// with the real Node behind a wrapper that logs one line per invocation.
type bindingFx struct {
	*approveFx
	log string
}

func newBindingFx(t *testing.T) *bindingFx {
	t.Helper()
	cucumber := os.Getenv("KOGEN_CUCUMBER")
	if cucumber == "" {
		t.Skip("run npm ci in testdata/tools/cucumber for the real Cucumber")
	}
	f := &bindingFx{approveFx: newApproveFx(t)}
	f.log = filepath.Join(f.Aux, "node.log")
	wrapper := filepath.Join(f.Aux, "node-wrapper.sh")
	script := fmt.Sprintf("#!/bin/sh\necho run >> '%s'\nexec '%s' \"$@\"\n", f.log, os.Getenv("KOGEN_NODE"))
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	f.Env = append(f.Env, "KOGEN_NODE="+wrapper, "KOGEN_CUCUMBER="+cucumber)
	f.addIntent("fixture", "Given('own: step 1', () => {});\n")
	return f
}

// addIntent writes an Intent with one scenario of one step `<slug>: step 1` and a step file
// of the given content.
func (f *bindingFx) addIntent(slug, steps string) {
	step := fmt.Sprintf("features/steps/%s_steps.js", slug)
	if slug == "fixture" {
		step = "features/steps/fixture_steps.js"
	}
	md := strings.ReplaceAll(approveIntentMD, "fixture", slug)
	md = strings.ReplaceAll(md, "features/steps/"+slug+"_steps.js", step)
	text := slug + ": step 1"
	if slug == "fixture" {
		text = "own: step 1"
	}
	f.write(project.IntentMDPath(slug), md)
	f.write(project.FeaturePath(slug), "Feature: "+slug+"\n  Scenario: First\n    Then "+text+"\n")
	f.write(step, "const { Given } = require('@cucumber/cucumber');\n"+steps)
}

func (f *bindingFx) loaders() int {
	b, _ := os.ReadFile(f.log)
	return strings.Count(string(b), "run\n")
}

func (f *bindingFx) check() error {
	s, _, _ := f.session()
	return bindingCollision(context.Background(), f.Root, "fixture", s, verify.Tools{})
}

func TestBindingCollisionStartsOneLoaderForAllStepFilePairs(t *testing.T) {
	f := newBindingFx(t)
	// Each file defines only its own Intent's text: no text is matched on both sides.
	f.addIntent("oa", "Given('oa: step 1', () => {});\n")
	f.addIntent("ob", "Given('ob: step 1', () => {});\n")
	f.addIntent("oc", "Given('oc: step 1', () => {});\n")
	if err := f.check(); err != nil {
		t.Fatalf("no collision: %v", err)
	}
	if got := f.loaders(); got != 1 {
		t.Fatalf("loaders = %d, want 1 (all three step-file pairs in one Node process)", got)
	}
}

func TestBindingCollisionRefusesTheFirstCollidingPairInIntentOrder(t *testing.T) {
	f := newBindingFx(t)
	f.addIntent("oa", "Given('oa: step 1', () => {});\n")
	f.addIntent("ob", "Given('own: step 1', () => {});\n")
	f.addIntent("oc", "Given('own: step 1', () => {});\n")
	err := f.check()
	e := approveWantError(t, err, "intent", "step_ownership_collision",
		"Intents fixture and ob have overlapping step bindings in features/steps/fixture_steps.js and features/steps/ob_steps.js", 1)
	if got := strings.Join(e.Lines, "|"); got != "features/steps/fixture_steps.js|features/steps/ob_steps.js" {
		t.Fatalf("lines = %q", got)
	}
	if got := f.loaders(); got != 1 {
		t.Fatalf("loaders = %d, want 1", got)
	}
}

func TestBindingCollisionNeedsOneTextMatchedOnBothSides(t *testing.T) {
	f := newBindingFx(t)
	// Each file's definition matches a different text, so no single text is matched twice.
	f.addIntent("fixture", "Given('own: step 1', () => {});\n")
	f.addIntent("oa", "Given('oa: step 1', () => {});\n")
	if err := f.check(); err != nil {
		t.Fatalf("definitions matching different texts: %v", err)
	}
	// The same text matched by a definition in each file collides.
	f.addIntent("oa", "Given(/^(own|oa): step 1$/, () => {});\n")
	approveWantError(t, f.check(), "intent", "step_ownership_collision", "", 1)
}

func TestBindingCollisionLoadFailuresAndMissingResultsDoNotRefuse(t *testing.T) {
	f := newBindingFx(t)
	f.addIntent("oa", "throw new Error('cannot load');\nGiven('own: step 1', () => {});\n")
	if err := f.check(); err != nil {
		t.Fatalf("file throwing before any definition: %v", err)
	}
	if f.loaders() != 1 {
		t.Fatalf("loaders = %d, want 1", f.loaders())
	}
	// A file keeps the definitions registered before it throws.
	f.addIntent("oa", "Given('own: step 1', () => {});\nthrow new Error('late');\n")
	approveWantError(t, f.check(), "intent", "step_ownership_collision", "", 1)
	// A Node that exits 1 without output yields no result: not a collision, no error.
	failing := filepath.Join(f.Aux, "node-fails.sh")
	if err := os.WriteFile(failing, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.Env = append(f.Env, "KOGEN_NODE="+failing)
	if err := f.check(); err != nil {
		t.Fatalf("loader without a result: %v", err)
	}
}

// Pairs are independent although they share one process: the own step file is loaded for every
// pair, so a module cached by an earlier pair would hide its definitions from the later ones.
func TestBindingCollisionOwnFileIsLoadedAgainForEveryPair(t *testing.T) {
	f := newBindingFx(t)
	f.addIntent("oa", "Given('oa: step 1', () => {});\n")
	f.addIntent("ob", "Given('ob: step 1', () => {});\n")
	f.addIntent("oc", "Given('own: step 1', () => {});\n")
	approveWantError(t, f.check(), "intent", "step_ownership_collision",
		"Intents fixture and oc have overlapping step bindings in features/steps/fixture_steps.js and features/steps/oc_steps.js", 1)
}

// A step file that ends the process loses only its own pair's result; the pairs after it are
// still evaluated.
func TestBindingCollisionProcessExitLosesOnlyItsPair(t *testing.T) {
	f := newBindingFx(t)
	f.addIntent("oa", "process.exit(3);\n")
	f.addIntent("ob", "Given('own: step 1', () => {});\n")
	approveWantError(t, f.check(), "intent", "step_ownership_collision",
		"Intents fixture and ob have overlapping step bindings in features/steps/fixture_steps.js and features/steps/ob_steps.js", 1)
}

func TestBindingCompletePipeInput(t *testing.T) {
	f := newBindingFx(t)
	var texts, lines []string
	for i := 0; i < 60; i++ {
		text := fmt.Sprintf("own: step %d %s", i, strings.Repeat("é", 60))
		texts = append(texts, text)
		lines = append(lines, "    Then "+text)
	}
	f.write("features/steps/fixture_steps.js", "const { Given } = require('@cucumber/cucumber');\nGiven(/^own: step \\d+ é+$/, () => {});\n")
	f.write(project.FeaturePath("fixture"), "Feature: fixture\n  Scenario: First\n"+strings.Join(lines, "\n")+"\n")
	var jobs []bindingJob
	for i := 1; i <= 60; i++ {
		slug := fmt.Sprintf("p%02d", i)
		f.addIntent(slug, fmt.Sprintf("Given('%s: step 1', () => {});\n", slug))
		jobs = append(jobs, bindingJob{[]string{"features/steps/fixture_steps.js", "features/steps/" + slug + "_steps.js"}, append(append([]string{}, texts...), slug+": step 1")})
	}
	node, cucumber := os.Getenv("KOGEN_NODE"), os.Getenv("KOGEN_CUCUMBER")
	relay := filepath.Join(f.Aux, "relay.js")
	code := `const {spawn} = require('child_process');
 const child = spawn(process.execPath, process.argv.slice(2), {stdio: ['pipe', 'inherit', 'inherit']});
 let chunks = []; process.stdin.on('data', c => chunks.push(c));
 process.stdin.on('end', () => { const data = Buffer.concat(chunks); const split = data.indexOf(Buffer.from('é')) + 1; child.stdin.write(data.subarray(0, split)); setTimeout(() => child.stdin.end(data.subarray(split)), 100); });
 child.on('exit', code => process.exit(code));`
	if err := os.WriteFile(relay, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}
	wrapper := filepath.Join(f.Aux, "relay.sh")
	if err := os.WriteFile(wrapper, []byte(fmt.Sprintf("#!/bin/sh\necho run >> '%s'\nexec '%s' '%s' \"$@\"\n", f.log, node, relay)), 0o755); err != nil {
		t.Fatal(err)
	}
	direct, err := runBindingProcesses(context.Background(), node, cucumber, f.Root, f.Env, jobs)
	if err != nil {
		t.Fatal(err)
	}
	chunked, err := runBindingProcesses(context.Background(), wrapper, cucumber, f.Root, f.Env, jobs)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(direct, chunked) {
		t.Fatal("chunked matches differ from whole input")
	}
	for i, result := range chunked {
		if !result.loaded || len(result.matches[0]) != 1 || len(result.matches[60]) != 1 {
			t.Fatalf("job %d: got %+v, want loaded matches", i, result)
		}
	}
	f.Env = append(f.Env, "KOGEN_NODE="+wrapper)
	if err := f.check(); err != nil {
		t.Fatalf("clean batch: %v", err)
	}
	for _, slug := range []string{"p03", "p40"} {
		f.addIntent(slug, "Given(/^own: step \\d+ é+$/, () => {});\n")
	}
	approveWantError(t, f.check(), "intent", "step_ownership_collision", "Intents fixture and p03 have overlapping step bindings in features/steps/fixture_steps.js and features/steps/p03_steps.js", 1)
}

func TestBindingProcessExitsWhenStepFileLeavesHandleOpen(t *testing.T) {
	node, cucumber := os.Getenv("KOGEN_NODE"), os.Getenv("KOGEN_CUCUMBER")
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "leaky.js"), []byte("setInterval(() => {}, 1000);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := runBindingProcesses(ctx, node, cucumber, root, os.Environ(), []bindingJob{{[]string{"leaky.js"}, []string{"x"}}})
	if err != nil || len(res) != 1 || !res[0].loaded {
		t.Fatalf("the binding scan did not return its result before the deadline: %+v, %v", res, err)
	}
}
