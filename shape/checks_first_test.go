package shape

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

func TestDeriveAcceptanceChecks(t *testing.T) {
	cases := []struct {
		name         string
		request      string
		wantChecks   int
		wantProblems []string
	}{
		{
			name:       "valid backticked criterion",
			request:    "# Add helper\n\n## Problem\nMissing.\n\n## Need\nAdd helper.\n\n## Acceptance\n- `calc.is_even(4)` returns true for four.\n",
			wantChecks: 1,
		},
		{
			name:       "valid fenced code block with lead-in",
			request:    "# Add helper\n\n## Problem\nMissing.\n\n## Need\nAdd helper.\n\n## Acceptance\n\nRun:\n\n```sh\ngo test ./...\n```\n",
			wantChecks: 1,
		},
		{
			name:       "valid explicit outcomes",
			request:    "# Add helper\n\n## Problem\nMissing.\n\n## Need\nAdd helper.\n\n## Acceptance\n1. Even input. Outcome: `is_even(4)` returns true.\n2. Odd input. Outcome: `is_even(3)` returns false.\n",
			wantChecks: 2,
		},
		{
			name:         "missing acceptance section",
			request:      "# Add helper\n\n## Problem\nMissing.\n\n## Need\nAdd helper.\n",
			wantProblems: []string{"missing Acceptance section"},
		},
		{
			name:         "empty acceptance section",
			request:      "# Add helper\n\n## Problem\nMissing.\n\n## Need\nAdd helper.\n\n## Acceptance\n",
			wantProblems: []string{"no checkable acceptance criteria"},
		},
		{
			name:         "uncheckable prose criterion",
			request:      "# Make faster\n\n## Problem\nSlow.\n\n## Need\nFast.\n\n## Acceptance\nIt feels fast.\n",
			wantProblems: []string{"uncheckable"},
		},
		{
			name:         "placeholder criterion",
			request:      "# Make faster\n\n## Problem\nSlow.\n\n## Need\nFast.\n\n## Acceptance\n- TBD\n",
			wantProblems: []string{"placeholder"},
		},
		{
			name:         "empty code block",
			request:      "# Make faster\n\n## Problem\nSlow.\n\n## Need\nFast.\n\n## Acceptance\n```sh\n```\n",
			wantProblems: []string{"code block is empty"},
		},
		{
			name:         "empty outcome",
			request:      "# Make faster\n\n## Problem\nSlow.\n\n## Need\nFast.\n\n## Acceptance\n1. Speed. Outcome:\n",
			wantProblems: []string{"empty Outcome"},
		},
		{
			name:         "mixed valid and uncheckable criteria reports problem",
			request:      "# Add helper\n\n## Problem\nMissing.\n\n## Need\nAdd helper.\n\n## Acceptance\n- `calc.is_even(4)` returns true for four.\n- TBD\n",
			wantChecks:   1,
			wantProblems: []string{"placeholder"},
		},
		{
			name:         "duplicate outcomes reported",
			request:      "# Add helper\n\n## Problem\nMissing.\n\n## Need\nAdd helper.\n\n## Acceptance\n1. First. Outcome: is_even(4) returns true.\n2. Second. Outcome: true is returned by is_even(4).\n",
			wantChecks:   1,
			wantProblems: []string{"same observable outcome"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checks, problems, _ := deriveAcceptanceChecks(tc.request)
			if len(checks) != tc.wantChecks {
				t.Fatalf("got %d checks (%v), want %d", len(checks), checks, tc.wantChecks)
			}
			if len(problems) != len(tc.wantProblems) {
				t.Fatalf("got problems %v, want %v", problems, tc.wantProblems)
			}
			for i, want := range tc.wantProblems {
				if !strings.Contains(problems[i], want) {
					t.Errorf("problem %d got %q, want substring %q", i, problems[i], want)
				}
			}
		})
	}
}

func TestChecksFirstWritesRecordBeforeIntent(t *testing.T) {
	f := newShpFx(t)
	request := "# Add an is-even helper\n\n## Problem\n\nThe helper is missing.\n\n## Need\n\nAdd it.\n\n## Acceptance\n\n- `calc.is_even(4)` returns true for four.\n"
	exit, err := f.shape(request)
	if exit != 0 || err != nil {
		t.Fatalf("shape got exit %d err %v, want 0 nil\nstderr:\n%s", exit, err, f.Stderr)
	}
	checksFile := filepath.Join(f.Root, checksFirstPath(shpSlug))
	raw, err := os.ReadFile(checksFile)
	if err != nil {
		t.Fatalf("read checks-first record: %v", err)
	}
	var rec checksFirstRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("decode checks-first record: %v", err)
	}
	if rec.Phase != "checks_validated" {
		t.Fatalf("got phase %q, want %q", rec.Phase, "checks_validated")
	}
	if len(rec.Checks) != 1 {
		t.Fatalf("got %d checks, want 1", len(rec.Checks))
	}
	if !strings.Contains(f.Stderr.String(), "checks-first validated 1 acceptance check(s)") {
		t.Fatalf("stderr %q missing checks-first progress line", f.Stderr.String())
	}
}

func TestChecksFirstFailsEarlyWithoutWritingIntent(t *testing.T) {
	cases := []struct {
		name    string
		request string
		wantSub string
	}{
		{
			name:    "missing acceptance section",
			request: "# Add an export helper\n\n## Problem\n\nExport is missing.\n\n## Need\n\nAdd export helper.\n",
			wantSub: "missing Acceptance section",
		},
		{
			name:    "uncheckable acceptance criterion",
			request: "# Make dashboard faster\n\n## Problem\n\nDashboard is slow.\n\n## Need\n\nMake it faster.\n\n## Acceptance\n\nIt feels fast.\n",
			wantSub: "uncheckable",
		},
		{
			name:    "mixed valid and placeholder",
			request: "# Add an is-even helper\n\n## Problem\n\nMissing.\n\n## Need\n\nAdd it.\n\n## Acceptance\n\n- `calc.is_even(4)` returns true for four.\n- TBD\n",
			wantSub: "placeholder",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newShpFx(t)
			exit, err := f.shape(tc.request)
			if exit != 1 {
				t.Fatalf("got exit %d (err %v), want 1", exit, err)
			}
			e, ok := sys.AsError(err)
			if !ok {
				t.Fatalf("got non-sys error %T: %v", err, err)
			}
			if e.Class != "request" || e.Reason != "checks_first_invalid" {
				t.Fatalf("got %s/%s, want request/checks_first_invalid", e.Class, e.Reason)
			}
			joined := strings.Join(e.Lines, "\n")
			if !strings.Contains(joined, tc.wantSub) {
				t.Fatalf("got lines %q, want substring %q", joined, tc.wantSub)
			}
			if len(f.Prov.requests()) != 0 {
				t.Fatalf("got %d model calls, want 0", len(f.Prov.requests()))
			}
			if f.exists(".kogen/intents/" + shpSlug + "/intent.md") {
				t.Fatal("intent.md was written despite failed checks-first validation")
			}
		})
	}
}
