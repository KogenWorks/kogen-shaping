package shape

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
)

const maxSharedHelperBytes = 1 << 20

var (
	sharedHelperRemoveVerbRe = regexp.MustCompile(`(?i)\b(?:remove|removes|removed|removing|drop|drops|dropped|dropping|delete|deletes|deleted|deleting|retire|retires|retired|retiring|deprecate|deprecates|deprecated|deprecating|stop\s+supporting|no\s+longer)\b`)
	sharedHelperChangeVerbRe = regexp.MustCompile(`(?i)\b(?:replace|replaces|replaced|replacing|rename|renames|renamed|renaming|change|changes|changed|changing)\b`)
	sharedHelperReplaceSepRe = regexp.MustCompile(`(?i)\b(?:with|by|to|into)\b`)
	sharedHelperFromRe       = regexp.MustCompile(`(?i)\bfrom\b`)
	sharedHelperKeepClauseRe = regexp.MustCompile(`(?i)\b(?:while\s+keeping|but\s+keep|and\s+keep|keeping|preserving|retaining)\b`)
	sharedHelperListItemRe   = regexp.MustCompile(`^\s*(?:[-*]|\d+\.)\s+`)
	sharedHelperDoubleSpanRe = regexp.MustCompile(`["“]([^"”\n]+)["”]`)
	sharedHelperBacktickRe   = regexp.MustCompile("`([^`\n]+)`")
	sharedHelperSingleSpanRe = regexp.MustCompile(`'([^'\n]+)'`)
)

type sharedHelperFinding struct {
	path   string
	values []string
}

func (sh *shaping) sharedHelperProblems(intentText string) ([]string, error) {
	if sh.repo == nil {
		return nil, nil
	}
	sources := protectedEditSources(sh.request, sh.rounds)
	values := removedRequestValues(sources)
	if len(values) == 0 {
		return nil, nil
	}
	tracked, err := sh.headFiles()
	if err != nil {
		return nil, err
	}
	findings, err := findAffectedSharedHelpers(sh.root, sh.slug, sh.cfg, sh.repo, tracked, values)
	if err != nil {
		return nil, err
	}
	return missingSharedHelperProblems(intentText, findings), nil
}

func sharedHelperCardFiles(root, slug string, cfg *project.Config, repo *git.Repo, intentText string, baseline []string) []string {
	out := slices.Clone(baseline)
	if repo == nil || strings.TrimSpace(intentText) == "" {
		return out
	}
	tracked, err := trackedPathsAtHead(repo)
	if err != nil {
		return out
	}
	protectedSet, err := protectedPathSet(root, cfg)
	if err != nil {
		return out
	}
	stepsDir := acceptanceStepsDir(cfg)
	otherOwned := otherIntentStepFiles(root, slug)
	inBaseline := make(map[string]bool, len(baseline))
	for _, p := range baseline {
		inBaseline[p] = true
	}
	var added []string
	for p := range tracked {
		if inBaseline[p] || protectedSet[p] {
			continue
		}
		if !isSharedHelperPath(p, stepsDir, slug, otherOwned) {
			continue
		}
		if namesPath(intentText, p) {
			added = append(added, p)
		}
	}
	sort.Strings(added)
	return append(out, added...)
}

func trackedPathsAtHead(repo *git.Repo) (map[string]bool, error) {
	out, err := repo.OK("ls-tree", "-r", "-z", "--name-only", "HEAD")
	if err != nil {
		return nil, err
	}
	tracked := map[string]bool{}
	for _, f := range strings.Split(strings.TrimSuffix(out, "\x00"), "\x00") {
		if f != "" {
			tracked[f] = true
		}
	}
	return tracked, nil
}

func protectedPathSet(root string, cfg *project.Config) (map[string]bool, error) {
	list, err := project.Protected(root, cfg)
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(list))
	for _, p := range list {
		set[p] = true
	}
	return set, nil
}

func acceptanceStepsDir(cfg *project.Config) string {
	if cfg == nil || cfg.Acceptance == nil {
		return ""
	}
	return strings.TrimSuffix(filepath.ToSlash(filepath.Clean(cfg.Acceptance.StepsDir)), "/")
}

func otherIntentStepFiles(root, slug string) map[string]bool {
	owned := map[string]bool{}
	others, _ := filepath.Glob(filepath.Join(root, ".kogen/intents/*/intent.md"))
	for _, op := range others {
		otherSlug := filepath.Base(filepath.Dir(op))
		if otherSlug == slug {
			continue
		}
		other, err := project.LoadIntent(root, otherSlug)
		if err != nil {
			continue
		}
		for _, sf := range other.StepFiles() {
			owned[filepath.ToSlash(filepath.Clean(sf))] = true
		}
	}
	return owned
}

