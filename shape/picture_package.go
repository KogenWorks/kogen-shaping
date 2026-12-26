package shape

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

// A picture package is shaped, revised and approved without controls.json, readiness run,
// configured check or contract review: the screen is judged in Build against its picture. In
// their place every step of the feature is matched to the loaded step definitions, and a
// declared model is checked on its own. It is a package for which all three hold: a cited
// picture exists, the checkout holds an executable scripts/screen, and the package writes,
// changes or removes no file under the steps folder.

const screenScript = "scripts/screen"

// noScenarioRan is the line that stands where the scenario lines of a picture package would.
const noScenarioRan = "No scenario ran before Build."

const stepMatchHeadline = "Step match failed; nothing was published. Every step of acceptance.feature must match exactly one loaded step definition: " +
	"use the project's step sentences as written, or add a step file of this Intent, which has the package checked as today."

// screenProject reports the two facts of a picture package that the checkout decides alone.
func screenProject(root string) (bool, error) {
	ok, err := hasScreenScript(root)
	if err != nil || !ok {
		return false, err
	}
	cited, err := citedImages(root)
	return len(cited) > 0, err
}

func hasScreenScript(root string) (bool, error) {
	fi, err := os.Lstat(filepath.Join(root, screenScript))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0, nil
}

// picturePackage reports whether the package of slug under root, in the checkout, is a picture
// package. overlay holds proposed files not yet written and removed the files a revision
// deletes; both may be nil. The package touches the steps folder when its proposals or its
// Acceptance list hold a file there, its protected replacements replace one or it retires one.
func picturePackage(checkout, root, slug string, cfg *project.Config, overlay map[string][]byte, removed []string) (bool, error) {
	if screen, err := screenProject(checkout); err != nil || !screen {
		return false, err
	}
	text, ok := overlay[project.IntentMDPath(slug)]
	if !ok {
		var err error
		text, err = os.ReadFile(filepath.Join(root, project.IntentMDPath(slug)))
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
	}
	paths := slices.Concat(sortedKeys(overlay), removed, standaloneRetirementPaths(string(text)))
	// An unreadable Intent or replacement file is refused by the checks that read them.
	if intent, err := project.ReadIntent(root, slug, overlay); err == nil {
		paths = append(paths, intent.Acceptance...)
	}
	diff, err := protectedDiff(root, slug, overlay)
	if err != nil {
		return false, nil
	}
	if diff != nil {
		rows, err := replacementRows(diff)
		if err != nil {
			return false, err
		}
		for _, r := range rows {
			paths = append(paths, r.Path)
		}
	}
	folder := path.Clean(configuredStepsDir(cfg)) + "/"
	return !slices.ContainsFunc(paths, func(p string) bool { return strings.HasPrefix(path.Clean(p), folder) }), nil
}

// configuredStepsDir is the steps folder of the configuration, without a trailing slash.
func configuredStepsDir(cfg *project.Config) string {
	if cfg != nil && cfg.Acceptance != nil && cfg.Acceptance.StepsDir != "" {
		return cfg.Acceptance.StepsDir
	}
	return strings.TrimSuffix(verify.StepsFolder, "/")
}

// stepMatch loads the step files the acceptance command loads and matches every step of the
// scenarios against their definitions; no scenario, hook or step body runs. It returns the
// refusal naming every step that does not match exactly one definition and every file that
// does not load, empty when there is none.
func stepMatch(ctx context.Context, node, cucumber, root, stepsDir string, env []string, slug string, scenarios []project.Scenario) (string, error) {
	_, files, texts := verify.StepAnalysisIn(root, stepsDir, &project.Intent{Slug: slug}, scenarios)
	// The script takes lists, not null: a project may have no step file yet.
	files = append([]string{}, files...)
	raw, loaded, err := runStepScript(ctx, node, cucumber, root, env, files, texts)
	if err != nil {
		return "", err
	}
	var items []verify.StepItem
	for _, l := range raw.Loads {
		if l.Error != "" {
			items = append(items, verify.StepItem{Check: "load", Target: l.File, Detail: l.Error})
		}
	}
	if !loaded && len(items) == 0 {
		return "", sys.Fail("environment", "step_match_failed", "Node could not match the steps with Cucumber", 3)
	}
	matches := map[string][]verify.StepDef{}
	for _, st := range raw.Steps {
		switch {
		case st.Count == 0:
			items = append(items, verify.StepItem{Check: "steps", Target: st.Text, Detail: "undefined step"})
		case st.Count > 1:
			items = append(items, verify.StepItem{Check: "steps", Target: st.Text, Detail: "ambiguous step"})
			// Matching this text alone marks exactly the definitions that match it as used.
			one, _, err := runStepScript(ctx, node, cucumber, root, env, files, []string{st.Text})
			if err != nil {
				return "", err
			}
			for _, d := range one.Defs {
				if d.Used {
					matches[st.Text] = append(matches[st.Text], d)
				}
			}
		}
	}
	feedback := selfcheckScenarioFeedback(items, scenarios, matches)
	if feedback == "" {
		return "", nil
	}
	return stepMatchHeadline + strings.TrimPrefix(feedback, selfcheckHeadline), nil
}

