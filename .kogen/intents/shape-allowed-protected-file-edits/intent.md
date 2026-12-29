# Shape allowed protected file edits

Slug: shape-allowed-protected-file-edits
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-allowed-protected-file-edits
Depends-on: kogen-coordinator/332a8550-0728-492a-af56-79e79c9cbe80, kogen-verification/db43ba17-6c0d-42b3-b3fd-b81d0ffd2863, kogen-review/9a4cbcbc-49d4-449d-b10c-4c7db287389e, kogen-build/7288518f-bfdd-49f5-bd1b-9e0dd6b0f1d1

### Problem

`kogen-shaping` routes protected-file requests through three broken paths: `shape/request_check.go` (`repairProtectedDemands`) strips protected-file edit sentences before shaping starts; `shape/static.go` (`applyReplacements`) writes `protected-changes.json` during Shape before Build can update tests; and `protected-changes.json` demands exact final bytes at Shape time, breaking tool-generated lockfiles.

### Need

Pin updated `kogen-coordinator`, `kogen-verification`, `kogen-review`, and `kogen-build` in `go.mod`/`go.sum`, retire `protected-changes.json` and earlier-file `patch` submissions (no legacy route), and implement Intent-declared protected-file allowances in Shape, Refine, Approve, and Contract Review:

- Remove `repairProtectedDemands` from `shape/request_check.go` and `shape/shape.go` so requests needing protected files reach model Shape intact (keeping `matchedProtectedPaths`); refuse malformed `This change edits protected ...` lines in `requestFindings`.
- Delete `shape/replacement_load.go` and `shape/replacement_load_test.go`; remove `applyReplacements`/`decodedReplacements` (`shape/static.go`) and `withReplacements`/`keptReplacements`/`withdrawsEveryReplacement`/`applyEarlierFilePatch`/earlier-file `patch` handling across `shape/shape.go`, `shape/history.go`, `shape/silencing.go`, `shape/checkorder.go`, `shape/refine.go`, `shape/policy.go`, and `shape/record.go` (reject `protected-changes.json`).
- Add `shape/protected_edits.go`:
  - `protectedEditsRequestProblems(root, slug, cfg, intent, request, rounds)` runs `project.ValidateProtectedEdits`, refuses any allowed path forbidden/negated by request or Q&A, and refuses allowing `project.ConfigPath` or `project.ModelsPath` unless asked for a config change.
  - `allowedProtectedCardLines(edits)` renders `Allowed protected edits` with `  - <path>: <reason>` lines.
- Wire validation into `shape/checkpackage.go` (`lintPackageWith`), `shape/checkorder.go`, `shape/refine.go`, `shape/history.go` (allow earlier Intent files via `This change edits protected file <path>: <reason>.` or delete via `This change retires <path>.`), `shape/picture_package.go`, and `shape/controls.go` (`controlsProtectedPaths` reads `project.ProtectedEdits`).
- In `shape/approve.go`, fail closed if `project.LoadIntent` fails, validate `project.ValidateProtectedEdits` on ordinary and Request Intents (`intent/protected_edits` on error), print `Allowed protected edits` on the card, and store `Approval.AllowedProtected` in `approvePublish`.
- In `shape/contract.go`, add optional-on-parse, required-in-schema `protected_edits` (`path`, `quote`, `why`) to Contract Review/Confirmation to reject allowances wider than the Request.
- Update `shape/prompts/shaper.md`, `shape/earlier_intents.go` (`closedShaperInstructions()` matching `shaper.md`), `shape/context.go`, and `shape/designref_test.go` (`TestShapeTaskTextWithoutCitedImages`), and regenerate ALL FOUR goldens (`shape/testdata/shaper_policy_golden.json`, `shape/testdata/prompts_golden.json`, `shape/testdata/defs_golden.json`, `shape/testdata/force_ordinary_golden.json`):
  - Teach Shape when to declare `This change edits protected file <path>: <reason>.` (only when needed without weakening checks) and when to omit it or report `blocked`.
  - Keep `printBlocked`'s `shape/protected_conflict` output and the five phrases in `shape/context.go` (`configured protect patterns`, `paths currently matched by those patterns`, `automatic baseline`, `Approval freezes this baseline`, `blocked`) intact.
- Update `spec/features/02-shaping.feature`, `spec/prose/02-shaping.md`, `spec/steps_test.go`, and `spec/cases_test.go` for `@SHP-11` and `@SHP-13` (requests naming protected files reach shaping intact without stripping demands) so `sh spec/check.sh` stays green.
- Update `consumes/kogen-coordinator/*_test.go`, `consumes/kogen-coordinator/README.md`, and affected `shape/*_test.go` (`request_check_test.go` adding `TestCheckRequestPreservesProtectedEdits`); add `shape/protected_edits_test.go` defining `TestProtectedEditsRequestProblems` and `TestAllowedProtectedCardLines`.

Unchanged: repo config, other Shape/Refine/Approve/Controls/Contract Review rules, `go build ./...`, `go vet ./...`, `go test ./...`, `go test ./consumes/...`, and `sh spec/check.sh`. Earlier Intents are history.

### Acceptance

Each fails on main and passes after, run from the repository root.

1. `shape/protected_edits.go` exists, `shape/replacement_load.go` is deleted, and `repairProtectedDemands`, `applyReplacements`, and `ProtectedDiff` are gone across `shape/`, `consumes/`, and `spec/`: `test -f shape/protected_edits.go && test ! -f shape/replacement_load.go && ! grep -rnE 'repairProtectedDemands|applyReplacements|ProtectedDiff' shape/ consumes/ spec/`
2. All three new tests and all four updated goldens pass: `grep -qE '^func TestProtectedEditsRequestProblems\(' shape/protected_edits_test.go && grep -qE '^func TestAllowedProtectedCardLines\(' shape/protected_edits_test.go && grep -qE '^func TestCheckRequestPreservesProtectedEdits\(' shape/request_check_test.go && go test -v -count=1 ./shape -run '^(TestProtectedEditsRequestProblems|TestAllowedProtectedCardLines|TestCheckRequestPreservesProtectedEdits|TestShaperPolicyGolden|TestPromptsAreByteEqualToTheElixirFunctions|TestDefinitionsMatchTheElixirDefinitions|TestShapeForceWireCompatibility)$'`


Landed prerequisites:
kogen-coordinator/332a8550-0728-492a-af56-79e79c9cbe80 484851cd2d186af5a6413e496271868371954707
kogen-verification/db43ba17-6c0d-42b3-b3fd-b81d0ffd2863 6d08f7bac6bce2e19716ff52eef8eb105ddcf2db
kogen-review/9a4cbcbc-49d4-449d-b10c-4c7db287389e 2c475a2afca0be1a27bf90985501c929079d430a
kogen-build/7288518f-bfdd-49f5-bd1b-9e0dd6b0f1d1 4b2592968cae990a5baf1f555fec78901929346d
