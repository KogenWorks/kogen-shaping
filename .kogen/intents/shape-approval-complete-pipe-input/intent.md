# Read complete pipe input in step ownership scan

Slug: shape-approval-complete-pipe-input
Model: not applicable — the change reads one input stream completely and keeps the same stateless matching.
Acceptance:
- .kogen/intents/shape-approval-complete-pipe-input/acceptance.feature
- features/steps/shape-approval-complete-pipe-input__steps.js
- features/steps/shape-approval-complete-pipe-input__driver/run.js
- features/steps/shape-approval-complete-pipe-input__driver/probe_test.go
- features/steps/shape-approval-complete-pipe-input__driver/relay.js

When approval or Shape passes a batch of step pairs larger than the pipe buffer to the step ownership loader, including input delivered in separate writes, the loader reads the complete UTF-8 input through EOF before matching. Each loadable pair has the same ordered matches as when the entire input is already available. With two conflicting pairs in a large batch, the existing `step_ownership_collision` diagnostic identifies the first pair in Intent order, and a clean batch still passes. Step files that throw or exit keep their current behavior: an exiting module affects its own pair only and a later collision remains visible. A normal batch keeps the single loader and the existing per-pair isolation. The change adds no option, fallback, comment or limit, and nothing beyond these outcomes.

## Decisions
- The loader reads the complete UTF-8 input through EOF before matching, and each loadable pair has the same ordered matches as when the entire input is already available, including input delivered in separate writes. (decision: D1, round 1) (evidence: shape/stepownership.go) (assumption: A scratch run on the unchanged tree reproduced EAGAIN on the stdin read for a large batch with delayed writes; the platform pipe buffer size is not otherwise asserted.) (source: request)
- With two conflicting pairs in a large batch the existing step_ownership_collision diagnostic identifies the first pair in Intent order; a clean batch still passes. (decision: D2, round 1) (evidence: shape/stepownership.go; shape/stepownership_test.go) (source: request)
- Keep the current behavior for step files that throw or exit: an exiting module affects its own pair only, a later collision remains visible, a normal batch keeps the single loader and the existing per-pair isolation. (decision: D3, round 1) (evidence: shape/stepownership.go; shape/stepownership_test.go) (source: request)
- Add a regression test with real pipe input and an early conflicting pair next to the existing step ownership tests, keep the existing step ownership checks, and keep the configured checks including go test ./... passing. (decision: D4, round 1) (evidence: shape/stepownership_test.go; .kogen/project.yaml) (source: request)
- Add no comments, fallbacks, options or limits: the full input is read through EOF with no size cap. (decision: D5, round 1) (constraint: no comments, no fallbacks, no options, nothing beyond the requested outcomes) (evidence: shape/stepownership.go) (assumption: The request's Not wanted line and the no hard limits decision settle this; no repository file states it.) (source: request)

## Source comparison
- Addressed — Request Wanted 1: the scenario `Same matches for separate writes` runs a 60-pair batch over 65536 bytes through the loader's real process, once with the whole input available and once with the input delivered in separate writes that split multi-byte characters, and requires identical ordered matches for every pair.
- Addressed — Request Wanted 2: `First collision in Intent order` plants two collisions (Intents `p03` and `p40`) in a large batch and requires the `step_ownership_collision` diagnostic for the first, `p03`; `Clean large batch` requires a pass with one loader. The Tests section requires the in-repository regression test with real pipe input and an early conflicting pair.
- Addressed — Request Wanted 3: `Isolation of throwing and exiting modules` puts a throwing and an exiting module before the collisions in a large batch and requires the collision with `p03` to stay visible.
- Addressed — Request Wanted 4: `Existing checks` runs the existing step ownership tests by name; the configured go test ./... runs in native verification.
- Addressed — Problem statement: the failing `EAGAIN` read at the loader's stdin read and the lost pairs are reproduced by the same large batch; no other behavior or literal is omitted.

## Tests
- Complete input through EOF with the same ordered matches: add a regression test in shape/stepownership_test.go that feeds a batch larger than the pipe buffer through a real pipe in separate writes and compares the matches with the whole-input result (regression)
- First conflicting pair in Intent order and clean batch: in the same regression test, plant an early and a later conflicting pair in a large batch and require the diagnostic of the first, and require a clean large batch to pass (regression)
- Throwing and exiting modules: keep the existing step ownership tests, including `TestBindingCollisionProcessExitLosesOnlyItsPair` and `TestBindingCollisionLoadFailuresAndMissingResultsDoNotRefuse` (existing)

## Feasibility
- Observed on this checkout: the loader's stdin read of a 1500-job input delivered half, then the rest after a pause, raised `EAGAIN: resource temporarily unavailable, read`, and an unchanged-tree run of the large batch through a relay lost every pair's result and the collision.
- evidence: {"id":"pipe-observer","kind":"observer","inputs":[".kogen/intents/shape-approval-complete-pipe-input/controls.json","features/steps/shape-approval-complete-pipe-input__driver/probe_test.go","features/steps/shape-approval-complete-pipe-input__driver/run.js","features/steps/shape-approval-complete-pipe-input__driver/relay.js"],"observers":["features/steps/shape-approval-complete-pipe-input__driver/probe_test.go","features/steps/shape-approval-complete-pipe-input__driver/run.js","features/steps/shape-approval-complete-pipe-input__driver/relay.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/shape-approval-complete-pipe-input__driver/run.js good","exit":0,"output":"observer accepted complete pipe input, first collision, clean batch and isolation\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/shape-approval-complete-pipe-input__driver/run.js bad","exit":1,"output":"observer rejected truncated reads, split characters, extra loaders, lost isolation and wrong order\n"}]}
