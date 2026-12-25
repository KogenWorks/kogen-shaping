package shape

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/agent"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
)

const (
	SubmitPictureCheckTool   = "submit_picture_check"
	pictureCheckGate         = "picture_check"
	pictureCheckRequestBound = 4
	pictureCheckToolBound    = 16
)

var pictureCheckInstructions = strings.Join([]string{
	"You check one candidate picture Intent against its approved design pictures before Build.",
	"Read-only: use only read_file, list_files, search_text and view_image, then call " + SubmitPictureCheckTool + " once.",
	"Open each picture listed under Design references before you answer, with view_image or with your own file reading tool.",
	"In picture_conflicts report, as {file, picture, path, quote, why}, only clear, unambiguous conflicts:",
	"(1) a distinct visible UI element, section, control, badge, tab, button, banner, icon, header, or footer of the picture inside governs that no shows line covers and accepted_differences does not name, with path and quote empty;",
	"(2) a sentence of the candidate intent.md or a step of acceptance.feature that requires something visible (a label, title, button, tab, element presence or absence, count of tabs/cards/controls, color, or layout) that the picture does not show or shows differently, with path set to that candidate file's exact repository path and quote set to the exact text copied from that file, unless accepted_differences names it.",
	"In picture say concisely what the picture actually shows there. In why explain what is omitted or contradicted.",
	"Do not report sample or placeholder text, fixture names, counts, dates, status bar items, minor styling granularity already covered by a broader shows line, or non-visual behavior (data wiring, navigation targets, state transitions) that does not contradict the picture.",
	"When unsure, or when everything visible inside governs is covered and consistent with the picture, answer picture_conflicts [].",
}, "\n")

func pictureCheckSchema() map[string]any {
	s := map[string]any{"type": "string"}
	item := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"file": s, "picture": s, "path": s, "quote": s, "why": s},
		"required":             []any{"file", "picture", "path", "quote", "why"},
		"additionalProperties": false,
	}
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"picture_conflicts": map[string]any{"type": "array", "items": item}},
		"required":             []any{"picture_conflicts"},
		"additionalProperties": false,
	}
}

func pictureCheckToolDef() map[string]any {
	return contractToolDef(SubmitPictureCheckTool, "Submit the picture check: clear conflicts between the approved design pictures and the candidate Intent or acceptance scenarios.", pictureCheckSchema())
}

func (sh *shaping) pictureRefusal(hash string) (string, outcome, bool) {
	lines, ok := sh.pictureRefused[hash]
	if !ok {
		return "", outcome{}, false
	}
	sh.refused(pictureCheckGate, lines)
	return pictureHeadline(len(lines)) + "\n" + strings.Join(lines, "\n"), outcome{kind: outInvalid, problems: lines}, true
}

