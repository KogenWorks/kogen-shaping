package shape

import (
	"context"
	"encoding/json"

	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

// Only an executor that can reopen its own saved question can implement this
// boundary. Conversational feedback within a process is insufficient.
type questionSaver interface {
	QuestionCheckpoint() (json.RawMessage, error)
}
type questionResumer interface {
	ResumeQuestion(context.Context, executor.Task, executor.Sink, json.RawMessage) (executor.Session, error)
}
type externalQuestion struct {
	Data       []byte
	Guidance   string
	Dispatched bool
}

// Keep the ordinary external start checks, including the checkout comparison.
// Only the primary Shape invocation gets this wrapper. Its helper calls still
// run independently.
type questionExecutor struct {
	executor.Executor
	saved *externalQuestion
}

func (e questionExecutor) Start(ctx context.Context, task executor.Task, sink executor.Sink) (executor.Session, error) {
	r, ok := e.Executor.(questionResumer)
	if !ok {
		return nil, questionCustody("external_unresumable", "the configured executor cannot reopen the saved question")
	}
	return r.ResumeQuestion(ctx, task, sink, e.saved.Data)
}

func (sh *shaping) saveExternalQuestion(x *extSession, guidance string) error {
	saver, ok := x.sess.(questionSaver)
	if !ok {
		return nil
	}
	data, err := saver.QuestionCheckpoint()
	if err != nil {
		return err
	}
	if !json.Valid(data) || string(data) == "null" {
		return sys.Fail("shape", "question_custody_invalid", "executor returned an invalid question checkpoint", 1)
	}
	sh.pendingExternal = &externalQuestion{Data: data, Guidance: guidance}
	return nil
}
