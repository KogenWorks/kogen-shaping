# Withdraw proposed replacements during Shape

Slug: shape-withdraws-a-proposed-replacement
Model: not applicable — a removal rule over the replacement rows one Shape run has accumulated, decided by the scenarios
Acceptance:
- .kogen/intents/shape-withdraws-a-proposed-replacement/acceptance.feature
- features/steps/shape-withdraws-a-proposed-replacement__steps.js
- features/steps/shape-withdraws-a-proposed-replacement__driver/observe_test.go.txt

During Shape, new content or a patch for a file of an earlier Intent keeps a replacement row in the current Intent's `protected-changes.json`, and today the author cannot take the row back. The full original content is refused, and `[]` or empty content is kept and then refused, after which every later change of an earlier file is refused too.

After this change the author withdraws one row by submitting that file's full original content, or all rows by submitting `[]` or empty content as `protected-changes.json`. No instruction or tool description given to a model changes, and no earlier Intent's file changes.

## Decisions
- Submitting the full original content of an earlier Intent's file that has a kept replacement row withdraws that file's row and leaves the other rows, so the author can withdraw any replacement proposed in an earlier round, one at a time or all of them (decision: D1, round 1) (constraint: Full original content for a file with no kept row is refused with today's text) (constraint: A patch that changes nothing is refused as today) (constraint: An earlier file omitted from a call keeps its latest proposal) (evidence: shape/shape.go; shape/history_replace_test.go) (source: request)
- Submitting [] or empty content as protected-changes.json withdraws every row kept so far; it is never retained as a proposal, and new content for earlier files in the same call is proposed as new rows (decision: D2, round 1) (constraint: Replacements that remain proposed are checked as today) (evidence: shape/shape.go; shape/history.go) (source: request)
- When no row remains, the retained proposal, including its kept copy, has no protected-changes.json, and the published Intent has none, so the copy an earlier round wrote into the checkout is removed too (decision: D3, round 1) (evidence: shape/shape.go) (source: request)
- A withdrawal applies wherever submitted files join the proposals: submit from a native or external shaper, propose_files, the pre-check of an incomplete submission and the check_package view; a call that retains nothing withdraws nothing (decision: D4, round 1) (constraint: No instruction or tool description given to a model changes) (constraint: Earlier Intents are history and the unit tests stay green) (evidence: shape/shape.go; shape/checkpackage.go; shape/checkorder.go) (source: request)

## Proof size
The driver `features/steps/shape-withdraws-a-proposed-replacement__driver/observe_test.go.txt` is compiled into package `shape` through a Go overlay because the scripted author is a test fixture internal to that package; the built command cannot run a scripted Shape without a live provider. It compiles once and runs one short scripted Shape per scenario.

## Source comparison
- Addressed, withdrawal by full original content, one row at a time: D1; acceptance scenarios 1 and 2.
- Addressed, withdrawal of every row by `[]` or empty content as `protected-changes.json`: D2; scenarios 3 and 4.
- Addressed, no `protected-changes.json` in the retained proposal or its kept copy when no row remains: D3; scenarios 1, 3, 4 and 5.
- Addressed, a later proposal after a withdrawal publishes exactly its own row, so the refusal of later changes is gone: D2; scenario 5, which also withdraws through `propose_files`.
- Addressed, unchanged behavior (refusal for a file with no kept row, refusal of a patch that changes nothing, omitted files keep their proposal, remaining replacements checked, no model instruction or tool description change, earlier Intents untouched): D1, D2, D4; existing tests and scenario 2.
- Preserved non-secret literals: `protected-changes.json`, `[]`, list-items, add-item.
- Omitted: none. Conflicting: none.

## Tests
- Full original content of a file with a kept row withdraws the row: add a regression test in shape/history_replace_test.go beside acceptance scenario 1 (regression)
- Withdrawing one of two rows keeps the other, and an omitted file keeps its proposal: acceptance scenario 2 (scenario)
- `[]` as protected-changes.json withdraws every row: acceptance scenario 3 (scenario)
- Empty content as protected-changes.json withdraws every row: acceptance scenario 4 (scenario)
- A withdrawal through propose_files removes the kept copy and a later proposal publishes only its own row: acceptance scenario 5 (scenario)
- Full original content for a file with no kept row is refused: TestShapeReturnsAReplacementThatChangesNothing in shape/history_replace_test.go (existing)
- A patch that changes nothing is refused: TestShapePatchRefusalRetainsOtherFilesAndAllowsCorrectedPatchRetry in shape/history_replace_test.go (existing)
- Model instructions and tool descriptions stay byte for byte: the policy golden tests in shape/policy_golden_test.go (existing)

## Feasibility
- none
