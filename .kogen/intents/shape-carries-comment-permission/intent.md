# Carry comment permissions through Shape

Slug: shape-carries-comment-permission
Model: not applicable — comment permission checks compare text and package files per submission and approval without new state transitions
Acceptance:
- .kogen/intents/shape-carries-comment-permission/acceptance.feature
- features/steps/shape-carries-comment-permission__steps.js
- features/steps/shape-carries-comment-permission__driver/observe_test.go.txt

`kogen-build` is gaining a check that refuses a Build that adds code comments or doc comments (such as `@doc`) unless `intent.md` holds a standalone line `This change adds comments in <path>: <reason>.`. Carry that comment permission line through Shape, Refine, Revise, approval, and the living spec by applying the already-written commit `c974dc7ff7be7a29e7de0247b26fe995f0ccc6af` on branch `lab/no-comments`.

Run `git fetch origin lab/no-comments` and apply `git diff --binary c974dc7ff7be7a29e7de0247b26fe995f0ccc6af^ c974dc7ff7be7a29e7de0247b26fe995f0ccc6af`. Do not rewrite the change. If the diff no longer applies cleanly, apply the same diff with `git apply --3way`, resolve only the conflicting lines so that both main's change and this one are kept, and change nothing more:

- `go.mod` and `go.sum` move `kogen-coordinator` to the commit (`v0.0.0-20261227090925-92cef9799612`) that reads comment permissions.
- The Shaper, Refine and Revise instructions (`shape/prompts/shaper.md` and `shape/prompts/refine.md`) gain the comment-permission sentence pair: write no comments unless the request asks, and when it asks, put the permission line in `intent.md` for each affected file. Regenerate `shape/testdata/prompts_golden.json`, `shape/testdata/shaper_policy_golden.json` and `shape/testdata/force_ordinary_golden.json` with `go test ./shape -update` and change nothing else in them.
- A comment permission Shape writes in `intent.md` is accepted although the request has no such line. A comment permission line the request carries must still be in `intent.md`. Silencing and lint-configuration permissions still come only from the request, and a comment permission permits neither.
- A malformed comment permission line is reported as `malformed comment permission`, also when a `KOGEN_SHAPE_REQUEST_INTENT=1` Intent is approved (`intent/silencing`).
- The approval card lists comment permission lines under `Permitted comments`, not under `Silenced checks`.
- The living spec gains promise `@SHP-15` with its scenario in `spec/features/02-shaping.feature`, prose in `spec/prose/02-shaping.md`, and steps in `spec/steps_test.go`, and `sh spec/check.sh` keeps passing. Update the scenario count in `living-spec-checked-by-every-build` from 54 to 55 via `protected-changes.json`.

Both `go test -count=1 -v ./shape -run '^TestCommentPermissionRuleInShapingAndReviseInstructions$'` and `go test -count=1 -v ./shape -run '^TestCommentPermissionsInShapeAndApprove$'` must run and pass, and all existing tests and `sh spec/check.sh` must keep passing.

The acceptance driver compiles into package `shape` through a Go overlay as `shape/sccp_observe_test.go` with `TestSCCPObserve` and `sccp*` helpers; Build must not define a file or identifiers with those names in package `shape`.

## Proof size
The scripted provider (`newShpFx`, `shpSubmit`, `optInRequestIntent`), fixture repository, and unexported prompt/revise helpers exist only as unexported test helpers of package `shape`, and no existing step file may be reused. The driver is one Go test laid over package `shape` at compile time that runs each scenario and writes its observation JSON; the step file makes every assertion.

