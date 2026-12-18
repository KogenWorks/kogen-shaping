package shape

import (
	"fmt"
	"path/filepath"
	"strings"
)

// proofSizeThresholdLines is the advisory package line-count trigger, derived from
// 451 landed items measured 11-17 Dec 2026 (median 229 package lines; packages of
// 500 or more lines landed 55% on the first attempt). It is not a cap and never
// refuses a submission.
const proofSizeThresholdLines = 500

// proofLineCount counts the lines in s, counting a trailing non-newline-terminated
// line as one line.
func proofLineCount(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

// hasProofSizeSection reports whether intentMD contains a "## Proof size" heading.
func hasProofSizeSection(intentMD string) bool {
	for _, line := range strings.Split(intentMD, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "## Proof size" || strings.HasPrefix(trimmed, "## Proof size ") {
			return true
		}
	}
	return false
}

// isDriverProgram reports whether path is a file under stepsDir that is not a
// top-level JavaScript step definition file directly under stepsDir.
func isDriverProgram(stepsDir, path string) bool {
	if stepsDir == "" {
		return false
	}
	dir := filepath.ToSlash(filepath.Clean(stepsDir))
	clean := filepath.ToSlash(filepath.Clean(path))
	if !strings.HasPrefix(clean, dir+"/") {
		return false
	}
	return !(filepath.ToSlash(filepath.Dir(clean)) == dir && filepath.Ext(clean) == ".js")
}

// proofProportionFinding returns one combined advisory finding for an external Shape
// package when it adds a hand-written driver program or reaches
// proofSizeThresholdLines without a "## Proof size" section in intent.md. It returns
// "" when neither trigger applies or the section is already present.
func (sh *shaping) proofProportionFinding() string {
	intentPath := filepath.ToSlash(filepath.Join(".kogen", "intents", sh.slug, "intent.md"))
	if hasProofSizeSection(sh.proposed[intentPath]) {
		return ""
	}
	stepsDir := ""
	if sh.cfg != nil && sh.cfg.Acceptance != nil {
		stepsDir = sh.cfg.Acceptance.StepsDir
	}
	var drivers []string
	totalLines := 0
	for _, p := range sortedKeys(sh.proposed) {
		totalLines += proofLineCount(sh.proposed[p])
		if isDriverProgram(stepsDir, p) {
			drivers = append(drivers, filepath.ToSlash(filepath.Clean(p)))
		}
	}
	var reasons []string
	if len(drivers) > 0 {
		reasons = append(reasons, fmt.Sprintf("driver program %s", strings.Join(drivers, ", ")))
	}
	if totalLines >= proofSizeThresholdLines {
		reasons = append(reasons, fmt.Sprintf("package size %d lines (typical threshold: %d lines)", totalLines, proofSizeThresholdLines))
	}
	if len(reasons) == 0 {
		return ""
	}
	return fmt.Sprintf(
		"Proof proportion advisory: %s. You may keep the proof by stating the reason in intent.md in a `## Proof size` section, or trim it and resubmit; resubmitting unchanged also proceeds.",
		strings.Join(reasons, "; "),
	)
}
