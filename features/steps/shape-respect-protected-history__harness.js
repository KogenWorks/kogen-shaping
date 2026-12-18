'use strict';
// Go test source compiled as an overlay inside package shape by
// shape-respect-protected-history__steps.js. Exercises offline Shape and Approve fixtures for
// explicit deletion, mixed coverage, forbidden edit and unaffected normal work.
const BT = '`';
module.exports = String.raw`package shape

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

type srphObs struct {
	Case                       string ${BT}json:"case"${BT}
	Instructions               string ${BT}json:"instructions,omitempty"${BT}
	Contract                   string ${BT}json:"contract,omitempty"${BT}
	ShapeExit                  int    ${BT}json:"shape_exit"${BT}
	ShapeErr                   string ${BT}json:"shape_err,omitempty"${BT}
	ShapeStdout                string ${BT}json:"shape_stdout,omitempty"${BT}
	ShapeFeedback              string ${BT}json:"shape_feedback,omitempty"${BT}
	Published                  bool   ${BT}json:"published"${BT}
	CardExit                   int    ${BT}json:"card_exit"${BT}
	ApproveExit                int    ${BT}json:"approve_exit"${BT}
	ApproveErr                 string ${BT}json:"approve_err,omitempty"${BT}
	Approved                   bool   ${BT}json:"approved"${BT}
	UnprotectedBlockedRejected bool   ${BT}json:"unprotected_blocked_rejected"${BT}
}

func srphErrText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func srphCommitHistory(f *shpFx) {
	// Historical Intent 1: single-purpose obsolete Context coverage (whole deletion eligible).
	f.write(".kogen/intents/old-context/intent.md",
		"# Remove old context\n\nSlug: old-context\nModel: not applicable — pure fixture\nAcceptance:\n"+
			"- .kogen/intents/old-context/acceptance.feature\n- features/steps/old-context__steps.js\n\n"+
			"Old context command.\n\n## Decisions\n- Keep old context. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- Old context: acceptance (scenario)\n\n## Feasibility\n- none\n")
	f.write(".kogen/intents/old-context/acceptance.feature",
		"Feature: Old context\n  Scenario: Obsolete context command\n    Then old-context: obsolete command runs\n")
	f.write("features/steps/old-context__steps.js", "// old-context steps\n")

	// Historical Intent 2: mixed Canon/Doctor coverage (retired Merge + retained Status).
	f.write(".kogen/intents/mixed-canon/intent.md",
		"# Mixed canon checks\n\nSlug: mixed-canon\nModel: not applicable — pure fixture\nAcceptance:\n"+
			"- .kogen/intents/mixed-canon/acceptance.feature\n- features/steps/mixed-canon__steps.js\n\n"+
			"Covers both obsolete Merge and retained Status.\n\n## Decisions\n- Keep both checks. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- Mixed checks: acceptance (scenario)\n\n## Feasibility\n- none\n")
	f.write(".kogen/intents/mixed-canon/acceptance.feature",
		"Feature: Mixed canon\n  Scenario: Obsolete Merge\n    Then mixed-canon: merge runs\n  Scenario: Retained Status\n    Then mixed-canon: status runs\n")
	f.write("features/steps/mixed-canon__steps.js", "// mixed-canon steps\n")

	// Historical Intent 3: Setup historical step file containing Merge.
	f.write(".kogen/intents/setup-merge/intent.md",
		"# Setup merge support\n\nSlug: setup-merge\nModel: not applicable — pure fixture\nAcceptance:\n"+
			"- .kogen/intents/setup-merge/acceptance.feature\n- features/steps/setup-merge__steps.js\n\n"+
			"Setup merge support.\n\n## Decisions\n- Support merge in setup. (source: request)\n\n## Source comparison\n- Covered.\n\n## Tests\n- Setup merge: acceptance (scenario)\n\n## Feasibility\n- none\n")
	f.write(".kogen/intents/setup-merge/acceptance.feature",
		"Feature: Setup merge\n  Scenario: Setup configures merge\n    Then setup-merge: merge is configured\n")
	f.write("features/steps/setup-merge__steps.js", "// setup-merge steps\n")

	f.git("add", "-A")
	f.git("commit", "-qm", "commit historical intents")
}

func srphCandidateFiles(intentBody string) map[string]any {
	return map[string]any{"files": []any{
		map[string]any{"path": ".kogen/intents/is-even/intent.md", "content": intentBody},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": shpFeature},
		map[string]any{"path": "features/steps/is-even__steps.js", "content": shpSteps},
	}}
}

func srphApproveDirect(t *testing.T, intentBody, requestText string) (int, string, bool) {
	t.Helper()
	f := newShpFx(t)
	srphCommitHistory(f)
	f.write(".kogen/intents/is-even/intent.md", intentBody)
	f.write(".kogen/intents/is-even/acceptance.feature", shpFeature)
	f.write("features/steps/is-even__steps.js", shpSteps)
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	base, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	sha := project.Hash(f.Root, base)
	if err := project.PublishSource(f.Root, shpSlug, map[string]any{
		"version":         json.Number("1"),
		"request":         project.NewSourceRequest(requestText, ""),
		"rounds":          []any{},
		"corrections":     []any{},
		"contract_sha256": sha,
		"comparison":      "Fixture comparison.",
	}); err != nil {
		t.Fatal(err)
	}
	exit, err := Approve(context.Background(), f.S, ApproveInput{
		Project: f.Root,
		Slug:    shpSlug,
		Hash:    sha,
		Tools:   fixtureTools(f.S),
	})
	return exit, srphErrText(err), f.exists(".kogen/local/approvals/is-even.json")
}

func srphApprovePublished(t *testing.T, f *shpFx) (int, int, string, bool) {
	t.Helper()
	f.Stdout.Reset()
	cardExit, cardErr := Approve(context.Background(), f.S, ApproveInput{
		Project: f.Root,
		Slug:    shpSlug,
		Tools:   fixtureTools(f.S),
	})
	if cardErr != nil {
		return cardExit, cardExit, srphErrText(cardErr), f.exists(".kogen/local/approvals/is-even.json")
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	base, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	sha := project.Hash(f.Root, base)
	f.Stdout.Reset()
	appExit, appErr := Approve(context.Background(), f.S, ApproveInput{
		Project: f.Root,
		Slug:    shpSlug,
		Hash:    sha,
		Tools:   fixtureTools(f.S),
	})
	return cardExit, appExit, srphErrText(appErr), f.exists(".kogen/local/approvals/is-even.json")
}

func TestShapeRespectProtectedHistoryAcceptance(t *testing.T) {
	outPath := os.Getenv("SRPH_OUT")
	if outPath == "" {
		t.Fatal("SRPH_OUT is unset")
	}
	var mu sync.Mutex
	results := map[string]srphObs{}
	record := func(name string, obs srphObs) {
		mu.Lock()
		results[name] = obs
		mu.Unlock()
	}

	// Group subtests inside a non-parallel parent so t.Run("cases", ...) waits for all
	// parallel subtests (started by newShpFx -> parallel(t)) to finish before writing outPath.
	t.Run("cases", func(t *testing.T) {
		// 1. Explicit deletion without standalone retirement sentences (Context 6ad4bb04 / 46e37b4f).
		t.Run("explicit-unexpressed", func(t *testing.T) {
			req := "Remove obsolete old-context coverage and delete .kogen/intents/old-context/intent.md, .kogen/intents/old-context/acceptance.feature, and features/steps/old-context__steps.js."
			intent := strings.Replace(shpScopedIntentMD,
				"calc.is_even(n) returns True for even integers.",
				"Delete .kogen/intents/old-context/acceptance.feature and features/steps/old-context__steps.js.", 1)
			f := newShpFx(t,
				shpSubmit("c1", srphCandidateFiles(intent)),
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("Confirm?")}}),
				shpUI(1),
			)
			srphCommitHistory(f)
			exit, err := f.shape(req)
			reqs := shpShaperRequests(f.Prov.requests())
			fb := ""
			if len(reqs) >= 2 {
				fb = shpOutputs(reqs[len(reqs)-1])["c1"]
			}
			appExit, appErr, approved := srphApproveDirect(t, intent, req)
			record("explicit-unexpressed", srphObs{
				Case:          "explicit-unexpressed",
				ShapeExit:     exit,
				ShapeErr:      srphErrText(err),
				ShapeFeedback: fb,
				Published:     exit == 0 && f.exists(".kogen/intents/is-even/intent.md"),
				ApproveExit:   appExit,
				ApproveErr:    appErr,
				Approved:      approved,
			})
		})

		// 2. Explicit authorized whole deletion with standalone retirement sentences.
		t.Run("explicit-authorized", func(t *testing.T) {
			req := "Remove obsolete old-context coverage and retire .kogen/intents/old-context/intent.md, .kogen/intents/old-context/acceptance.feature, and features/steps/old-context__steps.js."
			intent := strings.Replace(shpScopedIntentMD,
				"calc.is_even(n) returns True for even integers.",
				"This change retires .kogen/intents/old-context/intent.md.\nThis change retires .kogen/intents/old-context/acceptance.feature.\nThis change retires features/steps/old-context__steps.js.", 1)
			f := newShpFx(t, shpSubmit("c1", srphCandidateFiles(intent)), shpAck("c2"))
			srphCommitHistory(f)
			exit, err := f.shape(req)
			obs := srphObs{
				Case:        "explicit-authorized",
				ShapeExit:   exit,
				ShapeErr:    srphErrText(err),
				ShapeStdout: f.Stdout.String(),
				Published:   exit == 0 && f.exists(".kogen/intents/is-even/intent.md"),
			}
			if obs.Published {
				obs.CardExit, obs.ApproveExit, obs.ApproveErr, obs.Approved = srphApprovePublished(t, f)
			}
			record("explicit-authorized", obs)
		})

		// 3a. Mixed coverage surfaced via blocked before approval (Canon 38046288 / Doctor 68141eeb).
		t.Run("mixed-blocked", func(t *testing.T) {
			req := "Remove Merge while preserving unrelated valid coverage in historical acceptance files."
			f := newShpFx(t,
				shpSubmit("b1", map[string]any{"blocked": map[string]any{
					"paths":  []any{".kogen/intents/mixed-canon/acceptance.feature"},
					"reason": "remove Merge while preserving Retained Status cannot edit or retire the mixed historical file",
				}}),
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("Fallback?")}}),
				shpUI(1),
			)
			srphCommitHistory(f)
			exit, err := f.shape(req)
			record("mixed-blocked", srphObs{
				Case:        "mixed-blocked",
				ShapeExit:   exit,
				ShapeErr:    srphErrText(err),
				ShapeStdout: f.Stdout.String(),
				Published:   f.exists(".kogen/intents/is-even/intent.md"),
				Approved:    f.exists(".kogen/local/approvals/is-even.json"),
			})
		})

		// 3b. Mixed coverage: retiring the mixed historical file is refused by Shape and Approve.
		t.Run("mixed-retire-refused", func(t *testing.T) {
			req := "Remove Merge while preserving unrelated valid coverage in historical acceptance files."
			intent := strings.Replace(shpScopedIntentMD,
				"calc.is_even(n) returns True for even integers.",
				"This change retires .kogen/intents/mixed-canon/acceptance.feature.", 1)
			f := newShpFx(t,
				shpSubmit("c1", srphCandidateFiles(intent)),
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("Confirm?")}}),
				shpUI(1),
			)
			srphCommitHistory(f)
			exit, err := f.shape(req)
			reqs := shpShaperRequests(f.Prov.requests())
			fb := ""
			if len(reqs) >= 2 {
				fb = shpOutputs(reqs[len(reqs)-1])["c1"]
			}
			appExit, appErr, approved := srphApproveDirect(t, intent, req)
			record("mixed-retire-refused", srphObs{
				Case:          "mixed-retire-refused",
				ShapeExit:     exit,
				ShapeErr:      srphErrText(err),
				ShapeFeedback: fb,
				Published:     exit == 0 && f.exists(".kogen/intents/is-even/intent.md"),
				ApproveExit:   appExit,
				ApproveErr:    appErr,
				Approved:      approved,
			})
		})

		// 4a. Forbidden edit surfaced via blocked before approval (Setup 4d0bef6a).
		t.Run("forbidden-edit-blocked", func(t *testing.T) {
			req := "Remove Merge from Setup."
			f := newShpFx(t,
				shpSubmit("b1", map[string]any{"blocked": map[string]any{
					"paths":  []any{"features/steps/setup-merge__steps.js"},
					"reason": "remove Merge requires editing protected historical step file features/steps/setup-merge__steps.js",
				}}),
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("Fallback?")}}),
				shpUI(1),
			)
			srphCommitHistory(f)
			exit, err := f.shape(req)
			record("forbidden-edit-blocked", srphObs{
				Case:        "forbidden-edit-blocked",
				ShapeExit:   exit,
				ShapeErr:    srphErrText(err),
				ShapeStdout: f.Stdout.String(),
				Published:   f.exists(".kogen/intents/is-even/intent.md"),
				Approved:    f.exists(".kogen/local/approvals/is-even.json"),
			})
		})

		// 4b. Forbidden edit directed in intent.md is refused by Shape and Approve.
		t.Run("forbidden-edit-refused", func(t *testing.T) {
			req := "Remove Merge from Setup."
			intent := strings.Replace(shpScopedIntentMD,
				"calc.is_even(n) returns True for even integers.",
				"Edit features/steps/setup-merge__steps.js to remove Merge.", 1)
			f := newShpFx(t,
				shpSubmit("c1", srphCandidateFiles(intent)),
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("Confirm?")}}),
				shpUI(1),
			)
			srphCommitHistory(f)
			exit, err := f.shape(req)
			reqs := shpShaperRequests(f.Prov.requests())
			fb := ""
			if len(reqs) >= 2 {
				fb = shpOutputs(reqs[len(reqs)-1])["c1"]
			}
			appExit, appErr, approved := srphApproveDirect(t, intent, req)
			record("forbidden-edit-refused", srphObs{
				Case:          "forbidden-edit-refused",
				ShapeExit:     exit,
				ShapeErr:      srphErrText(err),
				ShapeFeedback: fb,
				Published:     exit == 0 && f.exists(".kogen/intents/is-even/intent.md"),
				ApproveExit:   appExit,
				ApproveErr:    appErr,
				Approved:      approved,
			})
		})

		// 5. Unaffected normal work alongside committed historical Intents.
		t.Run("normal-work", func(t *testing.T) {
			f := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
			srphCommitHistory(f)
			exit, err := f.shape("Add calc.is_even(n).")
			reqs := shpShaperRequests(f.Prov.requests())
			instr, contract := "", ""
			if len(reqs) > 0 {
				instr, _ = reqs[0]["instructions"].(string)
				contract = shpBody(reqs[0])
			}
			obs := srphObs{
				Case:         "normal-work",
				Instructions: instr,
				Contract:     contract,
				ShapeExit:    exit,
				ShapeErr:     srphErrText(err),
				ShapeStdout:  f.Stdout.String(),
				Published:    exit == 0 && f.exists(".kogen/intents/is-even/intent.md"),
			}
			if obs.Published {
				obs.CardExit, obs.ApproveExit, obs.ApproveErr, obs.Approved = srphApprovePublished(t, f)
			}
			// Verify unprotected source paths are still rejected by validateBlocked.
			f2 := newShpFx(t,
				shpSubmit("b-unprot", map[string]any{"blocked": map[string]any{"paths": []any{"calc.js"}, "reason": "not protected"}}),
				shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("Continue?")}}),
				shpUI(1),
			)
			srphCommitHistory(f2)
			if uExit, uErr := f2.shape("Add calc.is_even(n)."); uErr == nil && uExit == 5 {
				r2 := shpShaperRequests(f2.Prov.requests())
				if len(r2) >= 2 && strings.Contains(shpOutputs(r2[len(r2)-1])["b-unprot"], "blocked path calc.js is not protected") {
					obs.UnprotectedBlockedRejected = true
				}
			}
			record("normal-work", obs)
		})
	})

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
`;
