package shape

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/agent"
	"github.com/KogenAI/kogen-loop/provider"
)

// The shaper's context: instructions, selection accounting and first-message contract blocks.

// ContextSelection is what of one file the context carries.
type ContextSelection struct {
	Path                                string
	SHA256                              string
	IncludedBodyBytes, OmittedBodyBytes int
	Reason                              string
}

// ContextMeasure is the body bytes the context included and left out.
type ContextMeasure struct {
	Included, Omitted int
	Selection         []ContextSelection
}

const contextRetrieval = "read_file exact bytes and line ranges; list_files directories; search_text exact signatures"

// contextGuidance is the closing paragraph of the shaper's instructions.
func contextGuidance() string { return shaperPrompt("shaper-context-guidance") }

// namedTestGuidance is what Shape tells a new Intent's step helpers about tests the acceptance
// requires by name. It belongs to Shape alone: the builder's and reviewer's requests carry
// nothing of it, so a passing Build's requests are unchanged.
const namedTestGuidance = "Named-test helpers: when a step or helper requires named tests to have run (for example a step taking a test id and a package that runs `go test -run`), every assertion message must include the required test name, so a failure says which test is missing instead of a bare count such as `0 !== 1`. Also include the command or package the helper ran and the outcome, whether the test was absent, skipped or ran zero times.\n"

// unwrittenTestGuidance tells the shaper that acceptance may run only tests that already exist;
// Shape refuses a candidate whose named tests did not run on the unchanged tree.
const unwrittenTestGuidance = "Unwritten tests: acceptance must not depend on test names or files the Build has to invent. A step may run a named test only when that test already exists before the Build; Shape refuses a candidate whose acceptance runs a named test that did not run on the unchanged tree. Observe behaviour that any correct implementation produces instead.\n"

// runnerObserverGuidance tells the shaper that a step observing a test runner must accept the
// runner's real output; Shape refuses a candidate whose step rejects a passing run.
const runnerObserverGuidance = "Test-runner observers: a step that runs a test runner and judges its output must accept that runner's real output on the unchanged tree, in the environment acceptance runs in. Derive the summary wording and the name-filter semantics from a real run of an existing passing test there, not from memory; an observer control's known-good input is that real output, not hand-written runner text. Shape refuses a candidate whose step fails although the test runner it ran reported a passing run, or whose anchored name filter made the runner run nothing.\n"

// ShaperInstructions is the shaper's policy: its instructions, the context guidance, the
// named-test helper guidance, the unwritten-tests guidance and the test-runner observer guidance.
func ShaperInstructions() string {
	return shaperPrompt("shaper") + contextGuidance() + "\n" + namedTestGuidance + unwrittenTestGuidance + runnerObserverGuidance
}

// selectionEvent is the context_selection event of one request: what the context carried,
// the size of the whole conversation input and the references retained for the proposal.
func selectionEvent(input []any, manifest any, m ContextMeasure) (map[string]any, error) {
	enc, err := project.EncodeJSON(input)
	if err != nil {
		return nil, err
	}
	selection := make([]any, len(m.Selection))
	for i, s := range m.Selection {
		selection[i] = map[string]any{
			"path": s.Path, "sha256": s.SHA256, "included_body_bytes": s.IncludedBodyBytes,
			"omitted_body_bytes": s.OmittedBodyBytes, "reason": s.Reason,
		}
	}
	return map[string]any{
		"event": "context_selection", "selection": selection, "supplied_input_bytes": len(enc),
		"retained_references": manifest, "included_body_bytes": m.Included, "omitted_body_bytes": m.Omitted,
		"full_contract_reasons": []any{"Active request, README, testing rules, protection, Intent prose, Gherkin and model declarations are authoritative and are not clipped."},
	}, nil
}

// ---- the first message ----

