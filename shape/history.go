package shape

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
)

// standaloneRetirementRe matches a standalone sentence retiring one exact repository-relative path.
var standaloneRetirementRe = regexp.MustCompile(`^This change retires ([^\s` + "`" + `]+)\.$`)

const histDeleteVerbs = `delete|deletes|deleting|remove|removes|removing|drop|drops|dropping|retire|retires|retiring`
const histEditVerbs = `edit|edits|editing|modify|modifies|modifying|update|updates|updating|patch|patches|patching|rewrite|rewrites|rewriting|alter|alters|altering|change|changes|changing|trim|trims|strip|strips|replace|replaces|replacing`

// historyDeleteVerbRe matches deletion/removal directives in prose.
var historyDeleteVerbRe = regexp.MustCompile(`(?i)\b(` + histDeleteVerbs + `)\b`)

// historyEditVerbRe matches edit/modification directives in prose.
var historyEditVerbRe = regexp.MustCompile(`(?i)\b(` + histEditVerbs + `)\b`)

// historyNegatedVerbRe matches negated edit/delete verb phrases so prohibitions like
// "Do not edit <path>." or "Never delete <path>." are not mistaken for forbidden directives.
var historyNegatedVerbRe = regexp.MustCompile(`(?i)\b(?:do not|don't|must not|cannot|never|without|no)\s+(?:` + histDeleteVerbs + `|` + histEditVerbs + `)(?:\s*(?:,|or|and)\s*(?:` + histDeleteVerbs + `|` + histEditVerbs + `))*`)

// historyPartialFromRe matches partial removal from a file (an edit, not a whole deletion).
var historyPartialFromRe = regexp.MustCompile(`(?i)\b(?:remove|removes|removing|drop|drops|dropping|delete|deletes|deleting|strip|strips|stripping)\b[^\n` + "`" + `]{1,80}\bfrom\s+`)

// historyPreserveRe matches preservation/retention requirements in a request.
var historyPreserveRe = regexp.MustCompile(`(?i)\b(preserv\w*|retain\w*|unrelated|valid coverage|keep existing|do not drop|don't drop)\b`)

