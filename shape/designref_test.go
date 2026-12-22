package shape

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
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
		{"rule line", "x\n", []string{"Review compares that file with the picture). governs names the whole screen unless the request limits the picture to a part of it. The picture decides everything visible in that part, and the built screen adds nothing to it. When the request asks for something that the picture does not show or shows differently, add the optional field accepted_differences to the entry: an array of objects with difference (one sentence: what the built screen shows and what the picture shows) and request (the words of the request that ask for it, copied exactly). Never add a difference the request does not ask for. Review refuses every difference that is not listed\n- a.png"}, nil},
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
		}, []string{".kogen/intents/demo/intent.md"}, nil, nil, nil)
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
	t.Run("card names accepted differences below their file", func(t *testing.T) {
		text := strings.Replace(block, `"capture":"a.png"}`, `"capture":"a.png","accepted_differences":[`+
			`{"difference":"Shows a button.","request":"r"},{"difference":"Shows a pill.","request":"r"}]}`, 1)
		got := cardFor("# Demo\n\n" + text)
		want := "Design references\n  - a.png\n      accepted difference: Shows a button.\n      accepted difference: Shows a pill.\n  - b.png\n"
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
