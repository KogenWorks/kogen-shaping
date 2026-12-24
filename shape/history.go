package shape

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KogenAI/kogen-coordinator/project"
)

// standaloneRetirementRe matches a standalone sentence retiring one exact repository-relative path,
// with the path alphabet Build reads.
var standaloneRetirementRe = regexp.MustCompile(`^This change retires ([a-zA-Z0-9_.-]+(?:/[a-zA-Z0-9_.-]+)+)\.$`)

// protectedHistoricalFiles returns every regular file under another Intent's
// .kogen/intents/<other-slug>/ directory and every path listed under another
// Intent's Acceptance section, sorted and deduplicated.
func protectedHistoricalFiles(root, slug string) ([]string, error) {
	intentsDir := filepath.Join(root, ".kogen", "intents")
	entries, err := os.ReadDir(intentsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	seen := map[string]bool{}
	var paths []string
	add := func(rel string) {
		rel = filepath.ToSlash(strings.TrimSpace(rel))
		if rel == "" || seen[rel] {
			return
		}
		seen[rel] = true
		paths = append(paths, rel)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		otherSlug := e.Name()
		if otherSlug == slug {
			continue
		}
		otherDir := filepath.Join(intentsDir, otherSlug)
		if err := filepath.WalkDir(otherDir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if rel, err := filepath.Rel(root, p); err == nil {
				add(rel)
			}
			return nil
		}); err != nil {
			return nil, err
		}
		if other, err := project.LoadIntent(root, otherSlug); err == nil {
			for _, ap := range other.Acceptance {
				add(ap)
			}
		}
	}
	sort.Strings(paths)
	return paths, nil
}

// standaloneRetirementPaths returns every exact repository-relative path named by a
// standalone "This change retires <exact path>." sentence in intentText, read as Build reads it.
func standaloneRetirementPaths(intentText string) []string {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(intentText, "\n") {
		if strings.HasPrefix(line, "\t") || len(line)-len(strings.TrimLeft(line, " ")) >= 4 {
			continue
		}
		m := standaloneRetirementRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil || path.Clean(m[1]) != m[1] || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		out = append(out, m[1])
	}
	return out
}

// proseDirectiveLines returns lines of intentText that represent directive prose,
// excluding metadata headers, evidence citations, Source comparison, Feasibility,
// Tests, and standalone retirement sentences.
func proseDirectiveLines(intentText string) []string {
	var lines []string
	section := ""
	for _, raw := range strings.Split(intentText, "\n") {
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "## ") {
			section = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")))
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if section == "source comparison" || section == "feasibility" || section == "tests" {
			continue
		}
		if strings.HasPrefix(trimmed, "Slug:") || strings.HasPrefix(trimmed, "Model:") || strings.HasPrefix(trimmed, "Acceptance:") {
			continue
		}
		if standaloneRetirementRe.MatchString(trimmed) {
			continue
		}
		// Strip (evidence: ...) markers so cited historical files are not treated as edits/deletes.
		cleaned := evidenceMarkerRe.ReplaceAllString(trimmed, "")
		lines = append(lines, cleaned)
	}
	return lines
}

var evidenceMarkerRe = regexp.MustCompile(`\(evidence:[^)]*\)`)

// protectedHistoryProblems checks what a package declares about earlier Intents' files. A change
// to one is declared by a replacement row in the Intent's protected-changes.json, a whole
// deletion by a standalone "This change retires <exact path>." sentence. It returns the problems
// of an invalid replacement proposal, of a file both replaced and retired, and of an earlier
// Intent's file the directive prose names without either declaration. overlay supplies the
// proposal of a package that is not yet on disk.
func protectedHistoryProblems(root, slug, intentText string, overlay map[string][]byte) ([]string, error) {
	problems, _, err := protectedHistory(root, slug, intentText, overlay)
	return problems, err
}

