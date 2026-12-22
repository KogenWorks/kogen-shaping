# Name accepted differences from a design picture

Slug: intent-names-accepted-picture-differences
Model: not applicable — stateless checks of the Intent text and lines of the approval card
Acceptance:
- .kogen/intents/intent-names-accepted-picture-differences/acceptance.feature
- features/steps/intent-names-accepted-picture-differences__steps.js
- features/steps/intent-names-accepted-picture-differences__driver/observe_test.go.txt

An Intent can name the picture a screen must match, but not where the built screen is meant to differ from it. When a request pins a picture and also asks for something the picture does not show, both end up in the Intent and nobody is told that they disagree.

After this change an entry of the `kogen-design-reference` block may carry the optional field `accepted_differences`, an array of objects with exactly two non-blank strings:

- `difference`: one sentence that says what the built screen shows and what the picture shows;
- `request`: the words that ask for it.

The package check refuses a malformed field and request words that nobody said, the approval card prints each difference, and the rule line tells the shaper what the picture decides and when to use the field. The acceptance holds the exact text that the rule line gains.

Unchanged:

- An entry without the new field is judged as before and its card lines are the same.
- Every other refusal line after the rule line. Only the message for an invalid block may name the new optional field.
- The scenarios of the Intents intent-lists-design-references and design-reference-rule-names-capture-folder stay true, and no file of them changes.

The review component enforces the field in a change of its own; nothing here waits for it.

## Decisions
- An entry of the kogen-design-reference block may have the optional field accepted_differences, an array of objects with exactly two non-blank strings, difference and request (decision: D1, round 1) (constraint: A blank difference, a blank request, a missing one or a third field is refused by the name of the file and not as an unreadable block) (constraint: An entry without the field is judged as before) (evidence: shape/designref.go; shape/designref_test.go) (source: request)
- The words in request must occur in the text of the request or in an answer given during this shaping, otherwise the package is refused, so a shaper cannot excuse a difference nobody asked for (decision: D2, round 1) (constraint: The texts are those that literalSources in shape/literal.go returns, and runs of white space count as one space on both sides) (constraint: The check is made at both places where the package check calls designReferenceProblems, also when the Intent has another fault) (constraint: designReferenceProblems keeps its two arguments, because the steps of an earlier Intent call it) (constraint: Without a cited picture no block is judged, as before) (evidence: shape/checkpackage.go; shape/literal.go; shape/designref.go) (source: request)
- A refusal for this field is a line that starts with a dash, a space, the file name and ": accepted_differences", in the same list as the other design-reference refusals and below the same rule line (decision: D3, round 1) (evidence: shape/designref.go; shape/checkpackage.go) (source: request)
- The approval card prints each accepted difference below its file name, as six spaces, "accepted difference: " and the sentence (decision: D4, round 1) (constraint: The card lines of an entry without the field stay the same) (evidence: shape/designref.go; shape/approve.go) (source: request)
- The rule line of designReferenceProblems ends with the requested text, added after its present last character (decision: D5, round 1) (constraint: Every refusal still starts with this one rule line) (evidence: shape/designref.go) (source: request)

## Proof size
A Go test-overlay driver is required because designReferenceProblems and the scripted shaper exist only inside the shape package and its tests; no existing step submits an Intent with a cited picture, answers a question and prints its card. It is compiled once and makes one short run per scenario.

## Source comparison
- Need 1: D1; the first scenario and the outline of malformed differences.
- Need 2: D2; the scenarios of the unasked difference, the line break and the answer.
- Need 3: D3; every refusal scenario reads the line from the design-reference list.
- Need 4: D4; the two scenarios that read the card.
- Need 5: D5; the last scenario holds the requested text.
- The seven requested acceptance cases are the scenarios in the same order of behavior; the scenario with another fault adds the second call site that the request names.
- Omitted: enforcement in the review component, which the request leaves to a change of its own.

## Tests
- A well-formed accepted_differences whose request words are in the request passes the package check, and words nobody said are refused at both call sites: add cases to shape/designref_test.go that run the package check with a request (unit)
- A blank difference, a blank request and a third field are refused by file name: add cases to TestDesignReferenceProblems in shape/designref_test.go (unit)
- Request words that differ only by a line break pass, and words that occur only in an answer pass: cases of the same package check test in shape/designref_test.go (unit)
- The card prints each accepted difference directly below its file name: add a case to TestDesignReferenceCardAndHash in shape/designref_test.go (unit)
- The rule line of a package without a block contains the requested text: add a case to TestDesignReferenceProblems in shape/designref_test.go (unit)
- A scripted shaping is refused or published by these rules and its approval prints the card: the scenarios of acceptance.feature (scenario)
- An entry without the field is judged as before and its card lines are the same: TestDesignReferenceProblems and TestDesignReferenceCardAndHash in shape/designref_test.go (existing)

## Feasibility
- none
