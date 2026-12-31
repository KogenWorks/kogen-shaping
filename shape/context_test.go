package shape

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestRevisionFollowsTheCheckoutWithoutTouchingTheRealIndex(t *testing.T) {
	if !isolatedTmp(t) {
		return
	}
	f, _ := newGuardedShaping(t)
	index, _ := os.ReadFile(filepath.Join(f.Root, ".git/index"))
	a, err := CurrentRevision(f.Repo)
	if err != nil {
		t.Fatal(err)
	}
	shpEq(t, "head", a.Head, f.head())
	f.write(".kogen/local/anything.txt", "ignored")
	same, _ := CurrentRevision(f.Repo)
	shpEq(t, ".kogen/local is not part of the revision", same, a)
	f.write("new.txt", "drift")
	b, _ := CurrentRevision(f.Repo)
	if b.Tree == a.Tree || b.Head != a.Head {
		t.Fatalf("a non-ignored untracked file changes the tree only: %+v %+v", a, b)
	}
	after, _ := os.ReadFile(filepath.Join(f.Root, ".git/index"))
	if string(after) != string(index) {
		t.Fatal("the real index is not touched")
	}
	entries, _ := os.ReadDir(f.Tmp)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "kogen-context-index") || strings.HasPrefix(e.Name(), "kogen-index") {
			t.Fatalf("left behind: %s", e.Name())
		}
	}
}

