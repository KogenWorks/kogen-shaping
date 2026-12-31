package shape

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

const preflightLimitationText = "Setup, checks, hooks, providers, tool availability, signing and full readiness/resume safety were not executed or established. Build revalidates normally."

func (f *approveFx) preflight(slug string, jsonMode bool) (int, string) {
	f.t.Helper()
	s, out, errOut := f.session()
	in := PreflightInput{Project: f.Root, Slug: slug, JSON: jsonMode}
	if jsonMode {
		c, err := project.Checkout(f.Root)
		if err != nil {
			f.t.Fatal(err)
		}
		in.Checkout = c
	}
	exit, err := Preflight(context.Background(), s, in)
	if err != nil {
		f.t.Fatal(err)
	}
	if errOut.String() != "" {
		f.t.Fatalf("stderr %q", errOut.String())
	}
	return exit, out.String()
}

func (f *approveFx) preflightJSON(slug string) (int, map[string]any) {
	f.t.Helper()
	exit, out := f.preflight(slug, true)
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil || strings.Count(out, "\n") != 1 {
		f.t.Fatalf("not one JSON line: %q (%v)", out, err)
	}
	return exit, doc
}

func (f *approveFx) approved() {
	f.t.Helper()
	if exit, _, err := f.approve(ApproveInput{Hash: f.sha()[:8]}); err != nil || exit != 0 {
		f.t.Fatalf("approve: exit %d, err %v", exit, err)
	}
}

func preflightChecks(t *testing.T, doc map[string]any) map[string]string {
	t.Helper()
	data := doc["data"].(map[string]any)
	got := map[string]string{}
	for _, c := range data["checks"].([]any) {
		c := c.(map[string]any)
		got[c["name"].(string)] = c["status"].(string)
	}
	return got
}

func preflightBlockers(doc map[string]any) []map[string]any {
	var out []map[string]any
	for _, b := range doc["data"].(map[string]any)["blockers"].([]any) {
		out = append(out, b.(map[string]any))
	}
	return out
}

func TestPreflightReadyTextAndJSON(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	f.approved()

	exit, out := f.preflight(approveSlug, false)
	want := "preflight fixture: ready (observations only)\n" +
		"  configuration: passed\n  package: passed\n  approval: passed\n  cleanliness: passed\n  conflict: passed\n" +
		"  " + preflightLimitationText + "\n"
	if exit != 0 || out != want {
		t.Fatalf("exit %d, text:\n%s\nwant:\n%s", exit, out, want)
	}

	exit, doc := f.preflightJSON(approveSlug)
	checkout, _ := project.Checkout(f.Root)
	wantDoc := map[string]any{
		"schema_version": float64(1),
		"kind":           "preflight",
		"checkout":       map[string]any{"root": checkout.Root, "git_dir": checkout.GitDir, "id": checkout.ID},
		"error":          nil,
		"data": map[string]any{
			"slug":  "fixture",
			"ready": true,
			"checks": []any{
				map[string]any{"name": "configuration", "status": "passed"},
				map[string]any{"name": "package", "status": "passed"},
				map[string]any{"name": "approval", "status": "passed"},
				map[string]any{"name": "cleanliness", "status": "passed"},
				map[string]any{"name": "conflict", "status": "passed"},
			},
			"blockers":    []any{},
			"limitations": []any{preflightLimitationText},
		},
	}
	if exit != 0 || !reflect.DeepEqual(doc, wantDoc) {
		t.Fatalf("exit %d, JSON %v\nwant %v", exit, doc, wantDoc)
	}
}

func TestPreflightJSONDefaultsCheckoutFromProject(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	s, out, _ := f.session()
	if _, err := Preflight(context.Background(), s, PreflightInput{Project: f.Root, Slug: approveSlug, JSON: true}); err != nil {
		t.Fatal(err)
	}
	checkout, _ := project.Checkout(f.Root)
	var doc struct{ Checkout project.CheckoutFacts }
	if err := json.Unmarshal([]byte(out.String()), &doc); err != nil || doc.Checkout != checkout {
		t.Fatalf("checkout %v (%v)", doc.Checkout, err)
	}
}