func (sh *shaping) pictureCheck(ctx context.Context, hash string) ([]string, error) {
	if sh.pictureChecked[hash] {
		return nil, nil
	}
	images := sh.ext == nil
	if !images {
		caps, _ := sh.ext.Describe().For(executor.RoleShape)
		images = caps.Images
	}
	if !images {
		publishModelCheck(ctx, func() {
			sh.ev.Record(map[string]any{"event": "picture_check", "package": hash, "result": "skipped", "reason": "executor declares no images"})
		})
		return nil, nil
	}
	intentPath := project.IntentMDPath(sh.slug)
	featurePath := project.FeaturePath(sh.slug)
	intentBytes, err := os.ReadFile(filepath.Join(sh.root, intentPath))
	if err != nil {
		return nil, err
	}
	featureBytes, err := os.ReadFile(filepath.Join(sh.root, featurePath))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	hasFeature := err == nil
	pictures, err := contractPicturesOf(sh.root, string(intentBytes), true)
	if err != nil || pictures == nil {
		return nil, err
	}
	expectations := map[string]string{}
	if hasFeature {
		expectations[featurePath] = string(featureBytes)
	}
	ev := contractEvidence{
		expectations: expectations,
		featurePath:  featurePath,
		intentPath:   intentPath,
		intent:       string(intentBytes),
		request:      sh.request,
	}
	sections := [][2]string{
		{"Candidate intent.md (" + intentPath + ")", string(intentBytes)},
	}
	if hasFeature {
		sections = append(sections, [2]string{"Candidate acceptance.feature (" + featurePath + ")", string(featureBytes)})
	}
	if sh.request != "" {
		sections = append(sections, [2]string{"Request", sh.request})
	}
	input := contractReviewInput(sh.slug, sections, false) +
		"\n\n# " + contractPictureSection + "\n\n" +
		pictures.section("Open each picture above before you answer, with view_image or with your own file reading tool.")

	t0 := sh.ev.Millis()
	started := time.Now()
	sh.progress("kogen: checking the design pictures")
	findings, why, err := sh.pictureCheckCall(ctx, input, pictures)
	sh.bareProgress(fmt.Sprintf("kogen: picture check finished (%d s)", int64(time.Since(started)/time.Second)))
	elapsed := sh.ev.Millis() - t0
	if err != nil {
		return nil, err
	}
	if why != "" {
		sh.progress("kogen: picture check incomplete (" + why + "); the candidate goes on")
		publishModelCheck(ctx, func() {
			sh.ev.Record(map[string]any{"event": "picture_check", "package": hash, "result": "incomplete", "reason": why})
			if sh.roundGates != nil {
				sh.roundGates.setTime(pictureCheckGate, elapsed)
			}
		})
		return nil, nil
	}
	for _, p := range pictures.unopened() {
		sh.progress("kogen: picture check: picture not opened: " + p)
	}
	items := make([]contractPictureItem, len(findings))
	var lines []string
	for i, f := range findings {
		if f.path == "intent.md" {
			f.path = intentPath
		} else if hasFeature && f.path == "acceptance.feature" {
			f.path = featurePath
		}
		items[i] = ev.pictureItem(f, pictures)
		if items[i].evidenced {
			lines = append(lines, "- "+contractPictureBody(items[i]))
		}
	}
	result := "clean"
	if len(lines) > 0 {
		result = "refused"
	}
	event := withPictureEvent(map[string]any{
		"event": "picture_check", "package": hash, "result": result,
		"findings": len(items), "evidenced": len(lines),
	}, items)
	publishModelCheck(ctx, func() {
		sh.ev.Record(event)
		if sh.roundGates != nil {
			sh.roundGates.setTime(pictureCheckGate, elapsed)
		}
		if len(lines) == 0 {
			if sh.pictureChecked == nil {
				sh.pictureChecked = map[string]bool{}
			}
			sh.pictureChecked[hash] = true
		} else {
			if sh.pictureRefused == nil {
				sh.pictureRefused = map[string][]string{}
			}
			sh.pictureRefused[hash] = lines
		}
	})
	if len(lines) == 0 {
		return nil, nil
	}
	return append([]string{pictureHeadline(len(lines))}, lines...), nil
}

