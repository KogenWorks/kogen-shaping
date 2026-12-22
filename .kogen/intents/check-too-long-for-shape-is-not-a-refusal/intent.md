# Treat pre-existing static timeouts as unknown

Slug: check-too-long-for-shape-is-not-a-refusal
Model: not applicable — comparing a twice-timed-out static check against a base run without the shaped files has no durable state machine
Acceptance:
- .kogen/intents/check-too-long-for-shape-is-not-a-refusal/acceptance.feature
- features/steps/check-too-long-for-shape-is-not-a-refusal__steps.js
- features/steps/check-too-long-for-shape-is-not-a-refusal__driver/harness_test.go.txt

In `shape/static.go`, `staticGateRunner.run` currently refuses a Shape submission whenever a configured static check times out twice (beside other checks, then alone), without checking whether the same check can finish within the 120 s limit on the unchanged repository. When a repository's configured check cannot finish within 120 s even without the shaped files, every Shape in that repository is refused.

1. When a static check has timed out twice in a Shape submission (beside other checks, then alone), Shape runs it once without the shaped files, under the same 120 s limit (`verify.StepTimeout`), before judging.
2. If that run without the shaped files also times out, the check's status is `preexisting`, the static outcome is `unknown` (as for a pre-existing failure), the submission is not refused by that check, and the progress line says the check cannot finish within the limit on the unchanged repository either.
3. If the run without the shaped files finishes (pass or fail) within the limit, the timeout is attributable and the refusal of `timed-out-static-check-refuses-shape` stays as it is (`Static check <name> timed out after <n> s, alone and beside other checks; the shaped files are not established by it. Nothing was published.`).
4. The base result is stored and reused through `staticBaseMemo` (`g.base`) just as existing base results are (keyed by check name, command and base tree). Session timeout memory (`shaping.staticTimeouts`) keeps a pre-existing timeout too: in later rounds of the same session while its command and lockfiles are unchanged, the check is not started (`wall_ms` 0), stays `preexisting`, and does not refuse.
5. The wall time of the run without the shaped files is not charged to the shaping budget, just like the timed-out runs (excluded via `StaticUncharged`, capped at `verify.StepTimeout`).

Unchanged: the 120 s limit (`verify.StepTimeout`), the static-checks record JSON format apart from the status of a pre-existing timed-out check, the refusal text for an attributable timeout, and every other gate.

Earlier scenarios whose fixtures time out in every run (including without the shaped files) now publish with `unknown` and are updated via protected replacements: scenarios 1 (`double-timeout`) and 5 (`skipped-round-2`) of `timed-out-static-check-refuses-shape`, and scenarios 1 (`not-repeated`), 3 (`keeps-failed`), 4 (`lock-change`) and 5 (`new-session`) of `shape-static-timeout-not-repeated-in-session`. Scenarios 2, 3 and 4 of `timed-out-static-check-refuses-shape` and scenario 2 of `shape-static-timeout-not-repeated-in-session` stay unchanged.

## Proof size
A small Go test overlay harness (`features/steps/check-too-long-for-shape-is-not-a-refusal__driver/harness_test.go.txt`) is required because no existing step or fixture can inject fake static checks that observe whether the shaped files are absent from the copy and drive the shaping clock without waiting 120 real seconds per run.

