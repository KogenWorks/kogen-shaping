package shape

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/KogenAI/kogen-coordinator/project"
)

// modelRefusal is the feedback lines of one model check that refused a submission.
type modelRefusal struct {
	gate  string
	lines []string // the check's headline, when it has one, then its problems
	head  bool     // whether lines starts with a headline
}

func (r modelRefusal) problems() []string {
	if r.head {
		return r.lines[1:]
	}
	return r.lines
}

func (r modelRefusal) text() string {
	if r.gate == "example_check" {
		return "Examples contradict the rules:\n" + strings.Join(r.lines, "\n")
	}
	return strings.Join(r.lines, "\n")
}

// cutProblems are the problem lines a refusal records: at most 20, each at most 300 characters.
func cutProblems(problems []string) []string {
	if len(problems) > 20 {
		problems = problems[:20]
	}
	cut := make([]string, len(problems))
	for i, p := range problems {
		if r := []rune(p); len(r) > 300 {
			if short, ok := cutRequestText(p); ok {
				p = short
			} else if at := strings.Index(p, " | why: "); at >= 0 {
				why := []rune(p[at:])
				why = why[:min(len(why), 150)]
				p = string(r[:300-5-len(why)]) + " ... " + string(why)
			} else {
				p = string(r[:300])
			}
		}
		cut[i] = p
	}
	return cut
}

// cutRequestText shortens the quoted request text of a "| request: ... | problem: ..." line to fit
// 300 characters, with the cut marker, and keeps the problem and what follows it whole. It reports
// false when the line has no such structure or the problem leaves no room for any request text.
func cutRequestText(p string) (string, bool) {
	const requestMark, problemMark = " | request: ", " | problem: "
	start := strings.Index(p, requestMark)
	if start < 0 {
		return "", false
	}
	start += len(requestMark)
	end := strings.Index(p[start:], problemMark)
	if end < 0 {
		return "", false
	}
	end += start
	head, request, rest := []rune(p[:start]), []rune(p[start:end]), []rune(p[end:])
	keep := 300 - len(head) - 5 - len(rest)
	if keep <= 0 || keep >= len(request) {
		return "", false
	}
	return string(head) + string(request[:keep]) + " ... " + string(rest), true
}

// runModelChecks runs the decision, literal and example checks together and waits for all of
// them. It returns the refusals of the checks that refused, in that fixed order. When a check
// fails, the others are cancelled and the first failure is returned.
func runModelChecks(ctx context.Context, decision, literal, example func(context.Context) ([]string, error)) ([]modelRefusal, error) {
	return runModelChecksCancel(ctx, decision, literal, example, func() {})
}

func runModelChecksCancel(ctx context.Context, decision, literal, example func(context.Context) ([]string, error), cancelStatic func()) ([]modelRefusal, error) {
	return runModelChecksAll(ctx, decision, literal, example, nil, cancelStatic)
}

func runModelChecksAll(ctx context.Context, decision, literal, example, picture func(context.Context) ([]string, error), cancelStatic func()) ([]modelRefusal, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	checks := []struct {
		gate string
		head bool
		run  func(context.Context) ([]string, error)
	}{{"decision_check", true, decision}, {"literal_check", true, literal}, {"example_check", false, example}}
	if picture != nil {
		checks = append(checks, struct {
			gate string
			head bool
			run  func(context.Context) ([]string, error)
		}{pictureCheckGate, true, picture})
	}
	lines := make([][]string, len(checks))
	var (
		wg    sync.WaitGroup
		once  sync.Once
		first error
	)
	for i, c := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var err error
			if lines[i], err = c.run(ctx); err != nil {
				once.Do(func() { first = err; cancel(); cancelStatic() })
			}
		}()
	}
	wg.Wait()
	if first != nil {
		return nil, first
	}
	var refusals []modelRefusal
	for i, c := range checks {
		if len(lines[i]) > 0 {
			refusals = append(refusals, modelRefusal{gate: c.gate, lines: lines[i], head: c.head})
		}
	}
	return refusals, nil
}

// modelPublication holds semantic effects until static checks accept the candidate.
// Each model check owns its slot; the caller publishes them only after joining all work.
type modelPublicationKey struct{}

func publishModelCheck(ctx context.Context, publish func()) {
	if slot, ok := ctx.Value(modelPublicationKey{}).(*func()); ok {
		*slot = publish
	} else {
		publish()
	}
}

