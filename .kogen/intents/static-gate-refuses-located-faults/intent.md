# Refuse located faults on already failing checks

Slug: static-gate-refuses-located-faults
Model: not applicable — the verdict of a check is a pure comparison of two outputs, with no new state
Acceptance:
- .kogen/intents/static-gate-refuses-located-faults/acceptance.feature
- features/steps/static-gate-refuses-located-faults__steps.js
- features/steps/static-gate-refuses-located-faults__driver/observe_test.go.txt

When a configured check fails with the shaped files and also fails without them, the static gate in `shape/static.go` records it as `preexisting` with the outcome `unknown` and publishes the package. One unrelated failure so hides every fault the check locates in the shaped files, which Build may not edit.

After this change the gate also compares where the two outputs locate faults:

- An output locates a shaped file when it contains the file's repository path directly followed by a colon and a line number, as `occurrence` and `locationAt` already decide.
- When the output with the shaped files locates a shaped file that the output without them does not locate, the check is attributable and the existing static refusal refuses the submission. Only those files are listed, each with its first location.
- When there is no such file, the check stays `preexisting` and the package is published as today. A shaped file named without a line number does not refuse the package.
- A run without the shaped files that timed out or exited 126 or 127 is not compared: the check stays `preexisting` as today.
- In the refusal, directly after the line that names the check, its exit status, files and command, comes this line, indented by two spaces: `This check fails without the shaped files too. Repair only what it reports in the files named here; its other failures are not yours.`
- The progress line is the existing one for an attributable check, with the existing mark `(base result reused)` when it applies, and it ends with `; it fails without the shaped files too`.
- The full outputs are compared, not the shortened text kept for feedback. The comparison also applies when the result without the shaped files comes from the stored base result, and to approval when no recorded result exists.

Unchanged: a check that passes without the shaped files and fails with them is refused with the same texts; unavailable and timed-out checks; how often each check runs; reuse of passes, base results and recorded results.

This replaces, only for a check that fails both ways, two sentences of Intent `package-passes-repo-checks-before-approval`: "The only test is each check's exit status with and without the package. Nothing is decided by file names, tool names or words in a check's output."

The fixture of that Intent's scenario "A check that already fails without the package does not stop Shape" is updated on purpose: in `features/steps/package-passes-repo-checks-before-approval__driver/harness_test.go.txt` the check of `TestPPRPreexisting` now prints `features/steps/is-even__steps.js: also scanned`, without a location. Its scenario text and every other assertion stay.

The already failing scenario of Intent `shape-static-check-base-run-once`, which expects a removed traced run, is not part of this change.

## Proof size
The scripted shaper, the sample repositories and the approval fixture exist only in the tests of the `shape` package, and no existing step runs a check that fails with and without the package with a scripted output. One small Go driver, compiled once through a test overlay, shapes or approves one package per scenario and reports what it observed.

## Decisions
- A check that fails with and without the shaped files is attributable when its output with them locates a shaped file that the output without them does not locate, and otherwise stays preexisting (decision: D1, round 1) (constraint: A shaped file is located only by the existing rule of occurrence and locationAt; no new pattern is added) (constraint: Only the newly located shaped files are listed, each with its first location) (constraint: A run without the shaped files that timed out or exited 126 or 127 is not compared) (evidence: shape/static.go; shape/static_test.go) (source: request)
- The refusal of such a check has the requested two-space indented line directly after the line that names the check, and its progress line ends with the requested suffix (decision: D2, round 1) (constraint: The refusal and progress texts of a check that passes without the shaped files stay the same) (evidence: shape/static.go) (source: request)
- The comparison reads the full outputs, for a fresh and for a stored base result, in Shape and in approval without a recorded result (decision: D3, round 1) (constraint: No check runs more often than today) (evidence: shape/static.go; shape/approve_test.go) (source: request)
- Both full outputs are compared after the existing redaction, because the stored base output is already redacted and a fresh and a stored base result must give the same verdict (decision: D4, round 1) (evidence: shape/static.go) (source: request)
- The fixture of TestPPRPreexisting in the earlier Intent prints the step file without a location, and every other line of that harness stays (decision: D5, round 1) (evidence: features/steps/package-passes-repo-checks-before-approval__driver/harness_test.go.txt; .kogen/intents/package-passes-repo-checks-before-approval/acceptance.feature) (source: request)

## Source comparison
- Need 1, 2 and 3, and the runs that are not compared: D1; scenarios "A step file located only with the package refuses it", "Only newly located files are listed, from the full outputs", "A step file named without a line number does not refuse the package", "A step file located with and without the package does not refuse it" and "A check that cannot run without the step file is not compared".
- Need 4 and 5: D2; scenarios "A step file located only with the package refuses it" and "A second faulty round is refused from the stored base result".
- Need 6: D3 and D4; scenarios "Only newly located files are listed, from the full outputs", "A second faulty round is refused from the stored base result" and "Approval without a recorded static result refuses the located fault".
- Repair in round 2: scenario "The repaired package is published although the check still fails".
- Superseded: the two quoted sentences of Intent `package-passes-repo-checks-before-approval`, only for a check that fails both ways; its fixture changes under D5.
- Omitted: the already failing scenario of Intent `shape-static-check-base-run-once`, which the request excludes.

## Tests
- A check that fails both ways and newly locates a shaped file is attributable with that location and the longer progress line: update check `preexisting-names-shaped` of `TestStaticChecksAttribution` in `shape/static_test.go` to the entry `features/steps/fixture_steps.js:3:5` (integration)
- A base run that timed out or exited 126 or 127 is not compared: add cases beside `TestStaticChecksAttribution` in `shape/static_test.go` (integration)
- The refusal has the added line directly after the line of a check that also fails without the shaped files, and not for any other check: add a check to `TestStaticCheckFeedback` in `shape/static_test.go` (unit)
- Refusal, repair, stored base result, full outputs, approval and the cases that stay published: the scenarios of acceptance.feature (scenario)
- A check that passes without the shaped files is refused with the same texts: checks `steps` and `located` of `TestStaticChecksAttribution` in `shape/static_test.go` (existing)

## Feasibility
- none