## Decisions
- Run a twice-timed-out static check once without the shaped files under the 120 s limit before judging; treat a base timeout as preexisting with static outcome unknown and no refusal, and keep refusal when the base run finishes within the limit (decision: D1, round 1) (constraint: A static check that times out twice in a submission (beside other checks, then alone) runs once without the shaped files under verify.StepTimeout (120 s) before judging) (constraint: When that base run also times out, the check is recorded as preexisting, the static outcome is unknown, the submission is not refused by that check, and the progress line reports that the check cannot finish within the limit on the unchanged repository either) (constraint: When that base run finishes (pass or fail) within the limit, the timeout is attributable and refuses with the existing timeout refusal text) (evidence: shape/static.go; shape/shape.go; .kogen/intents/timed-out-static-check-refuses-shape/intent.md) (source: request)
- Reuse base timeout results through staticBaseMemo, keep pre-existing timeouts in session timeout memory without refusing later rounds, and exclude the base run from charged shaping time while keeping the 120 s limit, record format and other gates unchanged (decision: D2, round 1) (constraint: Base timeout results are stored and reused in staticBaseMemo keyed by check name, command and base tree alongside existing base results) (constraint: Session timeout memory keeps pre-existing timeouts so later rounds in the same session do not start the check and do not refuse) (constraint: The wall time of the base run after a double timeout is excluded from charged shaping time via StaticUncharged like the timed-out runs, while verify.StepTimeout (120 s), the static-checks record format apart from status, the attributable timeout refusal text, and every other gate stay unchanged) (evidence: shape/static.go; shape/shape.go; shape/evidence.go; shape/static_test.go; shape/budget_static_timeout_test.go) (source: request)
- Update the earlier scenarios of timed-out-static-check-refuses-shape (scenarios 1 and 5) and shape-static-timeout-not-repeated-in-session (scenarios 1, 3, 4 and 5) whose fixtures time out in every run through protected replacements to assert preexisting/unknown publication (decision: D3, round 1) (constraint: Only scenarios whose fixtures time out in every run are updated to assert publication with unknown/preexisting; scenarios testing attributable refusal, repeat-pass, repeat-fail, or exit 127 stay unchanged and strict) (evidence: .kogen/intents/timed-out-static-check-refuses-shape/acceptance.feature; features/steps/timed-out-static-check-refuses-shape__driver/harness_test.go.txt; .kogen/intents/shape-static-timeout-not-repeated-in-session/acceptance.feature; features/steps/shape-static-timeout-not-repeated-in-session__driver/harness_test.go.txt) (source: request)

## Source comparison
- Need 1 (run twice-timed-out check once without shaped files under 120 s limit; base timeout -> status `preexisting`, outcome `unknown`, no refusal, progress line says check cannot finish within the limit on the unchanged repository either): addressed by D1 and scenario 1.
- Need 2 (base run finishes pass or fail within the limit -> attributable timeout, existing refusal of `timed-out-static-check-refuses-shape` stays): addressed by D1 and scenarios 2 and 3.
- Need 3 (base result reused by check, command and base tree; session timeout memory keeps pre-existing timeout so later rounds do not start it and do not refuse): addressed by D2 and scenarios 4 and 5.
- Need 4 (time of the run without the shaped files is not charged to the shaping budget, like the timed-out runs): addressed by D2 and scenarios 1, 2 and 3.
- Unchanged (120 s limit, record format apart from status, attributable refusal text, every other gate): preserved by D1 and D2.
- Earlier scenarios made false (`timed-out-static-check-refuses-shape` scenarios 1 and 5, and `shape-static-timeout-not-repeated-in-session` scenarios 1, 3, 4 and 5): addressed by D3 and protected replacements.
- Collection scaling: not applicable, configured static checks are a fixed list and no operation over an unbounded collection of records is added.

## Tests
- A check that times out twice with the shaped files and also without them publishes with status `preexisting`, static outcome `unknown`, progress reporting it cannot finish within the limit on the unchanged repository, and all three runs excluded from charged time: scenario 1 in `acceptance.feature` and updated `shape/static_timeout_memory_test.go` (scenario)
- A check that times out twice with the shaped files and passes or fails without them is refused with the existing timeout text and excludes all three runs from charged time: scenarios 2 and 3 in `acceptance.feature` and `shape/static_timeout_memory_test.go` (integration)
- A pre-existing timed-out check remembered in session timeout memory is not started in round 2 and does not refuse: scenario 4 in `acceptance.feature` and updated `shape/static_timeout_memory_test.go` (integration)
- A base timeout result is stored and reused across sessions for the same check, command and base tree: scenario 5 in `acceptance.feature` and `shape/static_test.go` (integration)
- Existing static check timeout and budget tests remain passing after updating fixtures whose checks time out in every run in `shape/static_timeout_memory_test.go` and `shape/budget_static_timeout_test.go`: `go test ./shape` (regression)

## Feasibility
- none
