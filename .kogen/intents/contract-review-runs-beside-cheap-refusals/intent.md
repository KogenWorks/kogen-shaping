# Run contract review beside cheap refusals

Slug: contract-review-runs-beside-cheap-refusals
Model: not applicable — decides when existing sequential review checks run alongside held cheap refusals without adding domain state
Acceptance:
- .kogen/intents/contract-review-runs-beside-cheap-refusals/acceptance.feature
- features/steps/contract-review-runs-beside-cheap-refusals__steps.js
- features/steps/contract-review-runs-beside-cheap-refusals__driver/observe_test.go

In `shape/shape.go`, extend the held-refusal branch of `checkSubmission` (`if len(cheap.held) > 0`) so that when every held refusal is from `static_checks`, `decision_check`, `literal_check` or `example_check` and `joinReadiness` returns a fresh certification with no refusal, `checkSubmission` runs `contractCheck` and then `wrongImplementationCheck` as in the clean path and appends any resulting refusal to `cheap.held`.

The combined feedback keeps the cheap refusals first in today's order with today's texts, followed by the contract review or reference-run text as `contractFeedback` words it. The submission counts once against the retry budget (`submission_refused` events of that round share the same `total`), and `sh.contractRefused` records the package only when a contract refusal is held. `wrongImplementationCheck` runs only when `contractCheck` found nothing, and a clean review result is cached in `sh.contractReviews` as today so a later round with an unchanged review input reuses it. Neither `contractCheck` nor `wrongImplementationCheck` starts when any held refusal comes from another gate (such as a held rule refusal, `step_selfcheck`, `replacement_load` or a prior `contract_review` refusal) or when `joinReadiness` refuses. Prior readiness state on `shaping` is restored before returning so no refused submission is acknowledged.

This change supersedes the prose in earlier Intent `shape-report-all-refusing-gates` stating that sequential model-backed checks stay after a ready package and no model call is added; its executable scenarios stay true because their drafts are also refused by readiness or the decision record. Existing Go tests `TestCheapGateAndReadinessRefusalsAreReportedTogether` and `TestDecisionRecordRefusalIsReportedWithTheLaterGates` in `shape/batch_refusal_test.go` stay true; check `TestDecisionAndLiteralRefusalsAreBothReported` in `shape/checkorder_test.go` and update it only if it fails.

## Proof size
`checkSubmission` and the local scripted provider fixtures (`newShpFx`, `shpFiles`, `orderLiteralRefusal`, `ccReview`, `ccConfirm`) are unexported in package `shape` and cannot be exercised from outside the package without a Go overlay test (`features/steps/contract-review-runs-beside-cheap-refusals__driver/observe_test.go`).

## Decisions
- In checkSubmission's held-refusal path, when every held refusal is from static_checks, decision_check, literal_check or example_check and joinReadiness returns a fresh certification with no refusal, run contractCheck and then wrongImplementationCheck as in the clean path and append any refusal to the held refusals. (decision: D1, round 1) (constraint: Combined feedback puts the cheap refusals first in today's order with today's texts, followed by the contract review or reference-run text as contractFeedback words it.) (constraint: The submission counts once against the retry budget and sh.contractRefused records the package only when a contract refusal is held.) (constraint: wrongImplementationCheck runs only when contractCheck found nothing, as today.) (constraint: A clean review result is cached in sh.contractReviews as today so a later round with an unchanged review input reuses it.) (evidence: shape/shape.go; shape/checkorder.go; shape/contract.go; shape/controls.go; shape/readiness_overlap.go; shape/retrybudget.go) (source: request)
- Do not start contractCheck or wrongImplementationCheck in the held-refusal path when any held refusal comes from another gate or when joinReadiness refuses. (decision: D2, round 1) (constraint: Held rule refusals, step_selfcheck, replacement_load, prior contract_review refusals and readiness refusals keep contract review and wrong-implementation checks off.) (constraint: Restoring prior readiness fields after the held-refusal check leaves no refused submission acknowledged.) (evidence: shape/shape.go; shape/checkorder.go; shape/batch_refusal_test.go; shape/checkorder_test.go) (source: request)

## Source comparison
- Addressed: Request Need items 1 through 5 and all six Acceptance bullets map to D1, D2 and the four scenarios of `acceptance.feature` covering literal plus contract refusal ordering and retry-budget accounting, `contract_review` event recording and `sh.contractRefused` reuse, static refusal with failing `correct` implementation producing `Wrong-implementation check: ` and clean-review caching, and no `contract_review` event when readiness refuses or a held rule refusal is present.
- Addressed: Earlier Intent `shape-report-all-refusing-gates` is noted by slug; its scenarios remain true without modification, and `shape/batch_refusal_test.go` and `shape/checkorder_test.go` are preserved as requested.
- Motivation only, not thresholds: the Request's illustrative round timings are background motivation rather than runtime requirements.
- Omitted: no requested behavior.

## Tests
- Literal refusal with clean readiness runs contract review, appends its refusal after the literal text, records one contract_review event, counts once against the retry budget, skips wrongImplementationCheck and records sh.contractRefused: add a Go test in package shape and acceptance scenario (regression)
- Static refusal with clean readiness and clean review runs wrongImplementationCheck, reports Wrong-implementation check: after Static checks:, and caches the clean review for an unchanged review input: add a Go test in package shape and acceptance scenario (regression)
- Literal refusal with readiness refusal or a held rule refusal starts no contract review or wrong-implementation check: add Go tests in package shape and acceptance scenarios (regression)
- Existing held-refusal and check-order behavior stays intact: run go test ./shape including shape/batch_refusal_test.go and shape/checkorder_test.go (existing)

## Feasibility
- evidence: {"id":"cheap-refusal-contract-observer","kind":"observer","inputs":[".kogen/intents/contract-review-runs-beside-cheap-refusals/observer-good.json",".kogen/intents/contract-review-runs-beside-cheap-refusals/observer-bad.json"],"observers":["features/steps/contract-review-runs-beside-cheap-refusals__steps.js","features/steps/contract-review-runs-beside-cheap-refusals__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/contract-review-runs-beside-cheap-refusals__steps.js good .kogen/intents/contract-review-runs-beside-cheap-refusals/observer-good.json","exit":0,"output":"observer accepted\n"},{"name":"bad","command":"node features/steps/contract-review-runs-beside-cheap-refusals__steps.js bad .kogen/intents/contract-review-runs-beside-cheap-refusals/observer-bad.json","exit":1,"output":"observer rejected\n"}]}
