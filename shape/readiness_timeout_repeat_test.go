package shape

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

func timeoutRefusal() error {
	e := sys.Fail("intent", "not_ready", "acceptance timed out", 1)
	e.Lines = []string{"acceptance timed out: command exceeds the 120-second limit", "Acceptance ran for 120.2s before it was stopped."}
	return e
}

// An acceptance timeout of an overlapped observation is observed once more, alone; only that
// refusal, and only with overlap, is repeated.
func TestJoinReadinessRepeatsOverlappedTimeoutOnce(t *testing.T) {
	assertion := sys.Fail("intent", "not_ready", "acceptance failed", 1)
	for _, tc := range []struct {
		name       string
		overlapped bool
		results    []error // the error of each call
		calls      int32
		wantErr    string // "" for ready
		wantLast   string
	}{
		{"repeat passes", true, []error{timeoutRefusal(), nil}, 2, "", ""},
		{"both time out", true, []error{timeoutRefusal(), timeoutRefusal()}, 2, "acceptance timed out", readinessTimeoutRepeated},
		{"no overlap", false, []error{timeoutRefusal(), nil}, 1, "acceptance timed out", "Acceptance ran for 120.2s before it was stopped."},
		{"other refusal", true, []error{assertion, nil}, 1, "acceptance failed", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t)
			sh := f.shaping()
			sh.rd = &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: sh.cfg, Tools: fixtureTools(f.S), Evidence: sh.ev}
			var calls atomic.Int32
			sh.readinessObserver = func(context.Context, []string) (certification, error) {
				n := int(calls.Add(1))
				if err := tc.results[n-1]; err != nil {
					return certification{}, err
				}
				return certification{text: "accepted: the Intent is ready", out: outcome{kind: outReady}}, nil
			}
			run := sh.startReadiness(context.Background(), nil, "pkg")
			<-run.done
			run.overlapped = tc.overlapped
			cert, err := sh.joinReadiness(context.Background(), nil, run, "pkg")
			if calls.Load() != tc.calls {
				t.Fatalf("readiness called %d times, want %d", calls.Load(), tc.calls)
			}
			repeats := shpNamed(f.events(), "readiness_repeated")
			if tc.calls == 2 {
				if len(repeats) != 1 || repeats[0]["package"] != "pkg" {
					t.Fatalf("repeat events %v", repeats)
				}
				if _, ok := repeats[0]["first_wall_ms"].(float64); !ok {
					t.Fatalf("first_wall_ms is not a number: %v", repeats[0])
				}
				if !strings.Contains(f.Stderr.String(), "kogen: readiness timed out while other checks ran; repeating it alone") {
					t.Fatalf("progress line missing: %q", f.Stderr.String())
				}
			} else if len(repeats) != 0 {
				t.Fatalf("unexpected repeat events %v", repeats)
			}
			if tc.wantErr == "" {
				if err != nil || cert.out.kind != outReady {
					t.Fatalf("want ready, got %v", err)
				}
				return
			}
			e, ok := sys.AsError(err)
			if !ok || e.Detail != tc.wantErr {
				t.Fatalf("want refusal %q, got %v", tc.wantErr, err)
			}
			if tc.wantLast != "" && e.Lines[len(e.Lines)-1] != tc.wantLast {
				t.Fatalf("last line %q, want %q", e.Lines[len(e.Lines)-1], tc.wantLast)
			}
		})
	}
}

