# Refuse first files without intent.md

Slug: first-files-without-intent-are-refused
Model: not applicable — one missing condition is added to an existing refusal; its states and limits stay as they are
Acceptance:
- .kogen/intents/first-files-without-intent-are-refused/acceptance.feature
- features/steps/first-files-without-intent-are-refused__steps.js
- features/steps/first-files-without-intent-are-refused__driver/observe_test.go.txt

When a files submission leaves the package without an intent.md, and the checkout has none either, Shape ends with `controller/internal_error` and exit 70. The cause: `ruleChecks` in `shape/checkorder.go` calls `lintPackageWith` with an empty argument map. That call returns early with only a note, `ruleChecks` reads gates and not notes, and `checkSubmission` then writes the files and fails on reading intent.md.

After this change:

1. A files submission after which intent.md is neither proposed nor in the checkout is refused in the gate `intent` with the problem `intent.md does not exist`.
2. It is an ordinary incomplete-package refusal, the same one a missing acceptance.feature gets. Its well-formed files stay retained and the text says so, the round is recorded with the gate `intent` refused, and the conversation continues.
3. Other refusals of the same submission are reported with it, as today.
4. Nothing is written into the Intent folder or the step folder of the checkout for such a submission. This includes a submission that holds only the replacement of a file of an earlier Intent.
5. A shaper that never sends intent.md ends with the existing refusal `shape/incomplete_package`.

Unchanged: `check_package` without arguments still answers with its note when no intent.md is proposed. A submission that omits intent.md while the checkout holds one, for example the recovery of a retained draft, is checked as today. The limits on refused submissions and on rounds stay as they are. No earlier scenario or test changes.

## Proof size
The fixture project and the scripted external shaper are unexported test helpers of package `shape`, and no existing step can reach them. The driver is therefore one Go test that is laid over the package at compile time. It runs one shaping per scenario and writes down what that shaping left behind; the step file judges it.

## Decisions
- A files submission after which intent.md is neither proposed nor in the checkout is refused in the gate `intent` with the problem `intent.md does not exist`. (evidence: shape/checkorder.go; shape/checkpackage.go) (source: request)
- The refusal is raised in `ruleChecks`, which only submissions use, so the note of `check_package` stays. (evidence: shape/checkorder.go; shape/checkpackage.go) (source: request)
- The refusal takes the existing path of an incomplete package: earlier well-formed proposals are retained, the next call is pre-checked, and repeated refusals end with `shape/incomplete_package`. (evidence: shape/shape.go; shape/checkorder.go; shape/precheck_test.go) (source: request)
- Nothing is written into the Intent folder or the step folder of the checkout for such a submission. (evidence: shape/checkorder.go) (source: request)
- An intent.md that is only in the checkout counts as present, so the recovery of a retained draft is checked as today. (evidence: shape/checkpackage.go; shape/shape.go) (source: request)

## Source comparison
- Need 1 and acceptance items 1 to 3: scenario "A step file sent first is refused, kept and published in round 2".
- Need 2: the same scenario, and "Only step files in every round end with a named Shape refusal" for item 5 and the unchanged limit on refused submissions.
- Need 3: scenario "Another refusal of the same submission is reported with it".
- Need 4 and item 4: scenario "A replacement of an earlier Intent's file sent first is refused and writes nothing"; the first and third scenarios check the same for a step file.
- Item 6: scenario "A retained draft in the checkout supplies intent.md".
- Unchanged note of `check_package`: scenario "check_package without arguments keeps its note", with a step file already proposed.
- The request places its cases as Go tests in package `shape`; Build adds them there. Nothing is omitted or in conflict.

## Tests
- A first submission of only a step file is refused for the missing intent.md, and round 2 publishes with that step file: add a Go test in package shape with the external shaper (regression)
- That refusal is fed back, says that proposals are retained, and is one submission_refused event with the gate intent: the same new Go test (regression)
- A first submission of only an earlier Intent's replacement gets the same refusal and leaves no folder for the new Intent: add a Go test in package shape (regression)
- Another refusal of the same submission is reported with the missing intent.md: add a Go test in package shape (integration)
- Only step files in every round end with a named Shape refusal: add a Go test in package shape (regression)
- A retained draft whose intent.md is in the checkout accepts a submission of only the step file: add a Go test in package shape (integration)
- check_package without arguments keeps its note: TestCheckPackageReturnsEveryDeterministicProblemWithoutARound in shape/checkpackage_test.go (existing)
- The limits on refused submissions and pre-checks stay: TestShapeIncompleteBudgetEndsBlocked and TestShapeExternalPrecheckIsNotCounted in shape/precheck_test.go (existing)

## Feasibility
- none
