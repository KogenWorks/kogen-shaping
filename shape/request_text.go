package shape

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/agent"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
)

// The check of a request text on its own is advice for the writer before submitting: it has no
// Intent name, draft or earlier Shape, and `kogen intent shape` does not call it.

// submitRequestCheckTool is the answer tool of a native shape role's request check.
const submitRequestCheckTool = "submit_request_check"

// requestTextDir holds the evidence of the request checks, one folder per call.
const requestTextDir = ".kogen/local/request-checks"

const requestTextInstructions = `You check one feature request for contradictions within itself, before it is submitted. Compare lines that keep something unchanged with results that other lines demand, and check in the code where that decides the matter. You may read the project's files and must not change any of them.
Report every contradiction within the request in request_contradictions. Each entry has request_quotes (exactly two complete request lines copied verbatim) and why (why those lines cannot both hold). Report only mutually contradictory request requirements, not missing information or an open owner choice. Give an empty list when the request does not contradict itself.`

// RequestTextInput is a request to check on its own. The fields mean what they do in ShapeInput.
type RequestTextInput struct {
	Project  string // a directory inside the project's repository; empty: the session's directory
	Request  string
	Client   *provider.Client // nil is a new provider.Client
	External External         // the executor of a shape role with `executor: claude-code`
}

// RequestContradiction is two complete lines of the request that cannot both hold.
type RequestContradiction struct {
	First      string
	Second     string
	FirstLine  int // from 1; a line that occurs more than once has its first number
	SecondLine int
	Why        string
}

// RequestTextResult is what the check found. Findings are the lines of the model-free check's
// refusal; when there are any, no model was asked and Contradictions is empty.
type RequestTextResult struct {
	Findings       []string
	Contradictions []RequestContradiction
}

// CheckRequestText runs the model-free request check on the request and, when it passes, asks the
// project's shape role, in one read-only conversation, for contradictions within it. A model that
// fails or gives no valid answer is an error, never an empty result. It changes no tracked file and
// keeps its evidence in a folder of its own under .kogen/local/request-checks.
func CheckRequestText(ctx context.Context, s *sys.Session, in RequestTextInput) (RequestTextResult, error) {
	dir := in.Project
	if dir == "" {
		dir = s.Cwd
	} else if !filepath.IsAbs(dir) {
		dir = filepath.Join(s.Cwd, dir)
	}
	repo, err := git.Open(dir, s.Env)
	if err != nil {
		return RequestTextResult{}, err
	}
	cfg, err := project.LoadConfig(repo.Dir)
	if err != nil {
		return RequestTextResult{}, err
	}
	ev, err := newRequestTextEvidence(repo.Dir)
	if err != nil {
		return RequestTextResult{}, err
	}
	defer ev.Finish()
	// checkRequest refuses with these lines. Its repair of a demand to edit a protected file is
	// left to Shape: the model's line numbers refer to the caller's text.
	result := RequestTextResult{Findings: requestFindings(repo.Dir, in.Request)}
	if len(result.Findings) == 0 {
		result.Contradictions, err = askRequestText(ctx, s, in, repo, cfg, ev)
		if err != nil {
			ev.Record(map[string]any{"event": "request_text_check", "error": errorMessage(err)})
			return RequestTextResult{}, err
		}
	}
	ev.Record(map[string]any{"event": "request_text_check", "request_sha256": ContentHash([]byte(in.Request)),
		"findings": result.Findings, "contradictions": result.Contradictions})
	return result, nil
}

func newRequestTextEvidence(root string) (*Evidence, error) {
	if _, err := revisionParents(root, requestTextDir); err != nil {
		return nil, err
	}
	parent := filepath.Join(root, requestTextDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(parent, time.Now().UTC().Format("20060102T150405Z")+"-*")
	if err != nil {
		return nil, err
	}
	return NewEvidence(dir, "")
}

func requestTextInvalid(why string) error {
	return sys.Fail("shape", "request_check_invalid", "the request check answer is not valid ("+why+"); the request was not checked", 1)
}

// validRequestContradictions is nil when the answer has request_contradictions in the form its
// schema asks for. Whether the quotes are lines of the request is the filter's question.
func validRequestContradictions(args map[string]any) error {
	value, ok := args["request_contradictions"]
	if !ok {
		return requestTextInvalid("request_contradictions is missing")
	}
	if value == nil {
		return nil
	}
	list, ok := value.([]any)
	if !ok {
		return requestTextInvalid("request_contradictions must be a list")
	}
	for i, entry := range list {
		m, _ := entry.(map[string]any)
		quotes, _ := m["request_quotes"].([]any)
		texts := 0
		for _, q := range quotes {
			if _, ok := q.(string); ok {
				texts++
			}
		}
		if _, ok := m["why"].(string); !ok || len(quotes) != 2 || texts != 2 {
			return requestTextInvalid(fmt.Sprintf("entry %d needs two request_quotes and why", i+1))
		}
	}
	return nil
}

func requestTextSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"request_contradictions": requestContradictionsSchema()},
		"required":             []any{"request_contradictions"},
		"additionalProperties": false,
	}
}