// feasibilityUnproven is the line for declared Feasibility evidence: a readiness record needs
// the proof of every declared obligation, and a picture package has no run that gives one.
func feasibilityUnproven(root string, intent *project.Intent) []string {
	if verify.Valid(root, intent, []verify.Obligation(nil)) {
		return nil
	}
	return []string{"intent.md declares Feasibility evidence, and a picture package has no readiness run to prove it: write `- none` under ## Feasibility"}
}

// pictureModelCheck checks a declared model on its own, in a fresh copy of the candidate tree so
// that nothing is written into the checkout, and returns its problem lines.
func pictureModelCheck(ctx context.Context, s *sys.Session, repo *git.Repo, tools verify.Tools, intent *project.Intent, ev verify.Evidence, log verify.Logger) ([]string, error) {
	m := intent.Model
	if m == nil || m.None {
		return nil, nil
	}
	if err := tools.RequireInstall(true); err != nil {
		return nil, err
	}
	head := repo.Head()
	tree, err := repo.Tree(head, nil)
	if err != nil {
		return nil, err
	}
	scratch := sys.TmpPath("kogen-model")
	defer os.RemoveAll(scratch)
	if _, err := repo.MaterializeOnBase(head, tree, scratch); err != nil {
		return nil, err
	}
	res, err := verify.CheckModel(ctx, s, scratch, tools, m, ev, log)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, p := range res.Problems {
		lines = append(lines, strings.Split(p, "\n")...)
	}
	return lines, nil
}

// pictureApproval is the readiness of a picture package at approval: the Intent lint and feature
// parse, the step match and the model check. Its result holds no scenario result.
func pictureApproval(ctx context.Context, s *sys.Session, in ApproveInput, repo *git.Repo, cfg *project.Config) (*verify.Ready, error) {
	root, slug := repo.Dir, in.Slug
	intent, scenarios, _, err := checkIntentPackage(root, slug, nil)
	if err != nil {
		return nil, err
	}
	problems := feasibilityUnproven(root, intent)
	if len(scenarios) > 0 {
		node, cucumber := in.Tools.Node, in.Tools.Cucumber
		if node == "" {
			node = s.Getenv("KOGEN_NODE")
		}
		if cucumber == "" {
			cucumber = s.Getenv("KOGEN_CUCUMBER")
		}
		feedback, err := stepMatch(ctx, node, cucumber, root, configuredStepsDir(cfg), s.Env, slug, scenarios)
		if err != nil {
			return nil, err
		}
		if feedback != "" {
			problems = append(problems, strings.Split(feedback, "\n")...)
		}
	}
	modelProblems, err := pictureModelCheck(ctx, s, repo, in.Tools, intent, in.Evidence, in.Log)
	if err != nil {
		return nil, err
	}
	if problems = append(problems, modelProblems...); len(problems) > 0 {
		e := sys.Fail("intent", "not_ready", "the Intent is not ready to build", 1)
		e.Lines = problems
		return nil, e
	}
	// Like a one-time-proof package, its readiness is the package with no scenario result.
	return oneTimeReady(root, slug, repo, cfg, intent)
}

// matchPictureSteps is the step match of a submitted picture package, in the place of the step
// self-check: its refusal is held with the other gates'.
func (sh *shaping) matchPictureSteps(ctx context.Context) error {
	_, scenarios, oneTimeOnly, err := checkIntentPackage(sh.root, sh.slug, nil)
	if err != nil || oneTimeOnly {
		return nil // an unreadable package is reported by pictureGates
	}
	node, cucumber := sh.stepTool(sh.rd.Tools.Node, "KOGEN_NODE"), sh.stepTool(sh.rd.Tools.Cucumber, "KOGEN_CUCUMBER")
	feedback, err := stepMatch(ctx, node, cucumber, sh.root, sh.stepsDir(), sh.s.Env, sh.slug, scenarios)
	if err != nil {
		return err
	}
	sh.ev.Record(map[string]any{"event": "step_match", "ok": feedback == "", "feedback": feedback})
	if feedback != "" {
		sh.refused("step_selfcheck", strings.Split(feedback, "\n")[1:])
		sh.holdText(feedback)
	}
	return nil
}

