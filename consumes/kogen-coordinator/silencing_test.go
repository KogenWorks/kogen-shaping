package consumes

import (
	"testing"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/silencing"
)

func TestSilencingSignatures(t *testing.T) {
	var (
		_ func(string) ([]silencing.Permission, []silencing.Mistake)                   = silencing.Permissions
		_ func(*git.Repo, string, string, silencing.Options) (silencing.Result, error) = silencing.Compare
		_ string                                                                       = silencing.ConfigChange{}.Change
		_ string                                                                       = silencing.ConfigChange{}.Path
		_ []silencing.Marker                                                           = silencing.FileRise{}.Markers
		_ string                                                                       = silencing.FileRise{}.Path
		_ int                                                                          = silencing.Marker{}.Line
		_ string                                                                       = silencing.Marker{}.Rule
		_ string                                                                       = silencing.Marker{}.Text
		_ string                                                                       = silencing.Marker{}.Tool
		_ int                                                                          = silencing.Mistake{}.Line
		_ string                                                                       = silencing.Mistake{}.Text
		_ map[string]string                                                            = silencing.Options{}.Content
		_ []silencing.Permission                                                       = silencing.Options{}.Permissions
		_ int                                                                          = silencing.Permission{}.Line
		_ string                                                                       = silencing.Permission{}.Path
		_ string                                                                       = silencing.Permission{}.Rule
		_ []silencing.ConfigChange                                                     = silencing.Result{}.Configs
		_ []silencing.Rise                                                             = silencing.Result{}.Rises
		_ []silencing.FileRise                                                         = silencing.Rise{}.Files
		_ string                                                                       = silencing.Rise{}.Rule
		_ string                                                                       = silencing.Rise{}.Tool
	)
}

func TestSilencingPermissions(t *testing.T) {
	text := "Intro line.\n" +
		"  This change silences SampleRule in lib/a.ex: contract fixes order.\n" +
		"This change edits the lint configuration .credo.exs: enable check.\n" +
		"```\n" +
		"This change silences IgnoredRule in lib/ignored.ex: inside fence.\n" +
		"```\n" +
		"This change silences BadRule in lib/b.ex:\n"

	perms, mistakes := silencing.Permissions(text)
	if len(perms) != 2 {
		t.Fatalf("Permissions: got %d valid, want 2: %+v", len(perms), perms)
	}
	if perms[0].Line != 2 || perms[0].Rule != "SampleRule" || perms[0].Path != "lib/a.ex" {
		t.Errorf("perms[0] = %+v, want line 2 rule SampleRule path lib/a.ex", perms[0])
	}
	if perms[1].Line != 3 || perms[1].Rule != "" || perms[1].Path != ".credo.exs" {
		t.Errorf("perms[1] = %+v, want line 3 empty rule path .credo.exs", perms[1])
	}
	if len(mistakes) != 1 || mistakes[0].Line != 7 || mistakes[0].Text != "This change silences BadRule in lib/b.ex:" {
		t.Errorf("mistakes = %+v, want 1 mistake on line 7", mistakes)
	}
}

func TestSilencingCompare(t *testing.T) {
	dir := newRepo(t)
	credo := "# credo:disable-for-next-line Credo.Check.Readability.ModuleDoc"
	write(t, dir, "lib/existing.ex", "defmodule Existing do\n  "+credo+"\n  def run, do: :ok\nend\n")
	write(t, dir, ".credo.exs", "%{configs: [%{name: \"default\"}]}\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-qm", "initial")

	repo := git.New(dir, nil)
	head := repo.Head()

	// Added silence in a new Elixir driver is reported with tool, rule, path, line and text.
	driver := "features/steps/sample__driver/sample_test.exs"
	driverBody := "defmodule SampleTest do\n  " + credo + "\n  def run, do: :ok\nend\n"
	res, err := silencing.Compare(repo, head, head, silencing.Options{
		Content: map[string]string{driver: driverBody},
	})
	if err != nil {
		t.Fatalf("Compare(added driver silence): %v", err)
	}
	if len(res.Rises) != 1 || res.Rises[0].Tool != "credo" || res.Rises[0].Rule != "ModuleDoc" {
		t.Fatalf("Rises = %+v, want 1 credo rise for ModuleDoc", res.Rises)
	}
	if len(res.Rises[0].Files) != 1 || res.Rises[0].Files[0].Path != driver {
		t.Fatalf("Files = %+v, want %s", res.Rises[0].Files, driver)
	}
	if ms := res.Rises[0].Files[0].Markers; len(ms) != 1 || ms[0].Line != 2 || ms[0].Rule != "ModuleDoc" || ms[0].Tool != "credo" || ms[0].Text != credo {
		t.Fatalf("Markers = %+v, want line 2 credo marker", ms)
	}

	// Keeping the one existing silence in lib/existing.ex produces no rise; adding a second does.
	res, err = silencing.Compare(repo, head, head, silencing.Options{
		Content: map[string]string{
			"lib/existing.ex": "defmodule Existing do\n  " + credo + "\n  def run, do: :ok\n  def extra, do: :ok\nend\n",
		},
	})
	if err != nil || len(res.Rises) != 0 {
		t.Fatalf("Compare(kept silence) = %+v, %v, want no rises", res, err)
	}
	res, err = silencing.Compare(repo, head, head, silencing.Options{
		Content: map[string]string{
			"lib/existing.ex": "defmodule Existing do\n  " + credo + "\n  def run, do: :ok\n  " + credo + "\n  def extra, do: :ok\nend\n",
		},
	})
	if err != nil || len(res.Rises) != 1 {
		t.Fatalf("Compare(second silence) = %+v, %v, want 1 rise", res, err)
	}

	// A matching permission suppresses the rise.
	perms, _ := silencing.Permissions("This change silences Credo.Check.Readability.ModuleDoc in " + driver + ": sample reason.\n")
	res, err = silencing.Compare(repo, head, head, silencing.Options{
		Content:     map[string]string{driver: driverBody},
		Permissions: perms,
	})
	if err != nil || len(res.Rises) != 0 {
		t.Fatalf("Compare(permitted driver silence) = %+v, %v, want no rises", res, err)
	}

	// Editing a lint config is reported unless covered by a lint-config permission.
	res, err = silencing.Compare(repo, head, head, silencing.Options{
		Content: map[string]string{".credo.exs": "%{configs: [%{name: \"default\", strict: false}]}\n"},
	})
	if err != nil {
		t.Fatalf("Compare(lint config): %v", err)
	}
	if len(res.Configs) != 1 || res.Configs[0].Path != ".credo.exs" || res.Configs[0].Change != "changed" {
		t.Fatalf("Configs = %+v, want changed .credo.exs", res.Configs)
	}
	cfgPerms, _ := silencing.Permissions("This change edits the lint configuration .credo.exs: allow strict off.\n")
	res, err = silencing.Compare(repo, head, head, silencing.Options{
		Content:     map[string]string{".credo.exs": "%{configs: [%{name: \"default\", strict: false}]}\n"},
		Permissions: cfgPerms,
	})
	if err != nil || len(res.Configs) != 0 {
		t.Fatalf("Compare(permitted lint config) = %+v, %v, want no config changes", res, err)
	}
}
