# Stop restoring refused decision lines

Slug: refused-decision-line-is-not-restored
Model: not applicable — a recorded decision gains one way to stop standing; the scenarios walk each transition
Acceptance:
- .kogen/intents/refused-decision-line-is-not-restored/acceptance.feature
- features/steps/refused-decision-line-is-not-restored__steps.js
- features/steps/refused-decision-line-is-not-restored__driver/observe_test.go.txt

Shape can refuse a draft for a line that Shape itself puts back. `decisionRecordGate` in `shape/ledger.go` records a submission's sourced decisions before the other checks run. `protectedHistoryProblems` in `shape/history.go` then refuses the draft because a decision or a constraint names a file of an earlier Intent. The shaper corrects the decision, but the old one still stands, and `repairCarriedDecisionDraft` in `shape/decisions.go` writes its exact line, path included, into the next draft. The shaping ends after three submissions with `shape/invalid_output`.

After this change the refusal itself ends the standing of the recorded decisions that name the refused path, so a corrected draft publishes. The wording of the refusals, the three-attempt limit, the rule for revising a decision and the rule that every other standing decision stays in the Intent do not change.

## Decisions
- When the protected-file check refuses a draft for a path, a recorded decision whose Decisions line names that path outside its evidence no longer stands: it is not written back into a later draft, and a later draft without it is not refused for missing it (decision: D1, round 1) (constraint: Every other standing decision stays in the Intent and is carried as today, also one that cites the path only as evidence) (constraint: It holds for the rest of the shaping, also after a question and its answer) (constraint: Only a refused submission withdraws a decision; check_package only reports) (constraint: A decision that was not withdrawn is stored in decisions.json exactly as today) (evidence: shape/history.go; shape/ledger.go; shape/decisions.go; shape/checkorder.go; shape/checkpackage.go; shape/question_checkpoint.go; .kogen/intents/k-shape-sourced-decision-continuity/acceptance.feature) (source: request)
- The shaper needs no extra field for this: a corrected draft is enough (decision: D2, round 1) (constraint: A corrected line that still carries the withdrawn decision's identity keeps its text, loses the identity and is not refused for it) (constraint: The recorded line of the withdrawn decision also leaves the draft Shape retains, so a correction that does not send intent.md again is not refused for a line Kogen wrote) (evidence: shape/decisions.go; shape/ledger.go; shape/shape.go) (source: request)
- The rule for revising a decision is unchanged: a correction that names the withdrawn decision in revises, says why and cites evidence this round read or ran is recorded as its revision (decision: D3, round 1) (constraint: A note about a revision that is not recorded does not claim that a withdrawn decision stands) (evidence: shape/ledger.go) (source: request)
- A draft in which the shaper itself still names the path undeclared is refused again as today (decision: D4, round 1) (constraint: Shape never drops a line from a newly submitted draft because it names the path) (constraint: The wording of the refusals and the three-attempt limit are unchanged) (evidence: shape/history.go; shape/checkorder.go) (source: request)

## Proof size
A Go test-overlay driver is required because no existing step or fixture can run a scripted Shape session with several submissions, and the scripted provider lives in the shape package's own tests. It is compiled once; each scenario runs one session described by its table.

## Source comparison
- Need 1 and 3 (the refused decision no longer stands, others do): D1, scenarios 1, 2, 3 and 6.
- Need 2 (a corrected draft is enough): D2, scenarios 1, 4 and 5.
- Need 4 (the shaper's own undeclared path is refused again): D4, scenario 8.
- Unchanged revision rule: D3, scenario 7.
- The three requested acceptance cases, with `Preserve features/steps/old.js` and `Preserve the old Intent`, are scenarios 1 and 2.
- Observed final draft, whose second line is the one Kogen restored: the shaper's corrected line `- Add two prompts. (constraint: Preserve the assertions of the old Intent) (source: request)`, the restored line `- Add two prompts. (decision: D4, round 1) (constraint: Preserve the assertions of features/steps/old.js) (source: request)` and the line recorded at submission 2 `- Add two prompts. (decision: D5, round 1) (constraint: Preserve the assertions of the old Intent) (source: request)`. Every submission was refused with `features/steps/old.js belongs to an earlier Intent and is named without a declaration`.
- Intents `k-shape-sourced-decision-continuity` and `sh-revision-drops-carried-decisions` say nothing about a line refused by the protected-file check; both stay true and no file of theirs changes.

## Tests
- A corrected decision publishes without the refused line and keeps the other recorded decision: a scripted Shape regression test beside the carried-decision tests in shape/carried_repair_test.go, which fails on the unfixed code (regression)
- A path in the decision text withdraws the decision and a path cited only as evidence does not: table-driven cases in shape/decision_record_test.go (unit)
- A line that claims a withdrawn identity keeps its text, and the withdrawn line leaves the retained draft: scenarios 4 and 5 in acceptance.feature (scenario)
- The withdrawal survives a question and its answer: scenario 6 in acceptance.feature (scenario)
- A stated revision of the withdrawn decision is recorded, and the note of an unrecorded one does not say it stands: a case in shape/decision_record_test.go (unit)
- A draft that still names the path is refused each time: scenario 8 in acceptance.feature (scenario)
- Which lines the protected-file check refuses and its wording: TestProtectedHistoryProblems in shape/history_test.go (existing)

## Feasibility
- none
