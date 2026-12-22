# Check a request for contradictions on its own

Slug: request-contradictions-checked-alone
Model: not applicable — one read-only call that returns a result and keeps no state between calls
Acceptance:
- .kogen/intents/request-contradictions-checked-alone/acceptance.feature
- features/steps/request-contradictions-checked-alone__steps.js
- features/steps/request-contradictions-checked-alone__driver/observe_test.go.txt

Kogen finds a request that contradicts itself only at the end of a Shape round. The question is the field `request_contradictions` of the decision check, asked in `shape/decision.go` and filtered in `shape/request_contradictions.go`, and that check needs the shaper's finished `intent.md`. The model-free check at the start, `checkRequest` in `shape/request_check.go`, does not look for contradictions. A writer therefore spends a whole Shape to read `intent/not_ready: the request contradicts itself`.

kogen-shaping gets one exported function that checks a request text on its own, for a caller such as a command line. It takes the project folder and the request text, runs the model-free check, and then asks the project's shape role for contradictions within the request. The model needs the code for this: "Tools without actions stay as they are" and "No tool has `oneOf`" exclude each other only when a tool without actions has `oneOf` today.

The result is advice before submitting. `kogen intent shape` keeps its behavior, and this change adds no command.

## Proof size
A Go test-overlay driver is needed because no existing step or fixture can call a new exported function with a scripted model. It reuses the fixture project, scripted provider and scripted executor of the `shape` tests, compiles once and makes one call per scenario.

The Go names in D1 are the Shaper's choice for the new code and no scenario asserts them. The step finds the exported function by its parameters and its input, which has `Project` and `Request` and no `Slug`. The driver reads the result by kind: a list of strings, and a list of structs whose texts and line numbers stand in the order D1 gives. While the package has no such function, the driver calls a do-nothing form, so every scenario fails on behavior.

## Decisions
- The exported function is `shape.CheckRequestText`, called with a context, the `*sys.Session` and a `RequestTextInput`, and it returns a `RequestTextResult` and an error (decision: D1, round 1) (constraint: `RequestTextInput` has the fields `Project`, `Request`, `Client` and `External`, with the meaning they have in `ShapeInput`, and no Intent name, draft or earlier Shape) (constraint: `RequestTextResult` has `Findings`, a list of strings, and `Contradictions`, a list of `RequestContradiction` with `First`, `Second`, `FirstLine`, `SecondLine` and `Why`) (evidence: shape/shape.go; shape/common.go) (assumption: the request leaves the Go names open, so the user must confirm these) (source: request)
- The existing model-free request check runs first, and when it refuses the request its findings are the result and no model is asked (decision: D2, round 1) (constraint: The lines in `Findings` are the ones `checkRequest` refuses with, returned without an error) (evidence: shape/request_check.go) (source: request)
- The model receives the request text exactly as the caller gave it, also when `checkRequest` would repair it for Shape, because the line numbers refer to that text (decision: D3, round 1) (evidence: shape/request_check.go) (assumption: the user must confirm that the repair for protected files is left to Shape) (source: request)
- The project's shape role is asked in one conversation in which it can read the project's files and cannot change them (decision: D4, round 1) (constraint: A native role gets only `read_file`, `list_files` and `search_text` beside its answer tool) (constraint: A `claude-code` role runs through the existing read-only external session, whose changes to the checkout are refused) (evidence: shape/contract.go; shape/external.go) (source: request)
- The instructions tell the model to compare lines that keep something unchanged with results that other lines demand, and to check in the code where that decides the matter (decision: D5, round 1) (evidence: shape/decision.go) (source: request)
- Each finding has the two request lines word for word, their line numbers from 1 and the reason, and an entry whose two quotes are not complete lines of the request is dropped by the filter Shape uses today (decision: D6, round 1) (constraint: The answer has the field `request_contradictions` in the form the decision check asks for) (constraint: Shape and the new function share one filter) (evidence: shape/request_contradictions.go; shape/decision.go) (assumption: a line that occurs more than once gets the number of its first occurrence) (source: request)
- When the model fails or gives no valid answer, the function returns that error and never an empty list (decision: D7, round 1) (constraint: An answer without a valid `request_contradictions` list goes back to the model in the same conversation, and the same invalid answer again ends the call with the error) (evidence: shape/goal.go) (source: request)
- The function changes no tracked file, creates nothing under `.kogen/intents`, and keeps the evidence of each call in a folder of its own under `.kogen/local` (decision: D8, round 1) (constraint: Nothing under `.kogen/local/shaping` is written, so the state of any shaping stays as it was) (evidence: shape/evidence.go; shape/shape.go) (source: request)
- `kogen intent shape` is unchanged and does not call the new function, so its result is advice for the writer and no new reason for Shape to refuse (decision: D9, round 1) (constraint: The decision check, its `request_contradictions` field, its refusal and the number of model calls stay as they are) (evidence: shape/decision.go; shape/request_contradictions_test.go) (source: request)

## Source comparison
- Need 1 (project folder and request text only): D1 and every scenario.
- Need 2 (model-free check first): D2 and the scenario on the refused request.
- Need 3 (shape role, one conversation, read-only, told what to compare): D4, D5 and the scenarios on what the model gets and what it can do.
- Need 4 (lines, numbers, reason, filter): D6 and the scenarios on the reported pair and the dropped pair.
- Need 5 (no answer is an error): D7 and the two error scenarios.
- Need 6 (nothing changed, evidence under `.kogen/local`): D8 and the scenario on the project, which compares `git status`, `.kogen/intents` and a saved shaping.
- Unchanged behavior of `kogen intent shape`: D9 and the existing tests.
- Omitted: nothing. The trial figures are background and set no requirement.

## Tests
- A reported pair is returned with both lines, their numbers and the reason: a new test in shape/request_contradictions_test.go (integration)
- A pair with a line that is not in the request is dropped: a new test in shape/request_contradictions_test.go (unit)
- No contradiction is an empty list after one model call, and a failed call or an invalid answer is an error: new cases in shape/request_contradictions_test.go (integration)
- A request the model-free check refuses reaches no model: a new test in shape/request_contradictions_test.go (integration)
- The project, its Intents and a saved shaping stay as they were: scenario 7 in acceptance.feature (scenario)
- The model gets the whole request and no Intent text, and can read but not change files: scenarios 8 and 9 in acceptance.feature (scenario)
- Shape's own contradiction filter and refusal are unchanged: TestRequestContradictionsRequireVerbatimLines and TestShapeIgnoresUngroundedRequestContradiction in shape/request_contradictions_test.go (existing)

## Feasibility
- none