func TestContextBlocksCarryTheContractsAndEarlierRounds(t *testing.T) {
	parallel(t)
	f, sh := newGuardedShaping(t)
	st := &state{Request: "Add calc.is_even(n).", Rounds: []map[string]any{{
		"questions": []any{
			map[string]any{"question": "First?", "options": []any{map[string]any{"label": "yes", "recommended": true}, map[string]any{"label": "no"}}},
			map[string]any{"question": "Free?"},
		},
		"answers": map[string]any{"1": "a", "2": "my words"},
	}}}
	protected, _ := project.Protected(f.Root, sh.cfg)
	blocks, err := contextBlocks(promptInput{root: f.Root, slug: shpSlug, cfg: sh.cfg, state: st, protected: protected, selected: "Context index: {}\n"})
	if err != nil {
		t.Fatal(err)
	}
	shpEq(t, "two blocks", len(blocks), 2)
	stable := blocks[0].(map[string]any)["text"].(string)
	shpEq(t, "dynamic block", blocks[1].(map[string]any)["text"], any("Context index: {}\n"))
	for _, want := range []string{
		"# Request\n\nAdd calc.is_even(n).\n\n# Your earlier questions and the caller's answers (cite them as `(source: answer <n>)` using the numbers of the latest round)\n\nRound 1:\n1. First?\n   a) yes\n   b) no\n   answer: 1: a\n2. Free?\n   answer: 2: my words\n\n# The Intent to write\n\nSlug: is-even\nWrite `.kogen/intents/is-even/intent.md`, `.kogen/intents/is-even/acceptance.feature`, and step files under `features/steps/`. Update `spec/quint/*.qnt` and `spec/features/*.feature` in place.\n\nNew step files must be named `is-even__<suffix>.js` (nonempty suffix) directly under the steps directory. Prefix every step sentence and definition with `is-even: `; do not use other Intents' step files or bindings.\n\nAcceptance helpers in other languages belong under `features/steps/is-even__<suffix>/`, for example `features/steps/is-even__driver/main.go` or `features/steps/is-even__driver/check.exs`. List each helper under Acceptance and submit its contents with the step files. Files under the Intent directory may hold data, but cannot be listed as Acceptance step artifacts.\n\n# Project instructions (README.md)\n\n# Calc\n\nA tiny calculator.\n\n\n# Testing rules (docs/testing-rules.md)\n\n",
		"# Configured commands (.kogen/project.yaml)\n\nsetup: []\nfix: []\nchecks: unit: true\nacceptance: sh accept.sh\n  (it runs with KOGEN_ACCEPTANCE_FEATURES set to the Intent's feature path and KOGEN_ACCEPTANCE_REPORT to the report path)\n\n# Protection contract\n\nconfigured protect patterns: [\"guard.txt\"]\npaths currently matched by those patterns: [\"guard.txt\"]\nautomatic baseline: every file in `.kogen/intents/is-even/`, every path listed under the Intent's `Acceptance:` (including step files), ",
		"automatic paths currently present or listed: ",
		"Approval freezes this baseline.",
		"Full contract inclusions: exact request, Q&A, README, testing rules and protection/automatic baseline are authoritative and are not clipped.\n",
	} {
		shpContains(t, "contract block", stable, want)
	}

	_, automatic, found := strings.Cut(stable, "automatic paths currently present or listed: ")
	if !found {
		t.Fatal("automatic paths line missing")
	}
	line, _, _ := strings.Cut(automatic, "\n")
	shpContains(t, "automatic project config", line, `".kogen/project.yaml"`)

	// Without rounds there is no Q&A section; without a steps folder the shaper is told so.
	st.Rounds = nil
	cfg := *sh.cfg
	cfg.Acceptance = &project.Acceptance{Run: "x"}
	blocks, _ = contextBlocks(promptInput{root: f.Root, slug: shpSlug, cfg: &cfg, state: st, selected: "x"})
	stable = blocks[0].(map[string]any)["text"].(string)
	shpContains(t, "no rounds", stable, "# Request\n\nAdd calc.is_even(n).\n\n\n# The Intent to write\n")
	shpContains(t, "unset steps folder", stable, "and step files under `(commands.acceptance.steps_dir is unset: you cannot add step files)/`.")

	if err := os.Remove(filepath.Join(f.Root, "README.md")); err != nil {
		t.Fatal(err)
	}
	var entries []inputEntry
	head := f.head()
	blocks, err = contextBlocks(promptInput{root: f.Root, slug: shpSlug, cfg: &cfg, state: st, head: head, inputs: &entries})
	if err != nil {
		t.Fatal(err)
	}
	shpContains(t, "missing README still displays a placeholder", blocks[0].(map[string]any)["text"].(string), "# Project instructions (README.md)\n\n(no README.md)")
	want := inputEntry{Kind: "document", ID: ContentHash([]byte("repo:README.md")), Revision: &head, Disposition: "skipped", Reason: "not_available"}
	if len(entries) != 2 || !reflect.DeepEqual(entries[0], want) {
		t.Fatalf("document entries: %+v, want first %+v", entries, want)
	}
}

func TestInspectStringsMatchesElixir(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		in   []string
		want string
	}{
		{nil, "[]"},
		{[]string{"npm ci", "make test"}, `["npm ci", "make test"]`},
		{[]string{`a "q" #{x}`, "é\n\t\\"}, `["a \"q\" \#{x}", "é\n\t\\"]`},
	} {
		shpEq(t, "inspect", InspectStrings(tc.in), tc.want)
	}
	long := make([]string, 60)
	for i := range long {
		long[i] = fmt.Sprintf("tests/some/dir/file_%d.py", i+1)
	}
	got := InspectStrings(long)
	if strings.Contains(got, "\n") || strings.Contains(got, "...") || !strings.HasSuffix(got, `"tests/some/dir/file_60.py"]`) {
		t.Fatalf("long lists stay on one line, whole: %q", got[:80])
	}
}

func TestSubmittedPathsMustBeNormal(t *testing.T) {
	parallel(t)
	for p, want := range map[string]bool{
		"a.js": true, "dir/a.js": true, "a/b/c": true, "": false, "/a": false, "./a": false, "a/./b": false, "a//b": false,
		"a/../b": false, "../a": false, "a/": false, "~": false, "~/a": false, "..": false, "a/..": false, ".hidden": true,
	} {
		if normalPath(p) != want {
			t.Errorf("normalPath(%q) = %v, want %v", p, !want, want)
		}
	}
}

