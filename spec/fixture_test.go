//go:build spec

package spec

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/durable"
	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

const (
	slug         = "is-even"
	intentPath   = ".kogen/intents/is-even/intent.md"
	featurePath  = ".kogen/intents/is-even/acceptance.feature"
	stepFilePath = "features/steps/is-even__steps.js"
)

const feature = "Feature: Is even\n  Scenario: Even numbers\n    Given is-even: the number 4\n    Then is-even: it is even\n  Scenario: Odd numbers\n    Given is-even: the number 3\n    Then is-even: it is not even\n"

const steps = "// steps\nconst { Given, Then } = require('@cucumber/cucumber');\nGiven('is-even: the number {int}', function () {});\nThen('is-even: it is even', function () {});\nThen('is-even: it is not even', function () {});\n"

const intentMD = "# Add an is-even check\n\nSlug: is-even\nModel: not applicable — a pure function without state\nAcceptance:\n- .kogen/intents/is-even/acceptance.feature\n- features/steps/is-even__steps.js\n\ncalc.is_even(n) returns True for even integers.\n\n## Decisions\n- Non-integers raise TypeError. (source: request)\n\n## Source comparison\n- The request asks for is_even; the feature covers it.\n\n## Tests\n- is_even returns True for even integers: add test_is_even in tests/test_calc.py (unit)\n\n## Feasibility\n- none\n"

const threeScenarioFeature = "Feature: Is even\n  Scenario: Even numbers\n    Given is-even: the number 4\n    Then is-even: it is even\n  Scenario: Zero\n    Given is-even: the number 0\n    Then is-even: it is even\n  Scenario: Odd numbers\n    Given is-even: the number 3\n    Then is-even: it is not even\n"

const outlineFeature = "Feature: Is even\n  Scenario Outline: Parity\n    Given is-even: the number <n>\n    Then is-even: parity is <parity>\n    Examples:\n      | n | parity |\n      | 4 | even   |\n      | 3 | odd    |\n"

const outlineSteps = "const { Given, Then } = require('@cucumber/cucumber');\nGiven('is-even: the number {int}', function () {});\nThen('is-even: parity is {word}', function () {});\n"

func filesSubmission() map[string]any {
	return map[string]any{"files": []any{
		map[string]any{"path": intentPath, "content": intentMD},
		map[string]any{"path": featurePath, "content": feature},
		map[string]any{"path": stepFilePath, "content": steps},
	}}
}

func threeScenarioSubmission() map[string]any {
	return map[string]any{"files": []any{
		map[string]any{"path": intentPath, "content": intentMD},
		map[string]any{"path": featurePath, "content": threeScenarioFeature},
		map[string]any{"path": stepFilePath, "content": steps},
	}}
}

func outlineSubmission() map[string]any {
	return map[string]any{"files": []any{
		map[string]any{"path": intentPath, "content": intentMD},
		map[string]any{"path": featurePath, "content": outlineFeature},
		map[string]any{"path": stepFilePath, "content": outlineSteps},
	}}
}

const providerURL = "http://127.0.0.1:9"

const (
	baseConfig    = "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n"
	noAcceptance  = "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n"
	emptyAccept   = "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: '', steps_dir: features/steps}\n"
	blankAccept   = "version: 1\ncommands:\n  checks: [{name: unit, run: 'true'}]\n  acceptance: {run: '   ', steps_dir: features/steps}\n"
	protectConfig = baseConfig + "protect: ['%s']\n"
	protectTwoCfg = baseConfig + "protect: ['%s', '%s']\n"
)

var (
	baseTemplateDir  string
	draftTemplateDir string
	templateRootDir  string
)