func TestPreflightBlockedWithoutApproval(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	approval := filepath.Join(f.Root, ".kogen/local/approvals/fixture.json")

	exit, out := f.preflight(approveSlug, false)
	want := "preflight fixture: blocked\n" +
		"  configuration: passed\n  package: passed\n  approval: blocked\n  cleanliness: passed\n  conflict: passed\n" +
		"  intent/approval_changed: exact current approval is absent or changed\n    " + approval + "\n" +
		"  " + preflightLimitationText + "\n"
	if exit != 1 || out != want {
		t.Fatalf("exit %d, text:\n%s", exit, out)
	}

	exit, doc := f.preflightJSON(approveSlug)
	bl := preflightBlockers(doc)
	if exit != 1 || doc["data"].(map[string]any)["ready"] != false || len(bl) != 1 ||
		!reflect.DeepEqual(bl[0], map[string]any{"class": "intent", "reason": "approval_changed",
			"detail": "exact current approval is absent or changed", "paths": []any{approval}}) {
		t.Fatalf("exit %d, JSON %v", exit, doc)
	}
}

func TestPreflightStaleAndMalformedApproval(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	f.approved()
	f.write("features/steps/fixture_steps.js", "// changed after approval\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "change")
	exit, doc := f.preflightJSON(approveSlug)
	if bl := preflightBlockers(doc); exit != 1 || len(bl) != 1 || bl[0]["reason"] != "approval_changed" {
		t.Fatalf("changed baseline: exit %d, %v", exit, doc)
	}
	for _, broken := range []string{"{broken", "[1,2]", ""} {
		f.write(".kogen/local/approvals/fixture.json", broken)
		exit, doc = f.preflightJSON(approveSlug)
		if bl := preflightBlockers(doc); exit != 1 || len(bl) != 1 || bl[0]["reason"] != "approval_changed" {
			t.Fatalf("approval %q: exit %d, %v", broken, exit, doc)
		}
	}
}

func TestPreflightMissingPackage(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	exit, doc := f.preflightJSON("missing")
	checks := preflightChecks(t, doc)
	if exit != 1 || doc["error"] != nil || doc["data"].(map[string]any)["ready"] != false {
		t.Fatalf("exit %d, %v", exit, doc)
	}
	if checks["cleanliness"] != "not_evaluated" || checks["package"] != "blocked" || checks["approval"] != "blocked" {
		t.Fatalf("checks %v", checks)
	}
	bl := preflightBlockers(doc)
	if bl[0]["reason"] != "invalid_package" || bl[0]["detail"] != "intent.md does not exist" ||
		!reflect.DeepEqual(bl[0]["paths"], []any{".kogen/intents/missing/intent.md", ".kogen/intents/missing/acceptance.feature"}) {
		t.Fatalf("blockers %v", bl)
	}
	_, text := f.preflight("missing", false)
	if !strings.Contains(text, "  intent/invalid_package: intent.md does not exist\n    .kogen/intents/missing/intent.md\n    .kogen/intents/missing/acceptance.feature\n") ||
		!strings.Contains(text, "  cleanliness: not_evaluated\n") {
		t.Fatalf("text:\n%s", text)
	}
}

func TestPreflightInvalidPackageJoinsProblems(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	f.write(project.FeaturePath(approveSlug), "Feature: Empty\n")
	_, doc := f.preflightJSON(approveSlug)
	var package_ map[string]any
	for _, b := range preflightBlockers(doc) {
		if b["reason"] == "invalid_package" {
			package_ = b
		}
	}
	_, _, err := project.CheckIntent(f.Root, approveSlug, nil)
	e, _ := sys.AsError(err)
	if package_ == nil || e == nil || package_["detail"] != strings.Join(e.Lines, "; ") || len(e.Lines) == 0 {
		t.Fatalf("blockers %v (check: %v)", preflightBlockers(doc), err)
	}
}

func TestPreflightDirtyTree(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	f.approved()
	f.write("stray.txt", "x\n")
	f.write(".kogen/runs/other/draft.md", "run draft\n") // allowed
	f.write(".kogen/intents/other/draft.md", "another Intent's draft\n")
	f.write(".kogen/intents/fixture/notes.md", "own folder\n") // allowed (changes the baseline)
	exit, doc := f.preflightJSON(approveSlug)
	var dirty map[string]any
	for _, b := range preflightBlockers(doc) {
		if b["reason"] == "dirty_tree" {
			dirty = b
		}
	}
	if exit != 1 || dirty == nil || dirty["class"] != "environment" ||
		dirty["detail"] != "2 changed path(s) are not part of an Intent; commit, stash or discard them first" ||
		!reflect.DeepEqual(dirty["paths"], []any{".kogen/intents/other/draft.md", "stray.txt"}) {
		t.Fatalf("exit %d, %v", exit, doc)
	}
	_, text := f.preflight(approveSlug, false)
	if !strings.Contains(text, "  cleanliness: blocked\n") ||
		!strings.Contains(text, "  environment/dirty_tree: 2 changed path(s) are not part of an Intent; commit, stash or discard them first\n    .kogen/intents/other/draft.md\n    stray.txt\n") {
		t.Fatalf("text:\n%s", text)
	}
}

func TestPreflightDirtyTreeListsAtMostTwentyPaths(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	for i := 0; i < 25; i++ {
		f.write("stray/"+string(rune('a'+i))+".txt", "x\n")
	}
	_, doc := f.preflightJSON(approveSlug)
	for _, b := range preflightBlockers(doc) {
		if b["reason"] == "dirty_tree" {
			if b["detail"] != "25 changed path(s) are not part of an Intent; commit, stash or discard them first" || len(b["paths"].([]any)) != 20 {
				t.Fatalf("blocker %v", b)
			}
			return
		}
	}
	t.Fatal("no dirty_tree blocker")
}

func TestPreflightConflicts(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	f.approved()

	lock := git.NewLock(git.BuildLockPath(f.Root))
	if _, err := lock.Acquire(); err != nil {
		t.Fatal(err)
	}
	exit, doc := f.preflightJSON(approveSlug)
	bl := preflightBlockers(doc)
	if exit != 1 || len(bl) != 1 || bl[0]["reason"] != "build_running" || bl[0]["detail"] != "a Build owns this checkout" || preflightChecks(t, doc)["conflict"] != "blocked" {
		t.Fatalf("lock: exit %d, %v", exit, doc)
	}
	lock.Release()
	if exit, _ := f.preflightJSON(approveSlug); exit != 0 {
		t.Fatalf("released lock: exit %d", exit)
	}

	if err := os.WriteFile(filepath.Join(f.Root, ".git/MERGE_HEAD"), []byte(f.git("rev-parse", "HEAD")), 0o644); err != nil {
		t.Fatal(err)
	}
	exit, doc = f.preflightJSON(approveSlug)
	bl = preflightBlockers(doc)
	if exit != 1 || len(bl) != 1 || bl[0]["reason"] != "git_operation_in_progress" || bl[0]["detail"] != "merge" {
		t.Fatalf("merge: exit %d, %v", exit, doc)
	}
}

func TestPreflightProjectConfigurationUnreadable(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	if err := os.Remove(filepath.Join(f.Root, ".kogen/project.yaml")); err != nil {
		t.Fatal(err)
	}
	cfgErr := func() *sysErrorView {
		_, err := project.LoadConfig(f.Root)
		e, _ := sys.AsError(err)
		return &sysErrorView{e.Class, e.Reason, e.Detail}
	}()

	exit, out := f.preflight(approveSlug, false)
	if exit != 3 || out != "preflight: "+cfgErr.detail+"\n" {
		t.Fatalf("exit %d, text %q", exit, out)
	}
	exit, doc := f.preflightJSON(approveSlug)
	if exit != 3 || doc["data"] != nil || !reflect.DeepEqual(doc["error"],
		map[string]any{"class": cfgErr.class, "reason": cfgErr.reason, "detail": cfgErr.detail, "paths": []any{}}) {
		t.Fatalf("exit %d, %v", exit, doc)
	}
}

func TestPreflightObservesWithoutRunningGitHooksOrWriting(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	f.approved()
	monitor, marker := filepath.Join(f.Aux, "fsmonitor"), filepath.Join(f.Aux, "fsmonitor-ran")
	if err := os.WriteFile(monitor, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	f.git("config", "core.fsmonitor", monitor)
	index := f.read(".git/index")
	exit, doc := f.preflightJSON(approveSlug)
	if exit != 0 || doc["data"].(map[string]any)["ready"] != true {
		t.Fatalf("exit %d, %v", exit, doc)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the fsmonitor hook ran")
	}
	if f.read(".git/index") != index {
		t.Fatal("preflight changed the index")
	}
}

type sysErrorView struct{ class, reason, detail string }

func writeFileAbs(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (f *approveFx) writeProvidedJSON(slug, body string) {
	f.t.Helper()
	gitDir, err := f.Repo.GitDir()
	if err != nil {
		f.t.Fatal(err)
	}
	writeFileAbs(f.t, filepath.Join(gitDir, "kogen-provided", slug+".json"), body)
}

func (f *approveFx) writeProvidedMap(slug string, files map[string]string) {
	f.t.Helper()
	b, err := json.Marshal(files)
	if err != nil {
		f.t.Fatal(err)
	}
	f.writeProvidedJSON(slug, string(b))
}

func TestPreflightAcceptsValidProvidedFiles(t *testing.T) {
	parallel(t)
	f := newApproveFx(t)
	f.approved()
	tracked := "provided tracked change\n"
	untracked := "provided untracked file\n"
	f.write("app.txt", tracked)
	f.write("provided/new.txt", untracked)
	f.writeProvidedMap(approveSlug, map[string]string{
		"app.txt":          ContentHash([]byte(tracked)),
		"provided/new.txt": ContentHash([]byte(untracked)),
	})
	index := f.read(".git/index")

	exit, text := f.preflight(approveSlug, false)
	if exit != 0 || !strings.Contains(text, "  cleanliness: passed\n") || !strings.Contains(text, "ready (observations only)") {
		t.Fatalf("exit %d, text:\n%s", exit, text)
	}
	exit, doc := f.preflightJSON(approveSlug)
	if exit != 0 || doc["data"].(map[string]any)["ready"] != true || preflightChecks(t, doc)["cleanliness"] != "passed" {
		t.Fatalf("exit %d, JSON %v", exit, doc)
	}
	if f.read(".git/index") != index {
		t.Fatal("preflight modified the git index")
	}
	if f.read("app.txt") != tracked || f.read("provided/new.txt") != untracked {
		t.Fatal("preflight modified provided files")
	}

	f.write("stray.txt", "unlisted\n")
	exit, doc = f.preflightJSON(approveSlug)
	bl := preflightBlockers(doc)
	if exit != 1 || len(bl) != 1 || bl[0]["class"] != "environment" || bl[0]["reason"] != "dirty_tree" ||
		!reflect.DeepEqual(bl[0]["paths"], []any{"stray.txt"}) {
		t.Fatalf("with stray file: exit %d, %v", exit, doc)
	}
}

func TestPreflightRejectsInvalidProvidedFiles(t *testing.T) {
	parallel(t)
	sampleSum := ContentHash([]byte("sample\n"))
	cases := []struct {
		name  string
		setup func(f *approveFx)
	}{
		{"malformed json", func(f *approveFx) { f.writeProvidedJSON(approveSlug, "{broken") }},
		{"null json", func(f *approveFx) { f.writeProvidedJSON(approveSlug, "null") }},
		{"array json", func(f *approveFx) { f.writeProvidedJSON(approveSlug, "[]") }},
		{"non-string digest", func(f *approveFx) { f.writeProvidedJSON(approveSlug, `{"sample.txt":123}`) }},
		{"null digest", func(f *approveFx) { f.writeProvidedJSON(approveSlug, `{"sample.txt":null}`) }},
		{"short digest", func(f *approveFx) {
			f.write("sample.txt", "sample\n")
			f.writeProvidedMap(approveSlug, map[string]string{"sample.txt": sampleSum[:63]})
		}},
		{"uppercase digest", func(f *approveFx) {
			f.write("sample.txt", "sample\n")
			f.writeProvidedMap(approveSlug, map[string]string{"sample.txt": strings.ToUpper(sampleSum)})
		}},
		{"non-hex digest", func(f *approveFx) {
			f.write("sample.txt", "sample\n")
			f.writeProvidedMap(approveSlug, map[string]string{"sample.txt": strings.Repeat("z", 64)})
		}},
		{"parent traversal", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"../outside.txt": sampleSum}) }},
		{"nested traversal", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"sub/../sample.txt": sampleSum}) }},
		{"dot path", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{".": sampleSum}) }},
		{"leading dot slash", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"./sample.txt": sampleSum}) }},
		{"double slash", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"sub//sample.txt": sampleSum}) }},
		{"absolute path", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"/etc/passwd": sampleSum}) }},
		{"backslash path", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{`sub\sample.txt`: sampleSum}) }},
		{"control char path", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"bad\nname.txt": sampleSum}) }},
		{"nul char path", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"bad\x00name.txt": sampleSum}) }},
		{"git segment", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{".git/config": sampleSum}) }},
		{"git segment upper", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"sub/.GIT/x": sampleSum}) }},
		{"kogen segment", func(f *approveFx) {
			f.writeProvidedMap(approveSlug, map[string]string{".kogen/project.yaml": sampleSum})
		}},
		{"kogen segment upper", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"sub/.KoGeN/x": sampleSum}) }},
		{"missing file", func(f *approveFx) { f.writeProvidedMap(approveSlug, map[string]string{"missing.txt": sampleSum}) }},
		{"mismatched digest", func(f *approveFx) {
			f.write("sample.txt", "changed\n")
			f.writeProvidedMap(approveSlug, map[string]string{"sample.txt": sampleSum})
		}},
		{"directory leaf", func(f *approveFx) {
			if err := os.MkdirAll(filepath.Join(f.Root, "dirleaf"), 0o755); err != nil {
				f.t.Fatal(err)
			}
			f.writeProvidedMap(approveSlug, map[string]string{"dirleaf": sampleSum})
		}},
		{"symlink leaf", func(f *approveFx) {
			f.write("real.txt", "sample\n")
			if err := os.Symlink("real.txt", filepath.Join(f.Root, "link.txt")); err != nil {
				f.t.Fatal(err)
			}
			f.writeProvidedMap(approveSlug, map[string]string{"link.txt": sampleSum})
		}},
		{"symlink prefix", func(f *approveFx) {
			f.write("realdir/sample.txt", "sample\n")
			if err := os.Symlink("realdir", filepath.Join(f.Root, "linkdir")); err != nil {
				f.t.Fatal(err)
			}
			f.writeProvidedMap(approveSlug, map[string]string{"linkdir/sample.txt": sampleSum})
		}},
		{"symlink list file", func(f *approveFx) {
			gitDir, err := f.Repo.GitDir()
			if err != nil {
				f.t.Fatal(err)
			}
			target := filepath.Join(f.Aux, "provided.json")
			writeFileAbs(f.t, target, "{}")
			dir := filepath.Join(gitDir, "kogen-provided")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				f.t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(dir, approveSlug+".json")); err != nil {
				f.t.Fatal(err)
			}
		}},
		{"symlink list dir", func(f *approveFx) {
			gitDir, err := f.Repo.GitDir()
			if err != nil {
				f.t.Fatal(err)
			}
			target := filepath.Join(f.Aux, "provided-dir")
			writeFileAbs(f.t, filepath.Join(target, approveSlug+".json"), "{}")
			if err := os.Symlink(target, filepath.Join(gitDir, "kogen-provided")); err != nil {
				f.t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			f := newApproveFx(t)
			f.approved()
			tc.setup(f)
			exit, doc := f.preflightJSON(approveSlug)
			bl := preflightBlockers(doc)
			if exit != 1 || doc["data"].(map[string]any)["ready"] != false || len(bl) != 1 ||
				bl[0]["class"] != "environment" || bl[0]["reason"] != "provided_files" {
				t.Fatalf("%s: got exit %d, %v; want exit 1 with environment/provided_files", tc.name, exit, doc)
			}
		})
	}
}
