# List the parts of a design picture in the Intent

Slug: design-picture-parts-are-listed
Model: not applicable — stateless checks of the Intent text and lines of the approval card
Acceptance:
- .kogen/intents/design-picture-parts-are-listed/acceptance.feature
- features/steps/design-picture-parts-are-listed__steps.js
- features/steps/design-picture-parts-are-listed__driver/observe_test.go.txt

Shape looks at an approved picture once, and nothing in the package shows what it saw. A part of the picture that the Intent leaves out is lost, and a sentence that keeps the current screen as it is silently beats the picture.

After this change every entry of the `kogen-design-reference` block carries two lists:

- `shows`: a non-empty array of objects with exactly the strings `part`, `now` and `words`. `part` is one visible part of the picture and how it looks. `now` is `same`, `different` or `missing`: how the current screen has it. `words` is text of the Intent, outside the block, that requires the part.
- `removes`: an array, which may be empty, of objects with exactly the strings `part` and `words`. `part` is something the current screen shows and the picture does not. `words` is text of the Intent, outside the block, that removes it.

An Intent with cited images also says, outside the block, that the picture decides. The Background of the acceptance holds that exact text, and the last scenario holds the exact text that the rule line gains. The approval card prints each removal after `removed from the screen: `.

No check without a model can tell that a list is complete. This change makes the lists exist, ties each line to the Intent and shows removals to the approver.

Unchanged:

- Projects and packages without cited images.
- `designReferenceProblems` for an entry without the two lists: it still returns no lines.
- Every other refusal line, and Intents that are already approved.

Two earlier Intents build packages with a cited picture, so their fixtures carry the two lists and the required text from now on: intent-lists-design-references and intent-names-accepted-picture-differences. The second one also holds the exact end of the rule line, which grows by the new text. All their other assertions stay as they are.

## Decisions
- Every entry of the kogen-design-reference block has the field shows, a non-empty array of objects with exactly three non-blank strings, part, now and words, where now is same, different or missing (decision: D1, round 1) (constraint: words must occur in intent.md outside the block, and runs of white space count as one space) (constraint: A missing field, an empty array, a blank string, another value of now or a further field is refused) (evidence: shape/designref.go; shape/designref_test.go) (source: request)
- Every entry has the field removes, an array of objects with exactly two non-blank strings, part and words, which may be empty but not absent (decision: D2, round 1) (constraint: words must occur in intent.md outside the block, and runs of white space count as one space) (evidence: shape/designref.go; shape/designref_test.go) (source: request)
- When images are cited, intent.md has the requested text that an approved picture decides everything visible in the part it governs, outside the block, and a package without it is refused with a line that quotes the text (decision: D3, round 1) (constraint: The text is named in the refusal also when the block is missing or cannot be read) (constraint: Without a cited image nothing is asked) (evidence: shape/designref.go) (source: request)
- The new checks are made beside the two calls that judge the block in shape/checkpackage.go and refuse in the gate design_references, below the one rule line, with every problem in one pass (decision: D4, round 1) (constraint: A refusal line starts with a dash, a space, the file name and ": shows" or ": removes") (constraint: designReferenceProblems accepts the two fields and still returns no lines for an entry without them) (evidence: shape/checkpackage.go; shape/designref.go) (source: request)
- The rule line that designReferenceProblems returns first ends with the requested text about shows and removes, added after its present last character (decision: D5, round 1) (constraint: Every design-reference refusal still starts with this one rule line) (evidence: shape/designref.go) (source: request)
- The approval card prints each removal below its file name, as six spaces, "removed from the screen: " and the part (decision: D6, round 1) (constraint: Accepted differences of the same file stay directly below the file name and the removals follow them) (evidence: shape/designref.go; shape/approve.go) (source: request)
- The contract check never counts the text that the picture decides, or a part of it, as an invented literal (decision: D7, round 1) (constraint: The exemption is made in auditInventedKept, so the text is neither refused nor listed as a dropped literal) (evidence: shape/audit.go) (source: request)
- The fixtures of the Intents intent-lists-design-references and intent-names-accepted-picture-differences get the two fields and the required text, and the rule-line scenario of the second one expects the longer end (decision: D8, round 1) (constraint: Every other assertion of the two Intents stays exactly as strict as it is) (evidence: features/steps/intent-lists-design-references__steps.js; features/steps/intent-names-accepted-picture-differences__driver/observe_test.go.txt) (source: request)
- Every other refusal line keeps its present wording, also the line for a block that is not a valid array (decision: D9, round 1) (evidence: shape/designref.go) (assumption: The line for an unreadable block goes on listing only the fields it lists today, without shows and removes, because the request keeps all other refusal lines; the rule line above it names the two new fields) (source: request)

## Proof size
A Go test-overlay driver is required because the scripted shaper, the scripted contract review and designReferenceProblems exist only inside the shape package and its tests; no existing step submits an entry with chosen lists or lets the contract review report a sentence as invented. It is compiled once and makes one short run per scenario.

## Source comparison
- Need 1 and 3: D1; the first two scenarios and the outline of wrong lists of visible parts.
- Need 2 and 3: D2; the outline of wrong lists of removed parts and the first scenario with an empty array.
- Need 4: D3; the scenario of the Intent that does not say that the picture decides.
- Need 5: D4; every refusal scenario reads the line below the rule line, and one scenario covers the call made when the Intent has another fault.
- Need 6: D5; the last scenario holds the requested text.
- Need 7: D6; the scenario that reads the card.
- Need 8: D7; the outline of the contract review.
- Changed on purpose: D8; the request names the fixtures of the first earlier Intent, and the same two rules make those of the second one and its rule-line end out of date.
- Omitted: a check that a list is complete, which the request says no check without a model can make.

## Tests
- A package whose entry lists its parts in words of the Intent passes the package check, and a missing or empty shows, words outside the Intent or only in the block, a blank part and an unknown now are refused by file name: add package check cases with one cited picture to shape/designref_test.go (unit)
- A missing removes is refused by file name and an empty array passes: cases of the same package check test in shape/designref_test.go (unit)
- An Intent without the required text is refused with a line that contains it, also when the text stands only inside the block: cases of the same package check test in shape/designref_test.go (unit)
- The new problems are reported also when the Intent has another fault: run the same package check cases with a wrong slug in shape/designref_test.go (unit)
- The card prints each removal below its file name: add a case to TestDesignReferenceCardAndHash in shape/designref_test.go (unit)
- The rule line of a package without a block ends with the requested text: extend the rule line case of TestDesignReferenceProblems in shape/designref_test.go (unit)
- A contract review that reports the required text or a part of it as invented refuses and drops nothing: add a test to shape/audit_converge_test.go (integration)
- A scripted shaping is refused or published by these rules and its approval prints the card: the scenarios of acceptance.feature (scenario)
- designReferenceProblems returns no lines for an entry without the new fields, and packages without cited images are not judged: TestDesignReferenceProblems in shape/designref_test.go (existing)

## Feasibility
- none
