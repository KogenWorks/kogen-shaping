# Run configured repo checks before approval

Slug: package-passes-repo-checks-before-approval
Model: not applicable — each configured check's verdict depends solely on its exit status with and without the package on the exact candidate tree, with no new state machine beyond Shape's existing round limit
Acceptance:
- .kogen/intents/package-passes-repo-checks-before-approval/acceptance.feature
- features/steps/package-passes-repo-checks-before-approval__steps.js
- features/steps/package-passes-repo-checks-before-approval__driver/harness_test.go.txt

Before Shape offers a package for approval, it runs every configured check (`commands.checks` in `.kogen/project.yaml`) with the package's files in place, after running the repository's configured `fix` commands (`commands.fix`) on those files.

- A check that passes without the package (exit 0) and fails with it (nonzero exit) is a fault in the package. Shape refuses the submission, gives the check's output to the shaper to repair the package's own files, and checks again inside Shape's existing round limit (`submissionRetryLimit`).
- When the rounds run out and the check still fails, no package is offered for approval, and Shape's output names the failing check and the package file. When the check's output does not name a package file, the refusal lists the package's files so the failing check and the package file are always named.
- A check that also fails without the package (nonzero exit without the package) is not the package's fault and does not stop Shape; Shape offers the package and reports that the check was failing before the package.
- A package that passes every configured check is offered as it is today with no extra round, and each check runs once for that package.

The only test is each check's exit status with and without the package. Nothing is decided by file names, tool names or words in a check's output. A result Kogen already holds for the same tree (same candidate tree pass in the session, same base tree result, or same package/tree approval record) may be reused instead of running the check again.

Retired paths and checks: remove `isTestSuiteCheck`, `testSuiteCheck`, `staticNotRun`, `missingProgram`, `digitRun`, `failingLines`, `boundedLines`, `staticFlaky`, `Failing`/`TracedFailing`, the `set -x` traced re-run, and the `namedPaths`/`baselineNamed` attribution override from `shape/static.go`; remove tool-name `staticInputScope` and `staticScopeHash` from `shape/static_input_reuse.go` in favor of exact candidate-tree reuse. Remove the in-scope tests tied only to those retired heuristics (`TestStaticCheckSelection`, `TestStaticChecksSkipFullValidator`, `TestStaticChecksSkipStandaloneShellSuite`, `TestStaticChecksSkipMakeSuite`, `TestStaticChecksPreexistingSkipsTracedRerun`, `TestStaticChecksFlakyNotAttributable` in `shape/static_test.go`; `TestStaticInputScope`, `TestStaticScopeHash`, `TestStaticScopeHashUncomputable`, `TestStaticScopeHashSymlinkRoot` in `shape/static_input_reuse_test.go`), and update `TestStaticCheckFeedback`, `TestStaticChecksAttribution`, `TestStaticChecksNoneApply`, `TestStaticChecksRecordTimes` in `shape/static_test.go`, `TestStaticPassReuseIdentity` in `shape/static_input_reuse_test.go`, `TestStaticChecksOverlapModelChecks` in `shape/static_overlap_test.go`, and `TestApproveStaticChecks` in `shape/approve_test.go` to match the exit-status-only gate.

This change retires .kogen/intents/recognize-standalone-shell-test-suite/intent.md.
This change retires .kogen/intents/recognize-standalone-shell-test-suite/acceptance.feature.
This change retires .kogen/intents/recognize-standalone-shell-test-suite/controls.json.
This change retires features/steps/recognize-standalone-shell-test-suite__steps.js.
This change retires .kogen/intents/shape-static-gate-skips-full-validators/intent.md.
This change retires .kogen/intents/shape-static-gate-skips-full-validators/acceptance.feature.
This change retires .kogen/intents/shape-static-gate-skips-full-validators/controls.json.
This change retires features/steps/shape-static-gate-skips-full-validators__steps.js.
This change retires .kogen/intents/shape-static-gate-skips-make-targets/intent.md.
This change retires .kogen/intents/shape-static-gate-skips-make-targets/acceptance.feature.
This change retires .kogen/intents/shape-static-gate-skips-make-targets/controls.json.
This change retires features/steps/shape-static-gate-skips-make-targets__steps.js.
This change retires .kogen/intents/shape-static-gate-skips-rails-suite/intent.md.
This change retires .kogen/intents/shape-static-gate-skips-rails-suite/acceptance.feature.
This change retires .kogen/intents/shape-static-gate-skips-rails-suite/controls.json.
This change retires features/steps/shape-static-gate-skips-rails-suite__steps.js.
This change retires .kogen/intents/shape-static-check-flaky-not-attributable/intent.md.
This change retires .kogen/intents/shape-static-check-flaky-not-attributable/acceptance.feature.
This change retires .kogen/intents/shape-static-check-flaky-not-attributable/controls.json.
This change retires features/steps/shape-static-check-flaky-not-attributable__steps.js.
This change retires features/steps/shape-static-check-flaky-not-attributable__driver/harness_test.go.txt.
This change retires .kogen/intents/shape-static-preexisting-skips-traced-rerun/intent.md.
This change retires .kogen/intents/shape-static-preexisting-skips-traced-rerun/acceptance.feature.
This change retires .kogen/intents/shape-static-preexisting-skips-traced-rerun/controls.json.
This change retires features/steps/shape-static-preexisting-skips-traced-rerun__steps.js.
This change retires features/steps/shape-static-preexisting-skips-traced-rerun__driver/harness_test.go.txt.
This change retires .kogen/intents/shape-static-check-reuse-by-input-digest/intent.md.
This change retires .kogen/intents/shape-static-check-reuse-by-input-digest/acceptance.feature.
This change retires .kogen/intents/shape-static-check-reuse-by-input-digest/controls.json.
This change retires .kogen/intents/shape-static-check-reuse-by-input-digest/model.qnt.
This change retires .kogen/intents/shape-static-check-reuse-by-input-digest/observer.json.
This change retires features/steps/shape-static-check-reuse-by-input-digest__steps.js.
This change retires features/steps/shape-static-check-reuse-by-input-digest__driver/harness_test.go.txt.