// protectedHistory is protectedHistoryProblems, with the paths it refused as named without a
// declaration.
func protectedHistory(root, slug, intentText string, overlay map[string][]byte) (problems, undeclared []string, err error) {
	replaced := map[string]bool{}
	diff, err := protectedDiff(root, slug, overlay)
	if err != nil {
		problems = append(problems, err.Error())
	} else if diff != nil {
		rows, err := replacementRows(diff)
		if err != nil {
			return nil, nil, err
		}
		for _, r := range rows {
			replaced[r.Path] = true
		}
	}
	hist, err := protectedHistoricalFiles(root, slug)
	if err != nil {
		return nil, nil, err
	}
	kept, err := replacedOwnersCoverage(root, slug, replaced)
	if err != nil {
		return nil, nil, err
	}
	retired := map[string]bool{}
	for _, p := range standaloneRetirementPaths(intentText) {
		retired[p] = true
		if replaced[p] {
			problems = append(problems, fmt.Sprintf("%s is both replaced in %s and retired by a sentence; declare one", p, protectedChangesPath(slug)))
		} else if owner, ok := kept[p]; ok {
			problems = append(problems, fmt.Sprintf("%s is retired, but Intent %s has a replaced file and keeps all its other files as they are: replace this file's content instead of retiring it, or retire every file of Intent %s and replace none of them", p, owner, owner))
		}
	}
	for _, line := range proseDirectiveLines(intentText) {
		for _, h := range hist {
			if namesPath(line, h) && !replaced[h] && !retired[h] {
				undeclared = append(undeclared, h)
				problems = append(problems, fmt.Sprintf("%s belongs to an earlier Intent and is named without a declaration: to change it, submit its complete new content as a file at that path; to delete it whole, add the standalone sentence \"This change retires %s.\"; if the text only cites it, name the Intent instead of the file; if it needs no change, leave its path out of the Intent text, also out of sentences that say it stays as it is", h, h))
			}
		}
	}
	if ids := removedIdentifiers(intentText); len(ids) > 0 {
		files, err := removedIdentifierFiles(root, slug)
		if err != nil {
			return nil, nil, err
		}
		for _, h := range files {
			if replaced[h] || retired[h] {
				continue
			}
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(h)))
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return nil, nil, err
			}
			id, lineNo, scenario := firstIdentifierMatch(string(b), ids, strings.HasSuffix(h, ".feature"))
			if lineNo == 0 {
				continue
			}
			where := fmt.Sprintf("line %d", lineNo)
			if scenario != "" {
				where += fmt.Sprintf(" in scenario %q", scenario)
			}
			problems = append(problems, fmt.Sprintf("%s names the removed screen part %q at %s, and the picture removes it: to change the file, submit its complete new content as a file at that path in protected-changes.json (it may still contain the identifier, for example to assert the part is gone); to delete it whole, add the standalone sentence \"This change retires %s.\"; if the part stays, list it as an accepted difference instead of a removal", h, id, where, h))
		}
	}
	slices.Sort(problems)
	return slices.Compact(problems), undeclared, nil
}

