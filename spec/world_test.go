//go:build spec

package spec

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-shaping/shape"
)

type world struct {
	t    *testing.T
	f    *fx
	exit int
	err  error

	stdout, stderr string

	request, origRequest string
	hash                 string
	oldHash              string
	oldHead              string
	asked                int
	manifest             string
	digest               string
	before               map[string]string
	data                 map[string]any
	findings             []string
	contradicted         []shape.RequestContradiction
	buildLock            *git.Lock
	want                 map[string]string
	approvalBefore       string
	requestPath          string
}

func (w *world) project(s setup) {
	w.f = newFx(w.t, s)
	w.manifest, w.digest = "", ""
	w.origRequest, w.want, w.requestPath = "", nil, ""
}

func (w *world) script(turns ...turn) {
	w.f.Prov.mu.Lock()
	defer w.f.Prov.mu.Unlock()
	w.f.Prov.script = append(w.f.Prov.script, turns...)
}

func (w *world) equal(what string, got, want any) {
	w.t.Helper()
	if !reflect.DeepEqual(got, want) {
		w.t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func (w *world) contains(what, text, part string) {
	w.t.Helper()
	if !strings.Contains(text, part) {
		w.t.Errorf("%s does not contain %q:\n%.3000s", what, part, text)
	}
}

func (w *world) missing(what, text, part string) {
	w.t.Helper()
	if strings.Contains(text, part) {
		w.t.Errorf("%s contains %q", what, part)
	}
}

func (w *world) told() string {
	text := w.f.Stdout.String() + w.f.Stderr.String()
	if e, ok := sys.AsError(w.err); ok {
		text += e.Render()
	} else if w.err != nil {
		text += w.err.Error()
	}
	return text
}

func (w *world) refusal(class, reason string) {
	w.t.Helper()
	e, ok := sys.AsError(w.err)
	if !ok || (reason != "" && e.Reason != reason) || (class != "" && e.Class != class) {
		w.t.Errorf("want refusal %s/%s, got %v", class, reason, w.err)
		return
	}
	w.equal("exit status", w.exit, e.Exit)
}

func (w *world) sent() string { return strings.Join(w.f.Prov.requests(), "\n") }

func (w *world) firstResumedRequest() string {
	reqs := w.f.Prov.requests()
	if len(reqs) <= w.asked {
		return ""
	}
	return reqs[w.asked]
}

func (w *world) exists(rel string) bool {
	_, err := os.Stat(filepath.Join(w.f.Root, rel))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		w.t.Fatal(err)
	}
	return err == nil
}

func (w *world) snapshot() map[string]string {
	return w.snapshotExcluding("")
}

func (w *world) snapshotExcluding(skipPrefixes ...string) map[string]string {
	out := map[string]string{}
	err := filepath.WalkDir(w.f.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(w.f.Root, path)
		if rerr != nil {
			return rerr
		}
		slash := filepath.ToSlash(rel)
		for _, skipPrefix := range skipPrefixes {
			if skipPrefix != "" && (slash == skipPrefix || strings.HasPrefix(slash, skipPrefix+"/")) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(path)
		out[path] = string(b)
		return err
	})
	if err != nil {
		w.t.Fatal(err)
	}
	return out
}

func (w *world) command(project, stdin string, args []string) {
	w.t.Helper()
	guard, cancel := context.WithTimeout(background, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(guard, os.Getenv("SPEC_KOGEN_SHAPE"), args...)
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(stdin)
	home := w.t.TempDir()
	aux := w.t.TempDir()
	if w.f != nil {
		home = w.f.Home
		aux = w.f.Aux
	}
	cmd.Env = processEnv("HOME="+home, "KOGEN_PROVIDER_URL="+providerURL, "SPEC_AUX="+aux, "GIT_CEILING_DIRECTORIES="+filepath.Dir(project))
	cmd.Dir = project
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if guard.Err() != nil {
		w.t.Fatalf("kogen-shape did not end within 2 minutes: %s", errOut.String())
	}
	if err != nil && !errors.As(err, &exit) {
		w.t.Fatal(err)
	}
	w.exit, w.stdout, w.stderr = cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func (w *world) result() map[string]any {
	w.t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(w.stdout), &doc); err != nil || strings.Count(w.stdout, "\n") != 1 || !strings.HasSuffix(w.stdout, "\n") {
		w.t.Fatalf("stdout is not one JSON line: %q (%v)\n%s", w.stdout, err, w.stderr)
	}
	return doc
}

var background = context.Background()
