package shape

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-review/review"
)

const (
	requestModelLine = "Model: not applicable — the request is the whole contract"
	requestSection   = "## Request"
)

var trailingJoiners = map[string]bool{"a": true, "an": true, "the": true, "of": true, "in": true, "on": true, "to": true, "for": true,
	"with": true, "and": true, "or": true, "but": true, "at": true, "by": true, "from": true, "into": true, "about": true, "as": true,
	"over": true, "under": true, "between": true, "through": true, "without": true, "within": true, "against": true, "nor": true,
	"so": true, "yet": true, "if": true, "while": true, "because": true}

const shapedCheckWords = 5

const leftAlonePath = "(?:[\\w@*+-]*(?:[./]+[\\w@*+-]+)+/?|[\\w@*+-]+/)"

const leftAloneList = "(?:`" + leftAlonePath + "`|" + leftAlonePath + ")(?:(?:\\s*,\\s*(?:(?:and|or|nor)\\s+)?|\\s+(?:and|or|nor)\\s+)(?:`" + leftAlonePath + "`|" + leftAlonePath + "))*"

var (
	sentenceEndRe       = regexp.MustCompile("[.!?][)\\]\"'*_`]*(\\s+|$)")
	leftAloneSentenceRe = regexp.MustCompile("^(?:Do not|Don't|Must not|Never) (?:touch|change|edit|modify) " + leftAloneList + "\\.\\s*$")
	leftUnchangedRe     = regexp.MustCompile("^Unchanged: " + leftAloneList + "[.;](\\s+|$)")
)

func shapedHeading(line string) (int, string, bool) {
	s := strings.TrimLeft(line, " ")
	rest := strings.TrimLeft(s, "#")
	level := len(s) - len(rest)
	if len(line)-len(s) > 3 || level == 0 || level > 6 || rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return 0, "", false
	}
	name := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(rest), "#"))
	return level, strings.ToLower(strings.TrimSpace(strings.TrimSuffix(name, ":"))), true
}

func shapedLabel(line string) (string, bool) {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 {
		return "", false
	}
	s = strings.TrimSuffix(strings.TrimSpace(s), ":")
	if len(s) > 4 && strings.HasPrefix(s, "**") && strings.HasSuffix(s, "**") {
		s = strings.TrimSuffix(s[2:len(s)-2], ":")
	}
	name := strings.ToLower(s)
	return name, name == "problem" || name == "need" || name == "acceptance"
}

func isDivider(line string) bool {
	s := strings.Join(strings.Fields(line), "")
	return len(s) >= 3 && strings.ContainsAny(s[:1], "-*_") && strings.Trim(s, s[:1]) == ""
}

func listItemText(line string) (string, bool) {
	s := strings.TrimLeft(line, " \t")
	end := strings.IndexAny(s, " \t")
	if end < 1 {
		return "", false
	}
	marker, text := s[:end], s[end+1:]
	if marker == "-" || marker == "*" || marker == "+" {
		return text, true
	}
	number := marker[:len(marker)-1]
	ordered := number != "" && strings.Trim(number, "0123456789") == "" && strings.ContainsAny(marker[end-1:], ".)")
	return text, ordered
}

func isCheckText(text string, listItem bool) bool {
	words := 0
	for _, word := range strings.Fields(text) {
		if hasAlphaNum(word) {
			words++
		}
	}
	if words < shapedCheckWords {
		return false
	}
	parts := strings.SplitN(text, "`", 3)
	return listItem || len(parts) == 3 && strings.TrimSpace(parts[1]) != ""
}

func editableText(request string) string {
	lines := strings.Split(request, "\n")
	fence, finished := "", true
	for i, line := range lines {
		line = strings.TrimRight(line, "\r")
		text, listItem := listItemText(line)
		if !listItem {
			text = line
		}
		code := fence != "" || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "    ")
		if fence != "" {
			if closesFence(line, fence) {
				fence = ""
			}
		} else if marker, ok := fenceMarker(line); ok {
			fence, code = marker, true
		}
		if !code {
			if kept := leftUnchangedRe.ReplaceAllString(line, ""); kept != line {
				line = kept
			} else {
				line = line[:len(line)-len(text)] + withoutLeftAlone(text, finished)
			}
		}
		finished = fence == "" && endsBlock(strings.TrimRight(lines[i], "\r"))
		lines[i] = evidenceMarkerRe.ReplaceAllString(line, " ")
	}
	return strings.Join(lines, "\n")
}

