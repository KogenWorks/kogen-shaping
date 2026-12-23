package shape

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-loop/sys"
)

// requestContradictionPairs is the one filter of Shape and CheckRequestText: it keeps only pairs
// of complete, verbatim request lines.
func requestContradictionPairs(args map[string]any, request string) []RequestContradiction {
	entries, _ := args["request_contradictions"].([]any)
	var pairs []RequestContradiction
	lines := strings.Split(request, "\n")
	for _, entry := range entries {
		m, _ := entry.(map[string]any)
		quotes, ok := m["request_quotes"].([]any)
		if !ok || len(quotes) != 2 {
			continue
		}
		first, firstOK := quotes[0].(string)
		second, secondOK := quotes[1].(string)
		if !firstOK || !secondOK || first == "" || second == "" {
			continue
		}
		i, j := slices.Index(lines, first), slices.Index(lines, second)
		if i >= 0 && j >= 0 {
			pairs = append(pairs, RequestContradiction{First: first, Second: second, FirstLine: i + 1, SecondLine: j + 1, Why: textOf(m["why"])})
		}
	}
	return pairs
}

// requestContradictions are the refusal lines of Shape, one per kept pair.
func requestContradictions(args map[string]any, request string) []string {
	var problems []string
	for _, c := range requestContradictionPairs(args, request) {
		problems = append(problems, fmt.Sprintf("Request contradiction: %q and %q | why: %s", c.First, c.Second, c.Why))
	}
	return problems
}

// conflictQuotesKey is the key of a saved question that holds the two request lines it settles.
// Ordinary questions never carry it.
const conflictQuotesKey = "request_quotes"

// optionLabels are the distinct, non-empty option labels of a conflict entry.
func optionLabels(entry map[string]any) []string {
	list, _ := entry["options"].([]any)
	var labels []string
	for _, o := range list {
		label, _ := o.(string)
		if label = strings.TrimSpace(label); label != "" && !slices.Contains(labels, label) {
			labels = append(labels, label)
		}
	}
	return labels
}

// conflictPair is the pair of complete request lines an entry quotes; ok is false otherwise.
func conflictPair(entry any, request string) (RequestContradiction, bool) {
	pairs := requestContradictionPairs(map[string]any{"request_contradictions": []any{entry}}, request)
	if len(pairs) == 0 {
		return RequestContradiction{}, false
	}
	return pairs[0], true
}

// conflictQuestion puts a conflict to the caller: both lines, the earlier one first, then what
// is asked. No option is recommended.
func conflictQuestion(c RequestContradiction, entry map[string]any) map[string]any {
	if c.SecondLine < c.FirstLine {
		c.First, c.Second, c.FirstLine, c.SecondLine = c.Second, c.First, c.SecondLine, c.FirstLine
	}
	var options []any
	for _, label := range optionLabels(entry) {
		options = append(options, map[string]any{"label": label, "recommended": false})
	}
	return map[string]any{
		"question": fmt.Sprintf("The request contradicts itself: line %d \"%s\" and line %d \"%s\" cannot both hold. %s",
			c.FirstLine, c.First, c.SecondLine, c.Second, strings.TrimSpace(textOf(entry["question"]))),
		"kind": "product", "options": options, conflictQuotesKey: []any{c.First, c.Second},
	}
}

// settledConflict reports whether the caller was already asked about the same two lines, in
// either order. A saved round is answered in full before shaping continues.
func (sh *shaping) settledConflict(c RequestContradiction) bool {
	for _, round := range sh.rounds {
		for _, q := range questionsOf(round) {
			quotes, _ := q[conflictQuotesKey].([]any)
			if len(quotes) == 2 && (quotes[0] == c.First && quotes[1] == c.Second || quotes[0] == c.Second && quotes[1] == c.First) {
				return true
			}
		}
	}
	return false
}

// requestConflicts reads the request_conflicts of a submission: one question for the caller per
// entry, or what is missing in the entries. Both are nil when no entry is left to ask: the list
// is absent or empty, or the caller already answered every pair in it.
func (sh *shaping) requestConflicts(args map[string]any) (questions []map[string]any, problems []string) {
	value := args["request_conflicts"]
	if value == nil {
		return nil, nil
	}
	list, ok := value.([]any)
	if !ok {
		return nil, []string{"request_conflicts must be a list"}
	}
	for i, raw := range list {
		entry, _ := raw.(map[string]any)
		pair, quoted := conflictPair(entry, sh.request)
		if quoted && sh.settledConflict(pair) {
			continue
		}
		var missing []string
		if !quoted {
			missing = append(missing, "request_quotes must be two complete request lines, word for word")
		}
		if !isText(entry["question"]) {
			missing = append(missing, "question is missing")
		}
		if len(optionLabels(entry)) < 2 {
			missing = append(missing, "options must hold at least two different, non-empty labels")
		}
		if missing != nil {
			problems = append(problems, fmt.Sprintf("request_conflicts entry %d: %s", i+1, strings.Join(missing, "; ")))
			continue
		}
		questions = append(questions, conflictQuestion(pair, entry))
	}
	if problems != nil {
		return nil, problems
	}
	return questions, nil
}

// judgeContradictions reads the decision check's request_contradictions without the pairs the
// caller already answered. A technical pair ends Shape, since the request has to be rewritten:
// then problems lists every pair. When a person settles all of them, they are questions instead.
func (sh *shaping) judgeContradictions(args map[string]any) (problems []string, questions []map[string]any) {
	entries, _ := args["request_contradictions"].([]any)
	var open []any
	technical := false
	for _, raw := range entries {
		pair, quoted := conflictPair(raw, sh.request)
		if !quoted || sh.settledConflict(pair) {
			continue
		}
		open = append(open, raw)
		entry := raw.(map[string]any)
		if entry["needs_person"] == true && isText(entry["question"]) && len(optionLabels(entry)) >= 2 {
			questions = append(questions, conflictQuestion(pair, entry))
		} else {
			technical = true
		}
	}
	if technical {
		return requestContradictions(map[string]any{"request_contradictions": open}, sh.request), nil
	}
	return nil, questions
}

func requestContradictionDiagnostic(root, slug string, problems, files []string) error {
	e := sys.Fail("intent", "not_ready", "the request contradicts itself", 1)
	e.Lines = append(e.Lines, problems...)
	e.Lines = append(e.Lines, "Retained draft files:")
	e.Lines = append(e.Lines, draftFiles(root, slug, files)...)
	e.Lines = append(e.Lines, draftRecovery(slug)...)
	return e
}