// promptInput is what the first message of a shaping conversation is made of.
type promptInput struct {
	root, slug string
	cfg        *project.Config
	state      *state
	protected  []string
	selected   string   // the context index text
	restored   []string // exact owned helpers restored from private proposal custody
	// ledger is the shaping's recorded decisions (nil: none) and current the digest of a file's
	// checkout bytes they are judged against.
	ledger  *decisionLedger
	current digestOf
	// evidence is the verified evidence manifest bound to the run; nil without one.
	evidence        *evidenceAttachment
	head            string
	inputs          *[]inputEntry
	knowledgeDigest *string
	// closeEarlier leaves earlier Intents closed in the protection contract.
	closeEarlier bool
	// screen is whether the checkout holds a screen script and a cited picture; sentences are
	// then the project's step sentences that carry no Intent name.
	screen        bool
	sentences     []string
	resumed       *roundResume
	principles    string
	hasPrinciples bool
}

// roundsText is the shaper's earlier questions and the caller's answers, one `Round <k>:` block
// per round; "" when there is none.
func roundsText(all []map[string]any) string {
	var rounds []string
	for n, r := range all {
		var qa []string
		answers := answersOf(r)
		for i, q := range questionsOf(r) {
			var opts strings.Builder
			for k, o := range optionsOf(q) {
				fmt.Fprintf(&opts, "\n   %c) %s", 'a'+k, textOf(o["label"]))
			}
			qa = append(qa, fmt.Sprintf("%d. %s%s\n   answer: %d: %s", i+1, textOf(q["question"]), opts.String(), i+1, textOf(answers[fmt.Sprint(i+1)])))
		}
		rounds = append(rounds, fmt.Sprintf("Round %d:\n%s", n+1, strings.Join(qa, "\n")))
	}
	return strings.Join(rounds, "\n")
}

// modelsFilePath is the team lineup file, the only place the coordinator reads the model roles
// from besides `.kogen/local/models.yaml`; it is named literally because the coordinator has no
// constant for it. It is a protected baseline path exactly when the coordinator's baseline lists it.
const modelsFilePath = ".kogen/models.yaml"