// gherkinScenarioRe counts Scenario / Scenario Outline definitions in a feature file.
var gherkinScenarioRe = regexp.MustCompile(`(?m)^\s*Scenario(?: Outline)?:`)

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
// standalone "This change retires <exact path>." sentence in intentText.
func standaloneRetirementPaths(intentText string) []string {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(intentText, "\n") {
		trimmed := strings.TrimSpace(line)
		m := standaloneRetirementRe.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		p := filepath.ToSlash(m[1])
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// historicalFileIsMixed reports whether a historical file on disk appears to mix
// multiple behaviors/scenarios (for example, a feature file with more than one scenario,
// or an acceptance helper belonging to an Intent whose feature file has more than one scenario).
func historicalFileIsMixed(root, slug, rel string) bool {
	if strings.HasSuffix(rel, ".feature") {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return false
		}
		return len(gherkinScenarioRe.FindAllIndex(data, -1)) > 1
	}
	intentsDir := filepath.Join(root, ".kogen", "intents")
	entries, err := os.ReadDir(intentsDir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == slug {
			continue
		}
		other, err := project.LoadIntent(root, e.Name())
		if err != nil {
			continue
		}
		if !slices.ContainsFunc(other.Acceptance, func(ap string) bool {
			return filepath.ToSlash(strings.TrimSpace(ap)) == rel
		}) {
			continue
		}
		for _, ap := range other.Acceptance {
			ap = filepath.ToSlash(strings.TrimSpace(ap))
			if !strings.HasSuffix(ap, ".feature") {
				continue
			}
			if data, err := os.ReadFile(filepath.Join(root, ap)); err == nil && len(gherkinScenarioRe.FindAllIndex(data, -1)) > 1 {
				return true
			}
		}
	}
	return false
}

// requestPreservesCoverage reports whether requestText asks to preserve/retain
// unrelated or valid coverage.
func requestPreservesCoverage(requestText string) bool {
	return historyPreserveRe.MatchString(requestText)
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

// protectedHistoryProblems enforces Build a70bf6c3 protected-history rules on an Intent:
//   - Whole deletions of existing historical files require standalone sentences
//     "This change retires <exact repository-relative path>." in approved prose.
//   - Edits to protected historical files are refused naming the file and requirement.
//   - Retiring a historical file whose coverage mixes retired and retained behavior or
//     conflicts with a preservation requirement (without explicit request authorization)
//     is refused before approval.
func protectedHistoryProblems(root, slug, intentText, requestText string) ([]string, error) {
	hist, err := protectedHistoricalFiles(root, slug)
	if err != nil {
		return nil, err
	}
	if len(hist) == 0 {
		return nil, nil
	}
	histSet := map[string]bool{}
	for _, h := range hist {
		histSet[h] = true
	}
	retired := standaloneRetirementPaths(intentText)
	retiredSet := map[string]bool{}
	for _, r := range retired {
		retiredSet[r] = true
	}
	preserves := requestPreservesCoverage(requestText)

	var problems []string
	seen := map[string]bool{}
	addProblem := func(msg string) {
		if !seen[msg] {
			seen[msg] = true
			problems = append(problems, msg)
		}
	}

	// 1. Validate standalone retirement sentences.
	requestAuthorizesDelete := strings.TrimSpace(requestText) == "" || historyDeleteVerbRe.MatchString(requestText)
	for _, p := range retired {
		if !histSet[p] {
			continue
		}
		full := filepath.Join(root, p)
		if _, err := os.Stat(full); err != nil {
			continue
		}
		explicitlyNamed := strings.Contains(requestText, p)
		if historicalFileIsMixed(root, slug, p) && (preserves || !explicitlyNamed) {
			reason := "file mixes multiple scenarios/behaviors"
			if preserves {
				reason = "conflicts with request preservation requirement to retain unrelated or valid coverage"
			}
			addProblem(fmt.Sprintf("protected historical conflict for %s: cannot retire mixed historical file (%s); report blocked instead of discarding retained coverage", p, reason))
		} else if preserves && !explicitlyNamed {
			addProblem(fmt.Sprintf("protected historical conflict for %s: cannot infer authority to retire historical file while preserving unrelated or valid coverage; report blocked instead", p))
		} else if !requestAuthorizesDelete {
			addProblem(fmt.Sprintf("protected historical conflict for %s: request does not explicitly authorize removing historical coverage; report blocked instead", p))
		}
	}

	// 2. Inspect directive prose for unexpressed deletions or forbidden edits.
	directives := proseDirectiveLines(intentText)
	for _, line := range directives {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "out of scope:") {
			continue
		}
		cleaned := historyNegatedVerbRe.ReplaceAllString(line, "")
		hasDelete := historyDeleteVerbRe.MatchString(cleaned)
		hasEdit := historyEditVerbRe.MatchString(cleaned)
		partialIdx := historyPartialFromRe.FindStringIndex(cleaned)
		if !hasDelete && !hasEdit {
			continue
		}
		for _, h := range hist {
			if !strings.Contains(cleaned, h) {
				continue
			}
			isPartialEdit := partialIdx != nil && strings.Contains(cleaned[partialIdx[1]:], h)
			if hasEdit || isPartialEdit {
				addProblem(fmt.Sprintf("protected historical conflict for %s: protected historical files cannot be edited (%s); report blocked naming the file and requirement", h, line))
				continue
			}
			if hasDelete && !retiredSet[h] {
				addProblem(fmt.Sprintf("protected historical file %s: unexpressed deletion; express authorized whole deletion as standalone sentence \"This change retires %s.\" or report blocked", h, h))
			}
		}
	}

	slices.Sort(problems)
	return problems, nil
}