// removedIdentifierFiles returns every earlier Intent's acceptance.feature and the files listed
// under its Acceptance section, sorted and deduplicated.
func removedIdentifierFiles(root, slug string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, ".kogen", "intents"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	add := func(p string) {
		p = filepath.ToSlash(strings.TrimSpace(p))
		if p != "" && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == slug {
			continue
		}
		add(project.IntentDir(e.Name()) + "/acceptance.feature")
		if other, err := project.LoadIntent(root, e.Name()); err == nil {
			for _, ap := range other.Acceptance {
				add(ap)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

func isIdentRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// containsWhole reports whether line holds id with no letter, digit or underscore directly before or after it.
func containsWhole(line, id string) bool {
	if id == "" {
		return false
	}
	for off := 0; off < len(line); {
		i := strings.Index(line[off:], id)
		if i < 0 {
			return false
		}
		start := off + i
		end := start + len(id)
		beforeOK := start == 0
		if !beforeOK {
			r, _ := utf8.DecodeLastRuneInString(line[:start])
			beforeOK = !isIdentRune(r)
		}
		afterOK := end == len(line)
		if !afterOK {
			r, _ := utf8.DecodeRuneInString(line[end:])
			afterOK = !isIdentRune(r)
		}
		if beforeOK && afterOK {
			return true
		}
		off = start + 1
	}
	return false
}

// containsDelimited reports whether line holds id alone between two matching
// single quotation marks, double quotation marks, backquotes or slashes.
func containsDelimited(line, id string) bool {
	if id == "" {
		return false
	}
	for _, q := range []string{"'", `"`, "`", "/"} {
		if strings.Contains(line, q+id+q) {
			return true
		}
	}
	return false
}

func isStepLine(t string) bool {
	for _, kw := range []string{"Given", "When", "Then", "And", "But", "*"} {
		if strings.HasPrefix(t, kw) {
			rest := t[len(kw):]
			if rest == "" || rest[0] == ' ' || rest[0] == '\t' {
				return true
			}
		}
	}
	return false
}

// firstIdentifierMatch returns the first matching line of text for one of ids,
// its 1-indexed number and, in a feature file, the enclosing scenario name.
// In a feature file, only runnable lines (steps, step data tables, step doc-string
// content lines and Examples tables) are searched with whole-identifier matching.
// In a step file, identifiers containing white space match only when standing alone
// between matching single quotes, double quotes, backquotes or slashes; other
// identifiers use whole-identifier matching. lineNo is 0 without a match.
func firstIdentifierMatch(text string, ids []string, feature bool) (id string, lineNo int, scenario string) {
	if !feature {
		for i, line := range strings.Split(text, "\n") {
			for _, c := range ids {
				if strings.IndexFunc(c, unicode.IsSpace) >= 0 {
					if containsDelimited(line, c) {
						return c, i + 1, ""
					}
				} else if containsWhole(line, c) {
					return c, i + 1, ""
				}
			}
		}
		return "", 0, ""
	}

	const (
		secNone = iota
		secScenario
		secStep
		secExamples
	)
	section := secNone
	docDelim := ""
	current := ""
	for i, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if docDelim != "" {
			if t == docDelim {
				docDelim = ""
				continue
			}
			for _, c := range ids {
				if containsWhole(line, c) {
					return c, i + 1, current
				}
			}
			continue
		}
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "@") {
			continue
		}
		if strings.HasPrefix(t, "Feature:") || strings.HasPrefix(t, "Rule:") {
			section = secNone
			current = ""
			continue
		}
		if strings.HasPrefix(t, "Background:") {
			section = secScenario
			current = ""
			continue
		}
		isScenario := false
		for _, kw := range []string{"Scenario Outline:", "Scenario Template:", "Scenario:", "Example:"} {
			if strings.HasPrefix(t, kw) {
				current = strings.TrimSpace(strings.TrimPrefix(t, kw))
				section = secScenario
				isScenario = true
				break
			}
		}
		if isScenario {
			continue
		}
		if strings.HasPrefix(t, "Examples:") || strings.HasPrefix(t, "Scenarios:") {
			section = secExamples
			continue
		}
		if (section == secScenario || section == secStep) && isStepLine(t) {
			section = secStep
			for _, c := range ids {
				if containsWhole(line, c) {
					return c, i + 1, current
				}
			}
			continue
		}
		if section == secStep {
			if strings.HasPrefix(t, `"""`) {
				docDelim = `"""`
				continue
			}
			if strings.HasPrefix(t, "```") {
				docDelim = "```"
				continue
			}
			if strings.HasPrefix(t, "|") {
				for _, c := range ids {
					if containsWhole(line, c) {
						return c, i + 1, current
					}
				}
			}
			continue
		}
		if section == secExamples && strings.HasPrefix(t, "|") {
			for _, c := range ids {
				if containsWhole(line, c) {
					return c, i + 1, current
				}
			}
		}
	}
	return "", 0, ""
}

// replacedOwnersCoverage maps every file of an earlier Intent that has a replaced file, its own
// folder and its Acceptance paths, to that Intent: Build keeps all of them as approved.
func replacedOwnersCoverage(root, slug string, replaced map[string]bool) (map[string]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, ".kogen", "intents"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	kept := map[string]string{}
	for _, e := range entries {
		owner := e.Name()
		if !e.IsDir() || owner == slug || len(replaced) == 0 {
			continue
		}
		intent, err := project.LoadIntent(root, owner)
		if err != nil || strings.TrimSpace(intent.SlugLine) != owner {
			continue
		}
		reached := false
		for p := range replaced {
			reached = reached || strings.HasPrefix(p, project.IntentDir(owner)+"/") || slices.Contains(intent.Acceptance, p)
		}
		if !reached {
			continue
		}
		files := slices.Clone(intent.Acceptance)
		err = filepath.WalkDir(filepath.Join(root, project.IntentDir(owner)), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				files = append(files, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			kept[f] = owner
		}
	}
	return kept, nil
}

// namesPath reports whether line holds p as a whole path, not as the start of a longer one.
func namesPath(line, p string) bool {
	for rest := line; ; {
		i := strings.Index(rest, p)
		if i < 0 {
			return false
		}
		end := i + len(p)
		if end == len(rest) || !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-/", rune(rest[end])) {
			return true
		}
		rest = rest[end:]
	}
}

func protectedChangesPath(slug string) string {
	return project.IntentDir(slug) + "/protected-changes.json"
}

// protectedDiff is the ProtectedDiff of a proposed package. An empty replacement file in the
// overlay is a withdrawal that check_package does not retain: the copy still in the checkout
// does not count.
func protectedDiff(root, slug string, overlay map[string][]byte) ([]byte, error) {
	if b, ok := overlay[protectedChangesPath(slug)]; ok && len(b) == 0 {
		return nil, nil
	}
	return (&project.Intent{Root: root, Slug: slug, Overlay: overlay}).ProtectedDiff()
}

type replacementRow struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

func replacementRows(data []byte) ([]replacementRow, error) {
	var rows []replacementRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// applyEarlierFilePatch applies a unified diff patch for one file of an earlier Intent
// against its checkout bytes inside a temporary directory without modifying the checkout.
// A non-empty reason reports a patch refusal; unsafe distinguishes an unsafe patch result
// (such as replacing the file with a symlink) from a patch that does not apply or changes
// nothing. err is reserved for unexpected I/O failures.
func applyEarlierFilePatch(root, relPath, patch string) (content, reason string, unsafe bool, err error) {
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relPath)))
	if err != nil {
		return "", "cannot read the file to patch: " + err.Error(), false, nil
	}
	tmp, err := os.MkdirTemp("", "kogen-patch-*")
	if err != nil {
		return "", "", false, err
	}
	defer os.RemoveAll(tmp)

	target := filepath.Join(tmp, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", "", false, err
	}
	if err := os.WriteFile(target, before, 0o600); err != nil {
		return "", "", false, err
	}
	if !strings.HasSuffix(patch, "\n") {
		patch += "\n"
	}
	include := "--include=" + strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`).Replace(relPath)
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"apply", "--recount", include}, args...)...)
		cmd.Dir = tmp
		cmd.Env = append(os.Environ(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(tmp))
		cmd.Stdin = strings.NewReader(patch)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	out, err := git("--numstat", "-")
	if err != nil {
		msg := strings.TrimSpace(out)
		if msg == "" {
			msg = err.Error()
		}
		return "", msg, false, nil
	}
	if strings.TrimSpace(out) == "" {
		return "", "the patch has no change to that file", false, nil
	}
	out, err = git("-")
	if err != nil {
		msg := strings.TrimSpace(out)
		if msg == "" {
			msg = err.Error()
		}
		return "", msg, false, nil
	}
	st, err := os.Lstat(target)
	if err != nil {
		return "", "patch did not leave the target file in place: " + err.Error(), false, nil
	}
	if !st.Mode().IsRegular() {
		return "", "patch must leave a regular file in place", true, nil
	}
	after, err := os.ReadFile(target)
	if err != nil {
		return "", "patch did not leave the target file in place: " + err.Error(), false, nil
	}
	if string(after) == string(before) {
		return "", "the patch has no change to that file", false, nil
	}
	return string(after), "", false, nil
}

// retiredCardLines lists, for the approval card, every earlier Intent's file the Intent retires.
func retiredCardLines(root, slug, intentText string) ([]string, error) {
	hist, err := protectedHistoricalFiles(root, slug)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, p := range standaloneRetirementPaths(intentText) {
		if slices.Contains(hist, p) {
			lines = append(lines, "  - "+p)
		}
	}
	if len(lines) == 0 {
		return nil, nil
	}
	return append([]string{"Retired earlier Intent files"}, lines...), nil
}