// contextBlocks is the shaper's first message content: the stable contract text and the
// dynamic navigation index, as two input_text blocks.
func contextBlocks(p promptInput) ([]any, error) {
	stepsDir := ""
	runCommand := ""
	if p.cfg.Acceptance != nil {
		stepsDir, runCommand = p.cfg.Acceptance.StepsDir, p.cfg.Acceptance.Run
	}
	baseline, err := project.Baseline(p.root, p.slug, p.cfg)
	if err != nil {
		return nil, err
	}
	var acceptancePaths []string
	if project.IntentExists(p.root, p.slug) {
		if intent, err := project.LoadIntent(p.root, p.slug); err == nil {
			acceptancePaths = intent.Acceptance
		}
	}
	var automatic []string
	for _, path := range baseline {
		if path == project.ConfigPath || path == modelsFilePath || slices.Contains(acceptancePaths, path) || strings.HasPrefix(path, project.IntentDir(p.slug)+"/") {
			automatic = append(automatic, path)
		}
	}

	roundText := roundsText(p.state.Rounds)

	var checks []string
	for _, c := range p.cfg.Checks {
		checks = append(checks, c.Name+": "+c.Run)
	}
	stepsText := stepsDir
	if stepsDir == "" {
		stepsText = "(commands.acceptance.steps_dir is unset: you cannot add step files)"
	}

	var b strings.Builder
	if err := appendShapeKnowledge(&b, p.root, p.knowledgeDigest); err != nil {
		return nil, err
	}
	b.WriteString("# Request\n\n" + p.state.Request + "\n\n")
	if p.hasPrinciples {
		appendPrinciplesSection(&b, p.principles)
	}
	if names := requestScenarioNames(p.state.Request); len(names) > 0 {
		b.WriteString("acceptance.feature declares one Scenario for each of these names, copied exactly:\n")
		for _, n := range names {
			b.WriteString("\"" + n + "\"\n")
		}
		b.WriteString("\n")
	}
	var noOutcome []string
	for _, sc := range requestScenarios(p.state.Request) {
		if sc.outcome == "" {
			noOutcome = append(noOutcome, sc.number+". "+sc.text+"\n")
		}
	}
	if len(noOutcome) > 0 {
		b.WriteString("These numbered acceptance items have no `Outcome:` clause. State each item's outcome in acceptance.feature from its text, and submit a `questions` entry if the item truly states none:\n")
		for _, n := range noOutcome {
			b.WriteString(n)
		}
		b.WriteString("\n")
	}
	if literals := requestLiterals(p.state.Request); len(literals) > 0 {
		b.WriteString("The package states each of these request values unchanged:\n")
		for _, l := range literals {
			b.WriteString(l.literal + "\n")
		}
		b.WriteString("\n")
	}
	if p.evidence != nil {
		line, err := p.evidence.contextLine()
		if err != nil {
			return nil, err
		}
		b.WriteString(line + "\n\n")
		if p.inputs != nil {
			*p.inputs = append(*p.inputs, p.evidence.referenceInputs()...)
		}
	}
	if roundText != "" {
		b.WriteString("# Your earlier questions and the caller's answers (cite them as `(source: answer <n>)` using the numbers of the latest round)\n\n" + roundText + "\n")
	}
	if p.current != nil {
		b.WriteString(p.ledger.contextText(p.current))
	}
	b.WriteString("\n# The Intent to write\n\n")
	fmt.Fprintf(&b, "Slug: %s\nWrite `%s`, `%s`, and step files under `%s/`. Update `%s` and `%s` in place.\n\n", p.slug,
		project.IntentMDPath(p.slug), project.FeaturePath(p.slug), stepsText, specModelGlob, specFeatureGlob)
	fmt.Fprintf(&b, "New step files must be named `%s__<suffix>.js` (nonempty suffix) directly under the steps directory. Prefix every step sentence and definition with `%s: `; do not use other Intents' step files or bindings.\n\n", p.slug, p.slug)
	if stepsDir != "" {
		fmt.Fprintf(&b, "Acceptance helpers in other languages belong under `%s/%s__<suffix>/`, for example `%s/%s__driver/main.go` or `%s/%s__driver/check.exs`. List each helper under Acceptance and submit its contents with the step files. Files under the Intent directory may hold data, but cannot be listed as Acceptance step artifacts.\n\n", stepsDir, p.slug, stepsDir, p.slug, stepsDir, p.slug)
	}
	if err := appendDesignReferenceSection(&b, p.root); err != nil {
		return nil, err
	}
	if p.screen {
		b.WriteString(pictureSection(p.sentences))
	}
	readme, available := readmeBody(p.root)
	testing := agent.Prompt(agent.TestingRules)
	b.WriteString("# Project instructions (README.md)\n\n" + readme + "\n\n")
	b.WriteString("# Testing rules (docs/testing-rules.md)\n\n" + testing + "\n\n")
	if p.inputs != nil {
		*p.inputs = append(*p.inputs, documentInput("README.md", p.head, readme, available),
			documentInput("docs/testing-rules.md", "", testing, true))
	}
	b.WriteString("# Configured commands (.kogen/project.yaml)\n\n")
	fmt.Fprintf(&b, "setup: %s\nfix: %s\nchecks: %s\nacceptance: %s\n", InspectStrings(p.cfg.Setup), InspectStrings(p.cfg.Fix), strings.Join(checks, ", "), runCommand)
	b.WriteString("  (it runs with KOGEN_ACCEPTANCE_FEATURES set to the Intent's feature path and KOGEN_ACCEPTANCE_REPORT to the report path)\n\n")
	b.WriteString("# Protection contract\n\n")
	fmt.Fprintf(&b, "configured protect patterns: %s\npaths currently matched by those patterns: %s\n", InspectStrings(p.cfg.Protect), InspectStrings(p.protected))
	configFiles := "and `.kogen/project.yaml`"
	if slices.Contains(baseline, modelsFilePath) {
		configFiles = "`.kogen/project.yaml` and `" + modelsFilePath + "`"
	}
	fmt.Fprintf(&b, "automatic baseline: every file in `%s/`, every path listed under the Intent's `Acceptance:` (including step files), %s.\n", project.IntentDir(p.slug), configFiles)
	fmt.Fprintf(&b, "automatic paths currently present or listed: %s\n", InspectStrings(automatic))
	recovery, err := recoveryOwnedPaths(p.root, p.slug, p.cfg)
	if err != nil {
		return nil, err
	}
	if len(recovery) > 0 {
		fmt.Fprintf(&b, "Draft paths editable through Shape recovery: %s\n", InspectStrings(sortedKeys(recovery)))
		fmt.Fprintf(&b, "Helpers already restored as current proposals from byte-identical accepted private custody: %s\n", InspectStrings(p.restored))
		b.WriteString("This is recovery of a retained, unapproved draft. The original request and settled answers remain the product authority; this draft is a proposal, not additional product scope. Correct unrequested additions against that authority, preserving genuinely settled choices and using the standing decision ledger when a revision is needed. Its own Intent artifacts and slug-owned acceptance helpers may be repaired through propose_files and submit; the automatic baseline freezes the finished package for Build only after approval. Do not report a protected-edit blocker for repairing this unapproved draft. Configured protect patterns, project configuration and other Intents' artifacts remain protected. The restored helpers are already retained; submit them only if changing them. Other declared helpers must be read and resubmitted, even when unchanged. No prior readiness or approval is restored: the complete candidate is checked again.\n")
	} else if p.resumed != nil {
		if len(p.restored) > 0 {
			fmt.Fprintf(&b, "Helpers already restored as current proposals from byte-identical accepted private custody: %s\n", InspectStrings(p.restored))
		}
		fmt.Fprintf(&b, "Resuming from round %d (after saved round %d) for this same request. These draft files are already retained as current proposals; submit only the corrections needed to finish. No prior readiness or approval is restored: the complete candidate is checked again.\n", p.resumed.round+1, p.resumed.round)
		if p.resumed.baseMoved {
			fmt.Fprintf(&b, "The base commit moved from %s to %s; every check runs again on the new base before anything is published.\n", shortCommit(p.resumed.baseHead), shortCommit(p.resumed.newBase))
		}
	} else if len(p.restored) > 0 {
		fmt.Fprintf(&b, "Helpers already restored as current proposals from byte-identical accepted private custody: %s\n", InspectStrings(p.restored))
		b.WriteString("Continuing from a candidate left in place by an earlier attempt for this same request. These files are already retained as current proposals; submit only the corrections needed to finish. No prior readiness or approval is restored: the complete candidate is checked again.\n")
	}
	b.WriteString("Approval freezes this baseline. It is not an exception or authorization to change a protected path. Inspect the implementation edits required to deliver the requested outcome; do not infer a conflict by scanning request prose. If a required protected edit cannot be avoided without changing the requested outcome, submit the exclusive `blocked` report with actual protected paths and a reason. Never submit a ready package conditional on a protected-edit approval mechanism for such a path: no such override exists. ")
	if p.closeEarlier {
		b.WriteString(earlierIntentsClosed)
	} else {
		b.WriteString("Files of earlier Intents (every file under another Intent's `.kogen/intents/<other-slug>/` directory and every path listed under another Intent's `Acceptance:` section) are not protected paths for this report: when the request makes an earlier Intent's assertion false, keep every other assertion as strict as it is and declare `This change edits protected file <exact repository-relative path>: <reason>.` in `intent.md`; delete a file only when everything it tests is removed, with a standalone sentence `This change retires <exact repository-relative path>.`.")
	}
	b.WriteString("\n\n")
	b.WriteString("Full contract inclusions: exact request, Q&A, README, testing rules and protection/automatic baseline are authoritative and are not clipped.\n")
	return provider.ContractBlocks(b.String(), p.selected), nil
}

func appendShapeKnowledge(b *strings.Builder, root string, digest *string) error {
	knowledge, err := os.ReadFile(filepath.Join(root, ".kogen/local/knowledge/shape.md"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil {
		if digest != nil {
			*digest = ContentHash(knowledge)
		}
		b.WriteString("Acceptance steps must run in a clean checkout without private knowledge files. Verify delivered assets by their approved SHA-256. Never read a job snapshot from a step.\n\n")
		b.WriteString("# Knowledge for the Shape phase\n\n" + string(knowledge) + "\n\n")
	}
	return nil
}