// When another gate refuses a submission, an overlapped acceptance timeout is neither repeated
// nor reported; feedback and retry accounting record only the held refusal.
func TestCheckSubmissionSkipsReadinessRepeatWhenRefused(t *testing.T) {
	for _, tc := range []struct {
		name         string
		staticRefuse bool
		wantGate     string
		wantPrefix   string
	}{
		{"static refuses", true, staticGate, "Static checks:"},
		{"literal refuses", false, "literal_check", "Literal check:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t)
			started := filepath.Join(f.Aux, "static-started")
			release := filepath.Join(f.Aux, "static-release")
			command := "touch " + started + "; n=0; while ! test -f " + release + " && test $n -lt 600; do sleep 0.01; n=$((n+1)); done"
			if tc.staticRefuse {
				command += "; ! grep -q BAD features/steps/is-even__steps.js"
			}
			f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks:\n    - name: slow\n      run: '"+command+"'\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
			f.git("add", "-A")
			f.git("commit", "-qm", "slow check")
			sh := f.shaping()
			sh.request = "Add calc.is_even(n). Non-integers raise TypeError."
			if !tc.staticRefuse {
				sh.request = orderCodeRequest
			}
			sh.role = sh.cfg.Models["shape"]
			sh.started = time.Now()
			sh.submissions = 1
			sh.contractSessions = map[string]int{}
			sh.contractChecked = map[string]bool{}
			sh.contractRefused = map[string]contractConfirmed{}
			sh.rd = &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: sh.cfg, Tools: fixtureTools(f.S), Evidence: sh.ev}
			var files []string
			for _, file := range shpFiles()["files"].([]any) {
				m := file.(map[string]any)
				p, content := m["path"].(string), m["content"].(string)
				if tc.staticRefuse && strings.HasSuffix(p, ".js") {
					content += "\n// BAD\n"
				}
				sh.proposed[p] = content
				files = append(files, p)
			}
			if !tc.staticRefuse {
				literal := orderLiteralRefusal()
				f.Prov.route = func(req map[string]any) *shpStep {
					if literalRequest(req) {
						return &literal
					}
					return nil
				}
			}
			var calls atomic.Int32
			sh.readinessObserver = func(ctx context.Context, files []string) (certification, error) {
				if calls.Add(1) == 1 {
					poll, give := time.NewTicker(5*time.Millisecond), time.After(30*time.Second)
					defer poll.Stop()
					for {
						if _, err := os.Stat(started); err == nil {
							break
						}
						select {
						case <-poll.C:
						case <-give:
							t.Error("the static check never started while readiness ran")
							return certification{}, timeoutRefusal()
						}
					}
					seen := sh.ev.Millis()
					for sh.ev.Millis() <= seen {
						select {
						case <-poll.C:
						case <-give:
							t.Error("evidence clock did not advance after static check started")
							return certification{}, timeoutRefusal()
						}
					}
					if err := os.WriteFile(release, nil, 0o644); err != nil {
						t.Error(err)
					}
					return certification{}, timeoutRefusal()
				}
				return certification{text: "accepted: the Intent is ready", out: outcome{kind: outReady}}, nil
			}
			text, outRes, err := sh.checkSubmission(context.Background(), files)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := calls.Load(), int32(1); got != want {
				t.Fatalf("readiness calls got %d, want %d", got, want)
			}
			if repeats := shpNamed(f.events(), "readiness_repeated"); len(repeats) != 0 {
				t.Fatalf("readiness_repeated events got %v, want none", repeats)
			}
			const progress = "kogen: readiness timed out while other checks ran; repeating it alone"
			if strings.Contains(f.Stderr.String(), progress) {
				t.Fatalf("stderr unexpectedly contains %q: %q", progress, f.Stderr.String())
			}
			if outRes.kind != outInvalid {
				t.Fatalf("outcome kind got %v, want outInvalid", outRes.kind)
			}
			var gates []string
			var total float64
			for _, e := range shpNamed(f.events(), "submission_refused") {
				gates = append(gates, e["gate"].(string))
				if v, ok := e["total"].(float64); ok && total == 0 {
					total = v
				}
			}
			if !slices.Equal(gates, []string{tc.wantGate}) {
				t.Fatalf("refused gates got %v, want [%s]", gates, tc.wantGate)
			}
			if total != 1 {
				t.Fatalf("retry total got %v, want 1", total)
			}
			if !strings.Contains(text, tc.wantPrefix) {
				t.Fatalf("feedback missing %q:\n%s", tc.wantPrefix, text)
			}
			if strings.Contains(text, "acceptance timed out") {
				t.Fatalf("feedback unexpectedly contains timeout text:\n%s", text)
			}
		})
	}
}
