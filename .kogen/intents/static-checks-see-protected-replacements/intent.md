# Run static checks with protected replacements

Slug: static-checks-see-protected-replacements
Model: not applicable — applying and restoring protected replacement rows in the static-check copy has no multi-step state machine
Acceptance:
- .kogen/intents/static-checks-see-protected-replacements/acceptance.feature
- features/steps/static-checks-see-protected-replacements__steps.js
- features/steps/static-checks-see-protected-replacements__driver/observe_test.go.txt

Configured static checks run on the candidate tree from `repo.Tree(head, nil)` (via `(*shaping).staticChecks` and `approveStaticChecks`) with every replacement row from `.kogen/intents/<slug>/protected-changes.json` (produced by `withReplacements`) written into the prepared check directory, without writing to the checkout. Replaced paths count as shaped files so failures caused only by a replacement are attributed and refused with the check's output lines, and kept copies restore replaced files so later rounds see only the current content while preserving diff-based reuse. `approveStaticChecks` runs the same preparation when no recorded result is reused, and packages with no or undecodable `protected-changes.json` run unchanged. Check commands, limits, other outcomes, `replacementLoadCheck`, and Build's rule against editing acceptance files remain unchanged.

## Decisions
- Apply every decoded row of the Intent's protected-changes.json (after bytes at path) into the prepared static-check copy inside staticGateRunner.run after preparing the fresh or diff-updated copy and before any check or base run, without writing to the checkout. (decision: D1, round 1) (constraint: The checkout file is never written by static checks.) (constraint: Both Shape and approveStaticChecks share this preparation through staticGateRunner.run.) (evidence: shape/static.go; shape/shape.go; shape/history.go; shape/approve.go) (source: request)
- Include every applied replacement path in the shaped file set of staticGateRunner.run so the base run removes it, failures caused only by the replacement are recorded as attributable and refused naming the path and check output lines, and a passing replacement reuses its pass on an unchanged candidate tree. (decision: D2, round 1) (constraint: A replaced path is removed during the base run alongside the Intent's own shaped files.) (constraint: Existing check commands, limits, replacementLoadCheck, and Build's acceptance-file protection remain unchanged.) (evidence: shape/static.go; shape/static_input_reuse.go; shape/replacement_load.go) (source: request)
- Restore every replaced path in the prepared copy back to its pre-replacement tree content before staticGateRunner.run returns so a kept copy never retains an earlier round's replacement and still verifies for diff-based reuse when a replacement changes or is removed. (decision: D3, round 1) (constraint: A kept copy must verify against its candidate tree on the next round without falling back to a fresh copy.) (evidence: shape/static.go; shape/static_prepared_copy_test.go) (source: request)
- Treat a missing protected-changes.json or one whose rows are not decodable (invalid JSON, invalid base64, or unsafe path) as having no replacements to apply so static checks run unchanged while the undecodable proposal continues to be reported by its own checks. (decision: D4, round 1) (constraint: Validate and decode all rows before writing any replacement file into the prepared copy.) (evidence: shape/static.go; shape/replacement_load.go; shape/history.go) (source: request)

## Source comparison
- Addressed: writing every `after` row of `.kogen/intents/<slug>/protected-changes.json` (created by `withReplacements`) into the prepared copy in `staticGateRunner.run` (called from `(*shaping).staticChecks` on `repo.Tree(head, nil)` and from `approveStaticChecks`) before any check or base run without writing the checkout (D1; Scenario "A failing replacement is refused in round 1 and passes on the kept copy in round 2").
- Addressed: counting replaced paths as shaped files so the base run omits them and replacement-only failures are recorded as `attributable` and refused naming the check, path, and check output lines including `features/steps/old__driver/check.exs` and `check.exs:2:2 String "Alpha" appears 3 times` (D2; Scenario "A failing replacement is refused in round 1 and passes on the kept copy in round 2").
- Addressed: kept copy never retains an earlier round's replacement when updated or removed and continues to reuse the kept copy by diff (D3; Scenarios "A failing replacement is refused in round 1 and passes on the kept copy in round 2" and "Removing a replacement in round 2 restores the original file on the kept copy").
- Addressed: `approveStaticChecks` with no recorded static result runs the same preparation and refuses the same package, while reusing a recorded result for the identical package as today (D1; Scenario "Approving a package with no recorded static result refuses a failing replacement").
- Addressed: passing replacement publishes with outcome `checked` after starting the check once (D2; Scenario "A passing replacement is published after starting the check once").
- Addressed: packages without `protected-changes.json` or with undecodable rows run unchanged (D4; Scenario "An undecodable protected-changes.json does not break static checks").
- Addressed: earlier Intents `k-shape-artifact-static-checks`, `shape-approve-exact-protected-file-replacements`, and `shape-static-checks-overlap-model-checks` have no scenarios made false; check commands, limits, `replacementLoadCheck`, and Build's acceptance-file protection remain unchanged.

## Tests
- Failing protected replacement is refused as attributable with check output and checkout untouched: scenario "A failing replacement is refused in round 1 and passes on the kept copy in round 2" and shape/static_test.go (integration)
- Updated replacement in a later round passes on the reused kept copy and publishes with outcome checked: scenario "A failing replacement is refused in round 1 and passes on the kept copy in round 2" and shape/static_prepared_copy_test.go (integration)
- Removed replacement in a later round restores the tree content on the reused kept copy: scenario "Removing a replacement in round 2 restores the original file on the kept copy" and shape/static_prepared_copy_test.go (integration)
- Approving a package with no recorded static result refuses a failing replacement with the check output: scenario "Approving a package with no recorded static result refuses a failing replacement" and shape/static_test.go (integration)
- Passing replacement is published after starting the configured check once: scenario "A passing replacement is published after starting the check once" (scenario)
- Missing or undecodable protected-changes.json runs static checks as today without error: scenario "An undecodable protected-changes.json does not break static checks" and shape/static_test.go (unit)

## Proof size
A small Go test-overlay driver (`features/steps/static-checks-see-protected-replacements__driver/observe_test.go.txt`) is required because no existing step file or CLI flag can run a scripted Shape session, a scripted Approve call without a recorded static result, and a direct `staticGateRunner` kept-copy removal check over a synthetic project with an earlier Intent and `protected-changes.json`. The driver compiles once with `go test -c -vet=off -overlay ./shape` and runs the five focused cases in one process.

## Feasibility
- none
