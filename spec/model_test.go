//go:build spec

package spec

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

type number int

func (n *number) UnmarshalJSON(b []byte) error {
	var v struct {
		Int string `json:"#bigint"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	i, err := strconv.Atoi(v.Int)
	*n = number(i)
	return err
}

type state struct {
	Last            string `json:"last"`
	Refused         bool   `json:"refused"`
	Version         number `json:"version"`
	Base            number `json:"base"`
	ApprovedVersion number `json:"approvedVersion"`
	ApprovedBase    number `json:"approvedBase"`
}

func (w *world) replay() {
	paths, err := filepath.Glob("model/traces/*.itf.json")
	if err != nil || len(paths) == 0 {
		w.t.Fatalf("no traces: %v", err)
	}
	w.t.Run("traces", func(t *testing.T) {
		for _, path := range paths {
			path := path
			t.Run(filepath.Base(path), func(t *testing.T) {
				t.Parallel()
				(&world{t: t}).replayFile(path)
			})
		}
	})
}

func (w *world) replayFile(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		w.t.Fatal(err)
	}
	var trace struct {
		States []state `json:"states"`
	}
	if err := json.Unmarshal(b, &trace); err != nil || len(trace.States) == 0 {
		w.t.Fatalf("%s: %v", path, err)
	}
	w.replayTrace(path, trace.States)
}

func (w *world) replayTrace(path string, states []state) {
	w.readyDraft()
	hashes := map[number]string{0: w.hash}
	for i, s := range states {
		at := fmt.Sprintf("%s state %d (%s)", path, i, s.Last)
		switch s.Last {
		case "init":
		case "approve":
			w.approve(w.f.hash(), "Spec Approver <approver@example.invalid>")
		case "approveOld":
			w.approve(hashes[s.Version-1], "Spec Approver <approver@example.invalid>")
		case "edit":
			w.f.write(intentPath, strings.Replace(intentMD, "even integers.", fmt.Sprintf("even integers, take %d.", s.Version), 1))
			hashes[s.Version] = w.f.hash()
		case "commit":
			w.f.git("commit", "-q", "--allow-empty", "-m", "other work")
		default:
			w.t.Fatalf("%s: unknown action", at)
		}
		if s.Last == "approve" || s.Last == "approveOld" {
			w.equal(at+" refused: "+w.told(), w.err != nil, s.Refused)
			if s.Refused {
				w.equal(at+" approve exit", w.exit, 1)
				e, ok := sys.AsError(w.err)
				if !ok || e.Class != "intent" {
					w.t.Errorf("%s expected intent refusal, got %v", at, w.err)
				} else if s.Last == "approve" {
					w.equal(at+" refusal reason", e.Reason, "changed_since_approval")
				} else if e.Reason != "hash_mismatch" && e.Reason != "changed_since_approval" {
					w.t.Errorf("%s unexpected approveOld reason %q", at, e.Reason)
				}
			} else {
				w.equal(at+" approve exit", w.exit, 0)
			}
		}
		w.preflight(w.f.Root)
		wantReady := s.ApprovedVersion == s.Version && s.ApprovedBase == s.Base
		wantExit := 1
		if wantReady {
			wantExit = 0
		}
		w.equal(at+" preflight exit", w.exit, wantExit)
		data, _ := w.data["data"].(map[string]any)
		w.equal(at+" ready", data["ready"], wantReady)
		if !wantReady {
			blockers, _ := data["blockers"].([]any)
			var reasons []any
			for _, b := range blockers {
				m, _ := b.(map[string]any)
				reasons = append(reasons, m["reason"])
			}
			w.equal(at+" blockers", reasons, []any{"approval_changed"})
		}
		if w.t.Failed() {
			return
		}
	}
}
