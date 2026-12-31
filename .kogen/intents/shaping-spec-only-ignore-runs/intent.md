# Switch shaping to runs and ignore kogen runs

Slug: shaping-spec-only-ignore-runs
Model: not applicable — a path update with no state or interacting rules
Acceptance:
- .kogen/intents/shaping-spec-only-ignore-runs/acceptance.feature
- features/steps/shaping-spec-only-ignore-runs__steps.js
- features/steps/shaping-spec-only-ignore-runs__driver/main.go

Apply the minimal spec-only path update to `kogen-shaping`: it stops globbing `.kogen/intents/*/intent.md`, uses `.kogen/runs/` for draft recovery and preflight prefix checks, and ignores `.kogen/runs/` in Git.

Changes:

1. `shape/checkpackage.go`: drop the `.kogen/intents/*/intent.md` glob in `lintStepOwnership`.
2. `shape/draft_refusal.go`: drop that glob in `draftOwnedPaths` and switch `draftRecovery` to `.kogen/runs/`.
3. `shape/preflight.go`: switch the `other` prefix check from `.kogen/intents/` to `.kogen/runs/`.
4. `shape/refine.go`: drop the glob in `otherIntentAcceptance`.
5. `shape/shared_helpers.go`: drop the glob in `otherIntentStepFiles`.
6. `shape/stepownership.go`: drop the globs in `sharedStepCollision` and `bindingCollision`.
7. `.gitignore`: add `.kogen/runs/` right after `.kogen/local/`.

Every Go package compiles (`go test -run=^$ ./...`), and the `cmd/kogen-shape`, `cmd/shapebench` and `consumes/*` tests pass.

## Decisions
- Dropping each named glob removes the comparison with other Intents that it fed: delete the code left with nothing to compare (`sharedStepCollision`, `bindingCollision` and the step-binding loader only it uses, `otherIntentAcceptance`, `otherIntentStepFiles`) with its callers, tests and test seams, and keep the step file namespace rule of `lintStepOwnership`. (decision: D1, round 1) (evidence: shape/stepownership.go; shape/approve.go; shape/preflight.go; shape/refine.go; shape/shared_helpers.go) (source: request)
- Preflight and revision allow uncommitted files under `.kogen/runs/`, so an uncommitted file in another folder under `.kogen/intents/` is now blocked by `dirty_tree`; this Intent's own folder, its Acceptance files and provided files stay allowed, and the spec under `spec/` changes to say so. (decision: D2, round 1) (evidence: shape/preflight.go; spec/prose/04-approval.md) (source: request)
- Only the named paths move: `draftRecovery` advises deleting `.kogen/runs/<slug>/`, while draft files stay where `project.IntentDir` puts them and other readers of `.kogen/intents/` are unchanged. (decision: D3, round 1) (evidence: shape/draft_refusal.go; go.mod) (assumption: the recovery advice should name .kogen/runs/ although the pinned coordinator still places drafts under .kogen/intents/) (source: request)

## Source comparison
- Changes 1 and 4 to 6 (drop the globs): addressed by the change list, D1 and the one-time proof.
- Change 2 (`draftOwnedPaths`, `draftRecovery`): addressed by the change list, D1, D3 and the draft recovery scenario.
- Change 3 (`other` prefix): addressed by D2 and the two preflight scenarios.
- Change 7 (`.gitignore`): addressed by the Git ignore scenario.
- Acceptance lines (compile, `cmd/kogen-shape`, `cmd/shapebench`, `consumes/*`, `.gitignore`): addressed by the first scenario. The `shape` tests and the spec that assert the removed behaviour are also updated, because the configured checks run them.

## Tests
- Preflight allows uncommitted files under `.kogen/runs/` and blocks another folder under `.kogen/intents/`: update `TestPreflightDirtyTree` in `shape/preflight_test.go`, and PRE-1 and PRE-5 in `spec/prose/04-approval.md`, `spec/features/04-approval.feature`, `spec/cases_test.go` and `spec/steps_test.go` (integration)
- Draft recovery advice names `.kogen/runs/<slug>/`: add an assertion on the `draftRecovery` lines in `shape/recovery_protection_test.go` (unit)
- Another Intent's step list no longer removes recovery ownership: update `TestShapeRecoveryContextKeepsFrozenProtectionSeparate` in `shape/recovery_protection_test.go` and the `shared helper` case of `TestShapeRestoresOnlyExactOwnedDraftHelpers` in `shape/recovery_custody_test.go` (integration)
- Another Intent's list no longer makes a step file uneditable in revision: update `TestRefineRejectsProtectedAndSharedStepEditsWithoutChangingThePackage` in `shape/refine_test.go` (integration)
- Cross-Intent step file and binding refusals are removed: delete `TestSharedStepApprovalAndPreflight` and the `TestBinding*` tests with their fixture in `shape/stepownership_test.go`, and the binding memo wrapper in `shape/node_memo_test.go` (existing)
- Git ignores `.kogen/runs/`: the acceptance scenario on `.gitignore` (scenario)

## Proof size
The driver in `features/steps/shaping-spec-only-ignore-runs__driver/main.go` is needed because this repository has no command that runs `shape.Preflight` or `shape.Approve`; it calls only those two exported functions.

## One-time proofs
- cross-Intent globs are gone: `! git grep -nF '.kogen/intents/*/intent.md' -- shape ':!*_test.go'`

## Feasibility
- none