func TestMain(m *testing.M) {
	durable.SkipSyncInTests()
	root, err := os.MkdirTemp("", "spec-templates-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	templateRootDir = root
	baseTemplateDir = filepath.Join(root, "base")
	draftTemplateDir = filepath.Join(root, "draft")
	if err := buildTemplate(baseTemplateDir, false); err != nil {
		os.RemoveAll(root)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := buildTemplate(draftTemplateDir, true); err != nil {
		os.RemoveAll(root)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(root)
	os.Exit(code)
}

func buildTemplate(dir string, withDraft bool) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	env := processEnv("HOME=" + templateRootDir)
	gitRun := func(args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return nil
	}
	if err := gitRun("init", "-q"); err != nil {
		return err
	}
	cfgPath := filepath.Join(dir, ".git", "config")
	cfgData, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	extra := "\n[user]\n\tname = Fixture\n\temail = fixture@example.invalid\n[core]\n\thooksPath = .git/no-hooks\n[commit]\n\tgpgsign = false\n"
	if err := os.WriteFile(cfgPath, append(cfgData, []byte(extra)...), 0o644); err != nil {
		return err
	}
	write := func(rel, content string, mode fs.FileMode) error {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, []byte(content), mode)
	}
	acceptScript := "#!/bin/sh\ncase \"$KOGEN_ACCEPTANCE_FEATURES\" in */check.feature) : > \"$KOGEN_ACCEPTANCE_REPORT\"; exit 0;; esac\ncp \"$SPEC_AUX/report\" \"$KOGEN_ACCEPTANCE_REPORT\"\nexit $(cat \"$SPEC_AUX/exit\")\n"
	for _, item := range []struct {
		rel, content string
		mode         fs.FileMode
	}{
		{".gitignore", ".kogen/local/\n", 0o644},
		{"README.md", "# Calc\n\nA tiny calculator.\n", 0o644},
		{"calc.js", "function add(a, b) { return a + b }\n", 0o644},
		{"features/steps/calc_steps.js", "Given('a calculator', function () {});\n", 0o644},
		{".kogen/project.yaml", baseConfig, 0o644},
		{".kogen/models.yaml", "models:\n  shape: {provider: chatgpt, model: gpt-6.1-sol, effort: high}\n", 0o644},
		{"accept.sh", acceptScript, 0o755},
	} {
		if err := write(item.rel, item.content, item.mode); err != nil {
			return err
		}
	}
	if err := gitRun("add", "-A"); err != nil {
		return err
	}
	if err := gitRun("commit", "-qm", "fixture project"); err != nil {
		return err
	}
	if withDraft {
		for _, item := range []struct{ rel, content string }{
			{intentPath, intentMD},
			{featurePath, feature},
			{stepFilePath, steps},
		} {
			if err := write(item.rel, item.content, 0o644); err != nil {
				return err
			}
		}
		if err := gitRun("add", "-A"); err != nil {
			return err
		}
		if err := gitRun("commit", "-qm", "is-even draft"); err != nil {
			return err
		}
	}
	return nil
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

type fx struct {
	t      *testing.T
	Root   string
	Home   string
	Aux    string
	Env    []string
	Repo   *git.Repo
	Prov   *scripted
	Clock  *clock
	Client *provider.Client
	Stdout *strings.Builder
	Stderr *strings.Builder
	S      *sys.Session
}

type setup struct {
	config   string
	report   string
	signedIn bool
	draft    bool
}

func newFx(t *testing.T, s setup) *fx {
	t.Helper()
	f := &fx{t: t, Root: t.TempDir(), Home: t.TempDir(), Aux: t.TempDir(), Clock: newClock()}
	f.Prov = newScripted(f.Clock)
	f.Env = processEnv("HOME="+f.Home, "KOGEN_PROVIDER_URL="+providerURL, "SPEC_AUX="+f.Aux)
	f.Repo = git.New(f.Root, f.Env)
	tpl := baseTemplateDir
	if s.draft {
		tpl = draftTemplateDir
	}
	copyDir(t, tpl, f.Root)
	if s.config != "" && s.config != baseConfig {
		f.write(".kogen/project.yaml", s.config)
		f.git("add", ".kogen/project.yaml")
		f.git("commit", "-qm", "config")
	}
	switch s.report {
	case "PASSED":
		f.setReportFor(feature, "PASSED", 0)
	case "MIXED":
		f.setReportFor(feature, "MIXED", 1)
	case "MIXED3":
		f.setReportFor(threeScenarioFeature, "MIXED3", 1)
	default:
		f.setReportFor(feature, "FAILED", 1)
	}
	if s.signedIn {
		f.signIn()
	}
	f.newSession()
	f.Client = &provider.Client{
		Cache: provider.NewCache(nil),
		Sleep: func(ctx context.Context, d time.Duration) error { return nil },
		HTTP:  &http.Client{Transport: f.Prov},
		Now:   f.Clock.Now,
	}
	return f
}

func (f *fx) setReportFor(feat, status string, code int) {
	f.t.Helper()
	scenarios, err := project.ParseGherkin(feat)
	if err != nil {
		f.t.Fatal(err)
	}
	f.writeAbs(filepath.Join(f.Aux, "report"), messages(f.t, scenarios, status))
	f.writeAbs(filepath.Join(f.Aux, "exit"), fmt.Sprint(code))
}

func (f *fx) writeAbs(path, content string) {
	f.t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func processEnv(extra ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "SPEC_AUX=") {
			env = append(env, kv)
		}
	}
	env = append(env, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	return append(env, extra...)
}

func (f *fx) newSession() {
	f.Stdout, f.Stderr = &strings.Builder{}, &strings.Builder{}
	f.S = sys.NewWith(f.Env, f.Root)
	f.S.Stdout, f.S.Stderr = f.Stdout, f.Stderr
}

func (f *fx) signInWithExpiry(exp int64) {
	dir := filepath.Join(f.Home, ".kogen", "credentials")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		f.t.Fatal(err)
	}
	creds, _ := json.Marshal(map[string]any{
		"access_token": "access", "refresh_token": "refresh", "client_id": "oaiapp_fixture",
		"expires_at": exp,
	})
	if err := os.WriteFile(filepath.Join(dir, "chatgpt.json"), creds, 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fx) signIn() {
	f.signInWithExpiry(time.Now().Add(24 * time.Hour).Unix())
}

func (f *fx) signInExpired() {
	f.signInWithExpiry(time.Now().Add(-time.Hour).Unix())
}

func (f *fx) signInCorrupt() {
	dir := filepath.Join(f.Home, ".kogen", "credentials")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "chatgpt.json"), []byte("{corrupt"), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func messages(t *testing.T, scenarios []project.Scenario, status string) string {
	t.Helper()
	feature := project.FeaturePath(slug)
	type msg = map[string]any
	var children []any
	for i, sc := range scenarios {
		n := i + 1
		var astSteps []any
		for j, st := range sc.Steps {
			astSteps = append(astSteps, msg{"id": fmt.Sprintf("ast-step-%d-%d", n, j+1), "location": msg{"line": st.Line}, "keyword": st.Keyword})
		}
		children = append(children, msg{"scenario": msg{"id": fmt.Sprintf("ast-sc-%d", n), "location": msg{"line": sc.Line}, "steps": astSteps, "examples": []any{}}})
	}
	events := []msg{{"gherkinDocument": msg{"uri": feature, "feature": msg{"children": children}}}}
	for i, sc := range scenarios {
		n := i + 1
		scStatus := status
		switch status {
		case "MIXED":
			if i == 0 {
				scStatus = "FAILED"
			} else {
				scStatus = "PASSED"
			}
		case "MIXED3":
			if i < 2 {
				scStatus = "FAILED"
			} else {
				scStatus = "PASSED"
			}
		}
		var pickleSteps, testSteps, finished []any
		for j, st := range sc.Steps {
			pid, tid := fmt.Sprintf("p-%d-%d", n, j+1), fmt.Sprintf("t-%d-%d", n, j+1)
			pickleSteps = append(pickleSteps, msg{"id": pid, "astNodeIds": []any{fmt.Sprintf("ast-step-%d-%d", n, j+1)}, "text": st.Text})
			testSteps = append(testSteps, msg{"id": tid, "pickleStepId": pid})
			result := msg{"status": scStatus}
			if scStatus == "FAILED" {
				if j < len(sc.Steps)-1 {
					result["status"] = "PASSED"
				} else {
					result["message"] = "assertion failed in scenario " + sc.Name
				}
			}
			finished = append(finished, msg{"testStepFinished": msg{"testCaseStartedId": fmt.Sprintf("s-%d", n), "testStepId": tid, "testStepResult": result}})
		}
		events = append(events,
			msg{"pickle": msg{"id": fmt.Sprintf("pk-%d", n), "uri": feature, "name": sc.Name, "astNodeIds": []any{fmt.Sprintf("ast-sc-%d", n)}, "steps": pickleSteps}},
			msg{"testCase": msg{"id": fmt.Sprintf("c-%d", n), "pickleId": fmt.Sprintf("pk-%d", n), "testSteps": testSteps}},
			msg{"testCaseStarted": msg{"id": fmt.Sprintf("s-%d", n), "testCaseId": fmt.Sprintf("c-%d", n)}})
		for _, fin := range finished {
			events = append(events, fin.(msg))
		}
		events = append(events, msg{"testCaseFinished": msg{"testCaseStartedId": fmt.Sprintf("s-%d", n), "willBeRetried": false}})
	}
	var b strings.Builder
	for _, e := range events {
		line, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.String()
}

func (f *fx) git(args ...string) string {
	f.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = f.Root
	cmd.Env = f.Env
	out, err := cmd.CombinedOutput()
	if err != nil {
		f.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func (f *fx) write(rel, content string) {
	f.t.Helper()
	path := filepath.Join(f.Root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fx) read(rel string) string {
	f.t.Helper()
	b, err := os.ReadFile(filepath.Join(f.Root, rel))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(b)
}

func (f *fx) head() string { return strings.TrimSpace(f.git("rev-parse", "HEAD")) }

func (f *fx) tools() verify.Tools {
	return verify.Tools{Node: f.S.Getenv("KOGEN_NODE"), Cucumber: f.S.Getenv("KOGEN_CUCUMBER"), Quint: f.S.Getenv("KOGEN_QUINT")}
}

func (f *fx) draft() {
	f.t.Helper()
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		f.t.Fatal(err)
	}
	f.newSession()
	rd := &verify.Readiness{Root: f.Root, Repo: f.Repo, Config: cfg, Tools: f.tools()}
	if _, err := rd.Check(context.Background(), f.S, slug); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fx) hash() string {
	f.t.Helper()
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		f.t.Fatal(err)
	}
	paths, err := project.Baseline(f.Root, slug, cfg)
	if err != nil {
		f.t.Fatal(err)
	}
	return project.Hash(f.Root, paths)
}

func (f *fx) events(rel string) []map[string]any {
	f.t.Helper()
	b, err := os.ReadFile(filepath.Join(f.Root, rel))
	if err != nil {
		f.t.Fatal(err)
	}
	var out []map[string]any
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" {
			continue
		}
		var ev map[string]any
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			f.t.Fatalf("event %q: %v", line, err)
		}
		out = append(out, ev)
	}
	return out
}
