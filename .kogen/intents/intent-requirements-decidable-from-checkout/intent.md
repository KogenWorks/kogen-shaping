# Make Intent requirements decidable from checkout

Slug: intent-requirements-decidable-from-checkout
Model: not applicable — stateless checks on review payloads, request literals, blocked paths and prompt text
Acceptance:
- .kogen/intents/intent-requirements-decidable-from-checkout/acceptance.feature
- features/steps/intent-requirements-decidable-from-checkout__steps.js

An Intent that Shape publishes must be decidable from the checkout and the Intent itself, because the Review reads only the checkout.

After this change:
1. When a request makes the content of a file outside the repository the requirement, the Intent states what must be true afterwards in its own words, taken from the request's description. It may name the outside file as a convenience for the Build; it does not make the file's bytes the requirement or an acceptance expectation.
2. The contract review and its confirmation (`shape/contract.go`) report a requirement in `intent.md` or an acceptance expectation in `acceptance.feature` or a listed step file that can be decided only by reading a file outside the checkout. Kogen checks only that the quoted text exists in the cited candidate file and that the outside file and reason are non-empty, then sends evidenced findings to confirmation. A confirmed finding refuses the candidate without publishing, quoting the Intent or acceptance text, naming the outside file, and telling the shaper to state the requirement from the request or to report that it cannot. A refuted finding publishes the package as today.
3. When the request gives nothing to state the requirement from (only "apply that file"), Shape ends without publishing a package, and its reason names the outside file and says the request must carry the content itself.
4. A request that mentions an outside path only as background or evidence is not refused for it: this is judged by the contract review and confirmation model, not by a path pattern on the finding, and when unsure it reports nothing as today.
5. The required-literals check (`shape/literal_required.go` and `shape/literal.go`) does not force an outside file's path from a code span into the package as a required value when the Intent states the requirement in its own words.
6. The shaper's instructions (`shape/prompts/shaper.md`, with regenerated `shape/testdata/prompts_golden.json` and `shape/testdata/shaper_policy_golden.json`) and the contract reviewer's instructions (`shape/contract.go`) each state plainly that requirements must be decidable from the checkout and the Intent and that the Review reads only the checkout.

## Decisions
- Contract review and confirmation add an outside-checkout finding for any requirement in intent.md or acceptance expectation in acceptance.feature or a listed step file that can be decided only by reading a file outside the checkout; Kogen checks only that the quoted text exists in the cited candidate file and that the outside file and reason are non-empty, sends evidenced findings to confirmation, refuses confirmed findings quoting the Intent text, naming the outside file and saying how to correct it, and publishes when refuted. (decision: D1, round 1) (constraint: Keep the new top-level array field on submit_contract_review required in contractReviewSchema for strict tool schemas and optional when omitted by existing callers so existing tests stay green) (constraint: Do not use a path pattern to refuse an outside path mentioned only as background or evidence; rely on the contract review and confirmation model judgment) (evidence: shape/contract.go; shape/contract_check_test.go; shape/strict_schema_test.go) (source: request)
- The required-literals check skips host and parent-traversal paths outside the checkout in backtick code spans in requestLiterals and instructs the literal-check model to mark outside-checkout file paths informal when the Intent states the requirement in its own words without that path, while preserving required product literals and URL route paths. (decision: D2, round 1) (constraint: Keep URL route paths, repository-relative paths and other product code-span literals required) (evidence: shape/literal_required.go; shape/literal.go; shape/literal_required_test.go; shape/literal_test.go) (source: request)
- When a request gives nothing to state the requirement from (only to apply an outside file), Shape accepts a submit blocked report naming the outside-checkout path and reason, exits nonzero without publishing a package, and prints a reason naming the file and stating that the request must carry the content itself, while keeping existing protected-file conflict behavior for repository-relative paths. (decision: D3, round 1) (constraint: Keep rejecting unprotected repository-relative paths in blocked reports and preserve shape/protected_conflict output for protected files) (evidence: shape/shape.go; shape/shape_test.go; shape/policy.go) (source: request)
- Update shape/prompts/shaper.md and contractReviewInstructions in shape/contract.go to state plainly that requirements must be decidable from the checkout and the Intent and that the Review reads only the checkout, and regenerate shape/testdata/prompts_golden.json and shape/testdata/shaper_policy_golden.json. (decision: D4, round 1) (constraint: Regenerate prompt and policy goldens via go test ./... -update rather than hand-editing hashes) (evidence: shape/prompts/shaper.md; shape/policy_golden_test.go; shape/policy_test.go; shape/contract.go) (source: request)

## Proof size
Acceptance uses a small Go test harness compiled into package `shape` via `go test -overlay` (the same mechanism used by `failure-mode-assertion-accepts-step-keyword`) because scripted-provider contract review and confirmation runs, required-literals checks, blocked-report validation, and rendered shaper and contract reviewer instructions are internal to package `shape` and cannot be observed through the standalone CLI without live provider calls.

## Source comparison
- Addressed: Intent states requirements in its own words from the request rather than making an outside file's bytes the requirement (Need 1; D4; scenario 4).
- Addressed: Contract review and confirmation report, verify, and refuse confirmed outside-checkout requirements quoting the Intent text, naming the outside file, and telling the shaper how to correct it; refuted findings publish as today (Need 2, Need 4; Acceptance bullets 1-2; D1; scenarios 1-2).
- Addressed: Outside-only requests with nothing to state the requirement from end without a package, naming the file and stating that the request must carry the content itself (Need 3; D3; scenario 5).
- Addressed: Required-literals check does not force an outside file path from a code span into the package when the Intent states the requirement in its own words (Need 5; Acceptance bullet 3; D2; scenario 3).
- Addressed: Shaper and contract reviewer instructions state checkout-only decidability and that Review reads only the checkout (Need; Acceptance bullet 4; D4; scenario 4).
- Addressed: Repository configured checks pass via `.kogen/project.yaml` checks (`format`, `compile`, `vet`, `go-test`) (Acceptance bullet 5).
- Background problem quote preserved verbatim from the request: Shape then publishes an Intent whose requirement is that sentence. Shape itself never read the file and says so in the same Intent (and the Review cannot read outside the checkout).
- Omitted: none.

## Tests
- Confirmed outside-checkout finding refuses publication with quote, outside file and correction guidance: scenario 1 of acceptance.feature and Go test in shape/contract_check_test.go (integration)
- Refuted outside-checkout finding runs confirmation and publishes the package: scenario 2 of acceptance.feature and Go test in shape/contract_check_test.go (integration)
- Outside-checkout path in a request code span is not forced by required literals while product code-span literals stay required: scenario 3 of acceptance.feature and table-driven cases in shape/literal_required_test.go (unit)
- Shaper and contract reviewer instructions state checkout-only decidability and golden tests match: scenario 4 of acceptance.feature and tests in shape/policy_test.go and shape/policy_golden_test.go (unit)
- Outside-only blocked report ends without publishing a package while unprotected in-repo paths remain rejected: scenario 5 of acceptance.feature and Go test in shape/shape_test.go (integration)
- Repository configured checks remain green: configured checks format, compile, vet and go-test in .kogen/project.yaml (existing)

## Feasibility
- none
