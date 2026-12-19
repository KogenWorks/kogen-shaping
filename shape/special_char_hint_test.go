package shape

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestSpecialCharHintRegression(t *testing.T) {
	for _, tc := range []struct {
		text string
		hint bool
	}{
		{"the refusal in setup/init_route.go is provider/login", true},
		{"the refusal in build/unit_test.go is provider/login", true},
		{"the refusal (local) is literal", true},
		{"the refusal {mystery} is literal", true},
		{"the refusal is ordinary", false},
	} {
		t.Run(tc.text, func(t *testing.T) {
			text := "is-even: " + tc.text
			pattern := text
			if !tc.hint {
				pattern = "is-even: a different ordinary step"
			}
			feature := "Feature: Hint\n  Scenario: Undefined\n    Then " + text + "\n"
			steps := "const {Then}=require('@cucumber/cucumber');\nThen('" + pattern + "', function() {});\n"
			candidate := map[string]any{"files": []any{
				map[string]any{"path": project.IntentMDPath(shpSlug), "content": shpScopedIntentMD},
				map[string]any{"path": project.FeaturePath(shpSlug), "content": feature},
				map[string]any{"path": "features/steps/is-even__steps.js", "content": steps},
			}}
			f := newShpFx(t, shpSubmit("c1", candidate), shpSubmit("c2", candidate), shpSubmit("c3", candidate))
			f.newSession()
			_, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Tools: fixtureTools(f.S), Slug: shpSlug, Request: "Explain undefined literal steps.", Client: f.Client})
			problem := shpWantError(t, err, "intent", "not_ready", "the Intent is not ready to build", 1)
			feedback := strings.Join(problem.Lines, "\n")
			if !strings.Contains(feedback, "undefined step:") {
				t.Fatalf("did not reach undefined step: %s", feedback)
			}
			got := strings.Contains(feedback, "Cucumber Expressions read")
			if got != tc.hint {
				t.Fatalf("special character hint = %v, want %v: %s", got, tc.hint, feedback)
			}
			if tc.hint {
				for _, part := range []string{"alternation", "optional text", "parameters", `\\/`, `\\(`, `\\)`, "rephrase"} {
					if !strings.Contains(feedback, part) {
						t.Fatalf("missing hint guidance %q: %s", part, feedback)
					}
				}
			}
		})
	}
}

