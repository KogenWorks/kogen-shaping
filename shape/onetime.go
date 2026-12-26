package shape

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-review/review"
	"github.com/KogenAI/kogen-verification/verify"
)

// OneTimeProof is a single absence-only proof command declared under `## One-time proofs`
// in intent.md as `- <name>: \`<command>\“. It exits 0 when the removed item is absent
// and nonzero while it is still present.
type OneTimeProof struct {
	Name    string
	Command string
}

// parseOneTimeProofs extracts bullets under an optional `## One-time proofs` section of intent.md.
// Each non-blank line in that section must be `- <name>: \`<command>\“.
func parseOneTimeProofs(text string) (proofs []OneTimeProof, present bool, problems []string) {
	if review.IsRequestIntent(text) {
		return nil, false, nil
	}
	lines := strings.Split(text, "\n")
	inSection := false
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "## ") {
			if line == "## One-time proofs" {
				inSection = true
				present = true
				continue
			}
			if inSection {
				break
			}
			continue
		}
		if !inSection || line == "" {
			continue
		}
		if !strings.HasPrefix(line, "- ") {
			problems = append(problems, "one-time proofs: "+line+" must be `- <name>: `<command>``")
			continue
		}
		body := strings.TrimPrefix(line, "- ")
		name, cmd, ok := strings.Cut(body, ": ")
		name = strings.TrimSpace(name)
		cmd = strings.TrimSpace(cmd)
		if !ok || name == "" || len(cmd) < 3 || !strings.HasPrefix(cmd, "`") || !strings.HasSuffix(cmd, "`") {
			problems = append(problems, "one-time proofs: "+line+" must be `- <name>: `<command>``")
			continue
		}
		command := strings.TrimSpace(cmd[1 : len(cmd)-1])
		if command == "" {
			problems = append(problems, "one-time proofs: "+line+" must have a non-empty command")
			continue
		}
		proofs = append(proofs, OneTimeProof{Name: name, Command: command})
	}
	return proofs, present, problems
}

// oneTimeCardLines formats the `One-time proofs` section shown on the approval card.
// Empty when intent.md declares no one-time proofs.
func oneTimeCardLines(intentText string) []string {
	proofs, present, _ := parseOneTimeProofs(intentText)
	if !present || len(proofs) == 0 {
		return nil
	}
	lines := []string{"One-time proofs"}
	for _, p := range proofs {
		lines = append(lines, fmt.Sprintf("  - %s: `%s`", p.Name, p.Command))
	}
	return lines
}

// fileAbsent reports whether path is absent in both overlay and on disk under root.
func fileAbsent(root, path string, overlay map[string][]byte) bool {
	if overlay != nil {
		if _, ok := overlay[path]; ok {
			return false
		}
	}
	fi, err := os.Stat(filepath.Join(root, path))
	return err != nil || !fi.Mode().IsRegular()
}

// isOneTimeOnlyIntent reports whether intent is a valid pure-removal package:
// it declares `## One-time proofs` with at least one valid bullet, has an empty `Acceptance:`
// list, and has no `acceptance.feature`.
func isOneTimeOnlyIntent(root, slug string, overlay map[string][]byte) (*project.Intent, []OneTimeProof, bool) {
	if fileAbsent(root, project.IntentMDPath(slug), overlay) {
		return nil, nil, false
	}
	if !fileAbsent(root, project.FeaturePath(slug), overlay) {
		return nil, nil, false
	}
	intent, err := project.ReadIntent(root, slug, overlay)
	if err != nil {
		return nil, nil, false
	}
	if len(intent.Acceptance) > 0 {
		return nil, nil, false
	}
	if review.IsRequestIntent(intent.Text) {
		return intent, nil, true
	}
	proofs, present, problems := parseOneTimeProofs(intent.Text)
	if !present || len(problems) > 0 || len(proofs) == 0 {
		return nil, nil, false
	}
	return intent, proofs, true
}

