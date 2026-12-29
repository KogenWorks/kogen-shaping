# Share shape fixtures and stabilize clock test

Slug: shape-parallel-tests-and-hang-guard
Model: not applicable — sharing test fixtures and stabilizing a test fake clock add no product state
Acceptance:
- .kogen/intents/shape-parallel-tests-and-hang-guard/acceptance.feature
- features/steps/shape-parallel-tests-and-hang-guard__steps.js
- features/steps/shape-parallel-tests-and-hang-guard__driver/main.go

In `kogen-shaping`, `go test -count=1 ./...` and `go test -json -count=1 ./...` hit Go's 10-minute timeout because `newShpFxRun` in `shape/helper_test.go` repeatedly runs `git init -q`, `git add -A`, and `git commit -qm "fixture project"` and writes a fresh `accept.sh` executed via `sh` for every test (including slow `shape` tests such as `TestStaticTimeoutRetriedAcrossRoundsAndSessions` and `TestRefineKeepsBothControlsJudgedAsBefore`), while `t.Parallel()` alone still took 288s on 4-core EU2.

Replace unconditional per-fixture `git init`, `git add`, `git commit`, and `accept.sh` writes in `newShpFxRun` with a pre-initialized template git repository created once via `sync.Once` or `TestMain` and copied per fixture. Custom `run` commands other than `sh accept.sh` may still update `.kogen/project.yaml` and commit.

Make `TestControlsTimeCapHungRunEndedAndNamed` in `shape/controls_time_cap_test.go` independent of goroutine scheduling order under parallel execution and CPU contention (instead of reporting `after 1 of 5 runs completed` instead of `after 3 of 5 runs completed` when `controlsCheck` runs wrong implementations concurrently and `controlsFakeClock` counts global lines in `Aux/trace`). Preserve every existing test and assertion, drop or skip no test, weaken no assertion, and keep `.kogen/project.yaml` unchanged. The full `go test -count=1 ./shape` run targets under 360 seconds on a 2-to-4-core host, and `go test -count=5 -run TestControlsTimeCapHungRunEndedAndNamed ./shape` must pass reliably.

## Decisions
- Reuse a pre-initialized template git repository created once via sync.Once or TestMain and copied in newShpFxRun instead of running git init, git add, git commit, and writing accept.sh on every fixture call (decision: D1, round 1) (constraint: Do not edit .kogen/project.yaml) (constraint: Preserve every existing test and assertion without skipping or dropping tests) (evidence: shape/helper_test.go; shape/main_test.go; .kogen/project.yaml) (source: request)
- Decouple TestControlsTimeCapHungRunEndedAndNamed from global Aux/trace line-count ordering in controlsFakeClock and isolate process-global GOMAXPROCS mutations from concurrent tests (decision: D2, round 1) (constraint: TestControlsTimeCapHungRunEndedAndNamed must pass reliably under parallel execution without weakening assertions) (evidence: shape/controls_time_cap_test.go; shape/controls_test.go; shape/controls_starved_test.go; shape/controls.go) (assumption: An isolated 5-run check on this 2-core host passed in 6.551s because controlsReal sets runtime.GOMAXPROCS(1) when no other test races on GOMAXPROCS; full parallel go test -count=1 ./shape timing under 360s on a 2-to-4-core host is verified outside the 120s per-step acceptance limit.) (source: request)
- Keep full-suite go test -count=1 ./... and full go test -count=1 ./shape timing checks in Tests and the configured go-test check rather than inside a 120s-limited acceptance step (decision: D3, round 1) (evidence: .kogen/project.yaml) (source: request)
- The 360-second wall-clock limit for go test -count=1 ./shape on a 2-to-4-core host needs human evaluation because acceptance steps have a 120-second per-step limit and the configured go-test check neither passes -count=1 nor enforces a 360-second timeout (decision: D4, round 1) (evidence: .kogen/project.yaml) (source: request)

## Proof size
`features/steps/shape-parallel-tests-and-hang-guard__driver/main.go` parses `shape/helper_test.go` and `shape/controls_time_cap_test.go` using Go's `go/parser` and `go/ast` packages and hashes `.kogen/project.yaml` because no existing step parses Go ASTs or verifies the unchanged configuration file digest.

## Source comparison
- Need 1 (shared template git repository and avoiding per-test `accept.sh` writes in `newShpFxRun`): covered by `acceptance.feature` scenario 1 and `shape/helper_test.go`.
- Need 2 (order-independent `TestControlsTimeCapHungRunEndedAndNamed` without global `Aux/trace` start-order counting in `controlsFakeClock`): covered by `acceptance.feature` scenario 2 and `shape/controls_time_cap_test.go`.
- Need 3 (`go test -count=1 ./shape` under 360 seconds on a 2-to-4-core host): needs human evaluation; no automatic acceptance step can observe a 360-second budget within the 120-second per-step limit, and the configured `go-test` check neither passes `-count=1` nor enforces a 360-second timeout.
- Need 4 & Acceptance 4 (preserve every existing test and assertion; `.kogen/project.yaml` unchanged): enforced by the protection contract, the configured `go-test` check (`GOFLAGS=-trimpath go test ./...`), and the `.kogen/project.yaml` digest assertion in `acceptance.feature`.
- Acceptance 1 (`go test -count=1 ./...`): `.kogen/project.yaml`'s `go-test` check runs `GOFLAGS=-trimpath go test ./...` without `-count=1`; the uncached `go test -count=1 ./...` run is verified outside the 120-second per-step acceptance limit.
- Acceptance 3 (`go test -count=5 -run TestControlsTimeCapHungRunEndedAndNamed ./shape`): run directly inside `acceptance.feature` scenario 2.

## Tests
- `newShpFxRun` reuses a shared template repository without unconditional per-fixture `git init`, `git add`, `git commit`, or `accept.sh` writes: `newShpFxRun reuses a shared template repository` (scenario)
- `TestControlsTimeCapHungRunEndedAndNamed` does not depend on global `Aux/trace` line-count ordering and passes `go test -count=5 -run TestControlsTimeCapHungRunEndedAndNamed ./shape`: `TestControlsTimeCapHungRunEndedAndNamed is independent of trace order` (scenario)
- All tests in the repository pass with no skipped or dropped tests and no weakened assertions: configured check `go-test` runs `GOFLAGS=-trimpath go test ./...` (existing)
- `go test -count=1 ./...` uncached full-suite run: needs human evaluation outside the 120-second acceptance step limit (existing)
- `go test -count=1 ./shape` completes in under 360 seconds on a 2-to-4-core host: needs human evaluation on a 2-to-4-core host (existing)
- `.kogen/project.yaml` remains unchanged: digest check in `acceptance.feature` and protection baseline (existing)

## Feasibility
- none
