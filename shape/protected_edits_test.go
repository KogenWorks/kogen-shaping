package shape

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestProtectedEditsRequestProblems(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	mustWrite := func(rel, body string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("guard.txt", "guard\n")
	mustWrite(project.ConfigPath, "version: 1\n")
	mustWrite(project.ModelsPath, "models: {}\n")
	mustWrite("plain.txt", "plain\n")
	git("add", "-A")
	git("commit", "-qm", "init")

	cfg := &project.Config{Protect: []string{"guard.txt"}}
	cases := []struct {
		name    string
		text    string
		request string
		rounds  []map[string]any
		wantSub string
		wantLen int
	}{
		{
			name:    "valid protected edit",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file guard.txt: needed by feature.\n",
			request: "Edit guard.txt to add the entry.",
			wantLen: 0,
		},
		{
			name:    "forbidden by request",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file guard.txt: needed.\n",
			request: "Do not edit guard.txt.",
			wantSub: "forbid changing it",
			wantLen: 1,
		},
		{
			name:    "forbidden by qa round",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file guard.txt: needed.\n",
			request: "Add a feature.",
			rounds:  []map[string]any{{"answers": "Leave guard.txt untouched."}},
			wantSub: "forbid changing it",
			wantLen: 1,
		},
		{
			name:    "config path refused without config change request",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": tweak check.\n",
			request: "Add a helper function.",
			wantSub: "configuration change",
			wantLen: 1,
		},
		{
			name:    "config path allowed with config change request",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": update check.\n",
			request: "Update .kogen/project.yaml to run the new check.",
			wantLen: 0,
		},
		{
			name:    "config change keeping existing check lines",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": add check.\n",
			request: "This change edits protected file " + project.ConfigPath + ": add a check.\n" + project.ConfigPath + " gains a check named `spec`, and every existing check line is unchanged.",
			wantLen: 0,
		},
		{
			name:    "config change keeping every existing line",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": add check.\n",
			request: "Add a check to " + project.ConfigPath + " and keep every existing line unchanged.",
			wantLen: 0,
		},
		{
			name:    "config change keeping other checks and settings",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": add check.\n",
			request: "Add a check to " + project.ConfigPath + "; all other checks and settings stay untouched.",
			wantLen: 0,
		},
		{
			name:    "config ban beside kept lines",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": add check.\n",
			request: "Do not edit " + project.ConfigPath + ", and every existing line is unchanged.",
			wantSub: "forbid changing it",
			wantLen: 2,
		},
		{
			name:    "config ban on adding beside kept lines",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": add check.\n",
			request: "Do not add a check to " + project.ConfigPath + "; existing checks stay unchanged.",
			wantSub: "forbid changing it",
			wantLen: 2,
		},
		{
			name:    "config stays unchanged",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ConfigPath + ": add check.\n",
			request: project.ConfigPath + " stays unchanged.",
			wantSub: "forbid changing it",
			wantLen: 2,
		},
		{
			name:    "models path refused without config change request",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file " + project.ModelsPath + ": switch model.\n",
			request: "Fix a typo in README.",
			wantSub: "configuration change",
			wantLen: 1,
		},
		{
			name:    "unprotected path refused by ValidateProtectedEdits",
			text:    "# T\n\nSlug: s\n\nThis change edits protected file plain.txt: no reason.\n",
			request: "Update plain.txt.",
			wantSub: "not a protected path",
			wantLen: 1,
		},
		{
			name:    "malformed line refused by ValidateProtectedEdits",
			text:    "# T\n\nSlug: s\n\nThis change edits protected guard.txt without colon\n",
			request: "Update guard.txt.",
			wantSub: "must be",
			wantLen: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			intent := &project.Intent{Root: root, Slug: "s", Text: tc.text}
			got, err := protectedEditsRequestProblems(root, "s", cfg, intent, tc.request, tc.rounds)
			if err != nil {
				t.Fatalf("got unexpected error %v", err)
			}
			if len(got) != tc.wantLen {
				t.Fatalf("got %d problems %q, want %d", len(got), got, tc.wantLen)
			}
			if tc.wantSub != "" && !strings.Contains(strings.Join(got, "\n"), tc.wantSub) {
				t.Fatalf("got %q, want substring %q", got, tc.wantSub)
			}
		})
	}
}

func TestAllowedProtectedCardLines(t *testing.T) {
	if got := allowedProtectedCardLines(nil); got != nil {
		t.Fatalf("got %q, want nil", got)
	}
	got := allowedProtectedCardLines([]project.ProtectedEdit{
		{Path: "guard.txt", Reason: "update baseline"},
		{Path: "features/steps/old__steps.js", Reason: "match new output"},
	})
	want := []string{
		"Allowed protected edits",
		"  - guard.txt: update baseline",
		"  - features/steps/old__steps.js: match new output",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
