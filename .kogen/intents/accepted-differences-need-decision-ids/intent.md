# Require decision IDs for accepted differences

Slug: accepted-differences-need-decision-ids
Model: not applicable — stateless checks and texts about one Intent block
Acceptance:
- .kogen/intents/accepted-differences-need-decision-ids/acceptance.feature
- features/steps/accepted-differences-need-decision-ids__steps.js
- features/steps/accepted-differences-need-decision-ids__driver/observe_test.go.txt

`judgeDesignReferences` in `shape/designref.go` authorizes `accepted_differences` when its request words occur in the request or an answer, so generic boilerplate such as "leave everything else as it is today" lets Shape excuse unapproved visual defects and publish a ready Intent. After this change only an accepted decision ID from the omissions section of `.kogen/local/knowledge/shape.md` authorizes a difference.

The change already exists as one commit on branch `lab/accepted-differences-20261225` of this repository (commit `f63c733672b4f1616b4edfe47d2e894747a80398`). Fetch that branch and apply its single commit to the working tree uncommitted. It touches `shape/designref.go`, `shape/contract_picture.go` and `shape/designref_test.go`. The Decisions below state what it must do.

## Decisions
- In `shape/designref.go`, the request field of `accepted_differences` objects in `kogen-design-reference` blocks is replaced with `decision`, so an object holds exactly two non-blank strings, `difference` and `decision`; saidIn and the stale request-matching comments on `designReferenceProblems` and `judgeDesignReferences` are removed. (decision: D1, round 1) (evidence: shape/designref.go) (source: request)
- Verified decision IDs and titles are parsed from `.kogen/local/knowledge/shape.md` only under level-2 headings containing omission and none of retired, superseded, or rejected, case-insensitive, skipping code fences and stopping at level-1 or other level-2 headings, from each level-3 heading with a non-blank title ending with accepted decision or confirmed decision and one ID token in parentheses; proposed or fenced entries, other sections including product decisions and Brand, and a missing file yield no ID. (decision: D2, round 1) (constraint: The ID token is letters, digits, dot, underscore, or hyphen, with an optional revision number) (evidence: shape/designref.go; shape/context.go) (source: request)
- `judgeDesignReferences` and `designReferenceProblems` read `.kogen/local/knowledge/shape.md` at most once and only when valid `accepted_differences` exist, matching strictly by recorded ID and never by prose words; judging an Intent without `accepted_differences` never reads `.kogen/local/knowledge/shape.md`. (decision: D3, round 1) (evidence: shape/designref.go; shape/checkpackage.go) (source: request)
- An entry with a non-blank `difference` and a missing or blank `decision`, legacy request objects included, is refused by a line with `- `, the file name and `: accepted_differences` that names the difference, states it has no decision ID, and says to record an accepted Studio decision that authorizes it and name its decision ID in the request so that the omissions section of `.kogen/local/knowledge/shape.md` lists it, or remove it and submit `questions`. (decision: D4, round 1) (constraint: An unverified decision ID is refused the same way, naming the difference, the ID and `.kogen/local/knowledge/shape.md`) (constraint: Other malformed shapes are refused with `- `, the file name and `: accepted_differences`) (evidence: shape/designref.go) (source: request)
- `designReferenceRule`, `designReferenceExample` and `appendDesignReferenceSection` require `difference` and `decision` from the omissions section of `.kogen/local/knowledge/shape.md` authorizing that visual difference, forbid request prose, tell Shape to submit `questions` asking for a decision ID to be named in the request, list verified omission IDs with titles under `# Cited pictures` or say none and to omit `accepted_differences`, and use `decision` in the example. (decision: D5, round 1) (constraint: None of these texts or refusals mentions request_conflicts) (evidence: shape/designref.go) (source: request)
- `pictureHeadline` in `shape/contract_picture.go` requires an accepted decision ID from the omissions section of `.kogen/local/knowledge/shape.md`. (decision: D6, round 1) (evidence: shape/contract_picture.go) (source: request)
- `accepted_differences` stays optional; the approval card lines, the shows, removes, sha256, governs, capture and designPictureDecides checks, and projects without cited images are unchanged. (decision: D7, round 1) (evidence: shape/designref.go) (source: request)
- Earlier Intents are history and unit tests stay green; recorded values of intent-names-accepted-picture-differences, shaper-gets-the-picture-rule-first, design-picture-parts-are-listed and contract-check-opens-the-design-picture become false, and none of their files changes. (decision: D8, round 1) (evidence: shape/designref_test.go) (source: request)
- Build fetches branch `lab/accepted-differences-20261225` and applies its single commit to the working tree uncommitted. (decision: D9, round 1) (assumption: the branch still holds that one commit, f63c733672b4f1616b4edfe47d2e894747a80398, when Build fetches it) (source: request)

