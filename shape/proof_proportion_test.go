package shape

import (
	"fmt"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

func TestProofProportionHelpers(t *testing.T) {
	t.Run("proofLineCount", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			in   string
			want int
		}{
			{"empty", "", 0},
			{"single no newline", "a", 1},
			{"single newline", "a\n", 1},
			{"two lines with newline", "a\nb\n", 2},
			{"two lines without trailing newline", "a\nb", 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if got := proofLineCount(tc.in); got != tc.want {
					t.Errorf("got %d, want %d", got, tc.want)
				}
			})
		}
	})

	t.Run("hasProofSizeSection", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			in   string
			want bool
		}{
			{"absent", "# Title\n\n## Decisions\n", false},
			{"exact heading", "# Title\n\n## Proof size\nReason.\n", true},
			{"heading with trailing space", "# Title\n\n## Proof size  \nReason.\n", true},
			{"inline mention only", "# Title\nMention ## Proof size in prose.\n", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if got := hasProofSizeSection(tc.in); got != tc.want {
					t.Errorf("got %v, want %v", got, tc.want)
				}
			})
		}
	})

	t.Run("isDriverProgram", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			stepsDir string
			path     string
			want     bool
		}{
			{"top-level js step", "features/steps", "features/steps/is-even__steps.js", false},
			{"subdirectory go driver", "features/steps", "features/steps/is-even__driver/main.go", true},
			{"subdirectory js helper", "features/steps", "features/steps/is-even__driver/helper.js", true},
			{"top-level non-js file", "features/steps", "features/steps/is-even__helper.go", true},
			{"outside steps dir", "features/steps", ".kogen/intents/is-even/intent.md", false},
			{"empty steps dir", "", "features/steps/is-even__driver/main.go", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if got := isDriverProgram(tc.stepsDir, tc.path); got != tc.want {
					t.Errorf("got %v, want %v", got, tc.want)
				}
			})
		}
	})
}

func TestExternalShapeProofProportion(t *testing.T) {
	const (
		req        = "Add calc.is_even(n) that returns True for even integers."
		driverPath = "features/steps/is-even__driver/main.go"
		driverCode = "package main\n\nfunc main() {}\n"
	)
	buildPkg := func(driver, withReason bool, targetSize int) (map[string]any, int) {
		intent := shpScopedIntentMD
		if driver {
			intent = strings.Replace(intent,
				"- features/steps/is-even__steps.js\n",
				"- features/steps/is-even__steps.js\n- "+driverPath+"\n", 1)
		}
		if withReason {
			intent += "\n## Proof size\nRequired to observe the behavior directly.\n"
		}
		steps := shpSteps
		base := proofLineCount(intent) + proofLineCount(shpFeature) + proofLineCount(steps)
		if driver {
			base += proofLineCount(driverCode)
		}
		if targetSize > base {
			var b strings.Builder
			b.WriteString(steps)
			for i := 0; i < targetSize-base; i++ {
				fmt.Fprintf(&b, "// pad %d\n", i+1)
			}
			steps = b.String()
		}
		files := []any{
			map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intent},
			map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
			map[string]any{"path": "features/steps/is-even__steps.js", "content": steps},
		}
		total := proofLineCount(intent) + proofLineCount(shpFeature) + proofLineCount(steps)
		if driver {
			files = append(files, map[string]any{"path": driverPath, "content": driverCode})
			total += proofLineCount(driverCode)
		}
		return map[string]any{"files": files}, total
	}

	cases := []struct {
		name       string
		driver     bool
		withReason bool
		targetSize int
		wantRounds int
		wantDriver bool
		wantSize   bool
	}{
		{name: "small", targetSize: 150, wantRounds: 1},
		{name: "driver", driver: true, wantRounds: 2, wantDriver: true},
		{name: "driver-with-reason", driver: true, withReason: true, wantRounds: 1},
		{name: "below-threshold", targetSize: proofSizeThresholdLines - 1, wantRounds: 1},
		{name: "at-threshold", targetSize: proofSizeThresholdLines, wantRounds: 2, wantSize: true},
		{name: "large", targetSize: 900, wantRounds: 2, wantSize: true},
		{name: "large-with-reason", targetSize: 900, withReason: true, wantRounds: 1},
		{name: "driver-and-large", driver: true, targetSize: 900, wantRounds: 2, wantDriver: true, wantSize: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t)
			f.useExternalShape()
			f.setReport("PASSED", 0)
			pkg, totalLines := buildPkg(tc.driver, tc.withReason, tc.targetSize)
			x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){result(pkg), result(pkg), result(pkg)}}
			exit, err := f.shapeWith(x, req)
			if exit != 0 || err != nil {
				t.Fatalf("got exit=%d err=%v, want exit=0 err=nil\nstderr:\n%s", exit, err, f.Stderr.String())
			}
			if !strings.Contains(f.Stdout.String(), "Next: kogen intent approve is-even") {
				t.Fatalf("expected published intent, got stdout:\n%s", f.Stdout.String())
			}
			if got := len(shpNamed(f.events(), "submission_refused")); got != 0 {
				t.Errorf("got %d submission_refused events, want 0", got)
			}
			if got := len(x.starts); got != 1 {
				t.Errorf("got %d sessions, want 1", got)
			}
			if got := len(x.inputs); got != tc.wantRounds {
				t.Fatalf("got %d rounds, want %d", got, tc.wantRounds)
			}
			if tc.wantRounds == 2 {
				fb := x.inputs[1].Feedback
				if got := strings.Count(fb, "## Proof size"); got != 1 {
					t.Errorf("got %d occurrences of ## Proof size in feedback, want 1:\n%s", got, fb)
				}
				if tc.wantDriver && !strings.Contains(fb, driverPath) {
					t.Errorf("feedback missing driver path %q:\n%s", driverPath, fb)
				}
				if tc.wantSize && !strings.Contains(fb, fmt.Sprintf("%d lines", totalLines)) {
					t.Errorf("feedback missing line count %d lines:\n%s", totalLines, fb)
				}
			}
		})
	}
}
