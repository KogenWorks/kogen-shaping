# Name KOGEN_CAPTURE_DIR in design-reference rule

Slug: design-reference-rule-names-capture-folder
Model: not applicable — stateless rule text in designReferenceProblems with no state transitions
Acceptance:
- .kogen/intents/design-reference-rule-names-capture-folder/acceptance.feature
- features/steps/design-reference-rule-names-capture-folder__steps.js

In `shape/designref.go`, `designReferenceProblems` returns a rule line at the top of every refusal when a request cites images under `.kogen/local/knowledge/cited/`. Currently its `capture` clause says only `(a file name, no path)` and omits where that file must be written.

After this change:
1. One definition in `shape/designref.go` states the whole contract of `capture`: it is the name of a PNG (a file name, no path) that an acceptance scenario of this Intent leaves in the directory named by the environment variable `KOGEN_CAPTURE_DIR` during the acceptance run, and `Review` compares that file with the picture.
2. That same rule line reaches the shaper wherever it is shown today (every refusal returned by `designReferenceProblems` through Shape's check-package gate).
3. No new refusal is added: which steps or scripts write the file is the shaper's choice and is not checked by text matching.
4. A valid `kogen-design-reference` block in `intent.md` continues to return no lines, and every existing refusal line after the first rule line (missing entry, wrong sha256, blank governs, capture with a path, two blocks, unclosed block) stays unchanged.

## Decisions
- Define the design-reference rule line once in shape/designref.go and update its capture clause to state that capture names a PNG left by an acceptance scenario of this Intent in the directory named by the environment variable KOGEN_CAPTURE_DIR during the acceptance run, which Review compares with the picture (decision: D1, round 1) (constraint: Keep one single definition of the rule line used by every refusal returned by designReferenceProblems) (constraint: Add no new refusal and do not inspect step or script text for capture writes) (constraint: Keep a valid kogen-design-reference block returning no lines and keep every existing refusal line after the first rule line unchanged) (evidence: shape/designref.go; shape/designref_test.go; shape/checkpackage.go; shape/approve.go) (source: request)

## Proof size
Acceptance uses a small Go test harness compiled into package `shape` via `go test -overlay` because `designReferenceProblems` and scripted-provider Shape runs are internal to package `shape` and cannot be observed directly through the standalone CLI without live provider calls.

## Source comparison
- Addressed: updating the rule line in `shape/designref.go` (`designReferenceProblems`) from one definition so it states the full `capture` PNG contract naming `KOGEN_CAPTURE_DIR`, `acceptance` and `Review` (D1; Need; Acceptance item 1).
- Addressed: keeping a valid `kogen-design-reference` block returning no lines and adding no new refusal or text-matching check on step or script files (D1; Need; Acceptance item 2).
- Addressed: keeping every existing refusal line after the first rule line (missing entry, wrong sha256, blank governs, capture with a path, two blocks, unclosed block) unchanged (D1; Acceptance item 3).
- Preserved non-secret literals: `kogen-design-reference`, `capture`, `shape/designref.go`, `designReferenceProblems`, `KOGEN_CAPTURE_DIR`, `"capture": "listening.png"`, `listening.png`, `mkdtemp`, `no kept acceptance capture matches`, `Kept acceptance captures: none`, `intent.md`, `acceptance`, `Review`.
- Omitted: none; `designReferenceCardLines` in `shape/designref.go` and `shape/approve.go` displays only referenced file names with no rule line, and no prompt file describes the block.

## Tests
- Missing kogen-design-reference block returns a first rule line containing KOGEN_CAPTURE_DIR, acceptance and Review and stating the capture PNG contract: scenario 1 of acceptance.feature and table-driven case in shape/designref_test.go (unit)
- Shape returns that same rule line to the shaper in refusal feedback: scenario 1 of acceptance.feature and check-package test in shape/designref_test.go (integration)
- Valid kogen-design-reference block returns no lines: scenario 2 of acceptance.feature and existing valid case in shape/designref_test.go (regression)
- Existing refusal lines for missing entry, wrong sha256, blank governs, capture with a path, two blocks and unclosed block stay unchanged after the first rule line: scenario 3 of acceptance.feature and table-driven cases in shape/designref_test.go (regression)

## Feasibility
- none