## Proof size
A Go test-overlay driver is required because `judgeDesignReferences`, `appendDesignReferenceSection` and `pictureHeadline` are reachable only inside package shape, and the unit tests the request names do not exist before Build. It is compiled once and makes one short run per observation. Its one-read pipe observes the at-most-once read without a hook in production code.

## Source comparison
- Problem and the boilerplate example: the first scenario runs a scripted shaping that must not publish.
- Replacement of the request field and the parser: D1, D2; the scenarios of the published omission, the decision IDs and the refused values.
- Lazy and single read: D3; the scenario with the knowledge file that can be read only once, with 1 and 25 differences in each of two pictures.
- Refusal wording: D4; the first scenario and the refused values.
- Rule, example, section and headline: D5, D6; the last three scenarios.
- Unchanged behaviour: D7; the existing tests of `shape/designref_test.go`.
- Request acceptance items 1 to 4: the scenarios state their outcomes, and the Tests lines hold their commands. Item 5 is under One-time proofs.
- Narrower than the lab experiment: only omission sections are read, as the request states.

## Tests
- Only omission-section decision ids pass the gate, and every other, proposed, fenced or unknown id is refused: add `TestAcceptedKnowledgeDecisionsOmissionsOnly` to `shape/designref_test.go`, checked by `go test -count=1 -v ./shape -run '^TestAcceptedKnowledgeDecisionsOmissionsOnly$' | grep -q '^--- PASS: TestAcceptedKnowledgeDecisionsOmissionsOnly '` (unit)
- Request-field, missing and blank decision entries are refused with what to record, and an Intent without `accepted_differences` never reads the knowledge file: add `TestDesignReferenceActionableLegacyRefusalAndLazyRead` to `shape/designref_test.go`, checked by `go test -count=1 -v ./shape -run '^TestDesignReferenceActionableLegacyRefusalAndLazyRead$' | grep -q '^--- PASS: TestDesignReferenceActionableLegacyRefusalAndLazyRead '` (unit)
- The cited-pictures section lists the verified ids with titles, or none: add `TestAppendDesignReferenceSectionDecisions` to `shape/designref_test.go`, checked by `go test -count=1 -v ./shape -run '^TestAppendDesignReferenceSectionDecisions$' | grep -q '^--- PASS: TestAppendDesignReferenceSectionDecisions '` (unit)
- The picture refusal headline asks for a decision id from the omissions section: add `TestPictureHeadlineRequiresDecisionID` to `shape/designref_test.go`, checked by `go test -count=1 -v ./shape -run '^TestPictureHeadlineRequiresDecisionID$' | grep -q '^--- PASS: TestPictureHeadlineRequiresDecisionID '` (unit)
- Rule and refusal wording has no request_conflicts: cover it in `shape/designref_test.go` (unit)
- A scripted shaping is refused or published by these rules: the scenarios of acceptance.feature (scenario)
- Card lines and the other design-reference checks are unchanged: the existing tests of `shape/designref_test.go`, with their accepted-difference entries and recorded rule text updated (existing)

## One-time proofs
- prose match is gone: `! grep -q saidIn shape/designref.go`

## Feasibility
- none
