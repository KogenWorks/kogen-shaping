package shape

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

var (
	protectedForbidRe = regexp.MustCompile(`(?i)\b(?:must\s+not|do\s+not|don't|cannot|can't|never|forbid|forbidden|prohibit|prohibited|without|no|unchanged|untouched|leave\s+alone|do\s+not\s+touch|must\s+not\s+touch)\b`)
	protectedTouchRe  = regexp.MustCompile(`(?i)\b(?:edit|edits|editing|modify|modifies|modifying|change|changes|changing|update|updates|updating|rewrite|rewrites|rewriting|overwrite|overwrites|overwriting|replace|replaces|replacing|delete|deletes|deleting|remove|removes|removing|patch|patches|patching|alter|alters|altering|write|writes|writing|touch|touches|touching|untouched|unchanged)\b`)
	configChangeRe    = regexp.MustCompile(`(?i)\b(?:edit|modify|change|update|rewrite|overwrite|replace|patch|alter|add|remove|set)\b`)
	configWordRe      = regexp.MustCompile(`(?i)\b(?:config|configuration|project\.yaml|models\.yaml|model\s+lineup|checks?)\b`)
	keptRestRe        = regexp.MustCompile(`(?i)(?:\b(?:keep|keeps|keeping|leave|leaves|leaving)\s+)?(?:\b(?:all|every|each)\s+)?(?:\b(?:the|of\s+the)\s+)?\b(?:other|existing|remaining)\s+(?:check\s+)?(?:lines?|checks?|settings?)(?:(?:\s*,\s*|\s+(?:and|or)\s+)(?:lines?|checks?|settings?))*(?:\s+(?:is|are|stays?|remains?))?\s+(?:unchanged|untouched)\b`)
	askedChangeRe     = regexp.MustCompile(`(?i)\b(?:add|adds|gain|gains|edit|edits|change|changes|update|updates|replace|replaces|remove|removes|set|sets)\b`)
)

func protectedEditsRequestProblems(root, slug string, cfg *project.Config, intent *project.Intent, request string, rounds []map[string]any) ([]string, error) {
	if intent == nil {
		return nil, nil
	}
	edits, err := project.ValidateProtectedEdits(root, slug, cfg, intent)
	if err != nil {
		if e, ok := sys.AsError(err); ok && e.Class == "intent" && e.Reason == "protected_edits" {
			return e.Lines, nil
		}
		return nil, err
	}
	if len(edits) == 0 {
		return nil, nil
	}
	sources := protectedEditSources(request, rounds)
	var problems []string
	for _, edit := range edits {
		if sentence, forbidden := pathForbiddenBySources(edit.Path, sources); forbidden {
			problems = append(problems, fmt.Sprintf("%q cannot be allowed because the request or answers forbid changing it: %s", edit.Path, strings.TrimSpace(sentence)))
		}
		if (edit.Path == project.ConfigPath || edit.Path == project.ModelsPath) && !configChangeRequested(edit.Path, sources) {
			problems = append(problems, fmt.Sprintf("%q cannot be allowed unless the request or answers ask for a configuration change", edit.Path))
		}
	}
	return problems, nil
}

func protectedEditSources(request string, rounds []map[string]any) []string {
	var out []string
	if strings.TrimSpace(request) != "" {
		out = append(out, request)
	}
	for _, round := range rounds {
		for _, k := range []string{"answers", "answer", "response", "text"} {
			switch v := round[k].(type) {
			case string:
				if strings.TrimSpace(v) != "" {
					out = append(out, v)
				}
			case []any:
				for _, item := range v {
					if m, ok := item.(map[string]any); ok {
						if ans, ok := m["answer"].(string); ok && strings.TrimSpace(ans) != "" {
							out = append(out, ans)
						}
					}
				}
			case []map[string]any:
				for _, m := range v {
					if ans, ok := m["answer"].(string); ok && strings.TrimSpace(ans) != "" {
						out = append(out, ans)
					}
				}
			}
		}
	}
	return out
}

func pathForbiddenBySources(p string, sources []string) (string, bool) {
	for _, src := range sources {
		for _, line := range strings.Split(src, "\n") {
			for _, sentence := range splitProtectedSentences(line) {
				if !namesPath(sentence, p) {
					continue
				}
				judged := withoutKeptRest(p, sentence)
				if protectedForbidRe.MatchString(judged) && protectedTouchRe.MatchString(judged) {
					return sentence, true
				}
				if strings.Contains(strings.ToLower(judged), "is protected") && protectedForbidRe.MatchString(judged) {
					return sentence, true
				}
			}
		}
	}
	return "", false
}