// askRequestText is the one conversation with the shape role.
func askRequestText(ctx context.Context, s *sys.Session, in RequestTextInput, repo *git.Repo, cfg *project.Config, ev *Evidence) ([]RequestContradiction, error) {
	role := cfg.Models["shape"]
	found := []RequestContradiction{}
	goal := answerGoal{tool: submitRequestCheckTool, invalid: requestTextInvalid, parse: func(args map[string]any) error {
		if err := validRequestContradictions(args); err != nil {
			return err
		}
		found = append(found[:0], requestContradictionPairs(args, in.Request)...)
		return nil
	}}
	if role.External() {
		ext, max, err := selectExternal(in.External, role)
		if err != nil {
			return nil, err
		}
		task := requestTextInstructions + "\nThis is a read-only session: inspect the files with your own tools. Your final structured result is the answer.\n\n# Request\n\n" + in.Request
		x, err := startExternal(ctx, ext, max, repo, repo.Dir, s.Getenv("HOME"), filepath.Join(ev.Dir, "executor-request-check"),
			filepath.Base(ev.Dir), role, task, "", mustJSON(requestTextSchema()), ev, nil, nil)
		if err != nil {
			return nil, err
		}
		defer x.close()
		if err := goal.external(ctx, x); err != nil {
			return nil, err
		}
		return found, nil
	}

	if err := provider.RequireLogin(s.Getenv("HOME"), ShapeRoles(cfg)); err != nil {
		return nil, err
	}
	client := in.Client
	if client == nil {
		client = provider.NewClient("")
	}
	revision, err := CurrentRevision(repo)
	if err != nil {
		return nil, err
	}
	defs := append(agent.AsAny(agent.Defs(contractReadOnly()...)), map[string]any{
		"type": "function", "name": submitRequestCheckTool, "strict": true,
		"description": "Submit the contradictions within the request.", "parameters": requestTextSchema(),
	})
	instructions := requestTextInstructions + "\nRead-only: use only read_file, list_files and search_text, then call " + submitRequestCheckTool + " once."
	tl := &tools.Tools{Root: repo.Dir, Session: s, Repo: agent.Git(repo), Enabled: contractReadOnly()}
	cacheID := startConversation(ev, "request-check")
	conversation := []any{map[string]any{"role": "user", "content": in.Request}}
	made := map[string]bool{} // the calls so far
	repeats := func(calls []tools.Call) bool {
		repeated := true
		for _, c := range calls {
			key := c.Name + "\x00" + c.Arguments
			repeated = repeated && made[key]
			made[key] = true
		}
		return repeated
	}
	stalled := false // the last reads only repeated earlier ones; a second time in a row is no progress
	err = runGoal(ctx, conversation, func(ctx context.Context, _ []any) (*provider.Response, []any, error) {
		req := conversationRequest(provider.Request{
			Role: ProviderRole(role), Instructions: instructions, Input: conversation, Tools: defs,
			Scope: ev.Dir, Context: map[string]any{"phase": "shape", "role": "shape"},
		}, cacheID)
		call := ev.BeginCall("shape", "", revision.Map(), "request check", role).Sized(client, req)
		resp, err := client.Respond(ctx, s, req, call)
		call.End(resp, err)
		return resp, conversation, err
	}, func(ctx context.Context, resp *provider.Response) (string, error) {
		calls := tools.Calls(resp.Items)
		conversation = append(conversation, tools.Replay(resp.Items)...)
		submits := 0
		for _, c := range calls {
			if c.Name == submitRequestCheckTool {
				submits++
			}
		}
		if len(calls) == 0 || submits > 0 {
			var why string
			var err error
			if len(calls) == 1 {
				why, err = goal.check(calls[0].Args())
				if repeats(calls) && err == nil && why != "" {
					err = goal.failure // the same invalid answer again, with other responses in between
				}
			} else {
				why, err = goal.reject("expected one " + submitRequestCheckTool + " call")
			}
			if err != nil || why == "" {
				return "", err
			}
			for _, c := range calls {
				conversation = append(conversation, toolOutput(c, why))
			}
			conversation = append(conversation, map[string]any{"role": "user", "content": why})
			return why, nil
		}
		for _, c := range calls {
			if err := interrupted(ctx, s); err != nil {
				return "", err
			}
			out, err := tl.Run(c.Name, c.Args())
			if err != nil {
				return "", err
			}
			conversation = append(conversation, toolOutput(c, out))
		}
		next := "Call " + submitRequestCheckTool + " with the result."
		if !repeats(calls) {
			stalled = false
			return next, nil
		}
		why := requestTextInvalid("every call repeats an earlier one")
		if stalled {
			return "", why
		}
		stalled = true
		next = why.Error() + ". " + next
		conversation = append(conversation, map[string]any{"role": "user", "content": next})
		return next, nil
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}
