package shape

import (
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestAuditPayloadKeysAbsentAreEmptyAndMalformedRefused(t *testing.T) {
	parallel(t)
	rest, audit, why := auditPayload(decodeReviewJSON(t, `{"findings":[],"environment":[],"properties":[]}`))
	if why != "" || len(audit.invented)+len(audit.guarantees)+len(audit.modes) != 0 || len(rest) != 3 {
		t.Fatalf("absent keys: %q %+v %v", why, audit, rest)
	}
	_, audit, why = auditPayload(decodeReviewJSON(t, `{"findings":[],"environment":[],"invented":[{"scenario":"s","literal":"/a","why":"w"}],"guarantees":[{"property":"p","request":"r","needs_interrupted":true}],"failure_modes":[{"property":"p","direction":"interrupted","wrong_implementation":"w","scenario":"s","assertion":"a"}]}`))
	if why != "" || len(audit.invented) != 1 || len(audit.guarantees) != 1 || len(audit.modes) != 1 {
		t.Fatalf("complete: %q %+v", why, audit)
	}
	for _, bad := range []string{
		`{"invented":[{"scenario":"s","literal":"/a"}]}`,
		`{"invented":"x"}`,
		`{"guarantees":[{"property":"p","request":"r"}]}`,
		`{"failure_modes":[{"property":"p","direction":"sideways","wrong_implementation":"w","scenario":"s","assertion":"a"}]}`,
	} {
		if _, _, why := auditPayload(decodeReviewJSON(t, bad)); why == "" {
			t.Errorf("%s: accepted", bad)
		}
	}
}

func TestAuditFailureLinesCountOnlyFailingScenariosWithThenAssertions(t *testing.T) {
	parallel(t)
	feature := "Feature: f\n  Scenario: Red\n    Given a thing\n    Then it is once\n    And it is not twice\n  Scenario: Green\n    When it runs\n    Then it is once\n"
	scenarios, err := project.ParseGherkin(feature)
	if err != nil {
		t.Fatal(err)
	}
	ev := contractEvidence{request: "Deliver it exactly once.", failures: map[string][]string{"Red": {"boom"}}}
	g := []auditGuarantee{{"once", "deliver it exactly once", false}}
	mode := func(direction, scenario, assertion string) auditFailureMode {
		return auditFailureMode{"Once", direction, "wrong", scenario, assertion}
	}
	sh := &shaping{}
	lines, fixes := sh.auditFailureLines(ev, scenarios, auditReport{guarantees: g, modes: []auditFailureMode{
		mode(directionTooMuch, "Red", "it is not twice"), mode(directionTooLittle, "Green", "it is once"),
	}}, "")
	if len(lines) != 1 || len(fixes) != 1 || !strings.Contains(lines[0], "direction: too_little") || !strings.Contains(lines[0], "Green") || !strings.Contains(lines[0], "unchanged tree") {
		t.Fatalf("lines %q", lines)
	}
	lines, _ = sh.auditFailureLines(ev, scenarios, auditReport{guarantees: g, modes: []auditFailureMode{
		mode(directionTooMuch, "Red", "it is not twice"), mode(directionTooLittle, "Red", "Given a thing"),
	}}, "")
	if len(lines) != 1 || !strings.Contains(lines[0], "not the text of a Then step") {
		t.Fatalf("given step counted: %q", lines)
	}
	lines, _ = sh.auditFailureLines(ev, scenarios, auditReport{guarantees: g, modes: []auditFailureMode{
		mode(directionTooMuch, "Red", "it is once"), mode(directionTooLittle, "Red", "it is not twice"),
	}}, "")
	if len(lines) != 0 {
		t.Fatalf("complete modes refused: %q", lines)
	}
	lines, _ = sh.auditFailureLines(ev, scenarios, auditReport{guarantees: []auditGuarantee{{"once", "deliver it twice", false}}}, "")
	if len(lines) != 0 {
		t.Fatalf("a guarantee the request does not contain counted: %q", lines)
	}
}

func TestAuditFailureLinesStepKeywords(t *testing.T) {
	parallel(t)
	feature := strings.Join([]string{
		"Feature: Endpoint",
		"  Scenario: Start once",
		"    Given x: the service starts",
		"    Then x: the endpoint is started exactly 1 time",
		"    And x: no duplicate job runs",
		"    But x: no retry is scheduled",
		"    * x: the counter stays at 1",
		"",
	}, "\n")
	scenarios, err := project.ParseGherkin(feature)
	if err != nil {
		t.Fatal(err)
	}
	ev := contractEvidence{
		request:  "The endpoint is started exactly 1 time.",
		failures: map[string][]string{"Start once": {"boom"}},
	}
	g := []auditGuarantee{{"start once", "started exactly 1 time", false}}
	sh := &shaping{}
	cases := []struct {
		name      string
		assertion string
		wantRefus bool
	}{
		{"then keyword full step", "Then x: the endpoint is started exactly 1 time", false},
		{"then keyword normalized whitespace", "Then   x: the endpoint\tis started exactly 1 time", false},
		{"then keyword substring", "Then x: the endpoint is started", false},
		{"plain text without keyword", "x: the endpoint is started exactly 1 time", false},
		{"and keyword on and step", "And x: no duplicate job runs", false},
		{"but keyword on but step", "But x: no retry is scheduled", false},
		{"star keyword on star step", "* x: the counter stays at 1", false},
		{"wrong keyword then on and step", "Then x: no duplicate job runs", true},
		{"wrong keyword and on then step", "And x: the endpoint is started exactly 1 time", true},
		{"given step with keyword", "Given x: the service starts", true},
		{"keyword only", "Then   ", true},
		{"unmatched text with then keyword", "Then x: never happens", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lines, _ := sh.auditFailureLines(ev, scenarios, auditReport{
				guarantees: g,
				modes: []auditFailureMode{
					{"start once", directionTooMuch, "starts twice", "Start once", tc.assertion},
					{"start once", directionTooLittle, "never starts", "Start once", "x: the endpoint is started exactly 1 time"},
				},
			}, "")
			if tc.wantRefus {
				if len(lines) != 1 || !strings.Contains(lines[0], "its assertion is not the text of a Then step of the scenario") {
					t.Fatalf("got lines %q, want 1 refusal mentioning 'its assertion is not the text of a Then step of the scenario'", lines)
				}
				return
			}
			if len(lines) != 0 {
				t.Fatalf("got lines %q, want 0", lines)
			}
		})
	}
}

