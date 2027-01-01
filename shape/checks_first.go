package shape

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

type acceptanceCheck struct {
	Kind string `json:"kind"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type checksFirstRecord struct {
	Slug          string            `json:"slug"`
	Phase         string            `json:"phase"`
	RequestSHA256 string            `json:"request_sha256"`
	Checks        []acceptanceCheck `json:"checks"`
}

func checksFirstPath(slug string) string {
	return ".kogen/local/checks-first/" + slug + ".json"
}

func requiresChecksFirst(request string) bool {
	seen := map[string]bool{}
	fence := ""
	for _, raw := range strings.Split(request, "\n") {
		line := strings.TrimRight(raw, "\r")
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
		if level, name, ok := shapedHeading(line); ok {
			if level <= 2 {
				seen[name] = true
			}
			continue
		}
		if name, ok := shapedLabel(line); ok {
			seen[name] = true
		}
	}
	return seen["problem"] && seen["need"]
}

func isPlaceholderCheck(text string) bool {
	s := strings.ToLower(strings.Trim(strings.TrimSpace(text), ".:;-_[]()"))
	switch s {
	case "", "tbd", "todo", "n/a", "na", "none", "later", "placeholder", "fixme":
		return true
	}
	return false
}

func deriveAcceptanceChecks(request string) ([]acceptanceCheck, []string, bool) {
	var checks []acceptanceCheck
	var problems []string
	seenOutcomes := map[string]int{}
	hasAcceptance := false
	section, fence, block, fenceText := "", "", "", ""
	blockLine, fenceLine := 0, 0
	listItem := false
	endBlock := func() {
		trimmed := strings.TrimSpace(block)
		if section == "acceptance" && trimmed != "" {
			if m := requestOutcomeRe.FindStringSubmatchIndex(trimmed); m != nil {
				outcome := strings.TrimSpace(trimmed[m[2]:m[3]])
				if outcome == "" || isPlaceholderCheck(outcome) {
					problems = append(problems, fmt.Sprintf("acceptance item has an empty Outcome (request line %d)", blockLine))
				} else {
					key := outcomeKey(outcome)
					if prev, dup := seenOutcomes[key]; dup {
						problems = append(problems, fmt.Sprintf("acceptance items on lines %d and %d have the same observable outcome", prev, blockLine))
					} else {
						seenOutcomes[key] = blockLine
						checks = append(checks, acceptanceCheck{Kind: "outcome", Line: blockLine, Text: outcome})
					}
				}
			} else if isPlaceholderCheck(trimmed) {
				problems = append(problems, fmt.Sprintf("acceptance criterion is a placeholder (request line %d): %s", blockLine, trimmed))
			} else if !listItem && strings.HasSuffix(trimmed, ":") {
			} else if isCheckText(trimmed, listItem) {
				checks = append(checks, acceptanceCheck{Kind: "criterion", Line: blockLine, Text: trimmed})
			} else {
				problems = append(problems, fmt.Sprintf("acceptance criterion is uncheckable (request line %d): %s", blockLine, trimmed))
			}
		}
		block, blockLine, listItem = "", 0, false
	}
	for i, raw := range strings.Split(request, "\n") {
		lineNum := i + 1
		line := strings.TrimRight(raw, "\r")
		blank := strings.TrimSpace(line) == ""
		if fence != "" {
			if closesFence(line, fence) {
				if section == "acceptance" {
					code := strings.TrimSpace(fenceText)
					if code == "" {
						problems = append(problems, fmt.Sprintf("acceptance code block is empty (request line %d)", fenceLine))
					} else {
						checks = append(checks, acceptanceCheck{Kind: "command", Line: fenceLine, Text: code})
					}
				}
				fence, fenceText, fenceLine = "", "", 0
			} else if section == "acceptance" {
				if fenceText != "" {
					fenceText += "\n"
				}
				fenceText += line
			}
			continue
		}
		if marker, ok := fenceMarker(line); ok {
			endBlock()
			fence, fenceText, fenceLine = marker, "", lineNum
			continue
		}
		if level, name, ok := shapedHeading(line); ok {
			endBlock()
			if level <= 2 {
				section = name
				if name == "acceptance" {
					hasAcceptance = true
				}
			}
			continue
		}
		if name, ok := shapedLabel(line); ok {
			endBlock()
			section = name
			if name == "acceptance" {
				hasAcceptance = true
			}
			continue
		}
		if blank || isDivider(line) {
			endBlock()
			continue
		}
		if text, ok := listItemText(line); ok {
			endBlock()
			block, blockLine, listItem = text, lineNum, true
		} else {
			if blockLine == 0 {
				blockLine = lineNum
			}
			if block != "" {
				block += " "
			}
			block += strings.TrimSpace(line)
		}
	}
	endBlock()
	if !hasAcceptance {
		problems = append(problems, "missing Acceptance section")
	} else if len(checks) == 0 && len(problems) == 0 {
		problems = append(problems, "Acceptance section has no checkable acceptance criteria")
	}
	return checks, problems, hasAcceptance
}

func checksFirstRefusal(request string) ([]acceptanceCheck, error) {
	checks, problems, _ := deriveAcceptanceChecks(request)
	if len(problems) == 0 {
		return checks, nil
	}
	e := sys.Fail("request", "checks_first_invalid", "acceptance checks failed before prose generation: "+strings.Join(problems, "; "), 1)
	e.Lines = problems
	return nil, e
}

func writeChecksFirstRecord(root, slug, request string, checks []acceptanceCheck) (string, error) {
	rel := checksFirstPath(slug)
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o777); err != nil {
		return "", err
	}
	rec := checksFirstRecord{
		Slug:          slug,
		Phase:         "checks_validated",
		RequestSHA256: ContentHash([]byte(request)),
		Checks:        checks,
	}
	if err := project.WriteJSONAtomic(full, rec); err != nil {
		return "", err
	}
	return rel, nil
}

func validateChecksFirst(root, slug, request string) (string, []acceptanceCheck, error) {
	checks, err := checksFirstRefusal(request)
	if err != nil {
		return "", nil, err
	}
	rel, err := writeChecksFirstRecord(root, slug, request, checks)
	if err != nil {
		return "", nil, err
	}
	return rel, checks, nil
}
