# Name the refusal in the run record

Slug: run-record-names-shape-refusal
Model: not applicable — two string fields of one record event change, no state or transition does
Acceptance:
- .kogen/intents/run-record-names-shape-refusal/acceptance.feature
- features/steps/run-record-names-shape-refusal__steps.js
- features/steps/run-record-names-shape-refusal__driver/observe_test.go.txt

The `run_end` event of a failed Shape run does not say why it failed. `recordOutcome` in `shape/record.go` writes only the class into `error_class` and only the headline into `first_error`. Two real runs recorded:

- `"error_class":"shape","failed_stage":"protected_history","first_error":"shape/invalid_output: the shaper's output was not a valid Intent after 3 attempts"`, where the cause was `features/steps/old.js belongs to an earlier Intent and is named without a declaration`
- `"error_class":"executor","failed_stage":"failed","first_error":"executor/failed: ..."`

After this change `error_class` holds class and reason joined by a slash, as Build's record does (`candidate/build_blocked`), and `first_error` of `shape/invalid_output` also holds the first problem. The bare class is replaced; no second field keeps it.

Unchanged: everything printed to the terminal, including the headline and the order of its lines; `events.ndjson`; exit codes; `outcome` and `failed_stage`; `first_error` of all other errors; the record format version.

## Decisions
- When a Shape, approve or recheck run ends with a Kogen error, error_class in run_end is its class and reason joined by a slash, such as shape/invalid_output or executor/failed (decision: D1, round 1) (constraint: An interrupted run keeps interrupted) (constraint: An error that is not a Kogen error has no class and reason and keeps its present value) (constraint: Refine and revise runs close their records through the same function and get the same form, with no separate rule) (evidence: shape/record.go; shape/shape.go; shape/approve.go; shape/recheck.go; shape/refine.go) (source: request)
- When a shaping ends with shape/invalid_output and the error carries problems, first_error is the headline, then a colon and a space, then the first problem (decision: D2, round 1) (constraint: The first problem is the first line of the error's lines, the one the terminal prints on line 2) (constraint: The field stays one line with the checkout path replaced and at most 240 characters, rules the record writer already applies when it closes the record) (constraint: The error itself does not change, so its printed headline and lines stay as they are) (constraint: first_error of every other error stays its headline, also when that error has lines) (evidence: shape/record.go; shape/shape.go) (source: request)
- The rule for first_error holds for every way a shaping ends with shape/invalid_output, also when the shaper stops calling tools (decision: D3, round 1) (evidence: shape/shape.go; shape/force.go) (assumption: in that ending the first line of the error says that the shaper ended without calling submit, and that line is what the record then adds) (source: request)

## Proof size
A Go test-overlay driver is required because no existing step or fixture makes a scripted Shape run fail and reads its record, and the scripted shaper lives in the shape package's own tests. It is compiled once and makes one short run per When step.

## Source comparison
- Need 1: D1, scenarios 1, 3, 4 and 5.
- Need 2: D2 and D3, scenarios 1, 2 and 4.
- The three requested acceptance cases: scenario 1 (error_class, first_error, one line of at most 240 characters) and scenario 3 (executor and failed).
- Unchanged terminal lines, exit code, `outcome` and `failed_stage`: scenarios 1 and 3. `events.ndjson` is written elsewhere and not touched; its existing tests stay.
- Intent `shape-writes-run-record` names both fields without stating their form; it stays true and no file of it changes.
- Omitted: nothing requested.

## Tests
- error_class is class and reason for a Kogen error and stays interrupted for an interrupted run: extend the table of TestRecordOutcomeClassification in shape/record_test.go with the expected error_class (regression)
- first_error of shape/invalid_output adds the first problem, stays the headline without problems, and stays the headline of another error with lines: cases with the expected first_error in the same table (regression)
- A scripted Shape run, approve and recheck write these values, with one line, the checkout path replaced and the length limit kept: the scenarios of acceptance.feature (scenario)
- events.ndjson does not change: TestRecordMirrorsEvidenceWithoutChangingEventsNDJSON in shape/record_test.go (existing)
- The printed headline and lines of a refused shaping do not change: TestShapeThreeInvalidSubmissionsStopShapingAndWriteNothing in shape/shape_test.go (existing)

## Feasibility
- none
