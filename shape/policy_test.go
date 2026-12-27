package shape

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type policySnapshot struct {
	Prompt string                      `json:"prompt"`
	Tools  map[string][]map[string]any `json:"tools"`
}

func policyBytes() []byte {
	names := map[string][]string{}
	main := (&shaping{}).mainTools()
	names["default"] = append(append([]string{}, main...), ProposeFilesTool, CheckPackageTool, SubmitTool)
	snap := policySnapshot{Prompt: ShaperInstructions(), Tools: map[string][]map[string]any{}}
	for name, n := range names {
		snap.Tools[name] = ShaperToolDefinitions(n...)
	}
	b, _ := json.MarshalIndent(snap, "", "  ")
	return append(b, '\n')
}

// The golden was derived in K-SHAPE-PROMPT-MOVE from executor v0.0.0-20261102193603-1aea0728c24b
// (its Shaper prompt and definitions, with Shape's existing suffixes); executor no longer holds
// that policy, which shaping owns now, so -update rewrites it from the local policy. Use it only
// after an intended policy change, and review the diff.
func TestShaperPolicyGolden(t *testing.T) {
	path := "testdata/shaper_policy_golden.json"
	if *updateGoldens {
		if err := os.WriteFile(path, policyBytes(), 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(policyBytes(), want) {
		t.Fatal("local Shaper policy differs from executor-derived golden")
	}
}

func TestShaperPolicyRequest(t *testing.T) {
	f := newShpFx(t, shpSubmit("q", map[string]any{"questions": []any{shpQuestion("Q?")}}), shpUI(1))
	if exit, err := f.shape("A small change"); err != nil || exit != 5 {
		t.Fatalf("exit %d: %v", exit, err)
	}
	req := shpShaperRequests(f.Prov.requests())[0]
	if req["instructions"] != ShaperInstructions() {
		t.Fatal("request did not use local instructions")
	}
	if !strings.Contains(req["instructions"].(string), "\n"+goldenFilesBullet+"\n") {
		t.Error("first shaper request misses the golden files bullet")
	}
	got, _ := json.Marshal(req["tools"])
	names := append((&shaping{}).mainTools(), ProposeFilesTool, CheckPackageTool, SubmitTool)
	want, _ := json.Marshal(ShaperToolDefinitions(names...))
	if !bytes.Equal(got, want) {
		t.Fatalf("request tools differ from local policy\ngot %s\nwant %s", got, want)
	}
	if os.Getenv("SHAPER_POLICY_MUTATION_CHILD") == "1" {
		if !strings.Contains(req["instructions"].(string), "LOCAL POLICY MUTATION") {
			t.Fatal("mutation did not reach provider")
		}
		baseline, err := os.ReadFile("testdata/shaper_policy_golden.json")
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(policyBytes(), baseline) {
			t.Fatal("mutation did not cause golden drift")
		}
	}
}

// Compile with a Go overlay, editing only the local embedded policy without touching the pin.
func TestShaperPolicyMutation(t *testing.T) {
	source, err := filepath.Abs("prompts/shaper.md")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	modified := filepath.Join(dir, "shaper.md")
	if err := os.WriteFile(modified, append(b, []byte("\nLOCAL POLICY MUTATION\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	overlay, _ := json.Marshal(map[string]any{"Replace": map[string]string{source: modified}})
	overlayPath := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay", overlayPath, "-run", "^TestShaperPolicyRequest$", "-count=1", ".")
	cmd.Env = append(os.Environ(), "SHAPER_POLICY_MUTATION_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("mutated policy request: %v\n%s", err, out)
	}
}

func TestRenderedDecisionAndControlsGuidance(t *testing.T) {
	text := ShaperInstructions()
	for _, want := range []string{"D<n>", "(decision: D<n>, round <r>)", "(constraint: <c>)", "(evidence: <items joined by \"; \">)", "(assumption: <uncertainty>)", "(revises: <id> because <why>)", "tracked at HEAD", "never cite a file added", ".kogen/intents/<slug>/controls.json", "keyword included", "65536", "300-second", "not Feasibility's observer controls"} {
		if !strings.Contains(text, want) {
			t.Errorf("guidance missing %q", want)
		}
	}
	for _, want := range []string{
		"Before the first submission, write the forms Kogen's checks require:",
		"(assumption: <what the user must confirm>)", "(evidence: <tracked path>)",
		"- <choice the repository settles> (evidence: <tracked path>) (source: request)",
		"- <choice decided without evidence> (assumption: <what the user must confirm>) (source: request)",
		"ran `<command>`", "Evidence items are paths and commands only, never prose.",
		"Markers go before the trailing tag: every Decisions line ends with exactly (source: request) or (source: answer <n>), and nothing follows it.",
		"A repository fact (test location, framework, check command, current or unchanged behavior) is either cited with an evidence marker or left out.",
		"Concrete examples (inputs and their results) belong in acceptance.feature, not in intent.md or Tests lines.",
		"- <rule>: <test> (<layer>)", "with the layer last", "Step sentences are Cucumber Expressions", "is optional text",
		"A step that checks an exit code runs a built program", "not go run",
		"Given steps pass on the unchanged tree; each scenario's failure today comes from a Then step.",
		"<Short prose: the outcome and its boundaries as the request states them, including what the request replaces or removes.>",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("guidance missing %q", want)
		}
	}
	if strings.Contains(text, "including what existing behavior is replaced or removed") {
		t.Error("guidance keeps the old prose line")
	}
	if i, j := strings.Index(text, "Before the first submission, write the forms"), strings.Index(text, "The Intent's files:"); i < 0 || i > j {
		t.Error("the forms paragraph does not come before the Intent's files")
	}
	if !strings.Contains(externalNote, "A command this external session ran is no evidence of a submitted decision; cite the files read and put what the command showed in the decision's uncertainty.") {
		t.Error("external note missing evidence rule")
	}
}

const goldenFilesBullet = "- Golden files. When the requested behavior changes bytes that an existing golden, snapshot or recorded output pins, regenerating those files is part of the change, also when the request's scope list says that every other file is out of scope. Name the files and the command that regenerates them in the Intent's scope and in a Decision, and have Build change nothing else in them. Only a request line that names such a file keeps it unchanged. Do not design around a golden: a value the request adds to a persisted or printed form is added to that form itself, not only on a path that no golden reads. Do not ask the caller about it."

func TestShaperPolicyGoldenFilesGuidance(t *testing.T) {
	text := ShaperInstructions()
	if got := strings.Count(text, goldenFilesBullet); got != 1 {
		t.Fatalf("golden files bullet: got %d copies, want 1", got)
	}
	if !strings.Contains(text, "\n"+goldenFilesBullet+"\n- Retired paths and checks.") {
		t.Error("golden files bullet is not one line directly before the retired paths bullet")
	}
}

func TestShaperPolicyConstantsForFixedValues(t *testing.T) {
	text := ShaperInstructions()
	for _, want := range []string{"only when the request or the current code demonstrates a variability need that must stay supported", "a fixed value is a constant", "no setting, flag or environment variable", "Remove an obsolete form completely"} {
		if !strings.Contains(text, want) {
			t.Errorf("policy missing %q", want)
		}
	}
}

func TestShaperPolicyProofProportionGuidance(t *testing.T) {
	text := ShaperInstructions()
	for _, want := range []string{
		"Size the proof to the change.",
		"fewest scenarios",
		"signal to cut, not to extend",
		"hand-written driver program",
		"## Proof size",
		"Do not copy into intent.md what the request, the repository or the acceptance already hold.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("proof proportion guidance missing %q", want)
		}
	}
}

func TestRenderedAcceptanceStepBudgetGuidance(t *testing.T) {
	text := ShaperInstructions()
	for _, want := range []string{
		"120 s per-step approval limit",
		"Refuse acceptance steps that cannot finish within that limit",
		"readiness on the unchanged tree can fail fast",
		"whole test suite",
		"single test file, package or named test",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("acceptance step guidance missing %q", want)
		}
	}
}

func TestRealEntryPointGuidance(t *testing.T) {
	for name, instructions := range map[string]string{
		"shape":  ShaperInstructions(),
		"refine": refineInstructions(),
		"revise": (&refine{revision: &shapeRevision{}}).instructions(),
	} {
		for _, part := range []string{"never recreate the entry page", "removing the real link or control", "report the missing prerequisite", "wait for the target control", "networkidle", "role and exact approved name", "keyboard focus on that same control", "misrouted control"} {
			if strings.Count(instructions, part) != 1 {
				t.Errorf("%s needs one copy of %q", name, part)
			}
		}
	}
}

func TestShaperOneTimeProofGuidance(t *testing.T) {
	text := ShaperInstructions()
	for _, want := range []string{
		"One-time proofs for removals",
		"never by matching words in the request or scenario names",
		"## One-time proofs",
		"empty `Acceptance:`, no `acceptance.feature`",
		"keeps normal scenarios only for the added or changed behaviour",
		"protected-replacement and retirement path unchanged",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("shaper instructions missing %q", want)
		}
	}
}

func TestSilencingRuleInShapingAndReviseInstructions(t *testing.T) {
	const want = "Never plan or write a comment that silences a check, and never plan a change of a lint configuration that the request does not ask for. If the request cannot be met without one, submit a blocked report with the path and, as its reason, the exact permission line the request would need."
	for name, text := range map[string]string{
		"shape":  ShaperInstructions(),
		"refine": refineInstructions(),
		"revise": (&refine{revision: &shapeRevision{}}).instructions(),
	} {
		if strings.Count(text, want) != 1 {
			t.Errorf("%s instructions: got %d copies of silencing rule, want 1", name, strings.Count(text, want))
		}
	}
}

func TestCommentPermissionRuleInShapingAndReviseInstructions(t *testing.T) {
	const want = "Write no code comments, doc comments or TODOs unless the request asks for them. Only when the request asks to add or update code comments or doc comments (such as `#`, `//`, `///`, `/*`, `@doc` or `@typedoc`), put one standalone line `This change adds comments in <exact repository-relative path>: <reason>.` in `intent.md` for each affected file (copy any such line from the request verbatim); never add one when the request does not ask for comments or docs."
	for name, text := range map[string]string{
		"shape":  ShaperInstructions(),
		"refine": refineInstructions(),
		"revise": (&refine{revision: &shapeRevision{}}).instructions(),
	} {
		if strings.Count(text, want) != 1 {
			t.Errorf("%s instructions: got %d copies of comment permission rule, want 1", name, strings.Count(text, want))
		}
	}
}