// heldRefusal is one gate's refusal of a submission whose other independent gates still run: the
// gate, its bounded problem lines and the feedback text the gate gives on its own.
type heldRefusal struct {
	path     string
	gate     string
	problems []string
	items    []string // uncut refusal lines for progress comparison
	text     string
}

// holdText gives the refusal a gate just held its feedback text.
func (sh *shaping) holdText(text string) {
	if n := len(sh.batch); n > 0 {
		sh.batch[n-1].text = text
	}
}

// startBatch makes the refusals that follow wait for collectBatch.
func (sh *shaping) startBatch() {
	sh.batching, sh.batch = true, nil
}

// collectBatch ends the collection and returns the refusals held, the decision record refusal
// first.
func (sh *shaping) collectBatch() []heldRefusal {
	held := sh.batch
	sh.batching, sh.batch = false, nil
	if h := sh.heldRecord; h != nil {
		sh.heldRecord = nil
		held = append([]heldRefusal{*h}, held...)
	}
	return held
}

// settleHeld records the refusals of one submission once and returns the one feedback that names
// each refusing gate's problems, grouped by gate.
func (sh *shaping) settleHeld(held []heldRefusal) (string, outcome, bool) {
	if len(held) == 0 {
		return "", outcome{}, false
	}
	sh.recordRefusals(held)
	return combinedRefusal(held)
}

func combinedRefusal(held []heldRefusal) (string, outcome, bool) {
	var texts, problems []string
	for _, h := range held {
		texts = append(texts, h.text)
		problems = append(problems, h.problems...)
	}
	return strings.Join(texts, "\n\n"), outcome{kind: outInvalid, problems: problems}, true
}

// reportHeldRecord adds a decision record refusal that no later gate reported to the refusal a
// submission got from a gate that does not collect.
func (sh *shaping) reportHeldRecord(text string, out outcome) (string, outcome) {
	h := sh.heldRecord
	sh.heldRecord = nil
	if h == nil || out.kind != outInvalid {
		return text, out
	}
	sh.refusedAlso(h.gate, h.problems)
	text, out, _ = combinedRefusal([]heldRefusal{*h, {problems: out.problems, text: text}})
	return text, out
}