func endsBlock(line string) bool {
	if strings.TrimSpace(line) == "" || isDivider(line) {
		return true
	}
	if _, _, ok := shapedHeading(line); ok {
		return true
	}
	if _, ok := shapedLabel(line); ok {
		return true
	}
	if _, ok := fenceMarker(line); ok {
		return true
	}
	ends := sentenceEndRe.FindAllStringIndex(line, -1)
	return len(ends) > 0 && ends[len(ends)-1][1] == len(line)
}

func withoutLeftAlone(text string, finished bool) string {
	var kept strings.Builder
	start := 0
	for _, end := range append(sentenceEndRe.FindAllStringIndex(text, -1), []int{len(text), len(text)}) {
		if sentence := text[start:end[1]]; start == 0 && !finished || !leftAloneSentenceRe.MatchString(sentence) {
			kept.WriteString(sentence)
		}
		start = end[1]
	}
	return kept.String()
}

func isShapedRequest(request string) bool {
	filled := map[string]bool{}
	checks := false
	section, fence, block := "", "", ""
	listItem := false
	endBlock := func() {
		if section == "acceptance" && isCheckText(block, listItem) {
			checks = true
		}
		block, listItem = "", false
	}
	for _, line := range strings.Split(request, "\n") {
		line = strings.TrimRight(line, "\r")
		blank := strings.TrimSpace(line) == ""
		if fence != "" {
			if closesFence(line, fence) {
				fence = ""
			} else if !blank {
				filled[section] = true
				checks = checks || section == "acceptance"
			}
			continue
		}
		if marker, ok := fenceMarker(line); ok {
			endBlock()
			fence = marker
			continue
		}
		if level, name, ok := shapedHeading(line); ok {
			endBlock()
			if level <= 2 {
				section = name
			}
			continue
		}
		if name, ok := shapedLabel(line); ok {
			endBlock()
			section = name
			continue
		}
		if blank || isDivider(line) {
			endBlock()
			continue
		}
		filled[section] = true
		if text, ok := listItemText(line); ok {
			endBlock()
			block, listItem = text, true
		} else {
			block += " " + line
		}
	}
	endBlock()
	return filled["problem"] && filled["need"] && checks
}

func namesProvenCommit(request string) bool {
	open := ""
	for _, line := range strings.Split(strings.ReplaceAll(request, "\r\n", "\n"), "\n") {
		if open != "" {
			if closesFence(line, open) {
				open = ""
			}
			continue
		}
		if line == "```kogen-commit" {
			return true
		}
		if marker, ok := fenceMarker(line); ok {
			open = marker
		}
	}
	return false
}

// A checkpoint that cannot be read counts as live: the model route refuses it, and a request
// Intent would delete it.
func hasLiveQuestionCheckpoint(root, slug string) bool {
	st, err := readState(filepath.Join(root, ".kogen/local/shaping", slug))
	return err != nil || st != nil && len(st.Rounds) > 0
}

func canWriteRequestIntent(s *sys.Session, repo *git.Repo, root, slug, request string) (bool, error) {
	if hasLiveQuestionCheckpoint(root, slug) {
		return false, nil
	}
	if namesProvenCommit(request) {
		return true, nil
	}
	screen, err := hasScreenScript(root)
	if err != nil || screen {
		return false, err
	}
	cfg, err := project.LoadConfig(root)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(request) == "" || answersOnly(request) {
		return true, nil
	}
	if !isShapedRequest(request) {
		s.Progress("kogen: request has no filled Problem, Need and Acceptance sections with a check; shaping with model")
		return false, nil
	}
	matched, err := matchedProtectedPaths(repo, root, slug, cfg, request)
	if err != nil {
		return false, err
	}
	if len(matched) > 0 {
		s.Progress("kogen: request names protected path " + strings.Join(matched, ", ") + "; shaping with model")
		return false, nil
	}
	return true, nil
}