// checkIntentPackage validates an Intent package, allowing zero-scenario one-time-proof
// pure-removal packages alongside normal packages checked by project.CheckIntent.
// oneTimeOnly is true when the package has no acceptance.feature and relies solely on
// `## One-time proofs`.
func checkIntentPackage(root, slug string, overlay map[string][]byte) (intent *project.Intent, scenarios []project.Scenario, oneTimeOnly bool, err error) {
	intent, scenarios, err = project.CheckIntent(root, slug, overlay)
	if err == nil {
		if _, _, problems := parseOneTimeProofs(intent.Text); len(problems) > 0 {
			e := sys.Fail("intent", "lint", "the Intent needs changes", 1)
			e.Lines = problems
			return nil, nil, false, e
		}
		return intent, scenarios, false, nil
	}
	if fileAbsent(root, project.IntentMDPath(slug), overlay) {
		return nil, nil, false, err
	}
	if !fileAbsent(root, project.FeaturePath(slug), overlay) {
		return nil, nil, false, err
	}
	candidate, readErr := project.ReadIntent(root, slug, overlay)
	if readErr != nil || len(candidate.Acceptance) > 0 {
		return nil, nil, false, err
	}
	proofs, present, proofProblems := parseOneTimeProofs(candidate.Text)
	request := review.IsRequestIntent(candidate.Text)
	if !present && !request {
		return nil, nil, false, err
	}
	var problems []string
	problems = append(problems, titleProblems(candidate.Title)...)
	if strings.TrimSpace(candidate.SlugLine) != slug {
		problems = append(problems, "slug: the Slug: line must be "+slug)
	}
	if candidate.Model == nil {
		problems = append(problems, fmt.Sprintf("model: the Model: line must be `not applicable — <reason>` or `%s invariants=<Name> seed=<n> samples=<n> steps=<n>`", project.ModelPath(slug)))
	}
	if !request {
		for _, line := range candidate.Decisions {
			if !sourceTagRe.MatchString(strings.TrimSpace(line)) {
				problems = append(problems, "decisions: "+line+" must end with `(source: request)` or `(source: answer <n>)`")
			}
		}
	}
	if !strings.Contains(candidate.Text, "\n## Feasibility") && !strings.HasPrefix(candidate.Text, "## Feasibility") {
		problems = append(problems, "feasibility: intent.md needs a ## Feasibility section listing each probe, or - none")
	}
	if !request {
		problems = append(problems, proofProblems...)
		if len(proofProblems) == 0 && len(proofs) == 0 {
			problems = append(problems, "one-time proofs: ## One-time proofs must list at least one `- <name>: `<command>`` bullet when Acceptance is empty")
		}
	}
	if len(problems) > 0 {
		e := sys.Fail("intent", "lint", "the Intent needs changes", 1)
		e.Lines = problems
		return nil, nil, false, e
	}
	return candidate, nil, true, nil
}

// oneTimeReady constructs a verify.Ready for a zero-scenario one-time-proof Intent
// without invoking Cucumber or requiring acceptance.feature.
func oneTimeReady(root, slug string, repo *git.Repo, cfg *project.Config, intent *project.Intent) (*verify.Ready, error) {
	baseline, err := project.Baseline(root, slug, cfg)
	if err != nil {
		return nil, err
	}
	head := repo.Head()
	tree, err := repo.Tree(head, nil)
	if err != nil {
		return nil, err
	}
	return &verify.Ready{
		Intent:         intent,
		Model:          intent.Model,
		Scenarios:      nil,
		AcceptanceExit: 0,
		Baseline:       baseline,
		SHA256:         project.Hash(root, baseline),
		Head:           head,
		CandidateTree:  tree,
	}, nil
}

// oneTimeReadyCurrent reports whether ready still matches the checkout, HEAD, candidate tree,
// and baseline hash for a zero-scenario one-time-proof Intent.
func oneTimeReadyCurrent(root, slug string, repo *git.Repo, cfg *project.Config, ready *verify.Ready) bool {
	if ready == nil || ready.Head != repo.Head() {
		return false
	}
	baseline, err := project.Baseline(root, slug, cfg)
	if err != nil {
		return false
	}
	if !slices.Equal(baseline, ready.Baseline) || project.Hash(root, baseline) != ready.SHA256 {
		return false
	}
	tree, err := repo.Tree(ready.Head, nil)
	return err == nil && tree == ready.CandidateTree
}

// CheckOneTimeProofs evaluates every command listed under `## One-time proofs` in
// `.kogen/intents/<slug>/intent.md` and every configured check in `commands.checks`.
// It fails with every failing proof name (or failing check name) when any check fails,
// and succeeds when all pass.
func CheckOneTimeProofs(ctx context.Context, s *sys.Session, root, slug string) error {
	intent, err := project.ReadIntent(root, slug, nil)
	if err != nil {
		return err
	}
	proofs, _, problems := parseOneTimeProofs(intent.Text)
	if len(problems) > 0 {
		e := sys.Fail("intent", "one_time_proof_invalid", strings.Join(problems, "; "), 1)
		e.Lines = problems
		return e
	}
	cfg, err := project.LoadConfig(root)
	if err != nil {
		return err
	}
	var failures []string
	for _, p := range proofs {
		res, err := s.RunContext(ctx, p.Command, root, sys.Options{})
		if err != nil {
			failures = append(failures, fmt.Sprintf("one-time proof failed: %s (%v)", p.Name, err))
			continue
		}
		if res.Status != 0 {
			failures = append(failures, fmt.Sprintf("one-time proof failed: %s (exit %d)", p.Name, res.Status))
		}
	}
	for _, ch := range cfg.Checks {
		res, err := s.RunContext(ctx, ch.Run, root, sys.Options{})
		if err != nil {
			failures = append(failures, fmt.Sprintf("configured check failed: %s (%v)", ch.Name, err))
			continue
		}
		if res.Status != 0 {
			failures = append(failures, fmt.Sprintf("configured check failed: %s (exit %d)", ch.Name, res.Status))
		}
	}
	if len(failures) > 0 {
		e := sys.Fail("intent", "one_time_proof_failed", strings.Join(failures, "; "), 1)
		e.Lines = failures
		return e
	}
	return nil
}
