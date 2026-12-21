# Name no-change option in protected-file refusal

Slug: undeclared-file-refusal-names-no-change
Model: not applicable — stateless refusal message text for undeclared earlier Intent files
Acceptance:
- .kogen/intents/undeclared-file-refusal-names-no-change/acceptance.feature
- features/steps/undeclared-file-refusal-names-no-change__steps.js

In `shape/history.go`, `protectedHistoryProblems` builds the refusal message for a protected earlier Intent file named without a declaration, starting with the path and `"belongs to an earlier Intent and is named without a declaration"`.

After this change:
1. That refusal message also tells the shaper what to do when the file needs no change: leave its path out of the Intent text, also out of sentences that say it stays as it is.
2. Nothing else about the rule changes: the same lines trigger the refusal, an Intent text that does not name the file is not refused for it, one that names it without a declaration still is, and the three existing ways out stay in the message.

## Decisions
- Extend the undeclared earlier-file refusal in shape/history.go with a clause telling the shaper that when the file needs no change, leave its path out of the Intent text, also out of sentences that say it stays as it is (decision: D1, round 1) (constraint: Keep the refusal prefix starting with the path and "belongs to an earlier Intent and is named without a declaration" and keep all three existing ways out) (constraint: Keep the same trigger rules: an Intent text that does not name the file is not refused for it, and one that names it without a declaration still is) (evidence: shape/history.go; shape/history_test.go; shape/history_replace_test.go) (source: request)

## Proof size
Acceptance uses a small Go test harness compiled into package `shape` via `go test -overlay` because `protectedHistoryProblems` and scripted-provider Shape runs are internal to package `shape` and cannot be observed through the standalone CLI without live provider calls.

## Source comparison
- Addressed: adding the no-change clause ("leave its path out of the Intent text, also out of sentences that say it stays as it is") to the undeclared earlier-file refusal in `shape/history.go` (D1; Need 1; Acceptance bullet 1).
- Addressed: preserving the same trigger rules and the three existing ways out in the refusal message (D1; Need 2; Acceptance bullet 2).
- Addressed: deciding each acceptance criterion by a Go test in `shape/` beside the existing tests of that refusal (Acceptance; `shape/history_test.go`).
- Preserved non-secret literals: `shape/history.go`, `belongs to an earlier Intent and is named without a declaration`, `features/steps/alpha__driver.js`, `alpha__driver.js stays as it is`.
- Omitted: none.

## Tests
- Undeclared earlier-file refusal includes the no-change clause alongside the three existing ways out: scenario 1 of acceptance.feature and table-driven case in shape/history_test.go (unit)
- Intent text naming an earlier file without a declaration is refused while text omitting the path is not refused: scenario 2 of acceptance.feature and table-driven cases in shape/history_test.go (regression)
- End-to-end Shape refusal for an undeclared earlier file returns the updated refusal text to the shaper: scenario 1 of acceptance.feature and shape/history_replace_test.go (integration)

## Feasibility
- none
