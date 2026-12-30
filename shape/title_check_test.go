package shape

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestCheckTitleWithModel(t *testing.T) {
	parallel(t)
	cases := []struct {
		name    string
		title   string
		verdict titleVerdict
		wantAsk bool
		wantErr bool
		wantSub []string
	}{
		{
			name:    "valid imperative title",
			title:   "Require imperative commit titles",
			verdict: titleVerdict{Imperative: true, Why: "starts with an imperative verb"},
			wantAsk: true,
		},
		{
			name:    "unusual verb Treat",
			title:   "Treat stored brand identity as approved",
			verdict: titleVerdict{Imperative: true, Why: "starts with an imperative verb"},
			wantAsk: true,
		},
		{
			name:    "unusual verb Debounce",
			title:   "Debounce the search field",
			verdict: titleVerdict{Imperative: true, Why: "starts with an imperative verb"},
			wantAsk: true,
		},
		{
			name:    "refuse declarative subject",
			title:   "Queue says why nothing is built",
			verdict: titleVerdict{Imperative: false, Why: "is a declarative sentence, not an imperative command"},
			wantAsk: true,
			wantErr: true,
			wantSub: []string{"Queue says why nothing is built", "declarative sentence", "capitalized imperative verb", "50 characters", "trailing period", "\":\"", "backtick"},
		},
		{
			name:    "refuse past tense subject",
			title:   "Studio check regressed 20261229",
			verdict: titleVerdict{Imperative: false, Why: "reports a past event instead of an imperative verb"},
			wantAsk: true,
			wantErr: true,
			wantSub: []string{"Studio check regressed 20261229", "past event", "capitalized imperative verb", "50 characters", "trailing period", "\":\"", "backtick"},
		},
		{
			name:    "refuse fragment subject",
			title:   "No workspaces step1",
			verdict: titleVerdict{Imperative: false, Why: "is a fragment without an imperative verb"},
			wantAsk: true,
			wantErr: true,
			wantSub: []string{"No workspaces step1", "fragment", "capitalized imperative verb", "50 characters", "trailing period", "\":\"", "backtick"},
		},
		{
			name:    "code check skips model for trailing period",
			title:   "Require imperative commit titles.",
			wantAsk: false,
			wantErr: true,
			wantSub: []string{"period", "capitalized imperative verb", "50 characters", "backtick"},
		},
		{
			name:    "code check skips model for colon",
			title:   "Title: require imperative commit titles",
			wantAsk: false,
			wantErr: true,
			wantSub: []string{"\":\"", "capitalized imperative verb", "50 characters", "trailing period"},
		},
		{
			name:    "code check skips model for backtick",
			title:   "Fix `requestTitle` fallback",
			wantAsk: false,
			wantErr: true,
			wantSub: []string{"backtick", "capitalized imperative verb", "50 characters", "trailing period"},
		},
		{
			name:    "code check skips model for length over 50",
			title:   "Require imperative commit titles for every customer request",
			wantAsk: false,
			wantErr: true,
			wantSub: []string{"exceeds", "50 characters", "capitalized imperative verb"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			asked := false
			problems, err := checkTitleWithModel(context.Background(), func(_ context.Context, gotTitle string) (titleVerdict, error) {
				asked = true
				if gotTitle != tc.title {
					t.Errorf("got title %q, want %q", gotTitle, tc.title)
				}
				return tc.verdict, nil
			}, tc.title)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if asked != tc.wantAsk {
				t.Errorf("got asked=%v, want %v", asked, tc.wantAsk)
			}
			if tc.wantErr && len(problems) == 0 {
				t.Fatalf("got no problems, want refusal for %q", tc.title)
			}
			if !tc.wantErr && len(problems) != 0 {
				t.Fatalf("got problems %v, want none for %q", problems, tc.title)
			}
			joined := strings.Join(problems, "\n")
			for _, sub := range tc.wantSub {
				if !strings.Contains(joined, sub) {
					t.Errorf("got %q, want substring %q", joined, sub)
				}
			}
		})
	}
}