func configChangeRequested(p string, sources []string) bool {
	for _, src := range sources {
		for _, line := range strings.Split(src, "\n") {
			for _, sentence := range splitProtectedSentences(line) {
				if protectedForbidRe.MatchString(withoutKeptRest(p, sentence)) {
					continue
				}
				if namesPath(sentence, p) && configChangeRe.MatchString(sentence) {
					return true
				}
				if configWordRe.MatchString(sentence) && configChangeRe.MatchString(sentence) {
					return true
				}
			}
		}
	}
	return false
}

func withoutKeptRest(p, sentence string) string {
	if p != project.ConfigPath && p != project.ModelsPath {
		return sentence
	}
	asked := keptRestRe.ReplaceAllString(sentence, "")
	if !askedChangeRe.MatchString(asked) || protectedForbidRe.MatchString(asked) {
		return sentence
	}
	return asked
}

func splitProtectedSentences(line string) []string {
	var out []string
	rest := line
	for rest != "" {
		loc := requestSentenceRe.FindStringIndex(rest)
		if loc == nil {
			out = append(out, rest)
			break
		}
		out = append(out, rest[:loc[1]])
		rest = rest[loc[1]:]
	}
	return out
}

func allowedProtectedCardLines(edits []project.ProtectedEdit) []string {
	if len(edits) == 0 {
		return nil
	}
	lines := make([]string, 0, len(edits)+1)
	lines = append(lines, "Allowed protected edits")
	for _, edit := range edits {
		lines = append(lines, fmt.Sprintf("  - %s: %s", edit.Path, edit.Reason))
	}
	return lines
}

type contractProtectedEditFinding struct {
	path  string
	quote string
	why   string
}

type contractProtectedEditItem struct {
	finding   contractProtectedEditFinding
	evidenced bool
}

func parseContractProtectedEdits(v any) ([]contractProtectedEditFinding, string) {
	list, ok := v.([]any)
	if !ok {
		return nil, "protected_edits must be a list"
	}
	out := make([]contractProtectedEditFinding, 0, len(list))
	for _, raw := range list {
		m, ok := raw.(map[string]any)
		if !ok || !exactKeys(m, "path", "quote", "why") {
			return nil, `each protected_edits item must have exactly "path", "quote" and "why"`
		}
		p, pok := m["path"].(string)
		q, qok := m["quote"].(string)
		w, wok := m["why"].(string)
		if !pok || !qok || !wok {
			return nil, `each protected_edits field "path", "quote" and "why" must be a string`
		}
		out = append(out, contractProtectedEditFinding{path: p, quote: q, why: w})
	}
	return out, ""
}

func (e contractEvidence) protectedEditItem(f contractProtectedEditFinding) contractProtectedEditItem {
	evidenced := strings.TrimSpace(f.path) != "" && strings.TrimSpace(f.quote) != "" && strings.TrimSpace(f.why) != "" &&
		strings.Contains(e.intent, f.quote)
	return contractProtectedEditItem{finding: f, evidenced: evidenced}
}

func contractProtectedEditFindingLine(n int, item contractProtectedEditItem) string {
	f := item.finding
	return fmt.Sprintf("%d. protected_edit path=%q quote=%q why=%q", n, normalizeWhitespace(f.path), normalizeWhitespace(f.quote), normalizeWhitespace(f.why))
}

func applyProtectedEditVerdicts(items []contractProtectedEditItem, first int, verdicts []contractVerdict) []string {
	counted := countedVerdicts(verdicts)
	var out []string
	n := first
	for _, item := range items {
		if !item.evidenced {
			continue
		}
		v, ok := counted[n]
		n++
		if ok && v.verdict == "confirmed" {
			f := item.finding
			out = append(out, fmt.Sprintf("- %s: %s (%s)", f.path, strings.TrimSpace(f.why), strings.TrimSpace(f.quote)))
		}
	}
	return out
}

func protectedEditHeadline(n int) string {
	return fmt.Sprintf("Protected edits check: %d protected file allowance(s) are wider than the Request; remove each unnecessary `This change edits protected file ...` line from intent.md.", n)
}