func TestFormatWallPrintsAtLeastOneDecimal(t *testing.T) {
	parallel(t)
	for in, want := range map[float64]string{0: "0.0", 0.1: "0.1", 3: "3.0", 12.5: "12.5", 300: "300.0"} {
		shpEq(t, "wall", formatWall(in), want)
	}
}

func TestShapeCommonHelpers(t *testing.T) {
	parallel(t)
	shpEq(t, "shell quote", ShellQuote("it's"), `'it'\''s'`)
	shpEq(t, "hash", ContentHash([]byte("")), "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")
	shpEq(t, "no readme", ReadmeText(t.TempDir()), "(no README.md)")
	cfg, err := project.ParseConfig("version: 1\n", "x")
	if err != nil {
		t.Fatal(err)
	}
	roles := ShapeRoles(cfg)
	shpEq(t, "roles", len(roles), 1)
	shpEq(t, "shape role", roles[0].Model, "gpt-6.1-sol")
	shpEq(t, "exit of an unknown error", ExitCode(os.ErrNotExist), 70)
	shpEq(t, "exit of an error", ExitCode(project.RequireIntentDir(t.TempDir(), "x")), 2)
}

func TestExitCodeOfWrappedKogenError(t *testing.T) {
	parallel(t)
	inner := &sys.Error{Class: "provider", Reason: "refused", Detail: "refused", Exit: 4}
	wrapped := fmt.Errorf("outer: %w", fmt.Errorf("middle: %w", inner))
	shpEq(t, "exit of a wrapped Kogen error", ExitCode(wrapped), 4)
}

func TestExitCodeOfWrappedInterruption(t *testing.T) {
	parallel(t)
	for signal, code := range map[string]int{"SIGINT": 130, "SIGTERM": 143} {
		wrapped := fmt.Errorf("outer: %w", fmt.Errorf("middle: %w", &sys.Interrupted{Signal: signal}))
		shpEq(t, "exit of a wrapped "+signal, ExitCode(wrapped), code)
	}
}

func TestExitCodeOfWrappedUnrelatedError(t *testing.T) {
	parallel(t)
	wrapped := fmt.Errorf("outer: %w", fmt.Errorf("middle: %w", os.ErrNotExist))
	shpEq(t, "exit of a wrapped unrelated error", ExitCode(wrapped), 70)
}

// Ports test/kogen/shape_context_test.exs "navigation has fixed shape across empty, small and
// large candidate trees".
func TestNavigationHasFixedShapeAcrossEmptySmallAndLargeCandidateTrees(t *testing.T) {
	parallel(t)
	f, _ := newGuardedShaping(t)
	head := f.head()
	var sizes []int
	var trees []string
	for _, count := range []int{0, 1, 1800} {
		for n := 1; n <= count; n++ {
			f.write(fmt.Sprintf("deep/source/file-%d.ex", n), fmt.Sprintf("def declaration_%d, do: :ok\n", n))
		}
		text, descriptor, err := Navigation(f.Repo)
		if err != nil {
			t.Fatal(err)
		}
		if len(descriptor) != 3 {
			t.Fatalf("descriptor keys %v", descriptor)
		}
		revision, _ := descriptor["revision"].(map[string]any)
		current, err := CurrentRevision(f.Repo)
		if err != nil {
			t.Fatal(err)
		}
		if len(revision) != 2 || descriptor["root"] != f.Root || !reflect.DeepEqual(revision, current.Map()) || revision["head"] != head ||
			descriptor["retrieval"] != "read_file exact bytes and line ranges; list_files directories; search_text exact signatures" {
			t.Fatalf("descriptor %v", descriptor)
		}
		encoded, _ := project.EncodeJSON(descriptor)
		if text != "Context navigation: "+string(encoded)+"\n" || len(strings.Split(text, "\n")) != 2 || len(text) >= 1024 {
			t.Fatalf("text %q", text)
		}
		again, _, _ := Navigation(f.Repo)
		if again != text {
			t.Fatal("navigation is not deterministic")
		}
		sizes = append(sizes, len(encoded))
		trees = append(trees, revision["tree"].(string))
	}
	if sizes[0] != sizes[1] || sizes[1] != sizes[2] || trees[0] == trees[1] || trees[1] == trees[2] || trees[0] == trees[2] {
		t.Fatalf("sizes %v trees %v", sizes, trees)
	}
	_, before, _ := Navigation(f.Repo)
	f.write(".kogen/local/private", "not navigation")
	if _, got, _ := Navigation(f.Repo); !reflect.DeepEqual(got, before) {
		t.Fatalf("private local files changed the navigation: %v", got)
	}
	f.write("deep/source/file-1.ex", "changed candidate")
	_, changed, _ := Navigation(f.Repo)
	if changed["revision"].(map[string]any)["tree"] == before["revision"].(map[string]any)["tree"] || changed["revision"].(map[string]any)["head"] != head {
		t.Fatalf("a changed candidate keeps its tree: %v", changed)
	}
}