func TestShapeRefusesNonImperativeTitleFromModelCheck(t *testing.T) {
	parallel(t)
	badIntent := strings.Replace(shpScopedIntentMD, "# Add an is-even check\n", "# Queue says why nothing is built\n", 1)
	badFiles := shpFiles()
	badFiles["files"].([]any)[0] = map[string]any{"path": project.IntentMDPath(shpSlug), "content": badIntent}
	f := newShpFx(t, shpSubmit("c1", badFiles), shpSubmit("c2", shpFiles()), shpAck("c3"))
	f.Prov.route = func(req map[string]any) *shpStep {
		if !slices.Contains(shpToolNames(req), SubmitTitleCheckTool) {
			return nil
		}
		body := shpBody(req)
		verdict := map[string]any{"imperative": true, "why": "starts with an imperative verb"}
		if strings.Contains(body, "Queue says why nothing is built") {
			verdict = map[string]any{"imperative": false, "why": "is a declarative statement, not an imperative command"}
		}
		st := shpAnswer(shpCall("title-check", SubmitTitleCheckTool, verdict))
		return &st
	}
	exit, err := f.shape("Add an is-even check")
	if exit != 0 || err != nil {
		t.Fatalf("shape: exit %d, err %v\nstderr:\n%s", exit, err, f.Stderr)
	}
	reqs := f.Prov.requests()
	if len(reqs) < 2 {
		t.Fatalf("got %d shaper requests, want at least 2 after title refusal", len(reqs))
	}
	feedback := shpOutputs(reqs[1])["c1"]
	for _, want := range []string{"Queue says why nothing is built", "capitalized imperative verb", "50 characters", "trailing period", "\":\"", "backtick"} {
		if !strings.Contains(feedback, want) {
			t.Errorf("feedback missing %q:\n%s", want, feedback)
		}
	}
	if !strings.HasPrefix(f.read(project.IntentMDPath(shpSlug)), "# Add an is-even check\n") {
		t.Fatalf("unexpected final intent title:\n%s", f.read(project.IntentMDPath(shpSlug)))
	}
}

func TestApproveRefusesInvalidTitle(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	badIntent := "# Bad: trailing period.\n\nSlug: " + shpSlug + "\nModel: not applicable — the request is the whole contract\nAcceptance:\n\n## Feasibility\n\n- none\n\n## Request\n\nAdd a helper.\n"
	f.write(project.IntentMDPath(shpSlug), badIntent)
	exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
	e := approveWantError(t, err, "intent", "invalid_title", "", 1)
	if exit != e.Exit {
		t.Fatalf("got exit %d, want %d", exit, e.Exit)
	}
	for _, want := range []string{"period", "\":\"", "capitalized imperative verb", "50 characters", "backtick"} {
		if !strings.Contains(e.Detail, want) {
			t.Errorf("got %q, want substring %q", e.Detail, want)
		}
	}
}

func TestRequestTitleNeverUsesSlugFallback(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name    string
		request string
	}{
		{name: "bare slug", request: "require-imperative-commit-titles\n\n## Problem\n\nMissing.\n"},
		{name: "over 50 chars", request: "Require imperative commit titles for every single customer request in all cases\n\n## Problem\n\nMissing.\n"},
		{name: "colon", request: "Fix: require imperative titles\n\n## Problem\n\nMissing.\n"},
		{name: "backtick", request: "Fix `requestTitle`\n\n## Problem\n\nMissing.\n"},
		{name: "lowercase", request: "require imperative commit titles\n\n## Problem\n\nMissing.\n"},
		{name: "empty", request: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title, ok := requestTitle(tc.request)
			if ok || title != "" {
				t.Fatalf("got (%q, %v), want (\"\", false)", title, ok)
			}
		})
	}
	title, ok := requestTitle("Require imperative commit titles.\n\n## Problem\n\nMissing.\n")
	if !ok || title != "Require imperative commit titles" {
		t.Fatalf("got (%q, %v), want (\"Require imperative commit titles\", true)", title, ok)
	}
}

func TestTitleProblemsReportsAllViolationsInOnePass(t *testing.T) {
	parallel(t)
	got := strings.Join(titleProblems("fix: `x` in the very long commit title exceeding fifty chars."), "\n")
	for _, want := range []string{"capital", "\":\"", "backtick", "period", "exceeds"} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want substring %q", got, want)
		}
	}
}
