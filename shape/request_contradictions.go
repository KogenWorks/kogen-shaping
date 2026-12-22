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

func requestContradictionDiagnostic(root, slug string, problems, files []string) error {
	e := sys.Fail("intent", "not_ready", "the request contradicts itself", 1)
	e.Lines = append(e.Lines, problems...)
	e.Lines = append(e.Lines, "Retained draft files:")
	e.Lines = append(e.Lines, draftFiles(root, slug, files)...)
	e.Lines = append(e.Lines, draftRecovery(slug)...)
	return e
}