// ruleChecks runs every deterministic rule check of the accumulated proposals, the ones
// check_package lints plus the title rule, before any model check. All failing rules come back
// as one refusal and no model is called. title holds the title problems of the draft.
func (sh *shaping) ruleChecks(title []string, before map[string]string) (string, outcome, bool, error) {
	l, err := sh.lintPackageWith(map[string]any{}, false)
	if err != nil {
		return "", outcome{}, false, err
	}
	if len(l.silencingConfigPaths) > 0 {
		protectedList, _ := project.Baseline(sh.root, sh.slug, sh.cfg)
		recovery, _ := recoveryOwnedPaths(sh.root, sh.slug, sh.cfg)
		protectedList = slices.DeleteFunc(protectedList, func(path string) bool { return recovery[path] })
		var blockPaths []string
		for _, p := range l.silencingConfigPaths {
			if !outsideCheckout(sh.root, p) && !slices.Contains(protectedList, p) {
				blockPaths = append(blockPaths, p)
			}
		}
		if len(blockPaths) > 0 {
			if err := sh.leaveDraftProposed(); err != nil {
				return "", outcome{}, false, err
			}
			lines := make([]string, 0, len(blockPaths))
			for _, p := range blockPaths {
				lines = append(lines, fmt.Sprintf("This change edits the lint configuration %s: required by controls.json correct implementation.", p))
			}
			return "blocked: lint configuration edit requires permission", outcome{kind: outBlocked, paths: blockPaths, reason: strings.Join(lines, "\n")}, true, nil
		}
	}
	// The lint only notes a missing intent.md, for check_package; a submission is refused for it.
	if fileAbsent(sh.root, project.IntentMDPath(sh.slug), overlayOf(sh.proposed)) {
		l.add("intent", "intent.md does not exist")
	}
	if len(title) > 0 {
		if i := slices.IndexFunc(l.gates, func(g lintGate) bool { return g.gate == "intent" }); i >= 0 {
			l.gates[i].lines = append(slices.Clone(title), l.gates[i].lines...)
		} else {
			l.gates = append([]lintGate{{"intent", title}}, l.gates...)
		}
	}
	if pub := sh.publicationProblems(nil); len(pub) > 0 && !slices.ContainsFunc(l.gates, func(g lintGate) bool { return g.gate == "publication" }) {
		l.gates = append(l.gates, lintGate{"publication", pub})
	}
	if len(l.gates) == 0 && sh.heldRecord == nil {
		return "", outcome{}, false, nil
	}
	held := make([]heldRefusal, 0, len(l.gates)+1)
	if h := sh.heldRecord; h != nil {
		sh.heldRecord = nil
		held = append(held, *h)
	}
	for _, g := range l.gates {
		body := strings.Join(g.lines, "\n")
		switch g.gate {
		case "decision_evidence":
			body = evidenceHeadline(len(g.lines)) + "\n" + body
		case "carried_decisions":
			body = fmt.Sprintf(carriedDecisionsHeadline, len(g.lines)) + "\n" + body
		}
		if len(l.gates) > 1 {
			body = "[" + g.gate + "]\n" + body
		}
		held = append(held, heldRefusal{gate: g.gate, problems: cutProblems(g.lines), items: g.lines, text: body})
	}
	has := func(gates ...string) bool {
		return slices.ContainsFunc(held, func(h heldRefusal) bool { return slices.Contains(gates, h.gate) })
	}
	incomplete := slices.ContainsFunc(held, func(h heldRefusal) bool { return h.gate == "intent" }) && len(sh.declaredGaps(sh.proposed)) > 0
	// A package that passes the early gates is written, as before, so a stopped shaping keeps
	// its draft; a package that fails one is never written: it may name files it does not own.
	if !slices.ContainsFunc(held, func(h heldRefusal) bool {
		return slices.Contains([]string{"intent", "step_ownership", "retained", "publication", "validation", "protected_history", "design_references", "silencing"}, h.gate)
	}) {
		if err := sh.writeAttempt(sortedKeys(sh.proposed)); err != nil {
			return "", outcome{}, false, err
		}
	}
	if has("publication") {
		// A publication refusal retains nothing of its submission.
		if before == nil {
			before = map[string]string{}
		}
		sh.proposed = before
		if err := sh.keepProposals(); err != nil {
			return "", outcome{}, false, err
		}
		// That includes a withdrawal: the replacement file an earlier round wrote goes back.
		sidecar := protectedChangesPath(sh.slug)
		if rows, ok := before[sidecar]; ok {
			if _, written := sh.originals[sidecar]; written {
				if err := os.WriteFile(filepath.Join(sh.root, sidecar), []byte(rows), 0o666); err != nil {
					return "", outcome{}, false, err
				}
			}
		}
	}
	// A refused decision must not be written back. This follows the publication reset, so that the
	// restored earlier proposals lose its line too.
	if err := sh.withdrawDecisions(l.undeclared); err != nil {
		return "", outcome{}, false, err
	}
	text, out, _ := sh.settleHeld(held)
	if incomplete {
		if p := sh.priorRefusal; p != nil && p.gate == held[0].gate && slices.Equal(p.problems, sh.lastRefusal) {
			sh.sameOf = p.attempt
		}
		sh.incomplete = true
		sh.incompleteRefusal = sh.lastCounted
		sh.pending = sh.lastCounted
	}
	if has("intent") {
		text += "\nEarlier well-formed proposals are retained; submit only corrections."
	}
	if has("publication") {
		text += "\nNo proposals from this submission were retained; earlier proposals are unchanged."
	}
	if has("intent", "step_ownership", "publication") {
		text = sh.invalidHead() + text
	}
	return text, out, true, nil
}

