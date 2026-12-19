# Flag undeclared scoped step helpers in Shape

Slug: shape-keeps-helper-declarations-v2
Model: not applicable — stateless path membership check in retainedProblems over proposed files and declared step files
Acceptance:
- .kogen/intents/shape-keeps-helper-declarations-v2/acceptance.feature
- features/steps/shape-keeps-helper-declarations-v2__steps.js
- features/steps/shape-keeps-helper-declarations-v2__driver/harness_test.go.txt

Update `retainedProblems` in `shape/shape.go` (previously checking only `slices.Contains(sh.declaredSteps, p) && filepath.Ext(p) == ".js"`) so it flags any proposed file under the current Intent's scoped step directory (`scopedStepPath`) that is not listed in `intent.StepFiles()`, whether the helper was never declared or was dropped on a later turn, including nested and non-JavaScript helper files. Both Shape's package lint (`shape/checkpackage.go`) and final submission (`shape/shape.go`) return the exact missing helper path(s) to the shaper before publication so the shaper can add the missing declaration in the same conversation. When the shaper adds the missing declaration, Shape preserves the helper file's submitted content and publishes it as part of the Intent. Clean packages, declared helpers, and files outside the current slug's scoped step directory continue to pass unchanged. Add no comments, no fallbacks, no options, and nothing beyond these outcomes.

## Decisions
- retainedProblems in shape/shape.go flags every proposed file matching scopedStepPath for the current slug and configured steps_dir that is not listed in intent.StepFiles(), whether never declared or dropped on a later turn, including nested and non-JavaScript helpers, while keeping the existing checks for declaredSteps JavaScript files and the Intent model. (decision: D1, round 1) (constraint: no new setting, flag, option, fallback or comment) (evidence: shape/shape.go; shape/stepownership.go) (source: request)
- Both package lint (checkpackage.go) and final submission (shape.go via ruleChecks and readiness_overlap.go) report the exact missing helper path(s) through retainedProblems before publication, and retain the helper's submitted bytes so adding only the missing Acceptance declaration in the same conversation publishes the helper with its exact submitted content. (decision: D2, round 1) (constraint: return the exact missing helper path(s) before publication) (evidence: shape/checkpackage.go; shape/checkorder.go; shape/readiness_overlap.go; shape/shape.go) (source: request)
- Clean packages, declared helpers, and proposed files outside the current slug's scoped step directory continue to pass unchanged. (decision: D3, round 1) (constraint: files outside the slug's scoped step directory remain unflagged unless already governed by declaredSteps or model rules) (evidence: shape/shape.go; shape/stepownership.go; shape/checkpackage_test.go) (source: request)

## Source comparison
- Problem context and evidence (`8619ee8f`, `FAIL`, attempts `8c75292d`, `a6fbdf12`, `dcee4b2d`, `9b7efe38`, `shape/shape.go:2330-2342`, `slices.Contains(sh.declaredSteps, p) && filepath.Ext(p) == ".js"`, `shape/stepownership.go:19`, `7761a1cd`, `shape-retained-helpers-20261213`): addressed by updating `retainedProblems` in `shape/shape.go` using `scopedStepPath`.
- Wanted 1 (`retainedProblems` in `shape/shape.go` flags any proposed file under `scopedStepPath` not in `intent.StepFiles()`, whether never declared or dropped later, including nested and non-JS helpers): addressed by D1 and all acceptance scenarios.
- Wanted 2 (both `checkpackage.go` package lint and `shape.go` final submission return exact missing helper path(s) before publication): addressed by D2 and scenarios 1, 2 and 3.
- Wanted 3 (adding the missing declaration preserves submitted helper bytes and publishes it; clean packages, declared helpers, and files outside the slug's scoped step directory pass unchanged): addressed by D2, D3 and scenarios 2, 3 and 4.
- Wanted 4 (Go tests in `shape` verify an initially undeclared helper, a helper dropped on a later turn, nested non-JavaScript helpers, and a scripted Shape conversation that corrects the declaration and preserves the helper bytes): addressed in `## Tests`.
- Wanted 5 (all checks in `.kogen/project.yaml`: `format`, `compile`, `vet`, `go-test` pass): addressed in `## Tests` and project checks.
- Not wanted (no comments, no fallbacks, no options, nothing beyond the outcomes above): addressed in prose and D1.

## Tests
- Initially undeclared scoped helper is flagged with its exact path by retainedProblems and check_package: add Go unit/package-lint tests in `shape` (unit)
- Helper dropped on a later turn, including nested non-JavaScript helpers, is flagged with its exact path before publication: add Go regression tests in `shape` (regression)
- Scripted Shape conversation corrects an undeclared or dropped helper declaration and preserves the helper's submitted bytes on publication: add a scripted conversation test in `shape` (integration)
- Clean packages, declared helpers, and files outside the slug's scoped step directory continue to pass unchanged: verify in `shape` tests and scenario 4 (regression)
- All configured checks (`format`, `compile`, `vet`, `go-test`) in `.kogen/project.yaml` pass: run the configured checks (existing)

## Proof size
`retainedProblems`, `check_package`, and scripted Shape conversations are unexported `package shape` internals that no existing step or fixture exercises, so one minimal Go `-overlay` test harness (`features/steps/shape-keeps-helper-declarations-v2__driver/harness_test.go.txt`) observes all four scenarios directly without adding production entry points.

## Feasibility
- none
