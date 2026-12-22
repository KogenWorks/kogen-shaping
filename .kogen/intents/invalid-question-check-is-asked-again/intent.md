# Retry an invalid question check answer once

Slug: invalid-question-check-is-asked-again
Model: not applicable — retrying an invalid question-check answer once with a 2-attempt counter has no durable state machine
Acceptance:
- .kogen/intents/invalid-question-check-is-asked-again/acceptance.feature
- features/steps/invalid-question-check-is-asked-again__steps.js
- features/steps/invalid-question-check-is-asked-again__driver/harness_test.go.txt

In `shape/question.go`, Kogen classifies shaper questions with `questionInstructions` and parses the answer with `parseQuestionCheck`, using `questionInvalid` to build the invalid-payload error. Today an invalid question-check answer does not record the received answer in `events.ndjson` (leaving the record and `executor-question-1` without the failing payload), can stop immediately when an external session ends without a result or loop past two attempts when consecutive answers differ, and when failing reports only the single-answer `questionInvalid` message.

1. When the first question-check answer is invalid, Kogen asks once more with the same questions and one added line that quotes what was wrong (the text `questionInvalid` builds today). Only when the second answer is also invalid does Shape end with `shape/question_check_invalid` (exit 1), and its error message then says that two answers were invalid.
2. Both routes in `shape/question.go` behave this way: the external executor route and the native provider route.
3. Each invalid question-check answer is kept in the Shape record as one event in `events.ndjson` carrying the attempt number (1 or 2), the validation failure reason, and the answer as received, with credentials redacted as other recorded model output is (`verify.NewRedactor`) and cut to at most 2,000 bytes.
4. A valid first answer behaves as today: exactly one question-check call is made and no invalid-answer event is recorded in `events.ndjson`.
5. `questionInvalid` and `parseQuestionCheck` keep their existing single-answer payload validation and wording. Existing tests in `shape/` that assert the error message when two question-check answers are invalid are updated to the new two-invalid-answers message, and Go tests in `shape/` cover the recovery, two-invalid, and valid-first cases on the scripted executor and provider.

## Proof size
A small Go test overlay harness (`features/steps/invalid-question-check-is-asked-again__driver/harness_test.go.txt`) is required because no existing step or fixture can script the `shape/` package's local provider and external executor (`shapeExec`) to return invalid and valid question-check answers and inspect the resulting `events.ndjson` records without a real model.

## Decisions
- Retry an invalid question-check answer once on both the external executor route and the native provider route in shape/question.go, quoting the questionInvalid text on the second ask, and fail with shape/question_check_invalid saying two answers were invalid only when the second answer is also invalid (decision: D1, round 1) (constraint: When parseQuestionCheck or the response wrapper rejects the first question-check answer on either the external executor route or the native provider route, Kogen asks once more with the same questions and one added line quoting what was wrong (the text questionInvalid builds today)) (constraint: Only when the second answer is also invalid (whether identical to or different from the first, or ending without a result) does Shape stop with shape/question_check_invalid (exit 1), and its error message states that two answers were invalid) (constraint: A valid first answer makes exactly one question-check call and behaves as today without an extra call) (evidence: shape/question.go; shape/goal.go; shape/question_test.go) (source: request)
- Record each invalid question-check answer as one event in events.ndjson with the attempt number, the reason, and the received answer redacted for credentials and cut to at most 2,000 bytes (decision: D2, round 1) (constraint: Each invalid question-check attempt appends one event to events.ndjson carrying the attempt number (1 or 2), the validation failure reason, and the received answer) (constraint: The recorded answer is redacted with verify.NewRedactor before being cut to at most 2,000 valid UTF-8 bytes) (constraint: A valid first answer records no invalid question-check event in events.ndjson) (evidence: shape/question.go; shape/evidence.go; shape/force.go; shape/stepcheck_test.go) (source: request)

## Source comparison
- Need 1 (invalid question-check answer asks once more with the same questions and one added line quoting what `questionInvalid` builds today; second invalid answer ends Shape with `shape/question_check_invalid` saying two answers were invalid): addressed by D1 and scenarios 1 to 4.
- Need 2 (both external executor route and native provider route in `shape/question.go` behave so): addressed by D1 and scenarios 1 to 6.
- Need 3 (each invalid answer recorded as one event in `events.ndjson` with attempt number, reason, and answer as received cut to 2,000 bytes and credentials redacted): addressed by D2 and scenarios 1 to 4 (replacing the empty `executor-question-1` diagnostic gap).
- Need 4 (valid first answer behaves as today with no extra call and no invalid event): addressed by D1, D2, and scenarios 5 and 6.
- Request literals (`shape/question.go`, `questionInstructions`, `parseQuestionCheck`, `shape/question_check_invalid`, `events.ndjson`, `executor-question-1`, `questionInvalid`, `shape/`): all preserved.
- Collection scaling: not applicable; question classification runs at most two attempts per question-check call and processes no unbounded collection of records.

## Tests
- First answer has no items and second is valid on external and native routes: scenarios 1 and 2 in `acceptance.feature` and Go tests in `shape/question_test.go` (integration)
- Both answers invalid on external and native routes, including credential redaction and 2,000-byte truncation of the recorded answer: scenarios 3 and 4 in `acceptance.feature` and updated invalid-answer tests in `shape/question_test.go` (integration)
- Valid first answer on external and native routes makes one call and records no invalid event: scenarios 5 and 6 in `acceptance.feature` and existing tests in `shape/question_test.go` (regression)
- `parseQuestionCheck` and `questionInvalid` payload validation remain unchanged: `TestParseQuestionCheck` in `shape/question_test.go` (existing)

## Feasibility
- none
