package shape

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

// The static gate: before a shaped package is published or approved, the repository's configured
// checks (commands.checks) run unchanged in a fresh copy of the exact candidate, and a failure is
// attributed to the shaped files only when it is theirs: it passes without them, or it fails both
// ways and locates a shaped file only with them. Any other check that fails without them, or that
// cannot run, leaves the shaped files unestablished by it; nothing is waived or approximated.

const (
	staticPassed       = "passed"
	staticAttributable = "attributable"
	staticPreexisting  = "preexisting"
	staticUnavailable  = "unavailable"
	staticNotRun       = "not_run"

	staticChecked = "checked"
	staticUnknown = "unknown"
	staticNone    = "none"
	staticRefused = "refused"

	staticGate = "static_checks"

	// staticCheckTimeout ends a hung run of a configured check. A check runs until it is done, and
	// a project's whole suite needs far longer than one acceptance step (verify.StepTimeout).
	staticCheckTimeout = 30 * time.Minute
)

// staticRunCommand runs one configured check in the fresh copy. It is a seam for tests, which
// stand a fake command in for the real process; production always runs the command in the session.
var staticRunCommand = func(ctx context.Context, s *sys.Session, command, dir string, opts sys.Options) (sys.Result, error) {
	return s.RunContext(ctx, command, dir, opts)
}

// staticCheck is the result of one configured check.
type staticCheck struct {
	Reused bool     `json:"reused"`
	Name   string   `json:"name"`
	Run    string   `json:"run"`
	Status string   `json:"status"`
	Exit   *int     `json:"exit,omitempty"`
	Paths  []string `json:"paths"`
	Reason string   `json:"reason,omitempty"`
	Output string   `json:"output"`
	Trace  string   `json:"trace"`
	// BaseFails marks an attributable check that fails without the shaped files too.
	BaseFails bool `json:"base_fails,omitempty"`
	// WallMS is the wall time of the run of the check on the candidate in the copy; BaseWallMS is
	// that of the base run when it executed in this gate run. Both are 0 when there was no such run.
	WallMS     int64 `json:"wall_ms"`
	BaseWallMS int64 `json:"base_wall_ms"`
	Retried    bool  `json:"retried,omitempty"`
	FirstExit  *int  `json:"first_exit,omitempty"`
}

type staticFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type staticTimeoutKey struct {
	name       string
	run        string
	lockDigest string
}

type staticTimeoutMemo struct {
	round       int
	preexisting bool
}

type staticTimeoutRefusal struct {
	name  string
	round int // 0 when timed out twice in the current round; >0 when skipped from that earlier round
}

// staticRun is the result of one run of the gate on one candidate.
type staticRun struct {
	Outcome string        `json:"outcome"`
	Dir     string        `json:"dir"`
	Head    string        `json:"head"`
	Tree    string        `json:"tree"`
	SHA256  string        `json:"sha256"`
	Files   []staticFile  `json:"files"`
	Checks  []staticCheck `json:"checks"`
	// CopyMS is the wall time to build the fresh copy and its seeded dependencies; 0 when no copy was made.
	CopyMS int64 `json:"copy_ms"`

	executed bool // a selected check ran, for readiness overlap accounting
	// kept is the prepared copy this run leaves for the session (nil: the copy was removed).
	kept           *staticPreparedCopy
	timeoutRefusal []staticTimeoutRefusal
}

// staticRecord is .kogen/local/static-checks/<slug>.json.
type staticRecord struct {
	Version int `json:"version"`
	staticRun
}

func staticRecordPath(root, slug string) string {
	return filepath.Join(root, ".kogen/local/static-checks", slug+".json")
}

func writeStaticRecord(root, slug string, run *staticRun) error {
	b, err := json.Marshal(staticRecord{1, *run})
	if err != nil {
		return err
	}
	path := staticRecordPath(root, slug)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o666)
}

// staticUnavailableReason is why a finished check says nothing about the files: it timed out
// or exited 126 or 127.
func staticUnavailableReason(res sys.Result) (string, bool) {
	if res.TimedOut {
		return fmt.Sprintf("timed out after %d s", int(staticCheckTimeout.Seconds())), true
	}
	if res.Status == 126 || res.Status == 127 {
		return fmt.Sprintf("exit %d", res.Status), true
	}
	return "", false
}