// shellArguments evaluates quoted as the arguments of a /bin/sh command and returns the arguments
// the shell read. The environment holds MARKER, the path that a command substitution would create.
func shellArguments(t *testing.T, quoted, marker string) []string {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", "set -- "+quoted+"; for a in \"$@\"; do printf '%s\\0' \"$a\"; done")
	cmd.Env = append(os.Environ(), "MARKER="+marker)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("/bin/sh rejected %q: %v\n%s", quoted, err, out)
	}
	if len(out) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
}

func TestShellQuoteGivesOneEqualArgument(t *testing.T) {
	parallel(t)
	for _, value := range []string{"", " ", "two words", "  leading and trailing  ", "a\tb", "it's", "'", "''", "'quoted'", "a'b'c d", `\'`} {
		got := shellArguments(t, ShellQuote(value), "")
		if len(got) != 1 || got[0] != value {
			t.Fatalf("ShellQuote(%q) = %q reads as %q, want exactly one argument equal to the value", value, ShellQuote(value), got)
		}
	}
}

func TestShellQuoteKeepsShellSyntaxLiteral(t *testing.T) {
	parallel(t)
	marker := filepath.Join(t.TempDir(), "executed")
	for _, value := range []string{
		"$(touch $MARKER)",
		"`touch $MARKER`",
		"x; touch $MARKER",
		"x && touch $MARKER",
		"x | touch $MARKER",
		"x > $MARKER",
		"$MARKER",
		`"$(touch $MARKER)"`,
		`\$(touch $MARKER)`,
		"*",
		"~",
		"#comment",
		"a & b",
		"it's $(touch $MARKER)",
	} {
		got := shellArguments(t, ShellQuote(value), marker)
		if len(got) != 1 || got[0] != value {
			t.Fatalf("ShellQuote(%q) = %q reads as %q, want exactly one argument equal to the value", value, ShellQuote(value), got)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("ShellQuote(%q) = %q executed a command: %s exists", value, ShellQuote(value), marker)
		}
	}
}

func TestShellQuoteKeepsLineBreaksInOneArgument(t *testing.T) {
	parallel(t)
	for _, value := range []string{"\n", "a\nb", "a\n\nb\n", "line one\r\nline two", "it's\nnot $(touch $MARKER)\n"} {
		got := shellArguments(t, ShellQuote(value), filepath.Join(t.TempDir(), "executed"))
		if len(got) != 1 || got[0] != value {
			t.Fatalf("ShellQuote(%q) = %q reads as %q, want exactly one argument equal to the value", value, ShellQuote(value), got)
		}
	}
}