func (sh *shaping) pictureCheckCall(ctx context.Context, input string, pictures *contractPictures) ([]contractPictureFinding, string, error) {
	instructions := sh.withRules(pictureCheckInstructions)
	var findings []contractPictureFinding
	goal := answerGoal{
		tool:    SubmitPictureCheckTool,
		invalid: errors.New,
		parse: func(args map[string]any) error {
			if !exactKeys(args, "picture_conflicts") {
				return errors.New(`invalid ` + SubmitPictureCheckTool + ` payload: the payload must have exactly the field "picture_conflicts"`)
			}
			parsed, why := parsePictureConflicts(args["picture_conflicts"])
			if why != "" {
				return errors.New("invalid " + SubmitPictureCheckTool + " payload: " + why)
			}
			findings = parsed
			return nil
		},
	}
	var first []contractPictureFinding
	hasFirst := false
	goal.followUp = func() string {
		if hasFirst {
			return ""
		}
		question := pictures.questionFor(SubmitPictureCheckTool)
		if question != "" {
			first = slices.Clone(findings)
			hasFirst = true
		}
		return question
	}

	if sh.ext != nil {
		observe := func(e map[string]any) { pictures.noteExternal(sh.root, e) }
		sh.pictureChecks++
		x, err := startExternal(ctx, sh.ext, sh.extMax, sh.repo, sh.root, sh.s.Getenv("HOME"),
			fmt.Sprintf("%s/executor-picture-check-%d", sh.ev.Dir, sh.pictureChecks), sh.slug, sh.role,
			instructions+"\n\n"+input, "", mustJSON(pictureCheckSchema()), sh.ev, sh.evidence, observe)
		if err != nil {
			return nil, "", err
		}
		defer x.close()
		err = goal.external(ctx, x)
		sh.pictureRounds += x.rounds
		var why string
		e, ok := sys.AsError(err)
		if ok && e.Class == "executor" && e.Reason == executor.ReasonProtocol {
			err, why = nil, "the session ended without a result"
		} else if goal.failure != nil && (err == goal.failure || ok && (e.Reason == "goal_unchanged" || e.Reason == "executor_round_limit")) {
			// Invalid answers that differ from each other end with the loop's own error.
			err, why = nil, goal.failure.Error()
		}
		if hasFirst && (err == nil && why != "" || sh.noFurtherAnswer(ctx, err)) {
			return first, "", nil
		}
		if err != nil || why != "" {
			return nil, why, err
		}
		return findings, "", nil
	}

	revision, err := CurrentRevision(sh.repo)
	if err != nil {
		return nil, "", err
	}
	readOnly := append(contractReadOnly(), tools.ViewImageTool)
	def := pictureCheckToolDef()
	defs := append(agent.AsAny(agent.Defs(readOnly...)), def)
	cacheID := startConversation(sh.ev, "picture-check")
	tl := sh.agentTools(ctx, readOnly)
	conversation := []any{map[string]any{"role": "user", "content": input}}
	used := 0
	requests := 0
	var why string
	request := func(ctx context.Context, _ []any) (*provider.Response, []any, error) {
		if requests == pictureCheckRequestBound {
			if why == "" {
				why = fmt.Sprintf("the %d request bound was reached", pictureCheckRequestBound)
			}
			return nil, nil, stopped
		}
		offer := defs
		if requests == pictureCheckRequestBound-1 {
			offer = []any{def}
			conversation = append(conversation, map[string]any{"role": "user", "content": "This is the final permitted request. Call " + SubmitPictureCheckTool + " now with your result, based on the evidence already collected."})
		}
		req := conversationRequest(provider.Request{
			Role: ProviderRole(sh.role), Instructions: instructions, Input: conversation, Tools: offer,
			Scope: sh.ev.Dir, Context: map[string]any{"phase": "shape", "role": "shape", "slug": sh.slug},
		}, cacheID)
		if m, err := tools.Measure(sh.client.Body(req), req.Role); err != nil {
			return nil, nil, err
		} else if !m.Fits || m.RenderedBytes > provider.InputBudgetBytes {
			why = fmt.Sprintf("a request of %d bytes is above the %d-byte ceiling", m.RenderedBytes, provider.InputBudgetBytes)
			return nil, nil, stopped
		}
		call := sh.ev.BeginCall("shape", "", revision.Map(), "picture check", sh.role).Sized(sh.client, req)
		resp, err := tools.Deliver(conversation, "shape", sh.ev.Record, func() (*provider.Response, error) {
			r, err := sh.client.Respond(ctx, sh.s, req, call)
			call.End(r, err)
			return r, err
		})
		if err != nil {
			if e, ok := sys.AsError(err); ok && e.Class == "provider" {
				if hasFirst {
					return nil, nil, stopped
				}
				return nil, nil, sh.providerFailed(e)
			}
			return nil, nil, err
		}
		sh.contractUsage = sh.contractUsage.Add(resp.Usage)
		requests++
		return resp, conversation, nil
	}
	err = runGoal(ctx, conversation, request, func(ctx context.Context, resp *provider.Response) (string, error) {
		calls := tools.Calls(resp.Items)
		why = ""
		if len(calls) == 0 {
			why = "the answer called no tool"
		} else if slices.ContainsFunc(calls, func(c tools.Call) bool { return c.Name == SubmitPictureCheckTool }) {
			if len(calls) != 1 {
				why = "the answer called other tools besides " + SubmitPictureCheckTool
			} else {
				why, err = goal.check(calls[0].Args())
				if err != nil {
					why = err.Error()
					return "", stopped
				}
				if why == "" {
					return "", nil
				}
			}
		}
		if why != "" {
			conversation = append(conversation, tools.Replay(resp.Items)...)
			for _, c := range calls {
				conversation = append(conversation, toolOutput(c, why))
			}
			conversation = append(conversation, map[string]any{"role": "user", "content": why})
			return why, nil
		}
		if requests == pictureCheckRequestBound {
			why = fmt.Sprintf("the %d request bound was reached", pictureCheckRequestBound)
			return "", stopped
		}
		conversation = append(conversation, tools.Replay(resp.Items)...)
		for _, c := range calls {
			if used >= pictureCheckToolBound {
				why = fmt.Sprintf("the %d read-only tool call bound was reached", pictureCheckToolBound)
				return "", stopped
			}
			if err := interrupted(ctx, sh.s); err != nil {
				return "", err
			}
			out, err := sh.runChecked(tl, c.Name, c.Args())
			if err != nil {
				return "", err
			}
			used++
			if c.Name == tools.ViewImageTool {
				event := tools.ReadEvent(c, out, "shape")
				if event != nil {
					sh.ev.Record(event)
				}
				pictures.noteView(sh.root, c.Args(), event != nil)
			}
			conversation = append(conversation, toolOutput(c, out))
		}
		return "Call " + SubmitPictureCheckTool + " with the result.", nil
	})
	if hasFirst && sh.noFurtherAnswer(ctx, err) {
		return first, "", nil
	}
	if err == stopped {
		return nil, why, nil
	}
	if err != nil {
		return nil, "", err
	}
	return findings, "", nil
}