## Decisions
- Apply commit c974dc7ff7be7a29e7de0247b26fe995f0ccc6af from branch lab/no-comments via git fetch origin lab/no-comments and git diff --binary c974dc7ff7be7a29e7de0247b26fe995f0ccc6af^ c974dc7ff7be7a29e7de0247b26fe995f0ccc6af (using git apply --3way only if needed to resolve conflicts while keeping both main and this change) to bump kogen-coordinator in go.mod and go.sum, add the comment permission rule to shape/prompts/shaper.md and shape/prompts/refine.md, regenerate the prompt goldens with go test ./shape -update changing nothing else in them, and write nothing else. (decision: D1, round 1) (evidence: go.mod; shape/prompts/shaper.md; shape/prompts/refine.md; shape/policy_test.go) (source: request)
- Accept a comment permission line written by Shape in intent.md even when the request has no such line, require any comment permission in the request to be carried in intent.md, keep silencing and lint-configuration permissions request-only and unpermitted by comment permissions, report malformed comment permissions as malformed comment permission including intent/silencing at approval of KOGEN_SHAPE_REQUEST_INTENT=1 Intents, and list comment permissions under Permitted comments rather than Silenced checks on the approval card. (decision: D2, round 1) (evidence: shape/approve.go; shape/silencing.go; shape/silencing_test.go) (source: request)
- Add promise @SHP-15 to the living spec in spec/prose/02-shaping.md, spec/features/02-shaping.feature and spec/steps_test.go so sh spec/check.sh passes, and update the scenario count in living-spec-checked-by-every-build from 54 to 55 via protected-changes.json while keeping every other assertion unchanged. (decision: D3, round 1) (evidence: spec/prose/02-shaping.md; spec/features/02-shaping.feature; spec/check.sh; .kogen/intents/living-spec-checked-by-every-build/acceptance.feature) (source: request)
- Defer controls.json wrong-implementation runs while proving the shape scenarios against the 6-file correct overlay and marking the living spec @SHP-15 scenario unproven because the full 14-file commit exceeds the 8-file control limit and modifies spec/steps_test.go. (decision: D4, round 1) (evidence: spec/check.sh; go.mod; shape/approve.go; shape/silencing.go) (source: request)

## Source comparison
- Problem (`kogen-build` comment check, `This change adds comments in <path>: <reason>.`, `intent.md`, `KOGEN_SHAPE_REQUEST_INTENT=1`, `Silenced checks`, `Permitted comments`, `malformed comment permission`, `intent/silencing`, `@doc`): addressed in Intent prose, Decisions D2, and `acceptance.feature`.
- Need (apply commit `c974dc7ff7be7a29e7de0247b26fe995f0ccc6af` from `lab/no-comments` via `git fetch origin lab/no-comments` and `git diff --binary c974dc7ff7be7a29e7de0247b26fe995f0ccc6af^ c974dc7ff7be7a29e7de0247b26fe995f0ccc6af`, `git apply --3way` fallback, `go.mod`/`go.sum` `kogen-coordinator` bump, prompt rule and goldens, comment permission handling, approval card `Permitted comments`, living spec `@SHP-15`): addressed in Intent prose, Decisions D1–D3, and `acceptance.feature`.
- Acceptance (`go test -count=1 -v ./shape -run '^TestCommentPermissionRuleInShapingAndReviseInstructions$'`, `go test -count=1 -v ./shape -run '^TestCommentPermissionsInShapeAndApprove$'`, existing tests, and `sh spec/check.sh`): addressed in Intent prose, `## Tests`, and `acceptance.feature`.
- Earlier Intent adjustment (`living-spec-checked-by-every-build` scenario count 54 to 55): addressed in Decisions D3 and `protected-changes.json`.
- Omitted, conflicting or superseded: none.

## Tests
- Comment permission sentence pair in Shaper, Refine and Revise instructions and updated prompt goldens: run TestCommentPermissionRuleInShapingAndReviseInstructions in shape/policy_test.go (unit)
- Comment permission acceptance, request-carrying requirement, non-silencing boundary, malformed comment permission reporting including KOGEN_SHAPE_REQUEST_INTENT=1 approval, and Permitted comments approval card heading: run TestCommentPermissionsInShapeAndApprove in shape/silencing_test.go (integration)
- Living spec @SHP-15 promise, scenario and steps: run sh spec/check.sh (scenario)
- Existing shaping, approval, silencing, contract and unit behavior: existing configured format, compile, vet, go-test and spec checks pass unchanged (existing)

## Feasibility
- none