func TestLiteralExpressionDiagnostics(t *testing.T) {
	f := newShpFx(t)
	node, cucumber := f.S.Getenv("KOGEN_NODE"), f.S.Getenv("KOGEN_CUCUMBER")
	for _, tc := range []struct {
		name, definition, text string
		want                   bool
	}{
		{"slash", `Then('is-even: file a/b', function() {});`, "is-even: file a/b", true},
		{"parentheses-full", `Then('is-even: the refusal (local) is literal', function() {});`, "is-even: the refusal (local) is literal", true},
		{"parentheses", `Then('is-even: (local)', function() {});`, "is-even: (local)", true},
		{"unknown", `Then('is-even: {mystery}', function() {});`, "is-even: {mystery}", true},
		{"parameter", `Then('is-even: {int} a/b', function() {});`, "is-even: 42 a/b", true},
		{"mismatch", `Then('is-even: different a/b', function() {});`, "is-even: file a/b", false},
		{"escaped", `Then('is-even: file a\\/b', function() {});`, "is-even: file a/b", false},
		{"regex", `Then(/^is-even: file a\/b$/, function() {});`, "is-even: file a/b", false},
		{"parameter not literal", `Then('is-even: {int} a/b', function() {});`, "is-even: {int} a/b", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := "features/steps/is-even__" + strings.ReplaceAll(tc.name, " ", "-") + ".js"
			f.write(file, "const {Then} = require('@cucumber/cucumber');\n"+tc.definition)
			got, failure, err := literalExpressionHint(context.Background(), node, cucumber, f.Root, f.S.Env, []string{file}, []string{file}, []string{tc.text})
			if err != nil || failure != "" {
				t.Fatalf("node failed: %v %s", err, failure)
			}
			if got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestSpecialCharHintOnce(t *testing.T) {
	const feature = "Feature: Hint\n  Scenario: Undefined\n    Then is-even: first a/b\n    Then is-even: second c/d\n"
	const steps = "const {Then}=require('@cucumber/cucumber');\nThen('is-even: first a/b', function() {});\nThen('is-even: second c/d', function() {});\n"
	candidate := map[string]any{"files": []any{
		map[string]any{"path": project.IntentMDPath(shpSlug), "content": shpScopedIntentMD},
		map[string]any{"path": project.FeaturePath(shpSlug), "content": feature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": steps},
	}}
	f := newShpFx(t, shpSubmit("c1", candidate), shpSubmit("c2", candidate), shpSubmit("c3", candidate))
	f.newSession()
	_, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Tools: fixtureTools(f.S), Slug: shpSlug, Request: "Explain undefined literal steps.", Client: f.Client})
	problem := shpWantError(t, err, "intent", "not_ready", "the Intent is not ready to build", 1)
	feedback := strings.Join(problem.Lines, "\n")
	if strings.Count(feedback, "Cucumber Expressions read") != 1 {
		t.Fatalf("expected one hint: %s", feedback)
	}
}

func TestFailedLiteralHintRunIsReportedWithNodesError(t *testing.T) {
	const feature = "Feature: Hint\n  Scenario: Undefined\n    Then is-even: first a/b\n"
	const steps = "const {Then}=require('@cucumber/cucumber');\nThen('is-even: first a/b', function() {});\n"
	candidate := map[string]any{"files": []any{
		map[string]any{"path": project.IntentMDPath(shpSlug), "content": shpScopedIntentMD},
		map[string]any{"path": project.FeaturePath(shpSlug), "content": feature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": steps},
	}}
	f := newShpFx(t, shpSubmit("c1", candidate), shpSubmit("c2", candidate), shpSubmit("c3", candidate))
	f.newSession()
	real := f.S.Getenv("KOGEN_NODE")
	node := filepath.Join(t.TempDir(), "node")
	wrapper := "#!/bin/sh\ncase \"$2\" in *KOGEN_LITERAL_HINT*) echo 'node: out of memory' >&2; exit 134;; esac\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(node, []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}
	tools := fixtureTools(f.S)
	tools.Node = node
	_, err := Shape(context.Background(), f.S, ShapeInput{Project: f.Root, Tools: tools, Slug: shpSlug, Request: "Explain undefined literal steps.", Client: f.Client})
	problem := shpWantError(t, err, "intent", "not_ready", "the Intent is not ready to build", 1)
	feedback := strings.Join(problem.Lines, "\n")
	if !strings.Contains(feedback, "literal_hint undefined steps: node could not check the literal expression reading: node: out of memory") {
		t.Fatalf("node's failure is not reported: %s", feedback)
	}
}

func TestLiteralHintScriptWaitsForAStdinThatIsNotReadyYet(t *testing.T) {
	f := newShpFx(t)
	fds := make([]int, 2)
	if err := syscall.Pipe(fds); err != nil {
		t.Fatal(err)
	}
	syscall.CloseOnExec(fds[0])
	syscall.CloseOnExec(fds[1])
	reader, writer := os.NewFile(uintptr(fds[0]), "stdin-read"), os.NewFile(uintptr(fds[1]), "stdin-write")
	defer writer.Close()
	cmd := exec.Command(f.S.Getenv("KOGEN_NODE"), "-e", literalExpressionScript)
	cmd.Dir = f.Root
	cmd.Env = append(slices.Clone(f.S.Env), "NODE_PATH="+f.S.Getenv("KOGEN_CUCUMBER"))
	cmd.Stdin = reader
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := syscall.SetNonblock(fds[0], true); err != nil {
		t.Fatal(err)
	}
	<-time.After(700 * time.Millisecond)
	in, _ := json.Marshal(map[string]any{"files": []string{}, "own": []string{}, "texts": []string{}})
	writer.Write(in)
	writer.Close()
	if err := cmd.Wait(); err != nil || !strings.Contains(out.String(), "KOGEN_LITERAL_HINT:false") {
		t.Fatalf("err %v, stdout %q, stderr %q", err, out.String(), errb.String())
	}
}
