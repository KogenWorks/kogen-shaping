package shape

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestParseOneTimeProofs(t *testing.T) {
	cases := []struct {
		name         string
		text         string
		wantPresent  bool
		wantProofs   []OneTimeProof
		wantProblems int
	}{
		{
			name:        "absent section",
			text:        "# Title\n\n## Decisions\n- d (source: request)\n",
			wantPresent: false,
		},
		{
			name:        "valid bullets",
			text:        "## One-time proofs\n- old fn gone: `! grep -q oldFn a.js`\n- old test gone: `! grep -q oldFn a_test.sh`\n\n## Tests\n- none: pure removal\n",
			wantPresent: true,
			wantProofs: []OneTimeProof{
				{Name: "old fn gone", Command: "! grep -q oldFn a.js"},
				{Name: "old test gone", Command: "! grep -q oldFn a_test.sh"},
			},
		},
		{
			name:         "malformed bullet",
			text:         "## One-time proofs\n- missing backticks: true\nnot a bullet\n",
			wantPresent:  true,
			wantProblems: 2,
		},
		{
			name:         "empty command",
			text:         "## One-time proofs\n- empty: ``\n",
			wantPresent:  true,
			wantProblems: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			proofs, present, problems := parseOneTimeProofs(tc.text)
			if present != tc.wantPresent {
				t.Fatalf("present = %v, want %v", present, tc.wantPresent)
			}
			if len(problems) != tc.wantProblems {
				t.Fatalf("problems = %q (len %d), want len %d", problems, len(problems), tc.wantProblems)
			}
			if len(proofs) != len(tc.wantProofs) {
				t.Fatalf("proofs = %+v, want %+v", proofs, tc.wantProofs)
			}
			for i := range proofs {
				if proofs[i] != tc.wantProofs[i] {
					t.Errorf("proof[%d] = %+v, want %+v", i, proofs[i], tc.wantProofs[i])
				}
			}
		})
	}
}

func TestOneTimeOnlyIntentValidation(t *testing.T) {
	dir := t.TempDir()
	slug := "drop-old"
	valid := "# Remove old helper\n\nSlug: drop-old\nModel: not applicable — pure removal\nAcceptance:\n\n## Decisions\n- Remove old helper (source: request)\n\n## One-time proofs\n- helper is absent: `! grep -q oldHelper app.js`\n\n## Tests\n- none: pure removal\n\n## Feasibility\n- none\n"
	overlay := map[string][]byte{project.IntentMDPath(slug): []byte(valid)}
	in, scenarios, oneTimeOnly, err := checkIntentPackage(dir, slug, overlay)
	if err != nil {
		t.Fatalf("checkIntentPackage valid pure removal: %v", err)
	}
	if !oneTimeOnly || len(scenarios) != 0 || in == nil || in.Slug != slug {
		t.Fatalf("got in=%v scenarios=%d oneTimeOnly=%v, want non-nil intent, 0 scenarios, true", in, len(scenarios), oneTimeOnly)
	}

	emptySection := strings.Replace(valid, "- helper is absent: `! grep -q oldHelper app.js`\n", "", 1)
	if _, _, _, err := checkIntentPackage(dir, slug, map[string][]byte{project.IntentMDPath(slug): []byte(emptySection)}); err == nil {
		t.Fatal("checkIntentPackage accepted empty ## One-time proofs with empty Acceptance:")
	}

	noSection := "# Remove old helper\n\nSlug: drop-old\nModel: not applicable — pure removal\nAcceptance:\n\n## Feasibility\n- none\n"
	if _, _, _, err := checkIntentPackage(dir, slug, map[string][]byte{project.IntentMDPath(slug): []byte(noSection)}); err == nil {
		t.Fatal("checkIntentPackage accepted missing acceptance.feature without ## One-time proofs")
	}
}