func isNameByte(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// occurrence returns whether text names path p, and the first location (":<line>[:<column>]")
// that directly follows an occurrence of it. A name is an occurrence of p whose neighbours do not
// continue a longer path.
func occurrence(text, p string) (named bool, location string) {
	for from := 0; from <= len(text)-len(p); {
		i := strings.Index(text[from:], p)
		if i < 0 {
			break
		}
		i += from
		from = i + 1
		end := i + len(p)
		if i > 0 {
			if b := text[i-1]; isNameByte(b) || b == '_' || b == '-' || b == '.' {
				continue
			}
		}
		if end < len(text) {
			b := text[end]
			if isNameByte(b) || b == '_' || b == '-' || b == '/' {
				continue
			}
			if b == '.' && end+1 < len(text) && isNameByte(text[end+1]) {
				continue
			}
		}
		named = true
		if loc := locationAt(text, end); loc != "" {
			return true, loc
		}
	}
	return named, ""
}

// locationAt is ":<line>" or ":<line>:<column>" at text[at:], "" when there is none.
func locationAt(text string, at int) string {
	digits := func(from int) int {
		n := from
		for n < len(text) && text[n] >= '0' && text[n] <= '9' {
			n++
		}
		return n
	}
	if at >= len(text) || text[at] != ':' {
		return ""
	}
	line := digits(at + 1)
	if line == at+1 {
		return ""
	}
	if line < len(text) && text[line] == ':' {
		if col := digits(line + 1); col > line+1 {
			return text[at:col]
		}
	}
	return text[at:line]
}

// namedPaths are the paths of candidates that text names, sorted.
func namedPaths(candidates []string, texts ...string) []string {
	var out []string
	for _, p := range candidates {
		for _, text := range texts {
			if named, _ := occurrence(text, p); named {
				out = append(out, p)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// staticEntries are the entries of the paths: p:<line>[:<column>] from the first located
// occurrence in the output, else in the trace, else p alone.
func staticEntries(paths []string, output, trace string) []string {
	entries := make([]string, 0, len(paths))
	for _, p := range paths {
		entry := p
		for _, text := range []string{output, trace} {
			if _, loc := occurrence(text, p); loc != "" {
				entry = p + loc
				break
			}
		}
		entries = append(entries, entry)
	}
	return entries
}

// newlyLocated are the entries p:<line>[:<column>], in the order of paths, of those paths that
// output locates and base does not, each with its first location in output.
func newlyLocated(paths []string, output, base string) []string {
	var entries []string
	for _, p := range paths {
		_, loc := occurrence(output, p)
		_, baseLoc := occurrence(base, p)
		if loc != "" && baseLoc == "" {
			entries = append(entries, p+loc)
		}
	}
	return entries
}

// staticGateRunner runs the gate for one session and checkout.
type staticGateRunner struct {
	s          *sys.Session
	repo       *git.Repo
	rd         *verify.Readiness
	cfg        *project.Config
	root       string
	ledgerRoot string
	slug       string
	progress   func(string)
	// judged receives the lines of failed checks; Shape sets it to print them without its elapsed-time suffix.
	judged   func(string)
	redact   *verify.Redactor
	base     *staticBaseMemo
	passes   map[staticPassKey]staticPass
	timeouts map[staticTimeoutKey]staticTimeoutMemo
	round    int
	// waitAlone waits for concurrent model checks and readiness to finish before repeating a
	// timed-out check alone.
	waitAlone func()
	// now is the shaping clock and uncharged receives the wall time of a timed-out check on it;
	// both nil (Approve) measure and record nothing.
	now       func() time.Time
	uncharged func(time.Duration)
	// timedOut receives the name of a check that ended in a timeout.
	timedOut func(string)
	// keepCopy marks a Shape session: the prepared copy is kept for the next round instead of
	// removed at the end of the run. kept is the copy the session holds; Approve keeps none.
	keepCopy bool
	kept     *staticPreparedCopy
}

// staticLockNames are the lockfiles and manifests the build cache of verify keys on.
var staticLockNames = []string{"mix.lock", "package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml", "go.sum", "Cargo.lock",
	"mix.exs", "package.json", "go.mod", "Cargo.toml", ".tool-versions", ".mise.toml", ".nvmrc", ".node-version", ".go-version"}

// lockDigest is a digest of the contents of the lockfiles and manifests (at every depth) of the
// materialized candidate in dir; it does not depend on any toolchain version.
func lockDigest(dir string, paths []string) string {
	var files []string
	for _, p := range paths {
		if slices.Contains(staticLockNames, filepath.Base(p)) {
			files = append(files, p)
		}
	}
	sort.Strings(files)
	h := sha256.New()
	for _, p := range files {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil {
			fmt.Fprintf(h, "%s\x00unreadable\x00", p)
			continue
		}
		sum := sha256.Sum256(b)
		fmt.Fprintf(h, "%s\x00%x\x00", p, sum)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// shapingNow is the shaping clock's time, the real clock's when the runner has none.
func (g *staticGateRunner) shapingNow() time.Time {
	if g.now != nil {
		return g.now()
	}
	return time.Now()
}

func newStaticGateRunner(s *sys.Session, repo *git.Repo, rd *verify.Readiness, cfg *project.Config, root, slug string, progress func(string)) *staticGateRunner {
	home := s.Getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return &staticGateRunner{s: s, repo: repo, rd: rd, cfg: cfg, root: root, slug: slug, progress: progress, judged: progress, redact: verify.NewRedactor(s.Env, home), base: loadStaticBase(root, slug)}
}

// bounded is command output as feedback and evidence carry it: redacted, then cut.
func (g *staticGateRunner) bounded(text string) string {
	return verify.Diagnostic(g.redact.Redact(text))
}

// shapedFiles are the regular files under the Intent's folder and its acceptance paths, sorted.
func (g *staticGateRunner) shapedFiles() ([]string, error) {
	var files []string
	dir := filepath.Join(g.root, project.IntentDir(g.slug))
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == dir && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.Type().IsRegular() {
			if rel, err := filepath.Rel(g.root, path); err == nil {
				files = append(files, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if intent, err := project.LoadIntent(g.root, g.slug); err == nil {
		for _, p := range intent.Acceptance {
			if !filepath.IsLocal(p) {
				continue
			}
			if fi, err := os.Lstat(filepath.Join(g.root, p)); err == nil && fi.Mode().IsRegular() {
				files = append(files, p)
			}
		}
	}
	sort.Strings(files)
	return slices.Compact(files), nil
}

// baseTreeID identifies what a base run sees: the files of the candidate tree without the files the
// package adds (a replaced file stays, as the tree holds it), by mode, object and path. It is a
// pure function of that content.
func (g *staticGateRunner) baseTreeID(tree string, addedPaths []string) (string, error) {
	entries, err := g.repo.TreeEntries(tree)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, e := range entries {
		if slices.Contains(addedPaths, e.Path) {
			continue
		}
		fmt.Fprintf(h, "%s %s %s %s\x00", e.Mode, e.Type, e.Object, e.Path)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// staticBase is the raw outcome of one check's base run (on the repository as it was before the
// package).
type staticBase struct {
	Name     string `json:"name"`
	Run      string `json:"run"`
	Tree     string `json:"tree"`
	Status   int    `json:"status"`
	Output   string `json:"output"`
	TimedOut bool   `json:"timed_out,omitempty"`
}

// staticBaseMemo holds base-run results keyed by check name, check command and base tree. It is
// kept in .kogen/local/static-base/<slug>.json so later Shape rounds and Approve reuse it; an
// entry for another name, command or tree is never matched. A nil memo remembers nothing.
type staticBaseMemo struct {
	path    string
	entries []staticBase
}

func staticBasePath(root, slug string) string {
	return filepath.Join(root, ".kogen/local/static-base", slug+".json")
}

func loadStaticBase(root, slug string) *staticBaseMemo {
	m := &staticBaseMemo{path: staticBasePath(root, slug)}
	if b, err := os.ReadFile(m.path); err == nil {
		var rec struct {
			Version int          `json:"version"`
			Entries []staticBase `json:"entries"`
		}
		if json.Unmarshal(b, &rec) == nil && rec.Version == 1 {
			m.entries = rec.Entries
		}
	}
	return m
}

func (m *staticBaseMemo) lookup(name, run, tree string) (sys.Result, bool) {
	if m == nil {
		return sys.Result{}, false
	}
	for _, e := range m.entries {
		if e.Name == name && e.Run == run && e.Tree == tree {
			return sys.Result{Status: e.Status, Output: e.Output, TimedOut: e.TimedOut}, true
		}
	}
	return sys.Result{}, false
}

// store remembers a base run (including a timeout).
// The retained output is redacted; a failure to write only costs the reuse.
func (m *staticBaseMemo) store(name, run, tree string, res sys.Result, redact *verify.Redactor) {
	if m == nil {
		return
	}
	m.entries = slices.DeleteFunc(m.entries, func(e staticBase) bool { return e.Name == name && e.Run == run })
	m.entries = append(m.entries, staticBase{Name: name, Run: run, Tree: tree, Status: res.Status, Output: redact.Redact(res.Output), TimedOut: res.TimedOut})
	b, err := json.Marshal(struct {
		Version int          `json:"version"`
		Entries []staticBase `json:"entries"`
	}{1, m.entries})
	if err != nil || os.MkdirAll(filepath.Dir(m.path), 0o755) != nil {
		return
	}
	_ = os.WriteFile(m.path, append(b, '\n'), 0o666)
}

// shapedCopy is the shaped files as the copy holds them.
type shapedCopy struct {
	path    string
	content []byte
	mode    fs.FileMode
	sum     string
}

func readShaped(dir string, paths []string) ([]shapedCopy, error) {
	var out []shapedCopy
	for _, p := range paths {
		file := filepath.Join(dir, p)
		fi, err := os.Lstat(file)
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		out = append(out, shapedCopy{p, b, fi.Mode().Perm(), hex.EncodeToString(sum[:])})
	}
	return out, nil
}

// without runs fn with dir as it was before the package: the shaped files are removed (empty
// folders stay) and putBack returns the replaced ones to their original content and mode. It then
// writes the shaped files back with their bytes and mode and verifies their SHA-256.
func without(dir string, shaped []shapedCopy, putBack, fn func() error) error {
	for _, f := range shaped {
		if err := os.Remove(filepath.Join(dir, f.path)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if putBack != nil {
		if err := putBack(); err != nil {
			return err
		}
	}
	runErr := fn()
	var errs []error
	errs = append(errs, runErr)
	for _, f := range shaped {
		file := filepath.Join(dir, f.path)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			errs = append(errs, err)
			continue
		}
		// An original may be a symlink, which a write would follow.
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
			continue
		}
		if err := os.WriteFile(file, f.content, f.mode); err != nil {
			errs = append(errs, err)
			continue
		}
		if err := os.Chmod(file, f.mode); err != nil {
			errs = append(errs, err)
			continue
		}
		b, err := os.ReadFile(file)
		sum := sha256.Sum256(b)
		if err != nil || hex.EncodeToString(sum[:]) != f.sum {
			errs = append(errs, fmt.Errorf("static checks: %s was not restored in the copy", f.path))
		}
	}
	return errors.Join(errs...)
}

// staticPreparedCopy is the static-check copy one Shape session keeps between rounds: the
// directory, the head and candidate tree it holds, the lockfile digest at its last setup and the
// build-cache key its outputs are kept under when it is released. Nothing of it is persisted.
type staticPreparedCopy struct {
	dir         string
	head        string
	tree        string
	setupDigest string
	buildKey    string
}

// releaseStaticCopy keeps the build outputs of a prepared copy in the run's cache and removes it.
func releaseStaticCopy(rd *verify.Readiness, c *staticPreparedCopy) {
	if c == nil {
		return
	}
	rd.KeepBuild(c.buildKey, c.dir)
	os.RemoveAll(c.dir)
}

// updateKeptCopy applies the added, changed, removed and mode-changed files of the diff between
// the kept copy's candidate tree and tree to the kept directory, then verifies that the directory
// equals tree as a fresh Materialize holds it. It returns the number of changed files and the
// paths of tree. Any doubt is an error; the caller then makes a fresh copy.
func (g *staticGateRunner) updateKeptCopy(tree string) (int, []string, error) {
	oldEntries, err := g.repo.TreeEntries(g.kept.tree)
	if err != nil {
		return 0, nil, err
	}
	if err := g.verifyKeptCopy(g.kept.dir, oldEntries); err != nil {
		return 0, nil, err
	}
	newEntries, err := g.repo.TreeEntries(tree)
	if err != nil {
		return 0, nil, err
	}
	old := make(map[string]git.TreeEntry, len(oldEntries))
	for _, e := range oldEntries {
		old[e.Path] = e
	}
	fresh := make(map[string]git.TreeEntry, len(newEntries))
	treePaths := make([]string, 0, len(newEntries))
	n := 0
	for _, e := range newEntries {
		fresh[e.Path] = e
		treePaths = append(treePaths, e.Path)
		if prev, ok := old[e.Path]; ok && prev == e {
			continue
		}
		if err := g.applyTreeEntry(g.kept.dir, e); err != nil {
			return 0, nil, err
		}
		n++
	}
	for p := range old {
		if _, ok := fresh[p]; ok {
			continue
		}
		target, err := copyTarget(g.kept.dir, p)
		if err != nil {
			return 0, nil, err
		}
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return 0, nil, err
		}
		n++
	}
	if err := g.verifyKeptCopy(g.kept.dir, newEntries); err != nil {
		return 0, nil, err
	}
	return n, treePaths, nil
}

// copyTarget is the place of a tree path inside the kept copy; a path that is not local, names
// .git or passes through a symlink is a doubt.
func copyTarget(dir, p string) (string, error) {
	if !filepath.IsLocal(p) || slices.Contains(strings.Split(p, "/"), ".git") {
		return "", fmt.Errorf("static checks: unsafe path %q in the candidate tree", p)
	}
	target := filepath.Join(dir, filepath.FromSlash(p))
	for parent := filepath.Dir(target); parent != dir; parent = filepath.Dir(parent) {
		fi, err := os.Lstat(parent)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !fi.IsDir() {
			return "", fmt.Errorf("static checks: %s is not a directory in the prepared copy", parent)
		}
	}
	return target, nil
}

// applyTreeEntry writes one added or changed entry of the candidate tree into the kept copy with
// its exact bytes and mode.
func (g *staticGateRunner) applyTreeEntry(dir string, e git.TreeEntry) error {
	target, err := copyTarget(dir, e.Path)
	if err != nil {
		return err
	}
	var mode fs.FileMode
	switch {
	case e.Type == "blob" && e.Mode == "120000":
	case e.Type == "blob" && e.Mode == "100644":
		mode = 0o644
	case e.Type == "blob" && e.Mode == "100755":
		mode = 0o755
	default:
		return fmt.Errorf("static checks: unsupported tree entry %s %s at %s", e.Mode, e.Type, e.Path)
	}
	content, err := g.repo.OK("cat-file", "blob", e.Object)
	if err != nil {
		return err
	}
	if fi, err := os.Lstat(target); err == nil {
		if fi.IsDir() {
			return fmt.Errorf("static checks: %s is a directory in the prepared copy", e.Path)
		}
		if err := os.Remove(target); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if e.Mode == "120000" {
		return os.Symlink(content, target)
	}
	if err := os.WriteFile(target, []byte(content), mode); err != nil {
		return err
	}
	return os.Chmod(target, mode)
}

func (g *staticGateRunner) ignoredPaths(dir string) (map[string]bool, error) {
	out, err := g.repo.At(dir).OK("ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return nil, err
	}
	ignored := map[string]bool{".git": true}
	for _, rel := range strings.Split(out, "\x00") {
		if rel = strings.TrimSuffix(rel, "/"); rel != "" {
			ignored[rel] = true
		}
	}
	return ignored, nil
}

func treeEntryMatches(format, p string, e git.TreeEntry) bool {
	fi, err := os.Lstat(p)
	if err != nil {
		return false
	}
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		target, err := os.Readlink(p)
		if err != nil {
			return false
		}
		return e.Mode == "120000" && e.Type == "blob" && blobObjectID(format, []byte(target)) == e.Object
	case fi.Mode().IsRegular():
		b, err := os.ReadFile(p)
		if err != nil {
			return false
		}
		mode := fs.FileMode(0o644)
		if e.Mode == "100755" {
			mode = 0o755
		}
		return e.Type == "blob" && e.Mode != "120000" && fi.Mode().Perm() == mode && blobObjectID(format, b) == e.Object
	default:
		return false
	}
}

func (g *staticGateRunner) restoreTreeCopy(dir, tree string) error {
	entries, err := g.repo.TreeEntries(tree)
	if err != nil {
		return err
	}
	format, err := g.repo.ObjectFormat()
	if err != nil {
		return err
	}
	if format != "sha1" && format != "sha256" {
		return fmt.Errorf("static checks: unknown object format %q", format)
	}
	ignored, err := g.ignoredPaths(dir)
	if err != nil {
		return err
	}
	want := make(map[string]git.TreeEntry, len(entries))
	for _, e := range entries {
		want[e.Path] = e
	}
	var extraFiles []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if ignored[rel] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if _, ok := want[rel]; !ok {
			extraFiles = append(extraFiles, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, p := range extraFiles {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for _, e := range entries {
		target, err := copyTarget(dir, e.Path)
		if err != nil {
			return err
		}
		if treeEntryMatches(format, target, e) {
			continue
		}
		if fi, err := os.Lstat(target); err == nil && fi.IsDir() {
			if err := os.RemoveAll(target); err != nil {
				return err
			}
		}
		if err := g.applyTreeEntry(dir, e); err != nil {
			return err
		}
	}
	return g.verifyKeptCopy(dir, entries)
}

// verifyKeptCopy compares the kept copy with the candidate tree: the same file list, bytes and
// modes outside .git and the ignored paths, as a fresh Materialize holds them.
func (g *staticGateRunner) verifyKeptCopy(dir string, entries []git.TreeEntry) error {
	format, err := g.repo.ObjectFormat()
	if err != nil {
		return err
	}
	if format != "sha1" && format != "sha256" {
		return fmt.Errorf("static checks: unknown object format %q", format)
	}
	ignored, err := g.ignoredPaths(dir)
	if err != nil {
		return err
	}
	want := make(map[string]git.TreeEntry, len(entries))
	for _, e := range entries {
		want[e.Path] = e
	}
	seen := make(map[string]bool, len(entries))
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if ignored[rel] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		e, ok := want[rel]
		if !ok {
			return fmt.Errorf("static checks: %s is not in the candidate tree", rel)
		}
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			if e.Mode != "120000" || e.Type != "blob" || blobObjectID(format, []byte(target)) != e.Object {
				return fmt.Errorf("static checks: %s differs from the candidate tree", rel)
			}
		case d.Type().IsRegular():
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			fi, err := d.Info()
			if err != nil {
				return err
			}
			mode := fs.FileMode(0o644)
			if e.Mode == "100755" {
				mode = 0o755
			}
			if e.Type != "blob" || e.Mode == "120000" || fi.Mode().Perm() != mode || blobObjectID(format, b) != e.Object {
				return fmt.Errorf("static checks: %s differs from the candidate tree", rel)
			}
		default:
			return fmt.Errorf("static checks: %s is not a file in the prepared copy", rel)
		}
		seen[rel] = true
		return nil
	})
	if err != nil {
		return err
	}
	for p := range want {
		if !seen[p] {
			return fmt.Errorf("static checks: %s is missing from the prepared copy", p)
		}
	}
	return nil
}

// blobObjectID is the Git object id of content as a blob in the repository's object format.
func blobObjectID(format string, content []byte) string {
	header := fmt.Sprintf("blob %d\x00", len(content))
	if format == "sha256" {
		h := sha256.New()
		h.Write([]byte(header))
		h.Write(content)
		return hex.EncodeToString(h.Sum(nil))
	}
	h := sha1.New()
	h.Write([]byte(header))
	h.Write(content)
	return hex.EncodeToString(h.Sum(nil))
}

// staticStarted is what one started command of a check gave.
type staticStarted struct {
	res    sys.Result
	err    error
	wallMS int64
	// timedOutAfter is the shaping time from the start of the check's block to the end of a
	// timed-out command; 0 for any other.
	timedOutAfter time.Duration
}

func staticCheckEnv(s *sys.Session, tools verify.Tools) (map[string]string, *sys.Session) {
	env := tools.Env()
	if s == nil {
		return env, nil
	}
	for _, entry := range s.Env {
		if k, _, ok := strings.Cut(entry, "="); ok && k == "FORCE_COLOR" {
			return env, s
		}
	}
	if env == nil {
		env = map[string]string{}
	}
	env["NO_COLOR"] = "1"
	keyEnv := make([]string, 0, len(s.Env)+1)
	for _, entry := range s.Env {
		if k, _, ok := strings.Cut(entry, "="); ok && k == "NO_COLOR" {
			continue
		}
		keyEnv = append(keyEnv, entry)
	}
	keyEnv = append(keyEnv, "NO_COLOR=1")
	return env, sys.NewWith(keyEnv, s.Cwd)
}

var repoSuiteCheck = regexp.MustCompile(`(?:^|[\s;&|(\x60])(?:(?:go|cargo|dotnet|mix|deno|bun)\s+test|(?:npm|pnpm|yarn)\s+(?:run\s+)?(?:test|spec)|g?make(?:\s+(?:-C\s+[^\s;&|()\x60]+|-(?:[^\sC;&|()\x60][^\s;&|()\x60]*|C[^\s;&|()\x60]+)?|[^\s;&|()\x60-][^\s;&|()\x60]*))*\s+(?:tests?|specs?|check|ci|verify)|pytest|jest|vitest|mocha|rspec|(?:\./)?(?:bin/)?(?:rails|rake)\s+test(?::[\w:.-]+)?|(?:(?:sh|bash)\s+)?(?:\./)?spec/check\.sh|(?:[^\s;&|()\x60]*/)?validate_(?:repo|release|all)\.py)(?:$|[\s;&|)\x60])`)

func isStandaloneSuiteCommand(command string) bool {
	trimmed := strings.TrimSpace(command)
	return trimmed == "sh test/suite.sh" || trimmed == "bash test/suite.sh" || trimmed == "./test/suite.sh"
}

func onlyAcceptanceStepFiles(paths []string, intentDir, stepsDir string) bool {
	if stepsDir == "" {
		return false
	}
	stepsPrefix := strings.TrimSuffix(filepath.ToSlash(stepsDir), "/") + "/"
	intentPrefix := strings.TrimSuffix(filepath.ToSlash(intentDir), "/") + "/"
	sawStep := false
	for _, p := range paths {
		p = filepath.ToSlash(p)
		switch {
		case strings.HasPrefix(p, stepsPrefix):
			sawStep = true
		case strings.HasPrefix(p, intentPrefix):
		default:
			return false
		}
	}
	return sawStep
}

func commandReferencesShaped(command, stepsDir string, shapedPaths []string) bool {
	stepsPrefix := strings.TrimSuffix(filepath.ToSlash(stepsDir), "/") + "/"
	if strings.Contains(command, stepsPrefix) {
		return true
	}
	if named, _ := occurrence(command, strings.TrimSuffix(stepsPrefix, "/")); named {
		return true
	}
	for _, p := range shapedPaths {
		if named, _ := occurrence(command, p); named {
			return true
		}
	}
	return false
}

func isUnrelatedRepoSuiteCheck(command, stepsDir string, shapedPaths []string) bool {
	if commandReferencesShaped(command, stepsDir, shapedPaths) {
		return false
	}
	return isStandaloneSuiteCommand(command) || repoSuiteCheck.MatchString(command)
}

const staticSkippedReason = "repository-wide test or spec suite does not exercise shaped acceptance step files"

// run checks the candidate tree: sha is the hash of the package it holds.
func (g *staticGateRunner) run(ctx context.Context, head, tree, sha string) (*staticRun, error) {
	run := &staticRun{Head: head, Tree: tree, SHA256: sha, Files: []staticFile{}, Checks: []staticCheck{}}
	paths, err := g.shapedFiles()
	if err != nil {
		return nil, err
	}
	stepsDir := ""
	if g.cfg.Acceptance != nil {
		stepsDir = g.cfg.Acceptance.StepsDir
	}
	skipUnrelated := onlyAcceptanceStepFiles(paths, project.IntentDir(g.slug), stepsDir)
	var selected []string
	for _, c := range g.cfg.Checks {
		sc := staticCheck{Name: c.Name, Run: c.Run, Paths: []string{}}
		if skipUnrelated && isUnrelatedRepoSuiteCheck(c.Run, stepsDir, paths) {
			sc.Status = staticNotRun
			sc.Reason = staticSkippedReason
		} else {
			selected = append(selected, c.Name)
		}
		run.Checks = append(run.Checks, sc)
	}
	if len(selected) == 0 {
		g.progress("kogen: no configured static check applies to the shaped files")
		shaped, err := readShaped(g.root, paths)
		if err != nil {
			return nil, err
		}
		for _, f := range shaped {
			run.Files = append(run.Files, staticFile{f.path, f.sum})
		}
		for _, c := range run.Checks {
			if c.Status == staticNotRun {
				g.progress(fmt.Sprintf("kogen: static check %s skipped: %s", c.Name, c.Reason))
			}
		}
		run.Outcome = staticNone
		return run, nil
	}
	var tools verify.Tools
	if g.rd != nil {
		tools = g.rd.Tools
	}
	checkEnv, keySession := staticCheckEnv(g.s, tools)
	ledgerRoot := g.ledgerRoot
	if ledgerRoot == "" {
		ledgerRoot = g.root
	}
	hostHome := ""
	if tree != "" && keySession != nil && keySession.Getenv("KOGEN_BASELINE_REUSE") != "off" {
		if h := keySession.Getenv("HOME"); h != "" && filepath.IsAbs(h) {
			hostHome = h
		}
	}
	var hostEnvs []string
	var hostSnapReady bool
	var hostSnap verify.ReuseSnapshot
	hostSnapKey := func(command string) string {
		if !hostSnapReady {
			hostSnap = verify.NewReuseSnapshot(keySession, tools, tree, g.root)
			hostSnapReady = true
		}
		return hostSnap.Key(command)
	}
	if hostHome != "" {
		toolchain := verify.ToolchainIdentity(verify.CommandEnv(keySession, tools))
		hostEnvs = make([]string, len(g.cfg.Checks))
		for i, c := range g.cfg.Checks {
			hostEnvs[i] = verify.CheckEnvironment(toolchain, c)
		}
	}
	keys := g.reusePasses(run)
	if hostHome != "" {
		for i := range run.Checks {
			c := &run.Checks[i]
			if c.Status == staticNotRun || c.Reused {
				continue
			}
			key := verify.CheckKey(c.Name, c.Run, tree, hostEnvs[i])
			path := verify.HostCheckLedgerPath(hostHome, ledgerRoot, key)
			if path == "" {
				continue
			}
			if _, err := os.Stat(path); err != nil {
				continue
			}
			if rec, ok := verify.HostCheckLedgerFind(hostHome, ledgerRoot, g.cfg.Checks[i], tree, hostEnvs[i], hostSnapKey(c.Run)); ok {
				zero := 0
				c.Status = staticPassed
				c.Exit = &zero
				c.Output = g.bounded(rec.Output)
				c.Reused, c.WallMS, c.BaseWallMS = true, 0, 0
				if keys[i].tree != "" && g.passes != nil {
					g.passes[keys[i]] = staticPass{*c, g.round}
				}
				g.progress(fmt.Sprintf("kogen: static check %s reused from host ledger", c.Name))
			}
		}
	}
	selected = selected[:0]
	for _, c := range run.Checks {
		if c.Status == staticNotRun {
			g.progress(fmt.Sprintf("kogen: static check %s skipped: %s", c.Name, c.Reason))
		} else if !c.Reused {
			selected = append(selected, c.Name)
		}
	}
	if len(selected) == 0 {
		run.Outcome, run.kept = staticChecked, g.kept
		run.Files, err = g.staticTreeFiles(tree, paths)
		return run, err
	}
	copyStart := time.Now()
	var dir string
	var allPaths []string
	var lockDig string
	reusedCopy := false
	keepFresh := false
	if g.kept != nil {
		if g.kept.head == head {
			n, treePaths, err := g.updateKeptCopy(tree)
			if err == nil {
				reusedCopy = true
				dir, allPaths = g.kept.dir, treePaths
				plural := "s"
				if n == 1 {
					plural = ""
				}
				g.progress(fmt.Sprintf("kogen: static checks: the prepared copy was updated by diff for %d file%s", n, plural))
				if digest := lockDigest(dir, allPaths); digest != g.kept.setupDigest {
					g.progress("kogen: static checks: setup ran again because the lockfile digest changed")
					key := g.rd.SeedBuild(g.s, dir, g.slug, allPaths)
					if err := g.rd.Setup(ctx, g.s, dir, false); err != nil {
						return nil, err
					}
					g.kept.setupDigest, g.kept.buildKey = digest, key
				}
				lockDig = g.kept.setupDigest
				g.kept.tree = tree
				run.kept = g.kept
			}
		}
		if !reusedCopy {
			g.progress("kogen: static checks: the prepared copy could not be reused; using a fresh copy")
		}
	}
	if !reusedCopy {
		g.progress("kogen: running static checks on the shaped files in a fresh copy: " + strings.Join(selected, ", "))
		dir = sys.TmpPath("kogen-static")
		remove := true
		defer func() {
			if remove && !keepFresh {
				os.RemoveAll(dir)
			}
		}()
		mat, err := g.repo.Materialize(tree, dir)
		if err != nil {
			return nil, err
		}
		allPaths = mat.Paths
		_ = verify.SeedIgnored(g.root, dir)
		// Build outputs a readiness check of this package left in the run's cache (same lockfiles and
		// toolchain only), so the copy does not compile the dependencies again.
		key := g.rd.SeedBuild(g.s, dir, g.slug, mat.Paths)
		defer func() {
			if remove && !keepFresh {
				g.rd.KeepBuild(key, dir) // runs before the copy is removed
			}
		}()
		digest := lockDigest(dir, allPaths)
		lockDig = digest
		if err := g.rd.Setup(ctx, g.s, dir, false); err != nil {
			return nil, err
		}
		if g.keepCopy {
			run.kept = &staticPreparedCopy{dir: dir, head: head, tree: tree, setupDigest: digest, buildKey: key}
		}
	}
	run.Dir = dir
	run.CopyMS = time.Since(copyStart).Milliseconds()
	shaped, err := readShaped(dir, paths)
	if err != nil {
		return nil, err
	}
	shapedPaths := make([]string, len(shaped))
	addedPaths := make([]string, 0, len(shaped))
	for i, f := range shaped {
		shapedPaths[i] = f.path
		addedPaths = append(addedPaths, f.path)
		run.Files = append(run.Files, staticFile{f.path, f.sum})
	}
	var others []string
	for _, p := range allPaths {
		if !slices.Contains(shapedPaths, p) {
			others = append(others, p)
		}
	}
	opts := sys.Options{Env: checkEnv, Timeout: staticCheckTimeout, KillGroupOnExit: true}
	baseTree := ""
	var toRepeat []int
	newlyPassed := map[int]string{}
	usedWithout := false

	evaluateResult := func(i int, c *staticCheck, res sys.Result, reportUnavailable, allowConfirm bool) error {
		exit := res.Status
		c.Exit = &exit
		c.Output = g.bounded(res.Output)
		if reason, unavailable := staticUnavailableReason(res); unavailable {
			c.Status, c.Reason = staticUnavailable, reason
			if reportUnavailable {
				g.progress(fmt.Sprintf("kogen: static check %s unavailable: %s; the shaped files are not established by this check", c.Name, reason))
			}
			return nil
		}
		if res.Status == 0 {
			c.Status = staticPassed
			if keys[i].tree != "" && g.passes != nil {
				g.passes[keys[i]] = staticPass{*c, g.round}
			}
			if hostHome != "" {
				newlyPassed[i] = g.redact.Redact(res.Output)
			}
			g.progress(fmt.Sprintf("kogen: static check %s passed", c.Name))
			return nil
		}
		if baseTree == "" {
			var err error
			if baseTree, err = g.baseTreeID(tree, addedPaths); err != nil {
				return err
			}
		}
		baseline, baseReused := g.base.lookup(c.Name, c.Run, baseTree)
		if !baseReused {
			usedWithout = true
			baseStart := time.Now()
			if err := without(dir, shaped, nil, func() (err error) {
				baseline, err = staticRunCommand(ctx, g.s, c.Run, dir, opts)
				return err
			}); err != nil {
				return err
			}
			c.BaseWallMS = time.Since(baseStart).Milliseconds()
			g.base.store(c.Name, c.Run, baseTree, baseline, g.redact)
		}
		reusedMark := ""
		if baseReused {
			reusedMark = " (base result reused)"
		}
		_, baselineUnavailable := staticUnavailableReason(baseline)
		var newly []string
		if baseline.Status != 0 && !baselineUnavailable {
			// The full outputs, both redacted as the stored base output is.
			newly = newlyLocated(shapedPaths, g.redact.Redact(res.Output), g.redact.Redact(baseline.Output))
		}
		c.BaseFails = len(newly) > 0
		if !c.BaseFails && (baseline.Status != 0 || baselineUnavailable) {
			c.Status = staticPreexisting
			c.Paths = staticEntries(namedPaths(others, res.Output), res.Output, "")
			g.judged(fmt.Sprintf("kogen: static check %s failed (exit %d) without the shaped files too%s: pre-existing failure in %s; the shaped files are not established by this check", c.Name, res.Status, reusedMark, listOr(c.Paths, "(no path named)")))
			return nil
		}
		c.Status = staticAttributable
		suffix := ""
		if c.BaseFails {
			c.Paths, suffix = newly, "; it fails without the shaped files too"
		} else {
			c.Paths = staticEntries(namedPaths(shapedPaths, res.Output), res.Output, "")
		}
		if allowConfirm && !c.BaseFails && len(c.Paths) == 0 {
			if err := g.restoreTreeCopy(dir, tree); err != nil {
				return err
			}
			firstExit := res.Status
			retryStart := time.Now()
			second, err := staticRunCommand(ctx, g.s, c.Run, dir, opts)
			if err != nil {
				return err
			}
			c.WallMS += time.Since(retryStart).Milliseconds()
			c.Retried = true
			c.FirstExit = &firstExit
			secondExit := second.Status
			c.Exit = &secondExit
			c.Output = g.bounded(second.Output)
			if second.Status == 0 && !second.TimedOut {
				c.Status = staticPassed
				c.Paths = []string{}
				if keys[i].tree != "" && g.passes != nil {
					g.passes[keys[i]] = staticPass{*c, g.round}
				}
				if hostHome != "" {
					newlyPassed[i] = g.redact.Redact(second.Output)
				}
				g.progress(fmt.Sprintf("kogen: static check %s failed once (exit %d) and passed on a second run of the same files: not refused", c.Name, res.Status))
				return nil
			}
			c.Paths = staticEntries(namedPaths(shapedPaths, second.Output), second.Output, "")
			listed := c.Paths
			if len(listed) == 0 {
				listed = shapedPaths
			}
			g.judged(fmt.Sprintf("kogen: static check %s failed (exit %d) because of the shaped files%s: %s%s", c.Name, second.Status, reusedMark, listOr(listed, "(not named by the check)"), suffix))
			return nil
		}
		listed := c.Paths
		if len(listed) == 0 {
			listed = shapedPaths
		}
		g.judged(fmt.Sprintf("kogen: static check %s failed (exit %d) because of the shaped files%s: %s%s", c.Name, res.Status, reusedMark, listOr(listed, "(not named by the check)"), suffix))
		return nil
	}

	// A block is the adjacent checks of one parallel_group, or one check with no group. Its due
	// checks start together; once all have ended they are judged one by one in configured order,
	// so a base run never changes the copy under a running command.
	for first, next := 0, 0; first < len(run.Checks); first = next {
		group := g.cfg.Checks[first].ParallelGroup
		for next = first + 1; next < len(run.Checks); next++ {
			if group != "" {
				if g.cfg.Checks[next].ParallelGroup != group {
					break
				}
			} else if !verify.IndependentGo(g.cfg.Checks[first].Run, g.s) || g.cfg.Checks[next].ParallelGroup != "" || !verify.IndependentGo(g.cfg.Checks[next].Run, g.s) {
				break
			}
		}
		started := make([]*staticStarted, next-first) // nil: reused or skipped
		var wg sync.WaitGroup
		shapingStart := g.shapingNow()
		for i := first; i < next; i++ {
			c := run.Checks[i]
			if _, skipped := g.timeouts[staticTimeoutKey{c.Name, c.Run, lockDig}]; c.Status == staticNotRun || c.Reused || skipped {
				continue
			}
			run.executed = true
			r := &staticStarted{}
			started[i-first] = r
			wg.Go(func() {
				checkStart := time.Now()
				r.res, r.err = staticRunCommand(ctx, g.s, c.Run, dir, opts)
				r.wallMS = time.Since(checkStart).Milliseconds()
				if r.res.TimedOut {
					r.timedOutAfter = g.shapingNow().Sub(shapingStart)
				}
			})
		}
		wg.Wait()

		// The timed-out commands of a block overlapped, so their time counts once.
		var timedOutAfter time.Duration
		for _, r := range started {
			if r != nil {
				timedOutAfter = max(timedOutAfter, r.timedOutAfter)
			}
		}
		if timedOutAfter > 0 && g.uncharged != nil {
			g.uncharged(min(timedOutAfter, staticCheckTimeout))
		}

		for i := first; i < next; i++ {
			c := &run.Checks[i]
			if c.Status == staticNotRun || c.Reused {
				continue
			}
			r := started[i-first]
			if r == nil {
				prev := g.timeouts[staticTimeoutKey{c.Name, c.Run, lockDig}]
				c.Reason = fmt.Sprintf("timed out after %d s in round %d; not run again in this session", int(staticCheckTimeout.Seconds()), prev.round)
				if prev.preexisting {
					c.Status = staticPreexisting
					g.progress(fmt.Sprintf("kogen: static check %s preexisting: %s", c.Name, c.Reason))
				} else {
					c.Status = staticUnavailable
					g.progress(fmt.Sprintf("kogen: static check %s unavailable: %s", c.Name, c.Reason))
					run.timeoutRefusal = append(run.timeoutRefusal, staticTimeoutRefusal{name: c.Name, round: prev.round})
				}
				continue
			}
			if r.err != nil {
				return nil, r.err
			}
			c.WallMS = r.wallMS
			if r.res.TimedOut && g.timeouts == nil && g.timedOut != nil {
				g.timedOut(c.Name)
			}
			if err := evaluateResult(i, c, r.res, true, true); err != nil {
				return nil, err
			}
			if r.res.TimedOut && g.timeouts != nil {
				toRepeat = append(toRepeat, i)
			}
		}
	}

	if len(toRepeat) > 0 {
		if g.waitAlone != nil {
			g.waitAlone()
		}
		for _, i := range toRepeat {
			c := &run.Checks[i]
			c.Status, c.Reason, c.Paths, c.Exit, c.Output, c.BaseWallMS = "", "", []string{}, nil, "", 0
			checkStart := time.Now()
			shapingStart := g.shapingNow()
			res, err := staticRunCommand(ctx, g.s, c.Run, dir, opts)
			if err != nil {
				return nil, err
			}
			c.WallMS = time.Since(checkStart).Milliseconds()
			if res.TimedOut && g.timedOut != nil {
				g.timedOut(c.Name)
			}
			if g.uncharged != nil {
				g.uncharged(min(g.shapingNow().Sub(shapingStart), staticCheckTimeout))
			}
			if err := evaluateResult(i, c, res, false, false); err != nil {
				return nil, err
			}
			if res.TimedOut {
				if baseTree == "" {
					var err error
					if baseTree, err = g.baseTreeID(tree, addedPaths); err != nil {
						return nil, err
					}
				}
				baseline, baseReused := g.base.lookup(c.Name, c.Run, baseTree)
				if !baseReused {
					usedWithout = true
					baseStart := time.Now()
					baseShapingStart := g.shapingNow()
					if err := without(dir, shaped, nil, func() (err error) {
						baseline, err = staticRunCommand(ctx, g.s, c.Run, dir, opts)
						return err
					}); err != nil {
						return nil, err
					}
					c.BaseWallMS = time.Since(baseStart).Milliseconds()
					if g.uncharged != nil {
						g.uncharged(min(g.shapingNow().Sub(baseShapingStart), staticCheckTimeout))
					}
					g.base.store(c.Name, c.Run, baseTree, baseline, g.redact)
				}
				if baseline.TimedOut {
					c.Status = staticPreexisting
					reusedMark := ""
					if baseReused {
						reusedMark = " (base result reused)"
					}
					g.progress(fmt.Sprintf("kogen: static check %s timed out after %d s%s: check cannot finish within the limit on the unchanged repository either; the shaped files are not established by this check", c.Name, int(staticCheckTimeout.Seconds()), reusedMark))
					g.timeouts[staticTimeoutKey{c.Name, c.Run, lockDig}] = staticTimeoutMemo{round: g.round, preexisting: true}
				} else {
					g.timeouts[staticTimeoutKey{c.Name, c.Run, lockDig}] = staticTimeoutMemo{round: g.round, preexisting: false}
					run.timeoutRefusal = append(run.timeoutRefusal, staticTimeoutRefusal{name: c.Name})
				}
			}
		}
	}

	if hostHome != "" && len(newlyPassed) > 0 && !usedWithout {
		afterToolchain := verify.ToolchainIdentity(verify.CommandEnv(keySession, tools))
		envsStable := true
		for i, c := range g.cfg.Checks {
			if verify.CheckEnvironment(afterToolchain, c) != hostEnvs[i] {
				envsStable = false
				break
			}
		}
		if envsStable {
			if entries, err := g.repo.TreeEntries(tree); err == nil && g.verifyKeptCopy(dir, entries) == nil {
				writeSnap := verify.NewReuseSnapshot(keySession, tools, tree, dir)
				for i := range g.cfg.Checks {
					out, ok := newlyPassed[i]
					if !ok || run.Checks[i].Status != staticPassed || run.Checks[i].Reused {
						continue
					}
					c := g.cfg.Checks[i]
					verify.HostCheckLedgerWrite(hostHome, ledgerRoot, verify.CheckLedgerRecord{
						Name:        c.Name,
						Command:     c.Run,
						Tree:        tree,
						Environment: hostEnvs[i],
						Output:      out,
						Snapshot:    writeSnap.Key(c.Run),
					})
				}
			}
		}
	}

	keepFresh = g.keepCopy && !reusedCopy
	run.Outcome = staticChecked
	if len(run.timeoutRefusal) > 0 {
		run.Outcome = staticRefused
	}
	for _, c := range run.Checks {
		switch c.Status {
		case staticAttributable:
			run.Outcome = staticRefused
		case staticPreexisting, staticUnavailable:
			if run.Outcome != staticRefused {
				run.Outcome = staticUnknown
			}
		}
	}
	return run, nil
}

func listOr(items []string, none string) string {
	if len(items) == 0 {
		return none
	}
	return strings.Join(items, ", ")
}

func (r *staticRun) filePaths() []string {
	out := make([]string, len(r.Files))
	for i, f := range r.Files {
		out[i] = f.Path
	}
	return out
}

// refusal is the headline of a refused run and its problem lines.
func (r *staticRun) refusal() (string, []string) {
	var timeoutLines []string
	secs := int(staticCheckTimeout.Seconds())
	for _, t := range r.timeoutRefusal {
		if t.round > 0 {
			timeoutLines = append(timeoutLines, fmt.Sprintf("Static check %s timed out after %d s in round %d, alone and beside other checks; the shaped files are not established by it. Nothing was published.", t.name, secs, t.round))
		} else {
			timeoutLines = append(timeoutLines, fmt.Sprintf("Static check %s timed out after %d s, alone and beside other checks; the shaped files are not established by it. Nothing was published.", t.name, secs))
		}
	}
	var problems []string
	failing := 0
	for _, c := range r.Checks {
		if c.Status != staticAttributable {
			continue
		}
		failing++
		files := c.Paths
		if len(files) == 0 {
			files = r.filePaths()
		}
		problems = append(problems, fmt.Sprintf("- check %s: exit %d; files: %s; command: %s", c.Name, *c.Exit, listOr(files, "(not named by the check)"), c.Run))
		if c.BaseFails {
			problems = append(problems, "  This check fails without the shaped files too. Repair only what it reports in the files named here; its other failures are not yours.")
		}
		if strings.TrimSpace(c.Output) == "" {
			problems = append(problems, "  | (no output)")
			continue
		}
		for _, line := range strings.Split(c.Output, "\n") {
			problems = append(problems, "  | "+line)
		}
	}
	if failing == 0 {
		return "", timeoutLines
	}
	return fmt.Sprintf("Static checks: the shaped files fail %d configured static check(s); nothing was published. "+
		"Each check ran unchanged on the final submitted bytes in a fresh copy of the candidate; repair the named files so that every check passes. "+
		"Resubmitting this package unchanged is refused again.", failing), append(problems, timeoutLines...)
}

// staticChecks judges this Shape submission, with pass reuse limited to this session.
func (sh *shaping) staticChecks(ctx context.Context, hash string) (string, outcome, error) {
	head := sh.repo.Head()
	tree, err := sh.repo.Tree(head, nil)
	if err != nil {
		return "", outcome{}, err
	}
	g := newStaticGateRunner(sh.s, sh.repo, sh.rd, sh.cfg, sh.root, sh.slug, sh.progress)
	g.ledgerRoot = sh.ledgerRoot
	g.judged = sh.bareProgress
	g.keepCopy, g.kept = sh.keepStaticCopy, sh.staticKept
	if sh.staticPasses == nil {
		sh.staticPasses = map[staticPassKey]staticPass{}
	}
	if sh.staticTimeouts == nil {
		sh.staticTimeouts = map[staticTimeoutKey]staticTimeoutMemo{}
	}
	g.passes, g.timeouts, g.round = sh.staticPasses, sh.staticTimeouts, sh.submissions
	g.waitAlone = sh.waitStaticAlone
	g.now, g.uncharged, g.timedOut = sh.ev.clock, sh.ev.StaticUncharged, sh.ev.CheckTimedOut
	run, err := g.run(ctx, head, tree, hash)
	if err != nil {
		return "", outcome{}, err
	}
	if sh.keepStaticCopy {
		if prev := sh.staticKept; prev != nil && (run.kept == nil || run.kept.dir != prev.dir) {
			releaseStaticCopy(sh.rd, prev)
		}
		sh.staticKept = run.kept
	}
	sh.staticLast = run
	if err := writeStaticRecord(sh.root, sh.slug, run); err != nil {
		return "", outcome{}, err
	}
	reused := run.Outcome == staticChecked && !run.executed
	sh.ev.Record(map[string]any{"event": "static_checks", "attempt": sh.submissions, "outcome": run.Outcome, "reused": reused, "dir": run.Dir,
		"head": run.Head, "tree": run.Tree, "sha256": run.SHA256, "files": run.Files, "checks": run.Checks, "copy_ms": run.CopyMS})
	if run.Outcome != staticRefused {
		return "", outcome{}, nil
	}
	headline, problems := run.refusal()
	sh.refused(staticGate, problems)
	text := strings.Join(problems, "\n")
	if headline != "" {
		text = headline + "\n" + text
	}
	return text, outcome{kind: outInvalid, problems: problems}, nil
}

// reuseMeaning says in words what a reused recorded outcome means; checked keeps its bare word.
func reuseMeaning(outcome, record string) string {
	switch outcome {
	case staticUnknown:
		return "unknown: a check fails without the shaped files too or could not run, so the shaped files are not established by it; see static-checks.json in the Shape record at " + record
	case staticNone:
		return "none: no static check is configured"
	}
	return outcome
}

// staticRecordReused reports whether the recorded static result is the one approveStaticChecks
// reuses for this exact package: version 1, the same head, candidate tree and digest, and a known
// outcome. It returns that outcome; anything missing, malformed or mismatching is not reusable.
func staticRecordReused(root, slug, head, tree, sha string) (string, bool) {
	b, err := os.ReadFile(staticRecordPath(root, slug))
	if err != nil {
		return "", false
	}
	var rec staticRecord
	if json.Unmarshal(b, &rec) == nil && rec.Version == 1 && rec.Head == head && rec.Tree == tree && rec.SHA256 == sha &&
		slices.Contains([]string{staticChecked, staticUnknown, staticNone}, rec.Outcome) {
		return rec.Outcome, true
	}
	return "", false
}

// approveStaticChecks is the gate in `kogen intent approve`: it reuses the result Shape recorded
// for the identical package and otherwise runs the checks on the candidate tree of ready.
func approveStaticChecks(ctx context.Context, s *sys.Session, in ApproveInput, repo *git.Repo, cfg *project.Config, ready *verify.Ready, sha string, cache *verify.BuildCache) error {
	root, slug := repo.Dir, in.Slug
	if outcome, ok := staticRecordReused(root, slug, ready.Head, ready.CandidateTree, sha); ok {
		s.Progress("kogen: static checks: reusing the result recorded for this package (" + reuseMeaning(outcome, staticRecordPath(root, slug)) + ")")
		return nil
	}
	rd := &verify.Readiness{Root: root, Repo: repo, Config: cfg, Tools: in.Tools, Log: in.Log, Evidence: in.Evidence, Cache: cache}
	run, err := newStaticGateRunner(s, repo, rd, cfg, root, slug, s.Progress).run(ctx, ready.Head, ready.CandidateTree, sha)
	if err != nil {
		return err
	}
	if err := writeStaticRecord(root, slug, run); err != nil {
		return err
	}
	if run.Outcome != staticRefused {
		return nil
	}
	_, problems := run.refusal()
	e := sys.Fail("intent", staticGate, "the Intent's files fail configured static checks", 1)
	e.Lines = problems
	return e
}
