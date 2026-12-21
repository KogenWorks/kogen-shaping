# Skip readiness repeat on refused submissions

Slug: skip-readiness-repeat-when-refused
Model: not applicable — the change adds one condition to the existing single-submission readiness join, with no state that outlives a submission
Acceptance:
- .kogen/intents/skip-readiness-repeat-when-refused/acceptance.feature
- features/steps/skip-readiness-repeat-when-refused__steps.js

When another gate has already refused a submission, `checkSubmission` in `shape/shape.go` joins the overlapped readiness observation so a readiness refusal can be reported with the held refusals. If that overlapped readiness observation hit its acceptance timeout, `repeatReadiness` in `shape/readiness_overlap.go` currently observes readiness again alone, even though the feedback is already decided.

With this change, when at least one other gate has refused the submission, an overlapped readiness observation that timed out while other checks ran is neither repeated nor reported. Readiness is observed once for that submission, the feedback is the held refusals alone (as it is today when the repeat passes), no `readiness_repeated` event is recorded, and no progress line `kogen: readiness timed out while other checks ran; repeating it alone` is written.

Unchanged: an overlapped acceptance timeout with no other refusal is repeated alone once; two timeouts are refused with the existing added last line; a timeout with nothing overlapping is refused at once. A readiness refusal that is not an acceptance timeout is still reported with the held refusals. Retry accounting is unchanged. No earlier scenario of Intent `shape-readiness-timeout-retried-after-overlap` or Intent `shape-report-all-refusing-gates` becomes false.

## Decisions
- When checkSubmission in shape/shape.go has at least one held refusal from another gate, an overlapped readiness observation that hit the acceptance timeout is neither repeated nor reported; the feedback is the held refusals alone, with no readiness_repeated event and no "kogen: readiness timed out while other checks ran; repeating it alone" progress line. (decision: D1, round 1) (constraint: Readiness is observed once for that submission.) (constraint: Retry accounting records only the held refusals, unchanged from when a repeat passes.) (evidence: shape/shape.go; shape/readiness_overlap.go) (source: request)
- Keep the existing four-argument signature of joinReadiness and suppress the repeat from checkSubmission rather than inside cheapGates, so earlier Intents shape-readiness-timeout-retried-after-overlap and shape-report-all-refusing-gates keep passing unchanged. (decision: D2, round 1) (constraint: An overlapped timeout with no other refusal is still repeated alone once; two timeouts still add the existing last line; a non-overlapped timeout is still refused at once.) (constraint: A readiness refusal that is not an acceptance timeout is still reported together with the held refusals.) (evidence: shape/shape.go; shape/readiness_overlap.go; shape/readiness_timeout_repeat_test.go; shape/batch_refusal_test.go) (source: request)
- Acceptance drives checkSubmission in package shape through a Go overlay test using the existing readinessObserver seam on shaping, covering both a refusing static check and a refusing literal check with a passing static check. (decision: D3, round 1) (evidence: shape/shape.go; shape/readiness_overlap.go; shape/static_overlap_test.go) (source: request)

## Source comparison
- When another gate has refused the submission, an overlapped readiness timeout is not repeated and not reported, and feedback is the held refusals alone: addressed by D1 and both scenarios in acceptance.feature.
- No `readiness_repeated` event and no progress line `kogen: readiness timed out while other checks ran; repeating it alone`, with readiness called 1 time under a refusing static check and 1 time under a refusing literal check with a passing static check: addressed by D1, D3 and both scenarios in acceptance.feature.
- Unchanged behaviors (overlapped timeout with no other refusal repeated once, two timeouts refused with added last line, non-overlapped timeout refused at once, non-timeout readiness refusal still reported with held refusals, retry accounting unchanged, earlier Intents `shape-readiness-timeout-retried-after-overlap` and `shape-report-all-refusing-gates` unaffected): addressed by D1, D2 and existing tests.
- Context only (not a threshold): the request's 21-shape log counts and durations (80, 120, 124, 127, 128 and 130 s).
- Omitted: no new setting, flag or environment variable; no change to Refine or to any gate's refusal text.

## Tests
- Overlapped acceptance timeout under a refusing static check or a refusing literal check is neither repeated nor reported, with no repeat event or progress line: add a regression test in package shape exercising checkSubmission with readinessObserver (regression)
- Overlapped acceptance timeout with no other refusal is repeated once, two timeouts add the existing last line, and a non-overlapped timeout is refused at once: existing TestJoinReadinessRepeatsOverlappedTimeoutOnce in shape/readiness_timeout_repeat_test.go (existing)
- Non-timeout readiness refusal alongside other refusing gates is still reported together with them: existing TestCheapGateAndReadinessRefusalsAreReportedTogether in shape/batch_refusal_test.go (existing)

## Proof size
- No CLI flag or existing step can script an in-process readiness acceptance timeout overlapping a static or literal check without waiting 120 seconds, so the step file compiles a minimal Go overlay test in package shape using the existing `readinessObserver` seam.

## Feasibility
- none
