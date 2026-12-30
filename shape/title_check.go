package shape

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

const SubmitTitleCheckTool = "submit_title_check"

const titleCheckInstructions = "Judge whether the proposed commit subject starts with an imperative verb phrase stating what the change does, not a statement of fact, status, past tense, noun phrase, or fragment. " +
	"Unusual but correct imperative verbs such as \"Treat\", \"Debounce\", \"Wire\", or \"Enforce\" are valid. " +
	"Return imperative=true only when the subject begins with a clear imperative verb giving a command. " +
	"Otherwise return imperative=false and explain briefly in plain words why it is not imperative. " +
	"Answer by calling " + SubmitTitleCheckTool + "."

type titleVerdict struct {
	Imperative bool
	Why        string
}

func titleCheckSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"imperative", "why"},
		"properties": map[string]any{
			"imperative": map[string]any{
				"type":        "boolean",
				"description": "True when the subject starts with an imperative verb describing what the change does.",
			},
			"why": map[string]any{
				"type":        "string",
				"description": "Plain-word explanation of why the subject is or is not imperative.",
			},
		},
	}
}

func titleCheckProblem(title, why string) string {
	reason := strings.TrimSpace(why)
	if reason == "" {
		reason = "does not start with an imperative verb"
	}
	return fmt.Sprintf("title: %q %s; %s", title, reason, titleRepair)
}

func parseTitleCheckArgs(args map[string]any) (titleVerdict, error) {
	imp, ok := args["imperative"].(bool)
	if !ok {
		return titleVerdict{}, sys.Fail("shape", "title_check_invalid", "invalid title check imperative field", 1)
	}
	why, ok := args["why"].(string)
	if !ok {
		return titleVerdict{}, sys.Fail("shape", "title_check_invalid", "invalid title check why field", 1)
	}
	return titleVerdict{Imperative: imp, Why: why}, nil
}

func checkTitleWithModel(ctx context.Context, ask func(context.Context, string) (titleVerdict, error), title string) ([]string, error) {
	if problems := titleProblems(title); len(problems) > 0 {
		return problems, nil
	}
	verdict, err := ask(ctx, title)
	if err != nil {
		return nil, err
	}
	if !verdict.Imperative {
		return []string{titleCheckProblem(title, verdict.Why)}, nil
	}
	return nil, nil
}

func intentHeadingTitle(intent string) string {
	first, _, _ := strings.Cut(intent, "\n")
	if !strings.HasPrefix(first, "# ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(first, "# "))
}

func (sh *shaping) titleVerbCheck(ctx context.Context, intent string) ([]string, error) {
	title := intentHeadingTitle(intent)
	if title == "" {
		return nil, nil
	}
	verdict, err := sh.askTitleCheck(ctx, title)
	if err != nil {
		return nil, err
	}
	home := sh.s.Getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	red := verify.NewRedactor(sh.s.Env, home)
	var problems []string
	if !verdict.Imperative {
		problems = []string{red.Redact(titleCheckProblem(title, verdict.Why))}
	}
	publishModelCheck(ctx, func() {
		sh.ev.Record(map[string]any{
			"event":      "title_check",
			"title":      red.Redact(title),
			"imperative": verdict.Imperative,
			"why":        red.Redact(verdict.Why),
		})
	})
	return problems, nil
}

func (sh *shaping) askTitleCheck(ctx context.Context, title string) (titleVerdict, error) {
	input := "Subject: " + title
	var verdict titleVerdict
	goal := answerGoal{
		tool: SubmitTitleCheckTool,
		invalid: func(why string) error {
			return sys.Fail("shape", "title_check_invalid", why, 1)
		},
		parse: func(args map[string]any) error {
			v, err := parseTitleCheckArgs(args)
			if err != nil {
				return err
			}
			verdict = v
			return nil
		},
	}
	if sh.ext != nil {
		x, err := startExternal(ctx, sh.ext, sh.extMax, sh.repo, sh.root, sh.s.Getenv("HOME"), fmt.Sprintf("%s/executor-title-%d", sh.ev.Dir, sh.submissions), sh.slug, sh.role, titleCheckInstructions+"\n\n"+input, "", mustJSON(titleCheckSchema()), sh.ev, sh.evidence, nil)
		if err != nil {
			return titleVerdict{}, err
		}
		defer x.close()
		if err := goal.external(ctx, x); err != nil {
			return titleVerdict{}, err
		}
		return verdict, nil
	}
	revision, err := CurrentRevision(sh.repo)
	if err != nil {
		return titleVerdict{}, err
	}
	req := conversationRequest(provider.Request{
		Role:         ProviderRole(sh.role),
		Instructions: titleCheckInstructions,
		Input:        []any{map[string]any{"role": "user", "content": input}},
		Tools:        []any{map[string]any{"type": "function", "name": SubmitTitleCheckTool, "strict": true, "description": "Submit the title imperative check.", "parameters": titleCheckSchema()}},
		Scope:        sh.ev.Dir,
		Context:      map[string]any{"phase": "shape", "role": "shape", "slug": sh.slug},
	}, startConversation(sh.ev, "title-check"))
	err = goal.native(ctx, req, func(req provider.Request) (*provider.Response, error) {
		call := sh.ev.BeginCall("shape", "", revision.Map(), "title check", sh.role).Sized(sh.client, req)
		resp, err := sh.client.Respond(ctx, sh.s, req, call)
		call.End(resp, err)
		if err != nil {
			if p, ok := sys.AsError(err); ok && p.Class == "provider" {
				return nil, sh.providerFailed(p)
			}
			return nil, err
		}
		return resp, nil
	})
	if err != nil {
		return titleVerdict{}, err
	}
	return verdict, nil
}
