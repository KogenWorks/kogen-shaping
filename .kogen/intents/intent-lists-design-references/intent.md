# Require design references in Intents

Slug: intent-lists-design-references
Model: not applicable — stateless validation of intent text against cited image files and approval card rendering
Acceptance:
- .kogen/intents/intent-lists-design-references/acceptance.feature
- features/steps/intent-lists-design-references__steps.js
- features/steps/intent-lists-design-references__driver/main.go

When `.kogen/local/knowledge/cited/` holds image files at Shape time, `intent.md` must carry one fenced block with the info string `kogen-design-reference`, structured like the `kogen-locked-copy` block of the Review module: a JSON array with one object per image file in the folder. Each object has `file` (the file name), `sha256` (lowercase hex SHA-256 of the file bytes), `governs` (non-blank plain sentence; nothing checks its wording beyond non-blank) and `capture` (file name only, no path). A proposal missing the block, missing an entry for a cited image file, or supplying a wrong `sha256` is refused with feedback naming the offending file(s). The approved Intent hash covers the block, and the approval card lists the design-reference file names. Shaping when `.kogen/local/knowledge/cited/` does not exist or holds no image files, every other refusal, the Intent format outside this block, and the knowledge files themselves stay unchanged.

## Decisions
- Validate a single kogen-design-reference fenced JSON array block in intent.md during deterministic package checks whenever .kogen/local/knowledge/cited/ holds image files, requiring one object per image file with file, sha256, non-blank governs, and a bare file-name capture with no path. (decision: D1, round 1) (constraint: Nothing checks the wording of governs except that it is not blank.) (constraint: No new setting, flag, or environment variable.) (evidence: shape/checkpackage.go; shape/checkorder.go; shape/common.go) (source: request)
- Refuse any proposal that omits the block, omits an entry for a cited image file, or supplies a wrong sha256, with feedback that names each offending file and does not name valid files. (decision: D2, round 1) (evidence: shape/checkpackage.go; shape/checkorder.go; cmd/kogen-shape/main.go) (source: request)
- Keep shaping unchanged when .kogen/local/knowledge/cited/ does not exist or holds no image files, and keep every other refusal, the Intent format outside this block, and the knowledge files themselves unchanged. (decision: D3, round 1) (constraint: No change when .kogen/local/knowledge/cited/ is absent or holds no image files.) (evidence: shape/checkpackage.go; shape/context.go) (source: request)
- Store the kogen-design-reference block in intent.md so the approved Intent hash covers it, and list the design-reference file names on the approval card rendered by shape.Approve. (decision: D4, round 1) (evidence: shape/approve.go; shape/onetime.go) (assumption: The approval card lists the design-reference file names under a Design references heading only when the Intent contains a kogen-design-reference block.) (source: request)

## Source comparison
- Addressed: `.kogen/local/knowledge/cited/` image discovery, single `kogen-design-reference` fenced JSON array block (like `kogen-locked-copy`) with `file`, `sha256`, non-blank `governs` (wording unchecked), and path-free `capture` (D1).
- Addressed: refusal naming missing or mismatched files without naming valid files, exercised through `cmd/kogen-shape` with the request's cited image examples in `acceptance.feature` (D2).
- Addressed: unchanged shaping when the folder is absent or holds no image files, unchanged other refusals, unchanged Intent format outside the block, and unchanged knowledge files (D3).
- Addressed: approved Intent hash covering the block and approval card listing the design-reference file names (D4, `acceptance.feature`).

## Proof size
`features/steps/intent-lists-design-references__driver/main.go` is a minimal Go driver because `cmd/kogen-shape` invokes `shape.Shape` while `shape.Approve` (which renders the approval card) has no standalone CLI executable in this repository.

## Tests
- Missing kogen-design-reference block or missing cited image entries are refused naming each missing file: standalone cmd/kogen-shape acceptance scenario and unit tests for cited-image validation (scenario)
- Valid kogen-design-reference block with matching SHA-256 hashes is accepted and persisted in intent.md: standalone cmd/kogen-shape acceptance scenario (scenario)
- Wrong sha256 for one cited image is refused naming only the mismatched file: standalone cmd/kogen-shape acceptance scenario and unit test (scenario)
- Blank governs, path in capture, duplicate entries, and multiple blocks are refused while arbitrary non-blank governs text is accepted: unit tests in shape (unit)
- Absence of .kogen/local/knowledge/cited/ or a folder with no image files leaves shaping unchanged: standalone cmd/kogen-shape acceptance scenario and unit test (scenario)
- Approval card lists the design-reference file names and the approved Intent hash covers the block: shape.Approve acceptance scenario and unit test (integration)

## Feasibility
- none
