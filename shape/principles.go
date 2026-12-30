package shape

import (
	"fmt"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-loop/sys"
)

const (
	principlesFile     = "PRINCIPLES.md"
	maxPrinciplesBytes = 8 * 1024
)

const principlesGuidance = "These are the project's standing rules from PRINCIPLES.md. When the request contradicts a rule in PRINCIPLES.md, do not choose silently either way: submit a numbered question to the person naming that principle (this reaches the person even though Shape otherwise asks only about interface and handoff matters). Follow the rules the request does not mention."

func loadPrinciples(repo *git.Repo) (string, bool, error) {
	res, err := repo.Run("ls-tree", "-z", "HEAD", "--", principlesFile)
	if err != nil {
		return "", false, err
	}
	if res.Status != 0 || res.Stdout == "" {
		return "", false, nil
	}
	meta, path, ok := strings.Cut(strings.TrimRight(res.Stdout, "\x00"), "\t")
	fields := strings.Split(meta, " ")
	if !ok || path != principlesFile || len(fields) != 3 {
		return "", false, sys.Fail("shape", "principles_invalid", fmt.Sprintf("cannot inspect committed %s", principlesFile), 1)
	}
	if fields[0] != "100644" && fields[0] != "100755" {
		return "", false, sys.Fail("shape", "principles_invalid", fmt.Sprintf("%s must be a regular committed file", principlesFile), 1)
	}
	body, ok := repo.Show("HEAD", principlesFile)
	if !ok {
		return "", false, nil
	}
	if len(body) > maxPrinciplesBytes {
		return "", false, sys.Fail("shape", "principles_too_large", fmt.Sprintf("%s is %d bytes, exceeding the 8 KiB (%d bytes) limit", principlesFile, len(body), maxPrinciplesBytes), 1)
	}
	return body, true, nil
}

func appendPrinciplesSection(b *strings.Builder, body string) {
	b.WriteString("# Project principles (" + principlesFile + ")\n\n" + principlesGuidance + "\n\n" + body)
	if !strings.HasSuffix(body, "\n") {
		b.WriteString("\n")
	}
	b.WriteString("\n")
}