## Proof size
`Shape` accepts an in-process scripted provider (`shpProvider`) against a sample Git repository on the host; no existing step file or CLI flag injects a scripted shaper provider into `Shape`, so a small Go test overlay driver (`features/steps/package-passes-repo-checks-before-approval__driver/harness_test.go.txt`) runs the four requested scenarios through `Shape` and reports their observations to the step file.

## Decisions
- Shape runs every configured check in commands.checks on the candidate tree after commands.fix runs on the package files, removing test-suite and validator skipping by command pattern. (decision: D1, round 1) (constraint: Every configured check in commands.checks runs without skipping by command or tool name) (constraint: Configured fix commands run on the package files before configured checks run) (evidence: shape/static.go; shape/shape.go; .kogen/project.yaml) (source: request)
- A check that passes without the package (exit 0) and fails with it (nonzero exit) is a fault in the package; a check that also fails without the package does not stop Shape, and output-word unavailability, output-word flakiness, traced set -x re-runs and file-name attribution overrides are removed. (decision: D2, round 1) (constraint: Attribution compares only the check's exit status with and without the package) (constraint: No check verdict is decided by file names, tool names or words in check output) (evidence: shape/static.go; shape/static_test.go) (source: request)
- When a package fails a check in every round until Shape's existing round limit runs out, no package is offered for approval, and refusal lines list the package files when the check output names no path. (decision: D3, round 1) (constraint: Refusal problem lines and exhausted-round diagnostics always name the failing check and the package files) (evidence: shape/static.go; shape/shape.go; shape/draft_refusal.go; shape/retrybudget.go) (source: request)
- Static check pass reuse keys on the check name, command and exact candidate tree instead of tool-name command recognition, alongside existing base-tree and approval-record reuse for the same tree. (decision: D4, round 1) (constraint: Pass reuse keys on check name, command and exact candidate tree without matching tool names) (evidence: shape/static_input_reuse.go; shape/static.go; shape/approve.go) (source: request)
- Acceptance exercises Shape end to end through a Go test overlay driver in features/steps/package-passes-repo-checks-before-approval__driver/harness_test.go.txt invoked by the step file. (decision: D5, round 1) (constraint: The acceptance driver runs Shape in-process with a scripted shaper on a sample repo on the host) (evidence: shape/helper_test.go; features/steps/shape-static-prepared-copy-reused-by-diff__steps.js) (source: request)

## Source comparison
- Run `commands.checks` in `.kogen/project.yaml` with the package's files in place after running `fix` commands on those files: D1, `shape/shape.go` (`fixAttempt`) and `shape/static.go` (all configured checks run); verified by scenario "A package file that fails a repo check is repaired before approval".
- Check passes without package and fails with it -> fault in package, check output given to shaper, shaper repairs and checks again inside existing round limit: D2, scenario "A package file that fails a repo check is repaired before approval".
- Rounds run out and check still fails -> no package offered for approval, output names check and package file: D3, scenario "A package that keeps failing a repo check is not offered for approval".
- Check also fails without package -> not package's fault, does not stop Shape, output says check was failing before the package: D2, scenario "A check that already fails without the package does not stop Shape".
- Passing check -> offered as today with no extra round, check ran once for that package: D1, D4, scenario "A package that passes is offered as it is today".
- Only test is each check's exit status with and without the package; nothing decided by file names, tool names or words in output; same-tree result may be reused: D1, D2, D4, and retirement of tool-name/output-word heuristics and their earlier Intents.

## Tests
- Every configured check in commands.checks runs and attribution depends solely on exit status with and without the package: update TestStaticChecksAttribution in shape/static_test.go (integration)
- Passing check results are reused only for the exact same candidate tree without tool-name inspection: replace TestStaticInputScope and related tests with TestStaticPassReuseSameTree in shape/static_input_reuse_test.go (unit)
- Refusal problem lines and static/model overlap and approval gate work without traced re-runs: update TestStaticCheckFeedback in shape/static_test.go, TestStaticChecksOverlapModelChecks in shape/static_overlap_test.go, and TestApproveStaticChecks in shape/approve_test.go (integration)
- All four end-to-end sample-repo scenarios through Shape with a scripted shaper: acceptance.feature (scenario)

## Feasibility
- none
