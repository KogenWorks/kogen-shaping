//go:build ignore

package shape

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

const (
	pipeAccOthers  = 60
	pipeAccSteps   = 60
	pipeAccPad     = "éééééééééééééééééééééééééééééééééééééééééééééééééééééééééééé"
	pipeAccOwnFile = "features/steps/fixture_steps.js"
)

type pipeAccResult struct {
	Loaded  bool       `json:"loaded"`
	Matches [][]string `json:"matches"`
}

type pipeAccRefusal struct {
	Reason  string   `json:"reason"`
	Detail  string   `json:"detail"`
	Lines   []string `json:"lines"`
	Loaders int      `json:"loaders"`
}

type pipeAccReport struct {
	InputBytes int             `json:"inputBytes"`
	OwnFile    string          `json:"ownFile"`
	Slugs      []string        `json:"slugs"`
	Direct     []pipeAccResult `json:"direct"`
	Chunked    []pipeAccResult `json:"chunked"`
	Refusal    pipeAccRefusal  `json:"refusal"`
}

func pipeAccSlug(i int) string { return fmt.Sprintf("p%02d", i) }

func pipeAccBatch(t *testing.T, steps map[int]string) (*bindingFx, []string) {
	t.Helper()
	f := newBindingFx(t)
	var own, texts []string
	for i := 1; i <= pipeAccSteps; i++ {
		text := fmt.Sprintf("own: step %d %s", i, pipeAccPad)
		texts = append(texts, text)
		own = append(own, "    Then "+text)
	}
	f.write("features/steps/fixture_steps.js", "const { Given } = require('@cucumber/cucumber');\nGiven(/^own: step \\d+ é+$/, () => {});\n")
	f.write(".kogen/intents/fixture/acceptance.feature", "Feature: fixture\n  Scenario: First\n"+strings.Join(own, "\n")+"\n")
	var slugs []string
	for i := 1; i <= pipeAccOthers; i++ {
		slug := pipeAccSlug(i)
		slugs = append(slugs, slug)
		body, ok := steps[i]
		if !ok {
			body = fmt.Sprintf("Given('%s: step 1', () => {});\n", slug)
		}
		f.addIntent(slug, body)
	}
	return f, texts
}

func pipeAccRelay(t *testing.T, f *bindingFx) string {
	t.Helper()
	wrapper := filepath.Join(f.Aux, "node-relay.sh")
	script := fmt.Sprintf("#!/bin/sh\necho run >> '%s'\nexec '%s' '%s' \"$@\"\n", f.log, os.Getenv("KOGEN_NODE"), os.Getenv("PIPE_ACC_RELAY"))
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return wrapper
}

func TestShapeApprovalCompletePipeInputAcceptance(t *testing.T) {
	collisions := map[int]string{3: "Given(/^own: step \\d+ é+$/, () => {});\n", 40: "Given(/^own: step \\d+ é+$/, () => {});\n"}
	var report pipeAccReport
	switch mode := os.Getenv("PIPE_ACC_CASE"); mode {
	case "matches":
		f, texts := pipeAccBatch(t, collisions)
		var jobs []bindingJob
		for _, slug := range pipeAccBatchSlugs() {
			jobs = append(jobs, bindingJob{[]string{pipeAccOwnFile, "features/steps/" + slug + "_steps.js"}, append(append([]string{}, texts...), slug+": step 1")})
		}
		for _, j := range jobs {
			report.InputBytes += len(strings.Join(j.texts, ""))
		}
		node := os.Getenv("KOGEN_NODE")
		cucumber := os.Getenv("KOGEN_CUCUMBER")
		for _, run := range []struct {
			node string
			out  *[]pipeAccResult
		}{{node, &report.Direct}, {pipeAccRelay(t, f), &report.Chunked}} {
			results, err := runBindingProcesses(context.Background(), run.node, cucumber, f.Root, f.Env, jobs)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range results {
				*run.out = append(*run.out, pipeAccResult{r.loaded, r.matches})
			}
		}
		report.OwnFile = pipeAccOwnFile
		report.Slugs = pipeAccBatchSlugs()
	case "collision", "clean", "isolation":
		steps := collisions
		switch mode {
		case "clean":
			steps = nil
		case "isolation":
			steps = map[int]string{1: "throw new Error('cannot load');\n", 2: "process.exit(3);\n", 3: collisions[3], 40: collisions[40]}
		}
		f, _ := pipeAccBatch(t, steps)
		f.Env = append(f.Env, "KOGEN_NODE="+pipeAccRelay(t, f))
		s, _, _ := f.session()
		err := bindingCollision(context.Background(), f.Root, "fixture", s, verify.Tools{})
		if e, ok := sys.AsError(err); ok {
			report.Refusal = pipeAccRefusal{Reason: e.Reason, Detail: e.Detail, Lines: e.Lines}
		} else if err != nil {
			t.Fatal(err)
		}
		report.Refusal.Loaders = f.loaders()
	default:
		t.Fatalf("unknown case %q", mode)
	}
	out, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("PIPE_ACC_REPORT"), out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func pipeAccBatchSlugs() []string {
	var slugs []string
	for i := 1; i <= pipeAccOthers; i++ {
		slugs = append(slugs, pipeAccSlug(i))
	}
	return slugs
}
