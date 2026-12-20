# Repair control setup failures as shaper feedback

Slug: control-setup-failure-repair
Model: not applicable — local control-setup error classification and formatting in shape/controls.go with no new persistent state
Acceptance:
- .kogen/intents/control-setup-failure-repair/acceptance.feature
- features/steps/control-setup-failure-repair__steps.js
- features/steps/control-setup-failure-repair__harness.js

When a configured setup command fails while the correct implementation of `controls.json` is applied — either for the acceptance run or for a configured check run — `shape/controls.go` checks whether the same setup commands pass on a fresh copy of the untouched candidate tree without any control overlay.

- If setup passes on the untouched candidate tree, the failure is a defect of the correct implementation. The check returns no error and returns a single-line problem line for the shaper (within the existing repair rounds) naming the correct implementation, the setup command, its exit status and its last output lines. After the shaper repairs `controls.json`, the next round completes the check normally.
- If setup fails on the untouched candidate tree too, the failure belongs to the project or the host. The check returns no problem line and stays an internal error whose single-line message starts with `setup command "<cmd>" exited with status <n>` and appends the bounded output tail when non-empty (and appends nothing when output is empty).

Output lines are chosen and bounded from one shared place as for wrong implementations (the last five non-blank lines, joined on one line, bounded in bytes). The extra untouched-tree setup check runs only after a setup failure and is not reported as a control run.

Unchanged: the problem line for a wrong implementation whose setup fails; the error text and observation for a setup command that fails on every tree with no output (as in `fix-k-shape-wrong-implementation`); and the exit status of an internal error.

Build notes:
- The acceptance harness compiles `shape/control_setup_failure_repair_acceptance_test.go` via a Go overlay and calls `controlsReal`, `controlsUnitCandidate`, `controlsCandidate`, `controlsCalcFeature`, `controlsExactDef`, `controlsLooseDef`, `controlsCalc`, `controlsWrongs`, `shpFx`, `shpSlug` and `(*shaping).wrongImplementationCheck`. Keep those helpers and signatures compatible and do not create that overlay path in the repository.

## Proof size
A small Go overlay test in package `shape` (`features/steps/control-setup-failure-repair__harness.js`) is used because `wrongImplementationCheck` is unexported and the standalone CLI requires a live provider, while the overlay directly reuses `controlsReal` and `controlsUnitCandidate` to run real setup commands, real configured checks and real Cucumber acceptance without model calls.

## Decisions
- When a setup command fails while the correct implementation is applied (for acceptance or a configured check), run the configured setup commands once on a fresh copy of the untouched candidate tree; if setup passes there, return a single-line problem line for the shaper naming the correct implementation, the command, its exit status and its bounded output tail, with no error. (decision: D1, round 1) (constraint: untouched-tree setup runs only after a failure and is not reported as a control run) (evidence: shape/controls.go; shape/controls_test.go; shape/controls_check_witness_test.go) (source: request)
- When setup also fails on the untouched candidate tree, return the failure as an internal error whose single-line message begins with `setup command "<cmd>" exited with status <n>` and appends the bounded output tail when non-empty (and nothing when empty), with no problem line. (decision: D2, round 1) (constraint: internal error exit status and no-output setup error text stay unchanged) (evidence: shape/controls.go; shape/controls_test.go; .kogen/intents/fix-k-shape-wrong-implementation/acceptance.feature) (source: request)
- Choose and bound setup output lines as for wrong implementations (the last five non-blank lines, joined on one line, bounded in bytes) from one shared place, appending nothing when output is empty and keeping the wrong-implementation problem line unchanged. (decision: D5, round 1) (constraint: wrong-implementation setup problem line format stays unchanged) (evidence: shape/controls.go) (revises: D3 because follow the request's wording for setup output formatting without repeating unquoted constants) (source: request)
- Acceptance exercises `wrongImplementationCheck` through a Go overlay test in package `shape` reusing `controlsReal` and `controlsUnitCandidate`, because `wrongImplementationCheck` is unexported and the standalone CLI requires a live provider. (decision: D4, round 1) (evidence: shape/controls.go; shape/controls_test.go; shape/controls_check_witness_test.go; shape/shape.go) (source: request)

## Source comparison
- Request Need (correct implementation breaks setup -> problem line with command, status, last output lines, no error; extra setup only on failure and not reported as a control run) and Acceptance 1: addressed in prose, D1, and Scenario 1 of `acceptance.feature`.
- Request Need (second round after shaper repairs control completes normally) and Acceptance 2: addressed in prose, D1, and Scenario 2 of `acceptance.feature` (which also checks no extra untouched-tree setup runs when setup passes).
- Request Need (setup fails on untouched tree -> internal error beginning with `setup command` + quoted command + `exited with status` + number + last output lines on one line, nothing appended when empty) and Acceptance 3: addressed in prose, D2, and Scenarios 3 and 6 of `acceptance.feature`.
- Request Need (last five non-blank lines joined on one line, bounded in bytes, one shared place) and Acceptance 4: addressed in prose, D5, and Scenario 4 of `acceptance.feature`.
- Request Need (configured check run with correct implementation breaks setup -> problem line, no error) and Acceptance 5: addressed in prose, D1, and Scenario 5 of `acceptance.feature`.
- Request Unchanged (wrong implementation setup problem line; `fix-k-shape-wrong-implementation` setup error observation; internal error exit status): preserved in prose, D2, D5, and Scenario 6 of `acceptance.feature`.

## Tests
- Setup failure caused by the correct implementation during acceptance returns a single-line problem line with command, status and output tail, no error, and 1 reported control run: add a test in `shape/controls_test.go` and acceptance scenario 1 (integration)
- Repairing the correct implementation in a second round completes the check cleanly with no error, no problem line, and no extra untouched-tree setup run: add a test in `shape/controls_test.go` and acceptance scenario 2 (integration)
- Setup failure on the untouched candidate tree returns a single-line internal error containing the existing message text and output tail, with no problem line and 1 reported control run: add a test in `shape/controls_test.go` and acceptance scenario 3 (integration)
- Shared setup output tail formatting keeps only the last five non-blank lines on one line, bounded in bytes, and appends nothing when empty: extend `shape/controls_test.go` unit tests for `controlsSetupError.Error()` and `controlsSetupLine`, plus acceptance scenario 4 (unit)
- Setup failure caused by the correct implementation during a configured check run returns a single-line problem line with command, status and output tail and no error: add a test in `shape/controls_check_witness_test.go` or `shape/controls_test.go` and acceptance scenario 5 (integration)
- Existing wrong-implementation setup problem line and no-output setup error stay unchanged: keep existing tests in `shape/controls_test.go` and acceptance scenario 6 (existing)

## Feasibility
- evidence: {"id":"setup-repair-observer","kind":"observer","inputs":["features/steps/control-setup-failure-repair__steps.js","features/steps/control-setup-failure-repair__harness.js",".kogen/intents/control-setup-failure-repair/acceptance.feature"],"observers":["features/steps/control-setup-failure-repair__steps.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/control-setup-failure-repair__steps.js --control good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/control-setup-failure-repair__steps.js --control bad","exit":1,"output":"rejected\n"}]}
