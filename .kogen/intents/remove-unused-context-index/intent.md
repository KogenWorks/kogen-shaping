# Remove unused context index and excerpt code

Slug: remove-unused-context-index
Model: not applicable — pure removal of unused context index and excerpt helpers with no state transitions
Acceptance:

Remove the unused checkout context index and excerpt implementation and its obsolete tests in `kogen-shaping` only. Normal `Shape` and `Refine` entries (`shape/shape.go` and `shape/refine.go`) use `Navigation` (`shape/conversation.go`) and `contextBlocks` (`shape/context.go`), leaving `BuildContextIndex`, `Excerpt`, `ExcerptOf`, and their supporting types and helpers with no production callers in this repository.

Retired routes and obsolete tests to remove:
- In `shape/context.go`: remove `Signature`, `Signature.json`, `SignaturePage`, `ContextEntry`, `ContextEntry.json`, `ContextIndex`, `DirectoryCount`, `ContextOptions`, `signaturePageLimit`, `BuildContextIndex`, `stepPattern`, `declarationPattern`, `signatures`, `excerptBytes`, `Excerpt`, and `ExcerptOf`, together with any imports they leave unused (`regexp`, `sort`, `git`), and update the file header comment to describe the remaining context helpers.
- Delete the orphaned test file `shape/draft_authority_test.go` (whose sole test `TestContextKeepsUnapprovedDraftWithoutScopeAuthority` calls only `BuildContextIndex`; live unapproved-draft recovery and protection separation remain covered by `shape/recovery_protection_test.go`).
- In `shape/context_test.go`: remove `renderExcerpt`, `TestExcerptWindowsPreserveAdjacentLineAndUTF8ByteBounds`, `TestExcerptWindowsDoNotInventALineAfterTheSourceFinalNewline`, `TestExcerptStartsFiveLinesBeforeTheFirstMatch`, `TestContextIsIndexFirstAndExcerptsRetainExactFrozenProvenance`, `TestContextIndexOwnershipSkipsAndDirectories`, and `TestContextIndexPagesLongSignatureLists`, together with the unused `encoding/json` import. Keep every remaining test in `shape/context_test.go`, including `TestRevisionFollowsTheCheckoutWithoutTouchingTheRealIndex`, `TestContextBlocksCarryTheContractsAndEarlierRounds`, `TestNavigationHasFixedShapeAcrossEmptySmallAndLargeCandidateTrees`, and the `ExitCode` and `ShellQuote` tests relied on by earlier Intents `exit-code-wrapped-errors-tested` and `shell-quote-metacharacter-tests`.
- In `shape/refine_test.go`: update `TestRefineLargeRepositoryUsesNavigationAndKeepsCompleteOwnedAuthority` to use the literal `200` in place of the removed `signaturePageLimit` constant.

Preserved behavior and boundaries:
- Preserve actual context delivery (`Navigation`, `contextBlocks`, `ContextMeasure`, `ContextSelection`, `selectionEvent`, `contextRetrieval`, `ShaperInstructions`), file access, protected-file handling, and original-byte behavior, as well as the exported `contract/` API and prompt goldens.
- No other repository is changed, read, or needed; the synthetic step harness in the `kogen` repository is out of scope and handled separately by `drop-context-index-consumer-steps`.

