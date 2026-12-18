'use strict';
// The Go source of the shape-proof-proportion acceptance harness, compiled into the shape
// package's tests through a Go overlay as shape/shape_proof_proportion_acceptance_test.go.
// Contains no backquote and no dollar-brace so String.raw preserves it byte for byte.
module.exports = String.raw`package shape

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

type sppCase struct {
	driver     bool
	withReason bool
	targetSize int
}

const (
	sppRequest    = "Add calc.is_even(n) that returns True for even integers."
	sppDriverPath = "features/steps/is-even__driver/main.go"
	sppDriverCode = "package main\n\nfunc main() {}\n"
)

var sppCases = map[string]sppCase{
	"small":              {targetSize: 150},
	"driver":             {driver: true},
	"driver-with-reason": {driver: true, withReason: true},
	"large":              {targetSize: 900},
	"large-with-reason":  {targetSize: 900, withReason: true},
	"driver-and-large":   {driver: true, targetSize: 900},
}

func sppLineCount(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

func sppBuildPackage(c sppCase) (map[string]any, int) {
	intent := shpScopedIntentMD
	if c.driver {
		intent = strings.Replace(intent,
			"- features/steps/is-even__steps.js\n",
			"- features/steps/is-even__steps.js\n- "+sppDriverPath+"\n", 1)
	}
	if c.withReason {
		intent += "\n## Proof size\nThe proof size and helper are required to observe the behavior directly.\n"
	}
	steps := shpSteps
	baseLines := sppLineCount(intent) + sppLineCount(shpFeature) + sppLineCount(steps)
	if c.driver {
		baseLines += sppLineCount(sppDriverCode)
	}
	if c.targetSize > baseLines {
		var b strings.Builder
		b.WriteString(steps)
		for i := 0; i < c.targetSize-baseLines; i++ {
			fmt.Fprintf(&b, "// step helper note %d\n", i+1)
		}
		steps = b.String()
	}
	files := []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intent},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": steps},
	}
	total := sppLineCount(intent) + sppLineCount(shpFeature) + sppLineCount(steps)
	if c.driver {
		files = append(files, map[string]any{"path": sppDriverPath, "content": sppDriverCode})
		total += sppLineCount(sppDriverCode)
	}
	return map[string]any{"files": files}, total
}

func TestShapeProofProportionAcceptance(t *testing.T) {
	out := os.Getenv("SPP_OUT")
	if out == "" {
		t.Fatal("shape-proof-proportion: SPP_OUT is empty")
	}
	var mu sync.Mutex
	seen := map[string]any{}
	names := make([]string, 0, len(sppCases))
	for k := range sppCases {
		names = append(names, k)
	}
	slices.Sort(names)
	t.Run("cases", func(t *testing.T) {
		for _, name := range names {
			c := sppCases[name]
			t.Run(name, func(t *testing.T) {
				o := sppRun(t, name, c)
				mu.Lock()
				seen[name] = o
				mu.Unlock()
			})
		}
	})
	b, err := json.MarshalIndent(seen, "", "  ")
	if err == nil {
		err = os.WriteFile(out, b, 0o644)
	}
	if err != nil {
		t.Fatalf("shape-proof-proportion: writing observations to %s: %v", out, err)
	}
}

func sppRun(t *testing.T, name string, c sppCase) map[string]any {
	f := newShpFx(t)
	f.useExternalShape()
	f.setReport("PASSED", 0)
	pkg, totalLines := sppBuildPackage(c)
	rounds := []func(int, string) (executor.RoundResult, error){result(pkg), result(pkg), result(pkg)}
	x := &shapeExec{t: t, rounds: rounds}
	exit, err := f.shapeWith(x, sppRequest)
	instructions := ""
	if len(x.starts) > 0 {
		instructions = x.starts[0].Brief.Stable
	}
	feedbacks := make([]string, 0)
	for i := 1; i < len(x.inputs); i++ {
		feedbacks = append(feedbacks, x.inputs[i].Feedback)
	}
	published := exit == 0 && err == nil && strings.Contains(f.Stdout.String(), "Next: kogen intent approve is-even")
	refused := len(shpNamed(f.events(), "submission_refused"))
	return map[string]any{
		"case":          name,
		"exit":          exit,
		"err":           fmt.Sprint(err),
		"published":     published,
		"sessions":      len(x.starts),
		"rounds":        len(x.inputs),
		"feedbacks":     feedbacks,
		"instructions":  instructions,
		"refused":       refused,
		"package_lines": totalLines,
		"stderr":        f.Stderr.String(),
	}
}
`;