func TestCheckOneTimeProofs(t *testing.T) {
	f := newShpFx(t)
	slug := "drop-legacy"
	f.write("calc.js", "function add(a, b) { return a + b; }\nfunction legacyDouble(n) { return n * 2; }\n")
	f.write("check.sh", "#!/bin/sh\ngrep -q add calc.js\n")
	if err := os.Chmod(filepath.Join(f.Root, "check.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: [{name: unit, run: './check.sh'}]\n  acceptance: {run: './accept.sh', steps_dir: features/steps}\n")
	f.write(project.IntentMDPath(slug), "# Drop legacyDouble\n\nSlug: drop-legacy\nModel: not applicable — pure removal\nAcceptance:\n\n## One-time proofs\n- legacyDouble function is absent: `! grep -q legacyDouble calc.js`\n\n## Feasibility\n- none\n")

	err := CheckOneTimeProofs(context.Background(), f.S, f.Root, slug)
	if err == nil || !strings.Contains(err.Error(), "legacyDouble function is absent") {
		t.Fatalf("while present: got %v, want error naming 'legacyDouble function is absent'", err)
	}

	f.write("calc.js", "function add(a, b) { return a + b; }\n")
	if err := CheckOneTimeProofs(context.Background(), f.S, f.Root, slug); err != nil {
		t.Fatalf("once removed with passing check: got %v, want nil", err)
	}

	f.write("check.sh", "#!/bin/sh\nexit 1\n")
	err = CheckOneTimeProofs(context.Background(), f.S, f.Root, slug)
	if err == nil || !strings.Contains(err.Error(), "unit") {
		t.Fatalf("with failing configured check: got %v, want error naming 'unit'", err)
	}
}

func TestApproveOneTimeOnlyValidationAndMovedBase(t *testing.T) {
	t.Run("rejects invalid pure-removal intent", func(t *testing.T) {
		f := newShpFx(t)
		slug := "bad-pure"
		f.write("calc.js", "function add(a, b) { return a + b; }\n")
		f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: []\n  acceptance: {run: './accept.sh', steps_dir: features/steps}\n")
		badIntent := "# Bad title.\n\nSlug: " + slug + "\nModel: not applicable — pure removal\nAcceptance:\n\n## Decisions\n- drop old\n\n## One-time proofs\n- old gone: `! grep -q old calc.js`\n"
		f.write(project.IntentMDPath(slug), badIntent)
		f.git("add", "-A")
		f.git("commit", "-qm", "seed")

		f.newSession()
		ce, err := Approve(context.Background(), f.S, ApproveInput{
			Project: f.Root,
			Slug:    slug,
			Tools:   fixtureTools(f.S),
		})
		if err == nil {
			t.Fatalf("Approve on invalid pure-removal intent: got exit=%d err=nil, want lint error", ce)
		}
	})

	t.Run("allows moved base for pure-removal intent", func(t *testing.T) {
		f := newShpFx(t)
		slug := "move-pure"
		f.write("calc.js", "function add(a, b) { return a + b; }\nfunction oldFn() {}\n")
		f.write(".kogen/project.yaml", "version: 1\ncommands:\n  checks: []\n  acceptance: {run: './accept.sh', steps_dir: features/steps}\n")
		valid := "# Drop oldFn\n\nSlug: " + slug + "\nModel: not applicable — pure removal\nAcceptance:\n\n## Decisions\n- drop oldFn (source: request)\n\n## One-time proofs\n- oldFn gone: `! grep -q oldFn calc.js`\n\n## Tests\n- none: pure removal\n\n## Feasibility\n- none\n"
		f.write(project.IntentMDPath(slug), valid)
		f.git("add", "-A")
		f.git("commit", "-qm", "seed")

		f.newSession()
		ce, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: slug, Tools: fixtureTools(f.S)})
		if err != nil || ce != 5 {
			t.Fatalf("card failed: got exit=%d err=%v, want exit=5 err=nil", ce, err)
		}
		var hash string
		for _, line := range strings.Split(f.Stdout.String(), "\n") {
			if strings.HasPrefix(line, "SHA-256: ") {
				hash = strings.TrimPrefix(line, "SHA-256: ")
			}
		}
		f.newSession()
		ae, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: slug, Hash: hash, Tools: fixtureTools(f.S)})
		if err != nil || ae != 0 {
			t.Fatalf("approve failed: got exit=%d err=%v, want exit=0 err=nil", ae, err)
		}

		f.write("other.txt", "new commit\n")
		f.git("add", "other.txt")
		f.git("commit", "-qm", "move head")

		f.newSession()
		ce2, err2 := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: slug, Tools: fixtureTools(f.S)})
		if err2 != nil || ce2 != 5 {
			t.Fatalf("moved-base card failed: got exit=%d err=%v, want exit=5 err=nil", ce2, err2)
		}
	})
}