func buildProtectedSet(root, slug string, cfg *project.Config) (map[string]bool, error) {
	baseline, err := project.Baseline(root, slug, cfg)
	if err != nil {
		return nil, err
	}
	hist, err := protectedHistoricalFiles(root, slug)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	add := func(p string) {
		p = filepath.ToSlash(strings.TrimSpace(p))
		if p != "" {
			set[p] = true
		}
	}
	for _, p := range baseline {
		add(p)
	}
	add(project.ModelsPath)
	add(project.LocalModelsPath)
	add(project.LocalChecksPath)
	for _, p := range hist {
		add(p)
	}
	return set, nil
}

func historicalSlugs(repo *git.Repo, root string) ([]string, error) {
	seen := map[string]bool{}
	var slugs []string
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			slugs = append(slugs, s)
		}
	}
	if repo != nil {
		if out, err := repo.OK("ls-tree", "-r", "--name-only", "-z", "HEAD", "--", ".kogen/intents"); err == nil {
			for _, p := range strings.Split(out, "\x00") {
				if rest, ok := strings.CutPrefix(p, ".kogen/intents/"); ok {
					if s, _, ok := strings.Cut(rest, "/"); ok {
						add(s)
					}
				}
			}
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, ".kogen", "intents"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() {
			add(e.Name())
		}
	}
	slices.SortStableFunc(slugs, func(a, b string) int {
		if len(b) != len(a) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	return slugs, nil
}

func historicalStepsDirs(cfg *project.Config) []string {
	dirs := []string{"features/steps"}
	if cfg != nil && cfg.Acceptance != nil {
		if d := strings.TrimRight(filepath.ToSlash(strings.TrimSpace(cfg.Acceptance.StepsDir)), "/"); d != "" && d != "features/steps" {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

func historicalOwner(slugs []string, own string, stepsDirs []string, p string) string {
	if rest, ok := strings.CutPrefix(p, ".kogen/intents/"); ok {
		s, _, _ := strings.Cut(rest, "/")
		if s != "" && s != own && slices.Contains(slugs, s) {
			return s
		}
		return ""
	}
	for _, dir := range stepsDirs {
		rest, ok := strings.CutPrefix(p, dir+"/")
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(rest, "/")
		for _, s := range slugs {
			if strings.HasPrefix(name, s+"__") || strings.HasPrefix(name, strings.ReplaceAll(s, "-", "_")+"_") {
				if s == own {
					return ""
				}
				return s
			}
		}
	}
	return ""
}

func matchedProtectedPaths(repo *git.Repo, root, slug string, cfg *project.Config, request string) ([]string, error) {
	protectedSet, err := buildProtectedSet(root, slug, cfg)
	if err != nil {
		return nil, err
	}
	slugs, err := historicalSlugs(repo, root)
	if err != nil {
		return nil, err
	}
	stepsDirs := historicalStepsDirs(cfg)
	var matched []string
	seen := map[string]bool{}
	add := func(p string) {
		if p != "" && !seen[p] {
			seen[p] = true
			matched = append(matched, p)
		}
	}
	for _, raw := range requestPathTokens(editableText(request)) {
		if !hasAlphaNum(raw) {
			continue
		}
		for _, form := range tokenVariants(raw) {
			if !hasAlphaNum(form) {
				continue
			}
			norm := trimLeadingRoot(form)
			if norm == "" {
				continue
			}
			if hit := bareConfigPath(norm); hit != "" {
				add(hit)
				break
			}
			hit := ""
			for cand := norm; cand != ""; {
				if m := matchProtectedCandidate(cand, protectedSet, slugs, slug, stepsDirs, cfg.Protect); m != "" {
					hit = m
					break
				}
				_, rest, ok := strings.Cut(cand, "/")
				if !ok {
					break
				}
				cand = rest
			}
			if hit != "" {
				add(hit)
				break
			}
		}
	}
	return matched, nil
}

func bareConfigPath(norm string) string {
	switch norm {
	case "project.yaml":
		return project.ConfigPath
	case "models.yaml":
		return project.ModelsPath
	default:
		return ""
	}
}

func tokenVariants(raw string) []string {
	out := []string{raw}
	seen := map[string]bool{raw: true}
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for i := 0; i < len(out); i++ {
		s := out[i]
		add(strings.TrimRight(s, ".?"))
		add(strings.TrimLeft(s, "@"))
		if len(s) >= 2 && s[0] == s[len(s)-1] && (s[0] == '*' || s[0] == '_') {
			add(s[1 : len(s)-1])
		}
		if t := strings.TrimLeft(s, "*"); !strings.HasPrefix(t, ".") || strings.Contains(t, "/") {
			add(t)
		}
		add(strings.TrimRight(s, "*"))
		add(strings.TrimLeft(s, "_"))
		add(strings.TrimRight(s, "_"))
	}
	slices.SortStableFunc(out, func(a, b string) int {
		return len(a) - len(b)
	})
	// Emphasis may open right before a dot file (`**.env must change`). This reading comes last,
	// so a star glob such as `*.sum` is matched under its own name first.
	if rest := strings.TrimLeft(raw, "@*_"); strings.HasPrefix(rest, ".") {
		add(strings.TrimRight(rest, ".?*_"))
	}
	return out
}

func isPathGlob(cand string) bool {
	if !strings.Contains(cand, "/") {
		return false
	}
	if strings.HasPrefix(cand, "*") && !strings.HasPrefix(cand, "*/") && !strings.HasPrefix(cand, "**/") {
		return false
	}
	if strings.HasSuffix(cand, "*") && !strings.HasSuffix(cand, "/*") && !strings.HasSuffix(cand, "/**") {
		return false
	}
	return strings.Contains(cand, "*") || strings.Contains(strings.TrimRight(cand, "?"), "?")
}

func matchProtectedCandidate(cand string, protectedSet map[string]bool, slugs []string, own string, stepsDirs, protect []string) string {
	if protectedSet[cand] {
		return cand
	}
	if historicalOwner(slugs, own, stepsDirs, cand) != "" {
		return cand
	}
	for _, entry := range protect {
		if matchProtectEntry(entry, cand) {
			return cand
		}
	}
	if isPathGlob(cand) {
		for p := range protectedSet {
			if matchProtectGlob(cand, p) {
				return cand
			}
		}
	}
	return ""
}

func isTokenChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
		b == '_' || b == '-' || b == '/' || b == '.' || b == '@' || b == '+' || b == '*' || b == '?'
}

func hasAlphaNum(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' {
			return true
		}
	}
	return false
}

func trimLeadingRoot(s string) string {
	for {
		if rest, ok := strings.CutPrefix(s, "./"); ok {
			s = rest
		} else if rest, ok := strings.CutPrefix(s, "/"); ok {
			s = rest
		} else {
			return s
		}
	}
}

func requestPathTokens(text string) []string {
	var out []string
	seen := map[string]bool{}
	for i := 0; i < len(text); {
		for i < len(text) && !isTokenChar(text[i]) {
			i++
		}
		start := i
		for i < len(text) && isTokenChar(text[i]) {
			i++
		}
		if i == start {
			continue
		}
		tok := text[start:i]
		if seen[tok] {
			continue
		}
		seen[tok] = true
		out = append(out, tok)
	}
	return out
}

func matchProtectEntry(entry, candidate string) bool {
	pat := strings.TrimRight(entry, "/")
	if pat == "" {
		return false
	}
	if strings.HasSuffix(entry, "/") {
		return matchProtectGlob(pat+"/**", candidate)
	}
	return matchProtectGlob(pat, candidate) || matchProtectGlob(pat+"/**", candidate)
}

func matchProtectGlob(pat, s string) bool {
	m, n := len(pat), len(s)
	memo := make([]int8, (m+1)*(n+1))
	var match func(i, j int) bool
	match = func(i, j int) bool {
		idx := i*(n+1) + j
		if memo[idx] != 0 {
			return memo[idx] == 1
		}
		var ok bool
		switch {
		case i == m:
			ok = j == n
		case strings.HasPrefix(pat[i:], "**/"):
			if match(i+3, j) {
				ok = true
			} else {
				for k := j; k < n; k++ {
					if s[k] == '/' && match(i+3, k+1) {
						ok = true
						break
					}
				}
			}
		case strings.HasPrefix(pat[i:], "**"):
			ok = match(i+2, j) || (j < n && match(i, j+1))
		case pat[i] == '*':
			ok = match(i+1, j) || (j < n && s[j] != '/' && match(i, j+1))
		case pat[i] == '?':
			ok = j < n && s[j] != '/' && match(i+1, j+1)
		default:
			ok = j < n && pat[i] == s[j] && match(i+1, j+1)
		}
		if ok {
			memo[idx] = 1
		} else {
			memo[idx] = -1
		}
		return ok
	}
	return match(0, 0)
}

func requestTitle(slug, request string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(request), "\n")
	first = strings.TrimRight(strings.TrimSpace(strings.TrimLeft(first, "# ")), ".:")
	if strings.Contains(first, " ") && !strings.ContainsAny(first, "`:") && len(titleProblems(first)) == 0 {
		return capitalize(first)
	}
	words := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' })
	for len(words) > 1 && (titleLength(strings.Join(words, " ")) > 50 || trailingJoiners[words[len(words)-1]]) {
		words = words[:len(words)-1]
	}
	if len(words) == 0 {
		return "Change"
	}
	if trailingJoiners[words[len(words)-1]] {
		words = append(words, "change")
	}
	return capitalize(strings.Join(words, " "))
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

func requestIntentText(slug, request string) string {
	return "# " + requestTitle(slug, request) + "\n\n" +
		"Slug: " + slug + "\n" +
		requestModelLine + "\n" +
		"Acceptance:\n\n" +
		"## Feasibility\n\n- none\n\n" +
		"## Source comparison\n\n- addressed: the request below is the whole contract, quoted unchanged.\n\n" +
		requestSection + "\n\n" + demoteHeadings(request) + "\n"
}

func fenceMarker(line string) (string, bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return "", false
	}
	if strings.HasPrefix(trimmed, "```") {
		n := len(trimmed) - len(strings.TrimLeft(trimmed, "`"))
		if strings.Contains(trimmed[n:], "`") {
			return "", false
		}
		return trimmed[:n], true
	}
	if strings.HasPrefix(trimmed, "~~~") {
		n := len(trimmed) - len(strings.TrimLeft(trimmed, "~"))
		return trimmed[:n], true
	}
	return "", false
}

func closesFence(line, fence string) bool {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || !strings.HasPrefix(trimmed, fence) {
		return false
	}
	rest := strings.TrimLeft(trimmed, fence[:1])
	return strings.Trim(rest, " \t") == ""
}

func demoteHeadingLine(line string) string {
	i := 0
	for i < len(line) && i < 3 && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	hashes := 0
	for i+hashes < len(line) && line[i+hashes] == '#' {
		hashes++
	}
	if (hashes == 1 || hashes == 2) && i+hashes < len(line) && (line[i+hashes] == ' ' || line[i+hashes] == '\t') {
		return line[:i] + "###" + line[i+hashes:]
	}
	return line
}

func demoteHeadings(text string) string {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
	fence := ""
	for i, line := range lines {
		if fence != "" {
			if closesFence(line, fence) {
				fence = ""
			}
			continue
		}
		if marker, ok := fenceMarker(line); ok {
			fence = marker
			continue
		}
		lines[i] = demoteHeadingLine(line)
	}
	return strings.Join(lines, "\n")
}

type validPackageFacts struct {
	CheckoutID   string   `json:"checkout_id"`
	Paths        []string `json:"paths"`
	SHA256       string   `json:"sha256"`
	PackageState string   `json:"package_state"`
}

func writeValidPackageFacts(root, slug string, cfg *project.Config) error {
	paths, err := project.Baseline(root, slug, cfg)
	if err != nil {
		return err
	}
	paths = slices.Clone(paths)
	slices.Sort(paths)
	checkout, err := project.Checkout(root)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, ".kogen/local/packages")
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return err
	}
	return project.WriteJSONAtomic(filepath.Join(dir, slug+".json"), validPackageFacts{
		CheckoutID:   checkout.ID,
		Paths:        paths,
		SHA256:       project.Hash(root, paths),
		PackageState: "valid",
	})
}

