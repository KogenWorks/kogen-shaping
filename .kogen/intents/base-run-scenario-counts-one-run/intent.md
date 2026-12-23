# Expect one run per round in base-run scenario

Slug: base-run-scenario-counts-one-run
Model: not applicable — the change corrects one expected number and its wording in an existing scenario, with no state
Acceptance:
- .kogen/intents/base-run-scenario-counts-one-run/acceptance.feature
- features/steps/base-run-scenario-counts-one-run__steps.js

The only scenario of Intent `shape-static-check-base-run-once` fails: it expects the failing check "other" to run 4 times with the shaped files, a plain and a traced run in each of two rounds. The code runs it 2 times, once in each round. The code is right: Intent `package-passes-repo-checks-before-approval` removed the traced run for every check and did not update this scenario.

After this change the scenario states the current behaviour. The package carries the complete new content of the two files that hold the old expectation, the same as today except for these lines:

- In `.kogen/intents/shape-static-check-base-run-once/acceptance.feature`, the step about the check "other" with the shaped files ends with `ran with the shaped files 2 times, once in each of the two rounds`.
- In the comment of the same file, the sentence about each submission says that it runs every check once with the shaped files. The part about a plain and a traced run is removed.
- In `features/steps/shape-static-check-base-run-once__steps.js`, the definition of that step matches the new text. It still compares the observed number with the number in the step.

Unchanged: all Go code, every other step of the scenario and the Go harness of that Intent. The traced run is not brought back. The two replacements are the whole change, so nothing else is left to implement.

## Proof size
No configured check runs an earlier Intent's scenario, and the repository's code can never produce the observed count of 4 that the request asks about. One small step file therefore runs the earlier scenario in its own Cucumber process, once on the real code and, for a given count, with a stand-in `go` command that reports that count.

## Decisions
- The scenario of Intent shape-static-check-base-run-once expects the check "other" to run with the shaped files 2 times, once in each of the two rounds, and its comment says that each submission runs every check once with the shaped files (decision: D1, round 1) (constraint: Every other line of the two replaced files stays as it is) (constraint: No Go code changes and the traced run is not brought back) (evidence: .kogen/intents/shape-static-check-base-run-once/acceptance.feature; features/steps/shape-static-check-base-run-once__steps.js; .kogen/intents/package-passes-repo-checks-before-approval/intent.md) (source: request)
- The step still compares the observed number of runs exactly with the number in the step, so an observed count of 4 fails the step that says 2 times (decision: D2, round 1) (evidence: features/steps/shape-static-check-base-run-once__steps.js) (source: request)
- The absence of the old step text is a one-time proof and not a kept scenario (decision: D3, round 1) (evidence: shape/onetime.go) (source: request)
- The controls are deferred without a correct implementation, because the whole change is the two protected replacements and a control may not write under the .kogen or steps directories (decision: D4, round 1) (evidence: shape/controls.go) (source: request)

## Source comparison
- Need 1, 2 and 3: addressed by D1 and D2 and by the two replaced files.
- Acceptance, the scenario passes with 1 scenario passed and exit 0: scenario "The earlier scenario passes on the repository's code", which uses the requested acceptance command and adds only a message report.
- Acceptance, an observed count of 4 fails the step that says 2 times: the example with count 4; the example with count 2 shows that the same stand-in passes the step.
- Acceptance, the old step text no longer occurs in either file: the one-time proof.
- Superseded: the count of 4 in Intent `shape-static-check-base-run-once`. The request states that no Go test and no other scenario counts traced runs.
- Omitted: none.

## One-time proofs
- the plain and traced run is no longer named in the earlier scenario or its step file: `test -f .kogen/intents/shape-static-check-base-run-once/acceptance.feature && test -f features/steps/shape-static-check-base-run-once__steps.js && ! grep -nF -e 'a plain and a traced run' -e 'plain, then traced' .kogen/intents/shape-static-check-base-run-once/acceptance.feature features/steps/shape-static-check-base-run-once__steps.js`

## Tests
- A failing check runs once with the shaped files in each round: update the scenario of Intent `shape-static-check-base-run-once`, run on the repository's code by the first scenario of acceptance.feature (scenario)
- The step compares the observed number exactly: the outline of acceptance.feature with a matching and a different observed count (regression)

## Feasibility
- none