func TestAuditInventedFixChoosesRemedyByLiteralKind(t *testing.T) {
	parallel(t)
	defaultFix := func(l string) string {
		return `- fix for invented literal "` + l + `": find it at run time (for example find the form or link by its visible text), assert only what the request states, or move it to a Decision and stop asserting it`
	}
	for _, l := range []string{"test/acceptance/external-stall-outcome.test.cjs", "a/b.js"} {
		fix := auditInventedFix(l)
		for _, want := range []string{`"` + l + `"`, "list the directory at run time", "do not assert the file name"} {
			if !strings.Contains(fix, want) {
				t.Errorf("path literal %q: fix %q lacks %q", l, fix, want)
			}
		}
		if strings.Contains(fix, "visible text") {
			t.Errorf("path literal %q: fix %q names visible text", l, fix)
		}
	}
	for _, l := range []string{"alias Studio.Loop.Fairness", "hard_quota", "Studio.Loop"} {
		fix := auditInventedFix(l)
		for _, want := range []string{`"` + l + `"`, "Decision of intent.md", "Shaper choice", "approval card", "assert only the behaviour"} {
			if !strings.Contains(fix, want) {
				t.Errorf("code name %q: fix %q lacks %q", l, fix, want)
			}
		}
		for _, bad := range []string{"visible text", "list the directory"} {
			if strings.Contains(fix, bad) {
				t.Errorf("code name %q: fix %q contains %q", l, fix, bad)
			}
		}
	}
	for _, l := range []string{
		"The table has one column each for Shape, Build and Review",
		"a path with/space.txt",
		"dir/file",
		"dir/",
		"Save changes",
		"",
	} {
		if got := auditInventedFix(l); got != defaultFix(l) {
			t.Errorf("literal %q: fix %q, want the default sentence", l, got)
		}
	}
}
