# Report model refusals with static failures

Slug: report-model-refusals-with-static
Model: not applicable — holds already-computed model refusals on static failure without adding domain state
Acceptance:
- .kogen/intents/report-model-refusals-with-static/acceptance.feature
- features/steps/report-model-refusals-with-static__steps.js
- features/steps/report-model-refusals-with-static__driver/observe_test.go

In `shape/checkorder.go`, change `postSubmitChecks` so that when configured static checks refuse a submission, any refusals from the decision, literal and example checks that ran on that same package are still held after the static refusal instead of returning early.

The combined feedback carries the static refusal text followed by each refusing model check's own name and text (`Decision check:`, `Literal check:`, `Examples contradict the rules:`), separated by a blank line, in the fixed order static, decision, literal, example. All refusals of the submission are recorded as `submission_refused` events (`static_checks`, `decision_check`, `literal_check`, `example_check`) of one submission and count once against the retry budget, as combined refusals already do.

Unchanged: when static checks refuse, model publication callbacks are not invoked, so assumption marks, advisory notes, remembered refused statements and model-check ledger events stay unpublished. A static refusal with no model refusal gives the same static-only feedback it gives today. When the review scope or the step self-check refuses, no model check runs.

This change retires the scenario "Discard model answers when shaped files fail static checks" of Intent `shape-static-checks-overlap-model-checks` by replacing `.kogen/intents/shape-static-checks-overlap-model-checks/acceptance.feature` while keeping its first scenario unchanged. Update the existing shape-package tests in `shape/checkorder_test.go` (`TestStaticRefusalDiscardsTheModelChecks`) and `shape/static_overlap_test.go` (`TestStaticChecksOverlapModelChecks`) where they asserted static-only refusal when scripted model checks refused, keeping their checks that model publication effects stay unpublished.

## Proof size
`postSubmitChecks` is an unexported method on `*shaping` in package `shape` and cannot be invoked from outside the package without a Go overlay test (`features/steps/report-model-refusals-with-static__driver/observe_test.go`) that reuses the package's existing local scripted provider fixtures.

## Decisions
- When static checks refuse in postSubmitChecks, hold refusing decision, literal and example checks after the static refusal in fixed order static, decision, literal, example, separated by a blank line, while keeping model publication callbacks uninvoked. (decision: D1, round 1) (constraint: all refusals of the submission are recorded as one refusal set and count once against the retry budget) (constraint: assumption marks, advisory notes and model-check ledger events stay unpublished when static checks refuse) (constraint: a static refusal with no model refusal gives unchanged static-only feedback) (constraint: review scope and step self-check refusals still run no model checks) (evidence: shape/checkorder.go; shape/static.go; shape/shape.go; shape/decision.go; shape/literal.go; shape/examples.go) (source: request)
- Retire the scenario "Discard model answers when shaped files fail static checks" from Intent shape-static-checks-overlap-model-checks by replacing its acceptance.feature while keeping its overlap scenario unchanged. (decision: D2, round 1) (constraint: keep the first scenario Overlap the two independent waits verbatim) (evidence: .kogen/intents/shape-static-checks-overlap-model-checks/acceptance.feature) (source: request)
- Update existing shape-package tests in shape/checkorder_test.go and shape/static_overlap_test.go where they asserted that static refusal drops refusing model gates, keeping their checks that model publication effects stay unpublished. (decision: D3, round 1) (constraint: keep existing checks that decision_check and literal_check events, pendingMarks, notes and refusedStatements stay unpublished on static refusal) (evidence: shape/checkorder_test.go; shape/static_overlap_test.go) (source: request)

## Source comparison
- Addressed: Request Need and Acceptance map to `postSubmitChecks` in `shape/checkorder.go` holding refusing decision, literal and example checks after static refusal in fixed order (static, decision, literal, example) separated by a blank line, preserving `Literal check:` and `Decision check:` text, recording `submission_refused` events for `static_checks` and `literal_check` (and `decision_check` / `example_check` when refusing) with once-per-submission retry accounting, keeping assumption marks, advisory notes and ledger effects unpublished, keeping static-only feedback when no model check refuses, and keeping review-scope and step-self-check refusals free of model calls.
- Addressed: Request retirement of scenario "Discard model answers when shaped files fail static checks" of Intent `shape-static-checks-overlap-model-checks` is carried by submitting the complete replacement of `.kogen/intents/shape-static-checks-overlap-model-checks/acceptance.feature` at its path.
- Addressed as motivation, not runtime requirements: the Request's illustrative evidence (`docs/notes.md`, check name `test`, 21 recent shapes, 874 s) motivates the fix and is not a new threshold or literal requirement.
- Omitted: no requested behavior.

## Tests
- Static refusal reports refusing literal check after a blank line with one retry count: scenario Static failure with literal refusal reports both and counts once and updated shape-package tests (regression)
- Static refusal reports refusing decision check after a blank line without publishing model effects: scenario Static failure with decision refusal reports both and keeps model effects unpublished and updated shape-package tests (regression)
- Static refusal reports decision, literal and example refusals in fixed order: scenario Static failure with decision, literal and example refusals keeps fixed gate order (scenario)
- Static refusal with no model refusal keeps static-only feedback: scenario Static failure with no model refusal gives static-only feedback (existing)
- Step self-check and review-scope refusals run no model checks: scenario Step self-check refusal runs no model checks and existing checkorder tests (existing)

## Feasibility
- evidence: {"id":"static-model-refusal-observer","kind":"observer","inputs":[".kogen/intents/report-model-refusals-with-static/observer-good.json",".kogen/intents/report-model-refusals-with-static/observer-bad.json"],"observers":["features/steps/report-model-refusals-with-static__steps.js","features/steps/report-model-refusals-with-static__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/report-model-refusals-with-static__steps.js good .kogen/intents/report-model-refusals-with-static/observer-good.json","exit":0,"output":"observer accepted\n"},{"name":"bad","command":"node features/steps/report-model-refusals-with-static__steps.js bad .kogen/intents/report-model-refusals-with-static/observer-bad.json","exit":1,"output":"observer rejected\n"}]}
