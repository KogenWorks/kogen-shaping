package shape

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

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
	diff, err := (&project.Intent{Root: root, Slug: slug, Overlay: overlay}).ProtectedDiff()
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
	slices.Sort(problems)
	return slices.Compact(problems), undeclared, nil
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
