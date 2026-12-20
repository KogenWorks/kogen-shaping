# Run correct control across every scenario

Slug: reference-run-covers-every-scenario
Model: not applicable — this change extends one stateless check (wrongImplementationCheck) to run the correct implementation and check every scenario, with no new persistent state or interacting state transitions
Acceptance:
- .kogen/intents/reference-run-covers-every-scenario/acceptance.feature
- features/steps/reference-run-covers-every-scenario__steps.js
- features/steps/reference-run-covers-every-scenario__driver/observe_test.go.txt

When a package's `controls.json` holds a `correct` implementation, Shape runs the package's whole acceptance with it before approval, also when the contract review returned no checked property, and every scenario has to pass.

- A scenario that fails with the correct implementation in place stops the package. The refusal names the scenario, the step it failed at, and the runner's own error lines (the first line and the last 59), so the shaper sees the failing assertion.
- With no checked property and no required control, only the `correct` part of `controls.json` is read and run. The `wrong` implementations are not validated and not run, because nothing judges them.
- With a checked property, every scenario has to pass with the correct implementation, not only the scenarios of that property.
- Unchanged: a deferred `controls.json` is not run; a package without `controls.json` and without a checked property is not run; a correct run that does not finish inside the control time allowance, with no checked property, proves nothing and does not stop the package.
- `README.md`, under "Reading Shape controls", says the correct implementation runs the whole acceptance and must pass every scenario.
- Nothing is decided by words in a failure message: the only test is whether each scenario passed in the run with the correct implementation.

The change is already written and checked in the patch file `/home/lanes/work.noindex/lab-unsatisfiable-acceptance/out/unsatisfiable-acceptance.patch` on this host, made against commit `c24bd45` (sha256 begins `d400649a6b655e9e`). Apply that exact patch with `git apply` and change nothing else in `shape/`: it edits `README.md`, `shape/controls.go`, `shape/controls_test.go` and `shape/decision_record_test.go`, and adds `shape/controls_reference_test.go`. The two edited tests encoded the old behaviour (`TestContractCheckClearsReviewPropertiesWhenItReturnsEarly`, `TestShapeSyntheticWebRequestFirstPackage`). The earlier Intent `fix-k-shape-wrong-implementation` had the same stale-property setup with a present `controls.json`, so its harness is updated via protected replacement to remove `controls.json` in that case while keeping every assertion unchanged.

## Decisions
- Run the correct implementation in controls.json across the whole acceptance before approval even when the contract review returns no checked property, and require every scenario to pass (decision: D1, round 1) (constraint: A scenario that fails with the correct implementation in place stops the package, naming the scenario, the failing step, and the first line and last 59 error lines) (constraint: Nothing is decided by words in a failure message: the only test is whether each scenario passed in the run with the correct implementation) (constraint: With no checked property and no required control, only the correct part of controls.json is read and run; wrong implementations are not validated or run) (constraint: Unchanged: deferred controls.json is not run, a package without controls.json and without a checked property is not run, and a timed-out correct run with no checked property does not stop the package) (evidence: shape/controls.go; shape/controls_test.go; shape/decision_record_test.go) (source: request)
- Apply the checked patch file /home/lanes/work.noindex/lab-unsatisfiable-acceptance/out/unsatisfiable-acceptance.patch with git apply and update README.md under Reading Shape controls to state that the correct implementation runs the whole acceptance and must pass every scenario (decision: D2, round 1) (constraint: Change nothing else in shape/ beyond the patch edits to shape/controls.go, shape/controls_test.go, shape/decision_record_test.go and addition of shape/controls_reference_test.go) (evidence: README.md; shape/controls.go; shape/controls_test.go; shape/decision_record_test.go) (source: request)
- Remove controls.json in the stale case of fix-k-shape-wrong-implementation's harness so it continues to test that contractCheck clears reviewProps without triggering the new reference run for a present controls.json (decision: D3, round 1) (constraint: Keep every assertion in fix-k-shape-wrong-implementation/acceptance.feature unchanged) (evidence: features/steps/fix-k-shape-wrong-implementation__harness.js; .kogen/intents/fix-k-shape-wrong-implementation/acceptance.feature) (source: request)

## Source comparison
- Addressed: running the correct implementation when the review returns no checked property, skipping wrong implementations, recording 1 acceptance run, and offering the package when every scenario passes (Scenario "The correct implementation is run when the review checked nothing").
- Addressed: stopping the package when the correct implementation fails a scenario with no checked property, naming the scenario, failing step, and error lines (first line and last 59) (Scenario "A correct implementation that fails a scenario stops the package").
- Addressed: requiring every scenario to pass with the correct implementation even when the review returns a checked property for only a subset of scenarios (Scenario "Every scenario has to pass, not only the checked ones").
- Addressed: preserved non-secret literals: patch path `/home/lanes/work.noindex/lab-unsatisfiable-acceptance/out/unsatisfiable-acceptance.patch`, base commit `c24bd45`, sha256 prefix `d400649a6b655e9e`, edited/added files (`README.md`, `shape/controls.go`, `shape/controls_test.go`, `shape/decision_record_test.go`, `shape/controls_reference_test.go`), updated tests (`TestContractCheckClearsReviewPropertiesWhenItReturnsEarly`, `TestShapeSyntheticWebRequestFirstPackage`), README heading "Reading Shape controls", and exact scenario names.
- Addressed: unchanged behaviour for deferred `controls.json`, absent `controls.json` with no checked property, and timed-out correct run with no checked property, covered by `shape/controls_reference_test.go`.

## Tests
- Reference run executes once for a passing correct implementation and skips wrong implementations when review returns no checked property: scenario "The correct implementation is run when the review checked nothing" and `shape/controls_reference_test.go` (scenario)
- Failing scenario in a reference-only run stops the package and names the scenario, failing step, and error lines (first line and last 59): scenario "A correct implementation that fails a scenario stops the package" and `shape/controls_reference_test.go` (regression)
- Failing scenario outside reviewed properties stops the package and names that scenario: scenario "Every scenario has to pass, not only the checked ones" and `shape/controls_reference_test.go` (regression)
- Unchanged deferral, absent controls.json without checked properties, and reference-only timeout do not stop the package: `shape/controls_reference_test.go` (integration)
- Existing stale-property and synthetic-web tests match the new behaviour: updated `TestContractCheckClearsReviewPropertiesWhenItReturnsEarly` in `shape/controls_test.go` and `TestShapeSyntheticWebRequestFirstPackage` in `shape/decision_record_test.go` (integration)
- README under "Reading Shape controls" documents that the correct implementation runs the whole acceptance and must pass every scenario: verified by reading the updated `README.md` (existing)

## Proof size
A small Go test-overlay driver (`observe_test.go.txt`) is required because no existing step file or CLI flag can inject a scripted shaper and scripted contract review into `shape` over a sample repo; the driver compiles once with `go test -c -overlay ./shape` and runs the three requested scenarios.

## Feasibility
- none
