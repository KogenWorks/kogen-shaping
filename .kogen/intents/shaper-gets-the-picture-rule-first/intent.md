# Give the shaper the picture rule at the start

Slug: shaper-gets-the-picture-rule-first
Model: not applicable — one section of text computed from the cited files, with no kept state
Acceptance:
- .kogen/intents/shaper-gets-the-picture-rule-first/acceptance.feature
- features/steps/shaper-gets-the-picture-rule-first__steps.js
- features/steps/shaper-gets-the-picture-rule-first__driver/observe_test.go.txt

When a request cites an approved picture, intent.md must carry a design-reference block of a fixed form. Today the shaper learns that form only from refusals, one part at a time, and each refusal costs a round.

After this change the task text of a new Shape session in a checkout with cited images has a section about them, before the first submission. The section holds:
- the design-reference rule, the same constant that the refusals use;
- the sentence that intent.md must state outside the block;
- in one line, that every `words` value is copied character by character from intent.md outside the block, code marks included, and that runs of white space count as one space;
- one line per cited image file with its name and the SHA-256 of its bytes;
- one complete example of the block, and beside the rule, in one line, that `accepted_differences` is optional.

The native shaper and an external one get the same section.

Unchanged: the task text of a project without cited images, byte for byte; what the gate `design_references` accepts and refuses, and its refusal lines; `shape/prompts/shaper.md` and its goldens. The text of a refinement is not part of this change, because the request is about a new Shape session.

## Decisions
- The section is part of the task text that contextBlocks builds, so the native shaper and an external one get the same text before the first submission (decision: D1, round 1) (constraint: shape/prompts/shaper.md and its goldens stay as they are) (evidence: shape/context.go; shape/shape.go) (source: request)
- The rule has one source: the task text and the refusals use the same constant designReferenceRule, whose words stay as they are, and the required sentence comes from designPictureDecides (decision: D2, round 1) (constraint: What the rule does not say, such as how words is copied, stands beside it in the section, because a changed constant would change the refusal lines) (evidence: shape/designref.go) (source: request)
- The section says in one line that every words value is copied character by character from intent.md outside the block, code marks included, and that runs of white space count as one space (decision: D3, round 1) (evidence: shape/designref.go) (source: request)
- The section names every cited image file with its SHA-256, one line per file, as citedImages finds and hashes them for the gate (decision: D4, round 1) (evidence: shape/designref.go) (source: request)
- The example is valid JSON inside a kogen-design-reference fence, with one entry that has every required field, one object in shows with part, now and words, one object in removes with part, words and identifiers, and one object in accepted_differences with difference and request (decision: D5, round 1) (constraint: Its values are made up and the section says so) (constraint: The section says beside the rule, in one line, that accepted_differences is optional) (constraint: The task text has no other closed fence of that kind) (evidence: shape/designref.go) (source: request)
- A project without cited images gets the same task text as before, byte for byte, also when the folder of cited files holds only other files (decision: D6, round 1) (evidence: shape/context.go; shape/designref.go) (source: request)
- The gate design_references accepts and refuses what it does today, with the same refusal lines (decision: D7, round 1) (evidence: shape/checkpackage.go; shape/designref_test.go) (source: request)

## Proof size
A Go test-overlay driver is required because the scripted provider and the scripted external executor exist only in the tests of the shape package, and no existing step shows the text a session starts with. It is compiled once and starts one short session per run.

## Source comparison
- Need 1 and Acceptance 1: D1 and D2; the first scenario.
- Need 2 and Acceptance 3: D5; the scenario of the example block.
- Need 3: D3; the first and the second scenario.
- Need 4 and Acceptance 4: D4; the first scenario and the scenario of two pictures.
- Need 5: D2; the rule in the task text is compared with the first line of an actual refusal.
- Need 6 and Acceptance 2: D1; the second scenario.
- Unchanged parts and Acceptance 5 and 6: D6 and D7; the last two scenarios, which pass today and must go on passing.
- Acceptance asks for Go tests in the shape package: the Tests section names them, and the scenarios check the same outcomes from outside.
- No earlier scenario or test is made false: the refusal lines and the prompts keep their bytes.
- Background, no work: the four refused rounds of 23 Dec 2026.

## Tests
- An external session with one cited picture starts with the rule, the required sentence, the line about words, and the name and SHA-256 of the picture: add a scripted external test to shape/designref_test.go (integration)
- The first request of the native shaper has the same: a native case of that test (integration)
- The example block, fitted to the cited picture with its quotations in place, has no problem in the judgment of the gate: add a test to shape/designref_test.go (integration)
- Two cited pictures are both named with their checksums: a case with two pictures in shape/designref_test.go (integration)
- Without cited images the task text is the text of before: add a case to shape/designref_test.go that compares it with recorded text, with no folder of cited files and with one that holds no image (integration)
- A package without the block is refused with the same lines as before: extend TestDesignReferenceProblems in shape/designref_test.go with the exact lines (unit)
- The start of a Shape session with and without cited pictures: the scenarios of acceptance.feature (scenario)

## Feasibility
- none