// pictureGates holds what is left of readiness for a submitted picture package: the source
// comparison, the package's lint after the fixers, the Feasibility rule and the model check.
func (sh *shaping) pictureGates(ctx context.Context, files []string) error {
	intent, err := sh.pictureIntent(files)
	if err == nil {
		problems := feasibilityUnproven(sh.root, intent)
		err = sh.ev.Timed("model_checks", func() error {
			lines, err := pictureModelCheck(ctx, sh.s, sh.repo, sh.rd.Tools, intent, sh.ev, nil)
			problems = append(problems, lines...)
			return err
		})
		if err == nil && len(problems) > 0 {
			e := sys.Fail("intent", "not_ready", "the Intent is not ready to build", 1)
			e.Lines = problems
			err = e
		}
	}
	gate, problems, text, ok := readinessRefusal(err)
	if !ok {
		return err
	}
	sh.refused(gate, problems)
	sh.holdText(text)
	return nil
}

// pictureIntent is the written package of a picture submission: it still parses and keeps every
// proposed artifact declared after the fixers.
func (sh *shaping) pictureIntent(files []string) (*project.Intent, error) {
	if _, err := project.SourceComparison(sh.root, sh.slug); err != nil {
		return nil, err
	}
	intent, _, _, err := checkIntentPackage(sh.root, sh.slug, nil)
	if err != nil {
		return nil, err
	}
	if problems := sh.retainedProblems(intent, files); len(problems) > 0 {
		e := sys.Fail("intent", "lint", "the Intent needs changes", 1)
		e.Lines = problems
		return nil, e
	}
	return intent, nil
}

// acceptPicture makes the submitted picture package, which every gate passed, the ready one.
func (sh *shaping) acceptPicture() error {
	intent, _, _, err := checkIntentPackage(sh.root, sh.slug, nil)
	if err != nil {
		return err
	}
	sh.ready, err = oneTimeReady(sh.root, sh.slug, sh.repo, sh.cfg, intent)
	sh.lastFresh, sh.lastObservations, sh.lastObservationsPath = false, "", ""
	return err
}

// sharedSentences are the step sentences the project's step definitions define that carry no
// Intent name: no `<slug>: ` start whose slug is a folder under .kogen/intents/ or the part
// before __ in the name of the step file that defines the sentence.
func sharedSentences(ctx context.Context, node, cucumber, root, stepsDir string, env []string) ([]string, error) {
	_, files, _ := verify.StepAnalysisIn(root, stepsDir, &project.Intent{}, nil)
	files = append([]string{}, files...) // the script takes lists, not null
	raw, loaded, err := runStepScript(ctx, node, cucumber, root, env, files, []string{})
	if err != nil {
		return nil, err
	}
	if !loaded {
		return nil, sys.Fail("environment", "step_match_failed", "Node could not load the step definitions with Cucumber", 3)
	}
	var sentences []string
	for _, d := range raw.Defs {
		if slug, _, named := strings.Cut(strings.TrimPrefix(d.Pattern, "^"), ": "); named {
			owner, _, scoped := strings.Cut(filepath.Base(d.File), "__")
			fi, err := os.Stat(filepath.Join(root, ".kogen/intents", slug))
			if (scoped && slug == owner) || (slug != "" && filepath.Base(slug) == slug && err == nil && fi.IsDir()) {
				continue
			}
		}
		if !slices.Contains(sentences, d.Pattern) {
			sentences = append(sentences, d.Pattern)
		}
	}
	return sentences, nil
}

// pictureSection is the task text's section for a project with a screen script and a cited picture.
func pictureSection(sentences []string) string {
	var b strings.Builder
	b.WriteString("# A pictured screen: the project's step sentences\n\n")
	b.WriteString("This project has an executable " + screenScript + " and a cited picture. Write acceptance.feature in the step sentences the project already defines, listed below, " +
		"with one scenario per acceptance item of the request. Use a listed sentence as written, with your own values in place of its parameters and without this Intent's `<slug>: ` prefix, " +
		"although the instructions above ask for that prefix. Write no step file then.\n\n" +
		"Such a package has no `controls.json`, although the instructions above ask for one: write none, and declare no Feasibility evidence (write `- none` under `## Feasibility`). " +
		"No scenario runs before Build; every step of the feature is only matched to the loaded step definitions and must match exactly one.\n\n" +
		"Write a step file only when no listed sentence can observe a requirement. A package with a step file is checked as today, as the instructions above say, " +
		"so all its step sentences are its own prefixed ones and none is a listed one.\n\nThe project's step sentences:\n")
	if len(sentences) == 0 {
		b.WriteString("(none)\n")
	}
	for _, s := range sentences {
		b.WriteString("- " + s + "\n")
	}
	return b.String() + "\n"
}
