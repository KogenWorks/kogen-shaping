package consumes

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestIntentProtectedEdits(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	write(t, dir, ".kogen/project.yaml", "version: 1\nprotect:\n  - guard.txt\n")
	write(t, dir, "guard.txt", "original\n")
	write(t, dir, "plain.txt", "plain\n")
	git("add", "-A")
	git("commit", "-qm", "init")

	cfg, err := project.LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	validText := "# Title\n\nSlug: " + slug + "\n\nThis change edits protected file guard.txt: needed.\n"
	edits, mistakes := project.ProtectedEdits(validText)
	if len(mistakes) != 0 || len(edits) != 1 || edits[0].Path != "guard.txt" || edits[0].Reason != "needed" {
		t.Fatalf("ProtectedEdits = %+v, %+v", edits, mistakes)
	}
	got, err := project.ValidateProtectedEdits(dir, slug, cfg, &project.Intent{Root: dir, Slug: slug, Text: validText})
	if err != nil || len(got) != 1 || got[0].Path != "guard.txt" {
		t.Fatalf("ValidateProtectedEdits = %+v, %v", got, err)
	}
	if _, err := project.ValidateProtectedEdits(dir, slug, cfg, &project.Intent{
		Root: dir, Slug: slug,
		Text: "# Title\n\nSlug: " + slug + "\n\nThis change edits protected file plain.txt: no.\n",
	}); err == nil {
		t.Fatalf("ValidateProtectedEdits accepted unprotected path, want error")
	}
	if _, err := os.Stat(filepath.Join(dir, "guard.txt")); err != nil {
		t.Fatalf("guard.txt missing: %v", err)
	}
}