// postSubmitChecks runs the checks after a submission is written: the step self-check, the static
// checks and the decision, literal and example checks. Each refusing check is held with its
// problems, in that order, for the combined refusal.
func (sh *shaping) postSubmitChecks(ctx context.Context, intent, evidence, hash string) error {
	sh.progress("kogen: checking step code")
	// A picture package has no step code of its own: its steps are only matched.
	if sh.picture {
		if err := sh.matchPictureSteps(ctx); err != nil {
			return err
		}
	} else {
		feedback, err := sh.stepSelfcheck(ctx)
		if err != nil {
			return err
		}
		if feedback != "" {
			sh.refused("step_selfcheck", strings.Split(feedback, "\n")[1:])
			sh.holdText(feedback)
		}
	}
	loadFeedback, err := sh.replacementLoadCheck(ctx)
	if err != nil {
		return err
	}
	if loadFeedback != "" {
		sh.refused("replacement_load", strings.Split(loadFeedback, "\n")[1:])
		sh.holdText(loadFeedback)
	}
	// Any held rule refusal still runs static checks, but never calls a model.
	eligible := len(sh.batch) == 0 && sh.heldRecord == nil
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var refusals []modelRefusal
	var modelErr error
	var publications [4]func()
	var wg sync.WaitGroup
	if eligible {
		var picture func(context.Context) ([]string, error)
		if sh.picture {
			picture = func(ctx context.Context) ([]string, error) {
				return sh.pictureCheck(context.WithValue(ctx, modelPublicationKey{}, &publications[3]), hash)
			}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			modelErr = sh.ev.Timed("model_checks", func() (err error) {
				refusals, err = runModelChecksAll(ctx,
					func(ctx context.Context) ([]string, error) {
						return sh.decisionCheckWithEvidence(context.WithValue(ctx, modelPublicationKey{}, &publications[0]), intent, evidence)
					},
					func(ctx context.Context) ([]string, error) {
						return sh.literalCheck(context.WithValue(ctx, modelPublicationKey{}, &publications[1]))
					},
					func(ctx context.Context) ([]string, error) {
						return sh.exampleCheck(context.WithValue(ctx, modelPublicationKey{}, &publications[2]))
					}, picture, cancel)
				return err
			})
			if modelErr != nil {
				cancel()
			}
		}()
	}
	prevWait := sh.waitStaticAlone
	sh.waitStaticAlone = func() {
		wg.Wait()
		if prevWait != nil {
			prevWait()
		}
	}
	defer func() { sh.waitStaticAlone = prevWait }()
	var staticText string
	var staticOut outcome
	tStatic := sh.ev.Millis()
	var staticErr error
	if !sh.picture {
		staticErr = sh.ev.Timed("static", func() (err error) {
			staticText, staticOut, err = sh.staticChecks(ctx, hash)
			return err
		})
		sh.roundGates.setTime(staticGate, sh.ev.Millis()-tStatic)
	}
	wg.Wait()
	if modelErr != nil {
		return modelErr
	}
	if staticErr != nil {
		return staticErr
	}
	if staticOut.kind == outInvalid {
		sh.holdText(staticText)
	} else {
		for _, publish := range publications {
			if publish != nil {
				publish()
			}
		}
	}
	for _, r := range refusals {
		sh.refused(r.gate, r.problems())
		sh.holdText(r.text())
	}
	return nil
}

// refusedAlso records a further refusal of the submission refused by sh.refused: its event and
// its place among the unresolved refusals, without counting the submission against the retry
// budget a second time.
func (sh *shaping) refusedAlso(gate string, problems []string) {
	sh.refusedAlsoWithPath(gate, problems, "")
}

func (sh *shaping) refusedAlsoWithPath(gate string, problems []string, path string) {
	cut := cutProblems(problems)
	sh.unresolved = append(sh.unresolved, shapeRefusal{attempt: sh.submissions, gate: gate, problems: cut})
	event := map[string]any{"event": "submission_refused", "attempt": sh.submissions, "gate": gate, "problems": cut,
		"consecutive": sh.retry.consecutive, "total": sh.retry.total}
	if path != "" {
		event["path"] = path
	}
	sh.ev.Record(event)
}

// applyAssumptionMarks writes the assumption markers the decision check found missing into
// intent.md and records the rewrite.
func (sh *shaping) applyAssumptionMarks() error {
	marks := sh.pendingMarks
	sh.pendingMarks = nil
	if len(marks) == 0 {
		return nil
	}
	path := filepath.Join(sh.root, project.IntentMDPath(sh.slug))
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	intent := string(data)
	var done []any
	for _, m := range marks {
		if strings.Contains(intent, m.line) {
			intent = strings.ReplaceAll(intent, m.line, m.marked)
			done = append(done, map[string]any{"line": m.line, "marked": m.marked, "assumption": m.assumption})
		}
	}
	if len(done) == 0 {
		return nil
	}
	if err := os.WriteFile(path, []byte(intent), 0o666); err != nil {
		return err
	}
	sh.ev.Record(map[string]any{"event": "decision_marked", "lines": done})
	// The marked text is the shaper's proposal from now on. Left only on disk, every
	// resubmission would be written back unmarked and marked again in whatever words the check
	// found that time: the package would differ each time, no checked readiness could be
	// acknowledged and the same red would come back until shaping stopped.
	if rel := project.IntentMDPath(sh.slug); sh.proposed[rel] != "" {
		sh.proposed[rel] = intent
		return sh.keepProposals()
	}
	return nil
}