## Decisions
- Remove the unused checkout context index and excerpt symbols from shape/context.go while keeping Navigation, contextBlocks, ContextMeasure, ContextSelection, selectionEvent, contextRetrieval, and ShaperInstructions intact (decision: D1, round 1) (constraint: Remove BuildContextIndex, Excerpt, ExcerptOf, ContextIndex, ContextEntry, ContextOptions, DirectoryCount, Signature, SignaturePage, signaturePageLimit, stepPattern, declarationPattern, signatures, and excerptBytes from shape/context.go) (constraint: Keep Navigation, contextBlocks, ContextMeasure, ContextSelection, selectionEvent, contextRetrieval, ShaperInstructions, file access, protected-file handling, and original-byte behavior unchanged) (evidence: shape/context.go; shape/conversation.go; shape/shape.go; shape/refine.go; contract/README.md) (source: request)
- Delete the orphaned test file shape/draft_authority_test.go, remove only the obsolete index and excerpt tests from shape/context_test.go, and replace signaturePageLimit with 200 in shape/refine_test.go (decision: D2, round 1) (constraint: Keep all remaining tests in shape/context_test.go including the ExitCode, ShellQuote, Navigation, CurrentRevision, and contextBlocks tests) (constraint: Make no changes to any other repository or to earlier Intents' files) (evidence: shape/draft_authority_test.go; shape/context_test.go; shape/refine_test.go; shape/recovery_protection_test.go) (source: request)
- Verify this pure removal with one-time absence proofs in intent.md and the repository's configured checks, with empty Acceptance: and no acceptance.feature or step files (decision: D3, round 1) (constraint: Each one-time proof command exits 0 when the removed symbols or orphaned test file are absent and nonzero while they remain present) (constraint: All configured checks (format, compile, vet, go-test) pass after removal) (evidence: shape/onetime.go; shape/context.go; shape/context_test.go; shape/draft_authority_test.go) (source: request)

## Source comparison
- addressed: Request Problem/Need/Acceptance to trace `Shape` and `Refine` callers in `kogen-shaping` (at commit `e799bd641fcf4b3db1fa76eb953c8900ec1b8fba` and current HEAD) and remove `BuildContextIndex`, `ExcerptOf`, and the unused index/excerpt machinery and obsolete tests (`shape/context.go`, `shape/context_test.go`, `shape/draft_authority_test.go`, `shape/refine_test.go`), covered by prose, D1, D2, and `## One-time proofs`.
- addressed: Request Acceptance to preserve actual context delivery (`Navigation`, `contextBlocks`), file access, protected-file handling, and original-byte behavior and pass all configured checks (`format`, `compile`, `vet`, `go-test`), covered by prose, D1, D3, and `## Tests`.
- addressed: Request scope boundary excluding the `kogen` repository and its `drop-context-index-consumer-steps` item, preserved in prose and D2.
- omitted: none.
- conflicting: none.
- superseded: none.

## One-time proofs
- removed context index and excerpt symbols are absent from Go packages: `! grep -rnE '\b(BuildContextIndex|Excerpt|ExcerptOf|ContextIndex|ContextEntry|ContextOptions|DirectoryCount|SignaturePage|signaturePageLimit|stepPattern|declarationPattern|excerptBytes)\b|\btype Signature struct\b|\bfunc signatures\(' shape contract cmd consumes`
- obsolete index and excerpt tests are absent from shape tests: `! grep -rnE '\b(renderExcerpt|TestExcerptWindowsPreserveAdjacentLineAndUTF8ByteBounds|TestExcerptWindowsDoNotInventALineAfterTheSourceFinalNewline|TestExcerptStartsFiveLinesBeforeTheFirstMatch|TestContextIsIndexFirstAndExcerptsRetainExactFrozenProvenance|TestContextIndexOwnershipSkipsAndDirectories|TestContextIndexPagesLongSignatureLists|TestContextKeepsUnapprovedDraftWithoutScopeAuthority)\b' shape`
- orphaned draft authority test file is absent: `test ! -e shape/draft_authority_test.go`

## Tests
- Preserved context delivery, file access, protected-file handling, and original-byte behavior: existing tests in `shape/context_test.go`, `shape/shape_test.go`, `shape/refine_test.go`, `shape/recovery_protection_test.go`, and `contract/` via configured `go-test` (existing)
- Large-repository navigation test without removed `signaturePageLimit` constant: update `TestRefineLargeRepositoryUsesNavigationAndKeepsCompleteOwnedAuthority` in `shape/refine_test.go` to use literal `200` (integration)
- Absence of removed index/excerpt symbols, obsolete tests, and orphaned `shape/draft_authority_test.go`: verified by `## One-time proofs` and configured checks `format`, `compile`, `vet`, and `go-test` (existing)

## Feasibility
- none