func isSharedHelperPath(p, stepsDir, slug string, otherOwned map[string]bool) bool {
	p = filepath.ToSlash(filepath.Clean(p))
	if p == "" || p == "." || strings.HasPrefix(p, ".kogen/") {
		return false
	}
	if otherOwned[p] {
		return false
	}
	parts := strings.Split(p, "/")
	for _, seg := range parts[:len(parts)-1] {
		switch seg {
		case ".git", "node_modules", "vendor":
			return false
		}
	}
	if stepsDir != "" && stepsDir != "." {
		if strings.HasPrefix(p, stepsDir+"/") {
			rel := strings.TrimPrefix(p, stepsDir+"/")
			if isScopedStepEntry(rel) {
				return false
			}
			return true
		}
		parent := filepath.ToSlash(filepath.Dir(stepsDir))
		if parent != "." && parent != "" {
			for _, dir := range []string{"support", "helpers", "fixtures"} {
				if strings.HasPrefix(p, parent+"/"+dir+"/") {
					return true
				}
			}
		}
	}
	inTestDir := false
	for _, seg := range parts[:len(parts)-1] {
		switch strings.ToLower(seg) {
		case "test", "tests", "spec", "features", "acceptance", "testdata":
			inTestDir = true
		case "support", "helpers", "fixtures":
			if inTestDir {
				return true
			}
		}
	}
	return false
}

func isScopedStepEntry(rel string) bool {
	first, _, _ := strings.Cut(rel, "/")
	return strings.Contains(first, "__")
}

func findAffectedSharedHelpers(root, slug string, cfg *project.Config, repo *git.Repo, tracked map[string]bool, values []string) ([]sharedHelperFinding, error) {
	protectedSet, err := protectedPathSet(root, cfg)
	if err != nil {
		return nil, err
	}
	stepsDir := acceptanceStepsDir(cfg)
	otherOwned := otherIntentStepFiles(root, slug)
	paths := make([]string, 0, len(tracked))
	for p := range tracked {
		if protectedSet[p] || !isSharedHelperPath(p, stepsDir, slug, otherOwned) {
			continue
		}
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var findings []sharedHelperFinding
	for _, p := range paths {
		body, ok := repo.Show("HEAD", p)
		if !ok || len(body) == 0 || len(body) > maxSharedHelperBytes || strings.ContainsRune(body, '\x00') {
			continue
		}
		var matched []string
		for _, v := range values {
			if strings.Contains(body, v) {
				matched = append(matched, v)
			}
		}
		if len(matched) > 0 {
			findings = append(findings, sharedHelperFinding{path: p, values: matched})
		}
	}
	return findings, nil
}

func missingSharedHelperProblems(intentText string, findings []sharedHelperFinding) []string {
	var problems []string
	for _, f := range findings {
		quoted := formatSharedHelperValues(f.values)
		if !namesPath(intentText, f.path) {
			problems = append(problems, fmt.Sprintf("%s holds %s which the request removes or changes; name %s in intent.md and state which value changes", f.path, quoted, f.path))
			continue
		}
		mentioned := false
		for _, v := range f.values {
			if strings.Contains(intentText, v) {
				mentioned = true
				break
			}
		}
		if !mentioned {
			problems = append(problems, fmt.Sprintf("%s holds %s which the request removes or changes; state in intent.md which value in %s changes", f.path, quoted, f.path))
		}
	}
	return problems
}

func formatSharedHelperValues(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = fmt.Sprintf("%q", v)
	}
	return strings.Join(quoted, ", ")
}

func removedRequestValues(sources []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if len([]rune(v)) < 2 || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
	}
	for _, src := range sources {
		inFence := false
		listRemoves := false
		for _, line := range strings.Split(src, "\n") {
			if fenceLine.MatchString(line) {
				inFence = !inFence
				listRemoves = false
				continue
			}
			if inFence {
				continue
			}
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				listRemoves = false
				continue
			}
			if listRemoves && sharedHelperListItemRe.MatchString(line) {
				for _, v := range extractRemovedValuesFromSentence(trimmed, true, false) {
					add(v)
				}
				continue
			}
			listRemoves = strings.HasSuffix(trimmed, ":") && sharedHelperRemoveVerbRe.MatchString(trimmed)
			for _, sentence := range splitProtectedSentences(line) {
				isRemove := sharedHelperRemoveVerbRe.MatchString(sentence)
				isChange := sharedHelperChangeVerbRe.MatchString(sentence)
				if !isRemove && !isChange {
					continue
				}
				for _, v := range extractRemovedValuesFromSentence(sentence, isRemove, isChange) {
					add(v)
				}
			}
		}
	}
	return out
}

func extractRemovedValuesFromSentence(sentence string, isRemove, isChange bool) []string {
	if loc := sharedHelperKeepClauseRe.FindStringIndex(sentence); loc != nil {
		sentence = sentence[:loc[0]]
	}
	if isChange && !isRemove {
		if loc := sharedHelperFromRe.FindStringIndex(sentence); loc != nil {
			sentence = sentence[loc[1]:]
		}
		if loc := sharedHelperReplaceSepRe.FindStringIndex(sentence); loc != nil {
			sentence = sentence[:loc[0]]
		}
	}
	var values []string
	for _, m := range sharedHelperBacktickRe.FindAllStringSubmatch(sentence, -1) {
		values = append(values, m[1])
	}
	for _, m := range sharedHelperDoubleSpanRe.FindAllStringSubmatch(sentence, -1) {
		values = append(values, m[1])
	}
	for _, loc := range sharedHelperSingleSpanRe.FindAllStringSubmatchIndex(sentence, -1) {
		if isStandaloneQuote(sentence, loc[0], loc[1]) {
			values = append(values, sentence[loc[2]:loc[3]])
		}
	}
	return values
}

func isStandaloneQuote(s string, start, end int) bool {
	isWord := func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
	}
	if start > 0 && isWord(rune(s[start-1])) {
		return false
	}
	if end < len(s) && isWord(rune(s[end])) {
		return false
	}
	return true
}
