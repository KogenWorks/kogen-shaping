# Recognize the standalone shell test suite

Slug: recognize-standalone-shell-test-suite
Model: not applicable — recognising a command line as a test suite is a pure function of the text, with no state
Acceptance:
- .kogen/intents/recognize-standalone-shell-test-suite/acceptance.feature
- features/steps/recognize-standalone-shell-test-suite__steps.js

Shape's static gate never runs a configured check that runs a test suite: it reports the check `not_run` with no exit and the progress line `kogen: static check <name> not run: it runs the test suite`. It does not recognise the standalone command `sh test/suite.sh`, which Kogen's own `.kogen/project.yaml` configures, so Shape runs the whole suite as a static check; the retained Linux receipts of that check all timed out after 120 seconds and were recorded unavailable.

The standalone command `sh test/suite.sh`, alone on the line with optional surrounding whitespace, is recognised as a test suite check by Shape's existing static suite recognition and gets the existing `not_run` behavior with no exit and the usual explanation. The gate never invokes it. Every existing recognizer keeps its answer, and any command that is independently recognised as a suite (for example `sh test/suite.sh && go test ./...`) stays skipped. Ordinary checks keep running: a failing check that names a shaped file and line still refuses the candidate and keeps that location.

Nothing else is skipped: a command that echoes the string, passes additional arguments, names a similar file or another script, or combines this script with a command such as `gofmt -l .` or `false` is still run. Only Shape's static classification in `shape/static.go` and its regression tests in `shape/static_test.go` change; project configuration, Build, verification, setup, time limits, generated acceptance, dependencies and release policy stay as they are. No comments, fallbacks or options are added. Tests use the existing local Go fixtures and no provider.

## Decisions
- The gate never invokes the standalone command `sh test/suite.sh`: Shape's existing static suite recognition classifies it as a test suite, with the existing not_run status, no exit and the existing progress line, and no new status, message or setting (decision: D1, round 1) (constraint: every command recognised as a suite before keeps being recognised) (constraint: the not_run status, the absent exit and the progress line stay as they are) (evidence: shape/static.go; shape/static_test.go) (source: request)
- Only the exact spelling `sh test/suite.sh` with a single space between the two words is recognised, because the request names that one command (decision: D2, round 1) (evidence: shape/static.go) (assumption: a spelling with extra spaces between the words, or another interpreter, is not the command the request names and keeps running) (source: request)
- A command that echoes the string, adds arguments, names a similar file such as `sh test/suite.sh.bak` or `sh test/suites.sh`, names another script, or is a compound with `gofmt -l .` or `false` is not recognised because of `sh test/suite.sh` (decision: D3, round 1) (evidence: shape/static.go; shape/static_test.go) (source: request)
- Acceptance observes behavior through the existing `staticRunCommand` seam by running the real static gate once per command, configured as the check `suite` beside a failing `privacy` check that names a shaped file and line; the seam answers every command except the privacy one with a pass and records it, so nothing but the privacy command is ever executed; the harness is a Go test file the step copies into the shape package with a build overlay, because an unwritten test cannot be run by name (decision: D4, round 1) (evidence: shape/static_test.go; shape/clock_bound_test.go; features/steps/shape-static-gate-skips-full-validators__steps.js) (source: request)
- The step definitions declare `{timeout: -1}` and set no child process deadline (decision: D5, round 1) (evidence: features/steps/shape-static-gate-skips-full-validators__steps.js) (source: request)
- The edit is limited to `shape/static.go` and `shape/static_test.go`; `.kogen/project.yaml` is untouched (decision: D6, round 1) (evidence: .kogen/project.yaml; shape/static.go) (source: request)

## Source comparison
- Classify the standalone `sh test/suite.sh`, with optional surrounding whitespace, as a test suite with the existing `not_run` behavior, no exit and the usual explanation: addressed in scenarios "The standalone command is never run" and "Surrounding whitespace does not matter".
- Preserve every existing recognizer and keep independently recognised suites: addressed in scenario "Independently recognized suites stay skipped" (`go test`, `pytest`, `make test`, a validator script and a compound that also runs `go test`).
- Ordinary checks keep running and a failing privacy check naming the shaped file and line still refuses with its location, proved by behavior through the static gate seam: addressed in scenario "A failing privacy check still refuses the candidate with its location" and in the privacy assertion of the look-alike scenario.
- No skip for an echoed string, additional arguments, similar filenames, another script or a compound with gofmt or false: addressed in scenario "Commands that only resemble the standalone suite still run".
- Touch only static classification and regression tests; leave project configuration, Build, verification, setup, time limits, generated acceptance, dependencies and release policy alone: addressed by D6; the feature checks only the gate.
- Existing local Go fixtures, no providers, all acceptance helpers declared, `{timeout:-1}` and no child deadlines: addressed by D4 and D5; the only helper is the Go harness embedded in the declared step file.
- Not wanted: comments, fallbacks, options: no setting, status or message is added.

## Tests
- The standalone `sh test/suite.sh`, with and without surrounding whitespace, is a test suite check, and the look-alike commands are not: add rows to the table of TestStaticCheckSelection in shape/static_test.go (unit)
- The gate never gives the standalone command to the command seam, reports it not_run with no exit and the usual progress line, and a failing privacy check naming the shaped file and line still refuses with its location: add a gate test next to TestStaticChecksSkipFullValidator in shape/static_test.go (integration)
- Every existing recognizer keeps its answer: the existing rows of TestStaticCheckSelection (existing)
- The recognition and the gate behave as specified through the real gate: acceptance.feature, run through a Go overlay test of the shape package (scenario)

## Feasibility
- none
