package shape

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

var setupRepairRe = regexp.MustCompile(`^This change repairs setup: \S.*\.$`)

func setupRepairLines(text string) []string {
	var lines []string
	fence := byte(0)
	fenceLen := 0
	inComment := false
	for _, line := range strings.Split(text, "\n") {
		if inComment {
			if strings.Contains(line, "-->") {
				inComment = false
			}
			continue
		}
		if strings.Contains(line, "<!--") {
			if !strings.Contains(line, "-->") {
				inComment = true
			}
			continue
		}
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if indent <= 3 && len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			n := 0
			for n < len(trimmed) && trimmed[n] == trimmed[0] {
				n++
			}
			if n >= 3 {
				if fence == 0 {
					fence, fenceLen = trimmed[0], n
				} else if trimmed[0] == fence && n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
					fence = 0
				}
				continue
			}
		}
		if fence != 0 || indent >= 4 || strings.HasPrefix(line, "\t") {
			continue
		}
		if t := strings.TrimSpace(line); setupRepairRe.MatchString(t) {
			lines = append(lines, t)
		}
	}
	return lines
}

func requestedRepairLines(requests []string) []string {
	var lines []string
	for _, r := range requests {
		for _, l := range setupRepairLines(r) {
			if !slices.Contains(lines, l) {
				lines = append(lines, l)
			}
		}
	}
	return lines
}

func setupRepairProblems(intent string, requests []string) []string {
	want, got := requestedRepairLines(requests), setupRepairLines(intent)
	var problems []string
	for _, l := range got {
		if !slices.Contains(want, l) {
			problems = append(problems, "intent.md: the request does not hold the line `"+l+"`: remove it")
		}
	}
	for _, l := range want {
		if !slices.Contains(got, l) {
			problems = append(problems, "intent.md: copy the request's line `"+l+"` word for word onto its own line, outside code blocks")
		}
	}
	return problems
}

func tolerateSetup(s *sys.Session, root string, err error, requests ...string) (string, error) {
	f, failed := setupFailureOf(err)
	lines := requestedRepairLines(requests)
	if !failed || len(lines) == 0 {
		return "", err
	}
	if screen, serr := screenProject(root); serr != nil || screen {
		return "", errors.Join(err, serr)
	}
	redact := verify.NewRedactor(s.Env, s.Getenv("HOME")).Redact
	s.Progress("kogen: setup fails and the request repairs setup; no scenario runs before Build")
	return fmt.Sprintf("# Setup fails on the unchanged tree\n\nThe request repairs it. This setup command exits %d:\n\n    %s\n\nIts output:\n\n    %s\n\n"+
		"Put this line of the request word for word on its own line of intent.md, outside code blocks:\n\n%s\n\n"+
		"No scenario runs before Build, which runs the whole setup again on the change. Write no `controls.json`, although the instructions above ask for one, "+
		"and declare no Feasibility evidence (write `- none` under `## Feasibility`).\n",
		f.status, strings.ReplaceAll(redact(f.command), "\n", "\n    "), strings.ReplaceAll(redact(f.output), "\n", "\n    "), strings.Join(lines, "\n")), nil
}

func isMissingModule(message string) bool {
	return strings.Contains(message, "Cannot find module ") || strings.Contains(message, "Cannot find package ")
}

func excuseMissingModules(items []verify.StepItem) {
	missing := func(it verify.StepItem) bool { return it.Check == "load" && isMissingModule(it.Detail) }
	if !slices.ContainsFunc(items, missing) {
		return
	}
	for i, it := range items {
		if missing(it) || it.Check == "steps" && it.Detail == "undefined step" {
			items[i].OK, items[i].Detail = true, ""
		}
	}
}
