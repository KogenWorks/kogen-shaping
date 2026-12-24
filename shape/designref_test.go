package shape

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/agent"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

func TestDesignReferenceProblems(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, citedDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	sum := func(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
	if err := os.WriteFile(filepath.Join(dir, "a.png"), []byte("A"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.png"), []byte("B"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	entry := func(f, h, g, c string) string {
		return `{"file":"` + f + `","sha256":"` + h + `","governs":"` + g + `","capture":"` + c + `"}`
	}
	block := func(entries ...string) string {
		return "x\n```kogen-design-reference\n[" + strings.Join(entries, ",") + "]\n```\n"
	}
	good := block(entry("a.png", sum("A"), "Layout.", "a.png"), entry("b.png", sum("B"), "Layout.", "b.png"))
	accepted := func(value string) string {
		a := strings.TrimSuffix(entry("a.png", sum("A"), "g", "a.png"), "}") + `,"accepted_differences":` + value + "}"
		return block(a, entry("b.png", sum("B"), "g", "b.png"))
	}
	malformed := []string{"- a.png: accepted_differences"}
	notUnreadable := []string{"not a valid JSON array", "b.png"}
	tests := []struct {
		name, text string
		want       []string
		notWant    []string
	}{
		{"valid", good, nil, nil},
		{"arbitrary governs", block(entry("a.png", sum("A"), "xyzzy 123 arbitrary wording", "a.png"), entry("b.png", sum("B"), "whatever!", "b.png")), nil, nil},
		{"missing block", "x\n", []string{"KOGEN_CAPTURE_DIR", "acceptance", "Review", "PNG", "a.png", "b.png"}, nil},
		{"unclosed block", "x\n```kogen-design-reference\n[" + entry("a.png", sum("A"), "g", "a.png") + "]\n", []string{"not closed", "a.png", "b.png"}, nil},
		{"fenced example ignored", "```markdown\n" + good + "```\n", []string{"a.png", "b.png"}, nil},
		{"trailing json", strings.Replace(good, "]\n```", "]{}\n```", 1), []string{"only one JSON array"}, nil},
		{"missing entry", block(entry("a.png", sum("A"), "g", "a.png")), []string{"b.png"}, []string{"a.png:"}},
		{"wrong hash", block(entry("a.png", "0", "g", "a.png"), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png"}, []string{"b.png"}},
		{"uppercase hash", block(entry("a.png", strings.ToUpper(sum("A")), "g", "a.png"), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png"}, []string{"b.png"}},
		{"blank governs", block(entry("a.png", sum("A"), " ", "a.png"), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png: governs"}, []string{"b.png"}},
		{"capture path", block(entry("a.png", sum("A"), "g", "d/a.png"), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png: capture"}, []string{"b.png"}},
		{"capture backslash", block(entry("a.png", sum("A"), "g", `d\\a.png`), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png: capture"}, []string{"b.png"}},
		{"capture dotdot", block(entry("a.png", sum("A"), "g", ".."), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png: capture"}, []string{"b.png"}},
		{"capture blank", block(entry("a.png", sum("A"), "g", "  "), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png: capture"}, []string{"b.png"}},
		{"duplicate", block(entry("a.png", sum("A"), "g", "a.png"), entry("a.png", sum("A"), "g", "a.png"), entry("b.png", sum("B"), "g", "b.png")), []string{"a.png: more than one"}, []string{"b.png"}},
		{"two blocks", good + good, []string{"2 kogen-design-reference"}, nil},
		{"accepted difference", accepted(`[{"difference":"Shows a button.","request":"Add a button"}]`), nil, nil},
		{"blank difference", accepted(`[{"difference":" ","request":"Add a button"}]`), malformed, notUnreadable},
		{"blank request", accepted(`[{"difference":"Shows a button.","request":" "}]`), malformed, notUnreadable},
		{"missing request", accepted(`[{"difference":"Shows a button."}]`), malformed, notUnreadable},
		{"third field", accepted(`[{"difference":"Shows a button.","request":"Add a button","why":"x"}]`), malformed, notUnreadable},
		{"item not an object", accepted(`["Shows a button."]`), malformed, notUnreadable},
		{"differences not an array", accepted(`{}`), malformed, notUnreadable},
		{"differences null", accepted(`null`), malformed, notUnreadable},
		{"rule line", "x\n", []string{`. Open the picture and the current screen's code before you write the entry. In shows list every visible part of the picture inside governs: each element, icon, colour, text style, place and divider, with now (same, different or missing on the current screen) and the words of this Intent that require it. In removes list everything the current screen shows inside governs that the picture does not show, with the words of this Intent that remove it. Something the request asks to keep although the picture does not show it is an accepted difference, not a removal. A sentence such as "unchanged" or "as today" about something visible is right only when now is same` + ". Each object in removes also has identifiers: the names of the removed part in the code, or its exact visible text. An earlier scenario that requires a removed part must be changed or retired by this package\n- a.png"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := designReferenceProblems(root, tc.text)
			if err != nil {
				t.Fatal(err)
			}
			all := strings.Join(got, "\n")
			if (len(tc.want) == 0) != (len(got) == 0) {
				t.Fatalf("got %q, want problems %v", all, tc.want)
			}
			for _, w := range tc.want {
				if !strings.Contains(all, w) {
					t.Errorf("got %q, want it to contain %q", all, w)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(all, w) {
					t.Errorf("got %q, want it not to contain %q", all, w)
				}
			}
		})
	}
	t.Run("exact refusal lines without the block", func(t *testing.T) {
		got, err := judgeDesignReferences(root, "x\n", literalSources("Build it.", nil))
		if err != nil {
			t.Fatal(err)
		}
		want := []string{
			`design references: intent.md must carry one ` + "`" + `` + "`" + `` + "`" + `kogen-design-reference fenced block holding a JSON array with one object per image file in .kogen/local/knowledge/cited/, each with file, sha256 (lowercase hex SHA-256 of the file bytes), governs (a non-blank sentence) and capture (the name of a PNG file, no path, that an acceptance scenario of this Intent leaves in the directory named by the environment variable KOGEN_CAPTURE_DIR during the acceptance run; Review compares that file with the picture). governs names the whole screen unless the request limits the picture to a part of it. The picture decides everything visible in that part, and the built screen adds nothing to it. When the request asks for something that the picture does not show or shows differently, add the optional field accepted_differences to the entry: an array of objects with difference (one sentence: what the built screen shows and what the picture shows) and request (the words of the request that ask for it, copied exactly). Never add a difference the request does not ask for. Review refuses every difference that is not listed. Open the picture and the current screen's code before you write the entry. In shows list every visible part of the picture inside governs: each element, icon, colour, text style, place and divider, with now (same, different or missing on the current screen) and the words of this Intent that require it. In removes list everything the current screen shows inside governs that the picture does not show, with the words of this Intent that remove it. Something the request asks to keep although the picture does not show it is an accepted difference, not a removal. A sentence such as "unchanged" or "as today" about something visible is right only when now is same. Each object in removes also has identifiers: the names of the removed part in the code, or its exact visible text. An earlier scenario that requires a removed part must be changed or retired by this package`,
			"- a.png: no entry (the block is missing)",
			"- b.png: no entry (the block is missing)",
			"- intent.md must state outside the kogen-design-reference block: An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
	t.Run("no cited folder", func(t *testing.T) {
		got, err := designReferenceProblems(t.TempDir(), "x\n")
		if err != nil || got != nil {
			t.Fatalf("got %v, %v, want nil, nil", got, err)
		}
	})
	t.Run("empty cited folder", func(t *testing.T) {
		empty := t.TempDir()
		if err := os.MkdirAll(filepath.Join(empty, citedDir), 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := designReferenceProblems(empty, "x\n")
		if err != nil || got != nil {
			t.Fatalf("got %v, %v, want nil, nil", got, err)
		}
	})
	t.Run("cited folder with no images", func(t *testing.T) {
		noImg := t.TempDir()
		d := filepath.Join(noImg, citedDir)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "notes.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := designReferenceProblems(noImg, "x\n")
		if err != nil || got != nil {
			t.Fatalf("got %v, %v, want nil, nil", got, err)
		}
	})
}

func TestCheckPackageJudgesAcceptedDifferenceRequests(t *testing.T) {
	f := newShpFx(t)
	f.write(citedDir+"/a.png", "A")
	sum := sha256.Sum256([]byte("A"))
	intent := func(request string) string {
		return strings.Replace(shpScopedIntentMD, "\n## Decisions\n", "\n```kogen-design-reference\n"+
			`[{"file":"a.png","sha256":"`+hex.EncodeToString(sum[:])+`","governs":"g","capture":"a.png",`+
			`"accepted_differences":[{"difference":"Shows a button.","request":"`+request+`"}]}]`+
			"\n```\n\n## Decisions\n", 1)
	}
	rounds := []map[string]any{{
		"questions": []any{map[string]any{"question": "Q1"}},
		"answers":   map[string]any{"1": "Show a status pill"},
	}}
	tests := []struct {
		name, request string
		refused       bool
	}{
		{"words of the request", "Keep the Search button", false},
		{"line break for a space", `Keep the\nSearch button`, false},
		{"words of an answer", "Show a status pill", false},
		{"words nobody said", "Make the button green", true},
	}
	// The package check judges the block also when the Intent has another fault.
	for _, slug := range []string{shpSlug, "wrong"} {
		for _, tc := range tests {
			t.Run(slug+"/"+tc.name, func(t *testing.T) {
				sh := &shaping{root: f.Root, slug: shpSlug, repo: f.Repo, cfg: &project.Config{},
					request: "Build it. Keep the Search\nbutton.", rounds: rounds, proposed: map[string]string{
						pfIntentPath:  strings.Replace(intent(tc.request), "Slug: "+shpSlug, "Slug: "+slug, 1),
						pfFeaturePath: shpFeature,
						pfStepsPath:   shpSteps,
					}}
				l, err := sh.lintPackageWith(map[string]any{}, false)
				if err != nil {
					t.Fatal(err)
				}
				got := l.text()
				if strings.Contains(got, "- a.png: accepted_differences") != tc.refused {
					t.Fatalf("got %q, want refused = %v", got, tc.refused)
				}
				if strings.Contains(got, "[intent]") != (slug != shpSlug) {
					t.Fatalf("got %q, want [intent] list only for the wrong slug", got)
				}
			})
		}
	}
}

func TestDesignReferenceCardAndHash(t *testing.T) {
	sum := func(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
	block := "```kogen-design-reference\n" +
		`[{"file":"a.png","sha256":"` + sum("A") + `","governs":"First.","capture":"a.png"},` +
		`{"file":"b.png","sha256":"` + sum("B") + `","governs":"Second.","capture":"b.png"}]` +
		"\n```\n"
	cardFor := func(text string) string {
		s := sys.NewWith(nil, "")
		var out strings.Builder
		s.Stdout = &out
		approveCard(s, "demo", strings.Repeat("a", 64), "Me", &verify.Ready{
			Intent: &project.Intent{Title: "Demo", Text: text},
		}, false, []string{".kogen/intents/demo/intent.md"}, nil, nil, nil)
		return out.String()
	}
	t.Run("card lists files", func(t *testing.T) {
		got := cardFor("# Demo\n\n" + block)
		for _, want := range []string{"Design references\n  - a.png\n  - b.png\n"} {
			if !strings.Contains(got, want) {
				t.Fatalf("got %q, want it to contain %q", got, want)
			}
		}
	})
	t.Run("card names accepted differences and removals below their file", func(t *testing.T) {
		text := strings.Replace(block, `"capture":"a.png"}`, `"capture":"a.png","accepted_differences":[`+
			`{"difference":"Shows a button.","request":"r"},{"difference":"Shows a pill.","request":"r"}],`+
			`"removes":[{"part":"Search button","words":"w","identifiers":["a"]},{"part":"Old badge","words":"w","identifiers":["b"]}]}`, 1)
		got := cardFor("# Demo\n\n" + text)
		want := "Design references\n  - a.png\n      accepted difference: Shows a button.\n      accepted difference: Shows a pill.\n      removed from the screen: Search button\n      removed from the screen: Old badge\n  - b.png\n"
		if !strings.Contains(got, want) {
			t.Fatalf("got %q, want it to contain %q", got, want)
		}
	})
	t.Run("card omits heading without valid single block", func(t *testing.T) {
		for _, tc := range []struct{ name, text string }{
			{"absent", "# Demo\n"},
			{"two blocks", "# Demo\n" + block + block},
			{"unclosed", "# Demo\n```kogen-design-reference\n[]\n"},
			{"blank file", "# Demo\n```kogen-design-reference\n" + `[{"file":" ","sha256":"` + sum("A") + `","governs":"g","capture":"a.png"}]` + "\n```\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := cardFor(tc.text)
				if strings.Contains(got, "Design references") {
					t.Fatalf("got %q, want no Design references heading", got)
				}
			})
		}
	})
	t.Run("hash covers block", func(t *testing.T) {
		root := t.TempDir()
		rel := project.IntentMDPath("demo")
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("# Demo\n\n"+block), 0o644); err != nil {
			t.Fatal(err)
		}
		h1 := project.Hash(root, []string{rel})
		changed := strings.Replace(block, "First.", "Changed.", 1)
		if err := os.WriteFile(full, []byte("# Demo\n\n"+changed), 0o644); err != nil {
			t.Fatal(err)
		}
		h2 := project.Hash(root, []string{rel})
		if h1 == h2 {
			t.Fatalf("got equal hashes %s, want hash to change with kogen-design-reference block", h1)
		}
	})
}

func TestCheckPackageReportsDesignReferencesWithoutBlockingPreflight(t *testing.T) {
	f := newShpFx(t)
	d := filepath.Join(f.Root, citedDir)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "a.png"), []byte("A"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Write a valid Intent package on disk without a design-reference block.
	for rel, content := range map[string]string{
		pfIntentPath:  shpScopedIntentMD,
		pfFeaturePath: shpFeature,
		pfStepsPath:   shpSteps,
	} {
		full := filepath.Join(f.Root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// checkIntentPackage (used by shape.Preflight) must not fail due to cited images.
	if _, _, _, err := checkIntentPackage(f.Root, shpSlug, nil); err != nil {
		t.Fatalf("got checkIntentPackage error %v, want nil", err)
	}
	sh := &shaping{root: f.Root, slug: shpSlug, repo: f.Repo, cfg: &project.Config{}, proposed: map[string]string{
		pfIntentPath:  shpScopedIntentMD,
		pfFeaturePath: shpFeature,
		pfStepsPath:   shpSteps,
	}}
	// Valid package missing design-reference block fails design_references gate.
	l, err := sh.lintPackageWith(map[string]any{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(l.text(), "[design_references]") || !strings.Contains(l.text(), "a.png") || !strings.Contains(l.text(), "KOGEN_CAPTURE_DIR") {
		t.Fatalf("got %q, want [design_references] naming a.png and KOGEN_CAPTURE_DIR", l.text())
	}
	// Package with another intent error still reports design_references in the same pass.
	sh.proposed[pfIntentPath] = strings.Replace(shpScopedIntentMD, "Slug: "+shpSlug, "Slug: wrong", 1)
	l2, err := sh.lintPackageWith(map[string]any{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(l2.text(), "[intent]") || !strings.Contains(l2.text(), "[design_references]") || !strings.Contains(l2.text(), "a.png") || !strings.Contains(l2.text(), "KOGEN_CAPTURE_DIR") {
		t.Fatalf("got %q, want both [intent] and [design_references] naming a.png and KOGEN_CAPTURE_DIR", l2.text())
	}
}

func TestCheckPackageJudgesPicturePartsAndDecidesText(t *testing.T) {
	f := newShpFx(t)
	f.write("home.txt", "homeSearchBtn\n")
	f.write(".kogen/intents/old/note.txt", "onlyInIntent\n")
	f.git("add", "home.txt", ".kogen/intents/old/note.txt")
	f.git("commit", "-qm", "tracked identifiers fixture")
	f.write(citedDir+"/a.png", "A")
	sum := sha256.Sum256([]byte("A"))
	hash := hex.EncodeToString(sum[:])
	sentence := "The heading has a rounded icon on its left."
	removalSentence := "The Search button goes away."
	validShows := `"shows":[{"part":"Rounded icon left of the heading","now":"missing","words":"` + sentence + `"}]`
	validRemoves := `"removes":[]`
	intent := func(outside, extra string) string {
		if extra != "" {
			extra = "," + extra
		}
		return strings.Replace(shpScopedIntentMD, "\n## Decisions\n", "\n"+outside+"\n\n```kogen-design-reference\n"+
			`[{"file":"a.png","sha256":"`+hash+`","governs":"g","capture":"a.png"`+extra+"}]"+
			"\n```\n\n## Decisions\n", 1)
	}
	baseOutside := sentence + "\n\n" + removalSentence + "\n\n" + designPictureDecides
	tests := []struct {
		name    string
		text    string
		want    []string
		notWant []string
	}{
		{
			name:    "valid with empty removes",
			text:    intent(baseOutside, validShows+","+validRemoves),
			notWant: []string{"[design_references]"},
		},
		{
			name: "missing shows",
			text: intent(baseOutside, validRemoves),
			want: []string{"- a.png: shows"},
		},
		{
			name: "empty shows",
			text: intent(baseOutside, `"shows":[],`+validRemoves),
			want: []string{"- a.png: shows"},
		},
		{
			name: "shows words outside intent",
			text: intent(baseOutside, `"shows":[{"part":"Icon","now":"missing","words":"The heading is blue."}],`+validRemoves),
			want: []string{"- a.png: shows"},
		},
		{
			name: "shows words only inside block",
			text: intent(baseOutside, `"shows":[{"part":"A rounded icon beside the heading","now":"missing","words":"A rounded icon beside the heading"}],`+validRemoves),
			want: []string{"- a.png: shows"},
		},
		{
			name: "shows blank part",
			text: intent(baseOutside, `"shows":[{"part":"  ","now":"missing","words":"`+sentence+`"}],`+validRemoves),
			want: []string{"- a.png: shows"},
		},
		{
			name: "shows unknown now",
			text: intent(baseOutside, `"shows":[{"part":"Icon","now":"unknown","words":"`+sentence+`"}],`+validRemoves),
			want: []string{"- a.png: shows"},
		},
		{
			name: "shows fourth field",
			text: intent(baseOutside, `"shows":[{"part":"Icon","now":"missing","words":"`+sentence+`","why":"seen"}],`+validRemoves),
			want: []string{"- a.png: shows"},
		},
		{
			name: "missing removes",
			text: intent(baseOutside, validShows),
			want: []string{"- a.png: removes"},
		},
		{
			name: "removes words outside intent",
			text: intent(sentence+"\n\n"+designPictureDecides, validShows+`,"removes":[{"part":"Search button","words":"The Search button goes away.","identifiers":["homeSearchBtn"]}]`),
			want: []string{"- a.png: removes"},
		},
		{
			name: "removes blank part",
			text: intent(baseOutside, validShows+`,"removes":[{"part":" ","words":"`+sentence+`","identifiers":["homeSearchBtn"]}]`),
			want: []string{"- a.png: removes"},
		},
		{
			name:    "removes valid tracked identifier",
			text:    intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`","identifiers":["homeSearchBtn"]}]`),
			notWant: []string{"[design_references]"},
		},
		{
			name: "removes missing identifiers",
			text: intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`"}]`),
			want: []string{"- a.png: removes"},
		},
		{
			name: "removes empty identifiers array",
			text: intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`","identifiers":[]}]`),
			want: []string{"- a.png: removes"},
		},
		{
			name: "removes blank identifier",
			text: intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`","identifiers":["  "]}]`),
			want: []string{"- a.png: removes"},
		},
		{
			name: "removes fourth field",
			text: intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`","identifiers":["homeSearchBtn"],"extra":"x"}]`),
			want: []string{"- a.png: removes"},
		},
		{
			name: "removes identifier absent from tracked files",
			text: intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`","identifiers":["noSuchThing"]}]`),
			want: []string{"- a.png: removes", "noSuchThing"},
		},
		{
			name: "removes identifier only under .kogen/intents",
			text: intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`","identifiers":["onlyInIntent"]}]`),
			want: []string{"- a.png: removes", "onlyInIntent"},
		},
		{
			name: "removes identifier containing newline is not split by git grep",
			text: intent(baseOutside, validShows+`,"removes":[{"part":"Search button","words":"`+removalSentence+`","identifiers":["homeSearchBtn\nnoSuchThing"]}]`),
			want: []string{"- a.png: removes", "homeSearchBtn\\nnoSuchThing"},
		},
		{
			name: "missing picture decides text",
			text: intent(sentence, validShows+","+validRemoves),
			want: []string{designPictureDecides},
		},
		{
			name: "picture decides text only inside block",
			text: intent(sentence, validShows+`,"removes":[{"part":"Old","words":"`+designPictureDecides+`","identifiers":["x"]}]`),
			want: []string{designPictureDecides},
		},
		{
			name: "missing block also names picture decides text",
			text: strings.Replace(shpScopedIntentMD, "\n## Decisions\n", "\n"+sentence+"\n\n## Decisions\n", 1),
			want: []string{"- a.png: no entry (the block is missing)", designPictureDecides},
		},
	}
	for _, slug := range []string{shpSlug, "wrong"} {
		for _, tc := range tests {
			t.Run(slug+"/"+tc.name, func(t *testing.T) {
				sh := &shaping{root: f.Root, slug: shpSlug, repo: f.Repo, cfg: &project.Config{},
					request: "Build it.", proposed: map[string]string{
						pfIntentPath:  strings.Replace(tc.text, "Slug: "+shpSlug, "Slug: "+slug, 1),
						pfFeaturePath: shpFeature,
						pfStepsPath:   shpSteps,
					}}
				l, err := sh.lintPackageWith(map[string]any{}, false)
				if err != nil {
					t.Fatal(err)
				}
				got := l.text()
				for _, w := range tc.want {
					if !strings.Contains(got, w) {
						t.Errorf("got %q, want it to contain %q", got, w)
					}
				}
				for _, w := range tc.notWant {
					if strings.Contains(got, w) {
						t.Errorf("got %q, want it not to contain %q", got, w)
					}
				}
				if strings.Contains(got, "[intent]") != (slug != shpSlug) {
					t.Errorf("got %q, want [intent] list only for the wrong slug", got)
				}
			})
		}
	}
}

const designTaskRequest = "Build the home screen as pictured."

// designTaskText starts a native or external Shape session, stops it at its first turn and
// returns the task text it started with.
func designTaskText(t *testing.T, f *shpFx, shaper string) string {
	t.Helper()
	if shaper == "native" {
		f.shape(designTaskRequest)
		reqs := f.Prov.requests()
		if len(reqs) == 0 {
			t.Fatalf("got no native request, want one; stderr: %s", f.Stderr)
		}
		input, _ := reqs[0]["input"].([]any)
		if len(input) == 0 {
			t.Fatalf("got a first request without input: %v", reqs[0])
		}
		first, _ := input[0].(map[string]any)
		blocks, _ := first["content"].([]any)
		return blocksText(blocks)
	}
	f.useExternalShape()
	x := &shapeExec{t: t, rounds: []func(int, string) (executor.RoundResult, error){
		func(int, string) (executor.RoundResult, error) {
			return executor.RoundResult{}, errors.New("the task text is observed")
		},
	}}
	f.shapeWith(x, designTaskRequest)
	if len(x.starts) == 0 {
		t.Fatalf("got no external session, want one; stderr: %s", f.Stderr)
	}
	return x.starts[0].Brief.Stable
}

func TestShapeTaskTextStatesPictureRule(t *testing.T) {
	parallel(t)
	const sumA = "559aead08264d5795d3909718cdd05abd49572e84fe55590eef31a88a08fdffd"
	const sumB = "df7e70e5021544f4834bbee64a9e3789febc4be81470df629cad6ddb03320a5c"
	tests := []struct {
		name, shaper string
		cited        map[string]string
		want         []string
	}{
		{"external", "external", map[string]string{"a.png": "A"}, []string{"- a.png: sha256 " + sumA}},
		{"native", "native", map[string]string{"a.png": "A"}, []string{"- a.png: sha256 " + sumA}},
		{"two pictures", "external", map[string]string{"a.png": "A", "b.png": "B"}, []string{"- a.png: sha256 " + sumA + "\n- b.png: sha256 " + sumB + "\n"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			f := newShpFx(t)
			for name, content := range tc.cited {
				f.write(citedDir+"/"+name, content)
			}
			got := designTaskText(t, f, tc.shaper)
			for _, want := range append([]string{
				"\n" + designReferenceRule + "\n",
				"accepted_differences is optional",
				"\nAn approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.\n",
				"is copied character by character from intent.md outside the block, code marks included, and runs of white space count as one space.",
			}, tc.want...) {
				shpContains(t, "task text", got, want)
			}
		})
	}
}

func TestShapeTaskTextExampleBlockPassesTheGate(t *testing.T) {
	parallel(t)
	f := newShpFx(t)
	f.write(citedDir+"/a.png", "A")
	blocks, unclosed := designReferenceBlocks(designTaskText(t, f, "external"))
	if unclosed || len(blocks) != 1 {
		t.Fatalf("got %d blocks, unclosed = %v, want one closed block", len(blocks), unclosed)
	}
	var entries []map[string]any
	if err := json.Unmarshal([]byte(blocks[0]), &entries); err != nil || len(entries) != 1 {
		t.Fatalf("got %d entries, %v, want one entry", len(entries), err)
	}
	// Fit the example to the cited picture and put what it quotes where the gate looks for it.
	e := entries[0]
	sum := sha256.Sum256([]byte("A"))
	e["file"], e["sha256"] = "a.png", hex.EncodeToString(sum[:])
	first := func(list, field string) any {
		items, _ := e[list].([]any)
		if len(items) != 1 {
			t.Fatalf("got %s = %v, want one object", list, e[list])
		}
		item, _ := items[0].(map[string]any)
		return item[field]
	}
	identifiers, _ := first("removes", "identifiers").([]any)
	if len(identifiers) == 0 {
		t.Fatal("got no identifiers, want one")
	}
	f.write("screen.txt", fmt.Sprintln(identifiers...))
	f.git("add", "screen.txt")
	f.git("commit", "-qm", "the current screen")
	fitted, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	intent := fmt.Sprintf("# Home\n\n%s\n\n%s\n\n%s\n\n```%s\n%s\n```\n",
		first("shows", "words"), first("removes", "words"), designPictureDecides, designReferenceInfo, fitted)
	request := fmt.Sprintf("%s\n%s", designTaskRequest, first("accepted_differences", "request"))
	problems, err := judgeDesignReferences(f.Root, intent, literalSources(request, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("got %q, want no problem", problems)
	}
}

// designTaskTextWithoutImages is the task text recorded before the section about cited images,
// with the testing rules and the navigation left out.
const designTaskTextWithoutImages = `# Request

Build the home screen as pictured.


# The Intent to write

Slug: is-even
Write ` + "`" + `.kogen/intents/is-even/intent.md` + "`" + `, ` + "`" + `.kogen/intents/is-even/acceptance.feature` + "`" + `, optionally ` + "`" + `.kogen/intents/is-even/model.qnt` + "`" + `, and step files under ` + "`" + `features/steps/` + "`" + `.

New step files must be named ` + "`" + `is-even__<suffix>.js` + "`" + ` (nonempty suffix) directly under the steps directory. Prefix every step sentence and definition with ` + "`" + `is-even: ` + "`" + `; do not use other Intents' step files or bindings.

Acceptance helpers in other languages belong under ` + "`" + `features/steps/is-even__<suffix>/` + "`" + `, for example ` + "`" + `features/steps/is-even__driver/main.go` + "`" + ` or ` + "`" + `features/steps/is-even__driver/check.exs` + "`" + `. List each helper under Acceptance and submit its contents with the step files. Files under the Intent directory may hold data, but cannot be listed as Acceptance step artifacts.

# Project instructions (README.md)

# Calc

A tiny calculator.


# Testing rules (docs/testing-rules.md)

(testing rules)

# Configured commands (.kogen/project.yaml)

setup: []
fix: []
checks: unit: true
acceptance: sh accept.sh
  (it runs with KOGEN_ACCEPTANCE_FEATURES set to the Intent's feature path and KOGEN_ACCEPTANCE_REPORT to the report path)

# Protection contract

configured protect patterns: []
paths currently matched by those patterns: []
automatic baseline: every file in ` + "`" + `.kogen/intents/is-even/` + "`" + `, every path listed under the Intent's ` + "`" + `Acceptance:` + "`" + ` (including step files), ` + "`" + `.kogen/project.yaml` + "`" + ` and ` + "`" + `.kogen/models.yaml` + "`" + `.
automatic paths currently present or listed: [".kogen/project.yaml", ".kogen/models.yaml"]
Approval freezes this baseline. It is not an exception or authorization to change a protected path. Inspect the implementation edits required to deliver the requested outcome; do not infer a conflict by scanning request prose. If a required protected edit cannot be avoided without changing the requested outcome, submit the exclusive ` + "`" + `blocked` + "`" + ` report with actual protected paths and a reason. Never submit a ready package conditional on a protected-edit approval mechanism for such a path: no such override exists. Files of earlier Intents (every file under another Intent's ` + "`" + `.kogen/intents/<other-slug>/` + "`" + ` directory and every path listed under another Intent's ` + "`" + `Acceptance:` + "`" + ` section) are not protected paths for this report: when the request makes an earlier Intent's assertion false, change only those assertions by submitting the file at its own path as ` + "`" + `patch` + "`" + ` (a small change of an earlier file is best sent as a patch) or as its complete new content, send all changes of earlier files in the same submission as the Intent that names them, and keep every other assertion as strict as it is; delete a file only when everything it tests is removed, with a standalone sentence ` + "`" + `This change retires <exact repository-relative path>.` + "`" + `.

Full contract inclusions: exact request, Q&A, README, testing rules and protection/automatic baseline are authoritative and are not clipped.


Context navigation: (navigation)`

func TestShapeTaskTextWithoutCitedImages(t *testing.T) {
	parallel(t)
	navigation := regexp.MustCompile(`Context navigation: \{.*\}`)
	tests := []struct {
		name  string
		cited map[string]string
	}{
		{"no cited folder", nil},
		{"cited folder with no images", map[string]string{"notes.txt": "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			f := newShpFx(t)
			for name, content := range tc.cited {
				f.write(citedDir+"/"+name, content)
			}
			got := designTaskText(t, f, "native")
			got = strings.Replace(got, agent.Prompt(agent.TestingRules), "(testing rules)", 1)
			got = navigation.ReplaceAllLiteralString(got, "Context navigation: (navigation)")
			if got := strings.TrimRight(got, "\n"); got != designTaskTextWithoutImages {
				t.Fatalf("got task text\n%s\nwant\n%s", got, designTaskTextWithoutImages)
			}
		})
	}
}