func writeRequestIntent(ctx context.Context, s *sys.Session, in ShapeInput, repo *git.Repo) (exit int, err error) {
	root, slug := repo.Dir, in.Slug
	rec := openRunRecord(root, repo, "shape", slug, in.KogenVersion, nil, in.Now)
	defer func() {
		if rec != nil {
			_ = rec.Close(recordOutcome(exit, err, ""))
		}
	}()
	lock, err := git.AcquireBuild(root, s)
	if err != nil {
		return 0, err
	}
	defer lock.Release()
	if err := recoverRevision(root, slug); err != nil {
		return 0, err
	}
	cfg, err := project.LoadConfig(root)
	if err != nil {
		return 0, err
	}
	if in.Revise == "" && in.DispatchRequest != "" && in.DispatchRequest != in.Request {
		return 0, sys.Fail("knowledge", "request_changed", "this knowledge job belongs to another request. Restore the original request or dispatch a new job", 3)
	}
	if strings.TrimSpace(in.Request) == "" {
		return 0, sys.Fail("request", "empty", "request is empty", 2)
	}
	if err := requestPathRefusal(repo, root, slug, cfg, in.Request); err != nil {
		return 0, err
	}
	path := filepath.Join(root, project.IntentMDPath(slug))
	existing, readErr := os.ReadFile(path)
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		return 0, readErr
	}
	text := requestIntentText(slug, in.Request)
	var source *project.SourceRef
	if in.Revise != "" {
		if !refineHashPattern.MatchString(in.Revise) {
			return 0, sys.Fail("intent", "refinement_hash", "--revise requires the full 64-character lowercase SHA-256", 2)
		}
		if err := checkRevisionBuildCustody(root, slug, s.Env); err != nil {
			return 0, err
		}
		if err := checkRevisionHash(root, slug, in.Revise, cfg); err != nil {
			return 0, err
		}
		if source, err = project.BindSource(root, slug); err != nil {
			return 0, err
		}
		text = strings.TrimRight(string(existing), "\n") + "\n\n### Correction\n\n" + demoteHeadings(in.Request) + "\n"
	} else if readErr == nil {
		tracked, err := repo.OK("ls-files", "--", project.IntentDir(slug))
		if err != nil {
			return 0, err
		}
		if tracked != "" || !review.IsRequestIntent(string(existing)) {
			return 0, draftDiagnostic(root, slug, "exists", slug+" is already shaped", 5, nil, nil)
		}
	}
	origin, err := project.CaptureOrigin(root, cfg)
	if err != nil {
		return 0, err
	}
	sourcePath := in.RequestPath
	if sourcePath == "" {
		sourcePath = "-"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return 0, err
	}
	if in.Revise != "" {
		if _, err := project.RefineSource(root, slug, project.NewSourceRequest(in.Request, sourcePath), in.Revise, source); err != nil {
			return 0, err
		}
	} else if err := project.CaptureSource(root, slug, cfg, project.ShapeSource{
		Request: in.Request, SourcePath: sourcePath, Rounds: []map[string]any{}, Origin: project.SourceOrigin{
			Head: origin.Head, Tree: origin.Tree, Configuration: origin.Configuration,
		},
	}); err != nil {
		return 0, err
	}
	if in.Revise == "" {
		if err := os.RemoveAll(filepath.Join(root, ".kogen/local/shaping", slug)); err != nil {
			return 0, err
		}
		if err := retireStaleApproval(s, root, slug, cfg); err != nil {
			return 0, err
		}
	}
	if err := writeValidPackageFacts(root, slug, cfg); err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	s.Puts("shaped " + slug)
	s.Puts("  - " + project.IntentMDPath(slug))
	s.Puts("Next: kogen intent approve " + slug)
	return 0, nil
}

func requestPathRefusal(repo *git.Repo, root, slug string, cfg *project.Config, request string) error {
	if answersOnly(request) {
		return sys.Fail("request", "answers_file", "a request Intent takes no answers file without pending questions: pass the whole request, with the decisions in its text", 2)
	}
	if err := requestRefusal(root, request); err != nil {
		return err
	}
	if namesProvenCommit(request) {
		return nil
	}
	files, err := matchedProtectedPaths(repo, root, slug, cfg, request)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		e := sys.Fail("request", "protected_file", "the request names a protected file, which a request Intent cannot change: delete .kogen/intents/"+slug+"/ and shape again so a model can shape it", 1)
		for _, f := range files {
			e.Lines = append(e.Lines, "`"+f+"` is protected")
		}
		return e
	}
	return nil
}

func answersOnly(input string) bool {
	if strings.TrimSpace(input) == "all: recommended" {
		return true
	}
	lines := 0
	for _, line := range strings.Split(input, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !answerLine.MatchString(line) {
			return false
		}
		lines++
	}
	return lines > 0
}

func isRequestIntentFile(root, slug string) bool {
	b, err := os.ReadFile(filepath.Join(root, project.IntentMDPath(slug)))
	return err == nil && review.IsRequestIntent(string(b))
}
