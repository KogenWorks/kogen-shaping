# Refuse removed picture parts in older scenarios

Slug: removed-screen-parts-name-older-scenarios
Model: not applicable — stateless checks of design-reference removals and earlier scenario files
Acceptance:
- .kogen/intents/removed-screen-parts-name-older-scenarios/acceptance.feature
- features/steps/removed-screen-parts-name-older-scenarios__steps.js
- features/steps/removed-screen-parts-name-older-scenarios__driver/observe_test.go.txt

An approved picture can omit a screen part that an earlier Intent's scenario still requires. Because Build keeps earlier Intents' files, a builder cannot satisfy both the picture and the older scenario unless Shape detects the conflict and requires the package to declare the change or retirement.

After this change, every object in the `removes` array of a `kogen-design-reference` entry requires a third field, `identifiers`: a non-empty array of non-blank strings, each naming the removed part in the code or, when it has none, its exact visible text. Any identifier that occurs in no tracked file outside `.kogen/intents/` is refused so a wrong name cannot hide a conflict.

For each listed identifier, Shape searches earlier Intents' `acceptance.feature` files and the step files listed under their `Acceptance` section (never their `controls.json` or `intent.md`). A match requires no letter, digit or underscore directly before or after the identifier. Every earlier file with a match must be declared by the package—either replaced through `protected-changes.json` (which may still contain the identifier, for example to assert the part is gone) or retired with the standalone retirement sentence—otherwise Shape refuses the package in the `protected_history` gate with one line per file naming the identifier, path, first matching line number and, in a feature file, the enclosing scenario name, explaining how to replace or retire the file or list the part as an accepted difference instead of a removal.

The first rule line returned by `designReferenceProblems` gains the requested text about `removes` `identifiers` and earlier scenarios at its end, as asserted by the last scenario of `acceptance.feature`.

Unchanged:
- Packages without a removal keep the same checks and texts.
- `protectedHistory` and `protectedHistoryProblems` for a path named without a declaration, and every rule on replaced and retired files.
- `controls.json` and `intent.md` of earlier Intents are not searched.
- Already-approved Intents.

Earlier Intents updated on purpose: `design-picture-parts-are-listed` (its removals get `identifiers`, its fixture tracks the removed identifier, and its rule-line check gets the new suffix) and `intent-names-accepted-picture-differences` (its rule-line check gets the new suffix). All other assertions of both Intents stay unchanged.

## Decisions
- Each object in removes requires a third field identifiers, a non-empty array of non-blank strings naming the removed part in the code or its exact visible text (decision: D1, round 1) (constraint: A missing identifiers field, an empty array, a blank string element or a fourth field is refused with a line starting with "- <file>: removes" in design_references) (constraint: An empty removes array remains valid) (constraint: designReferenceProblems keeps its two-argument signature and still returns no lines for an entry without shows and removes) (evidence: shape/designref.go; shape/designref_test.go) (source: request)
- Every identifier in removes is checked against files tracked at HEAD outside .kogen/intents/ using git grep -F, and any identifier found in none is refused (decision: D2, round 1) (constraint: Files under .kogen/intents/ do not satisfy the tracked-file check) (constraint: The refusal line names the missing identifier and is reported in design_references alongside the other removes checks) (evidence: shape/designref.go; shape/checkpackage.go; shape/audit.go) (source: request)
- When an Intent lists removals with identifiers, protectedHistory searches earlier Intents' acceptance.feature files and the step files listed under their Acceptance section for whole-identifier matches (decision: D3, round 1) (constraint: controls.json and intent.md of earlier Intents are not searched) (constraint: Matching checks that no letter, digit or underscore appears directly before or after the identifier) (evidence: shape/history.go; shape/history_test.go) (source: request)
- An earlier scenario or step file matching a removed identifier must be replaced in protected-changes.json or retired by a standalone sentence, otherwise protectedHistory refuses it in the protected_history gate (decision: D4, round 1) (constraint: One refusal line is emitted per undeclared matching file, naming the identifier, path, 1-indexed first matching line number and, for a feature file, the enclosing scenario name) (constraint: The refusal line explains how to submit the complete new content of the file, retire it with the standalone sentence, or list the part as an accepted difference instead of a removal) (constraint: A replaced file passes even when its new content still contains the identifier) (constraint: Packages without removals and existing undeclared-path refusals in protectedHistory and protectedHistoryProblems stay unchanged) (evidence: shape/history.go; shape/checkpackage.go) (source: request)
- The rule line returned first by designReferenceProblems ends with the requested text about removes identifiers and earlier scenarios, appended after its present last character (decision: D5, round 1) (constraint: Every design-reference refusal still starts with this one rule line) (evidence: shape/designref.go) (source: request)
- The acceptance files of design-picture-parts-are-listed and intent-names-accepted-picture-differences are updated for removes identifiers, the tracked identifier fixture and the longer rule-line suffix (decision: D6, round 1) (constraint: Every other assertion of both earlier Intents stays exactly as strict as it is) (evidence: .kogen/intents/design-picture-parts-are-listed/acceptance.feature; features/steps/design-picture-parts-are-listed__driver/observe_test.go.txt; .kogen/intents/intent-names-accepted-picture-differences/acceptance.feature) (source: request)

## Proof size
A Go test-overlay driver is required because the scripted shaper, `protected_history`, `design_references` and `designReferenceProblems` exist only inside the `shape` package and its tests; no existing step creates an earlier Intent with a scenario or step file referencing a removed identifier and submits a package with a cited picture and optional protected replacement. It is compiled once and makes one short run per scenario.

## Source comparison
- Need 1: D1; acceptance scenario outline for missing, empty and blank `identifiers`.
- Need 2: D2; acceptance scenario for an identifier absent from tracked files outside `.kogen/intents/`.
- Need 3: D3; acceptance scenarios for older feature file, older step file, longer identifier boundary and older `controls.json`.
- Need 4 and 5: D4; acceptance scenarios for undeclared feature refusal in `protected_history` (identifier, path, line, scenario, remedy), undeclared step refusal, and replacement keeping the identifier.
- Need 6: D5; acceptance scenario asserting the exact suffix of the first line of `designReferenceProblems`.
- Changed on purpose: D6; protected replacements for `design-picture-parts-are-listed` and `intent-names-accepted-picture-differences`, plus unit test updates in `shape/designref_test.go`.
- Omitted: checking whether an earlier scenario requires another visual look of a part that stays, which the request explicitly excludes.

## Tests
- A removal without identifiers, with an empty identifiers array or with a blank identifier is refused in design_references starting with "- <file>: removes", and an identifier absent from tracked files outside .kogen/intents/ is refused naming it: add cases and update existing removal fixtures in shape/designref_test.go (unit)
- The first rule line of designReferenceProblems ends with the requested text about removes identifiers and earlier scenarios: update the rule line case of TestDesignReferenceProblems in shape/designref_test.go (unit)
- An undeclared earlier acceptance.feature or Acceptance step file matching a removed identifier with word boundaries is refused by protectedHistory with identifier, path, line number, scenario name and remedy, while replacements (including those still containing the identifier), retirements, longer identifiers and controls.json/intent.md are not refused: add cases to TestProtectedHistoryProblems in shape/history_test.go (unit)
- End-to-end scripted shaping exercises all eight acceptance cases through the real package check and protected_history/design_references gates: the scenarios of acceptance.feature (scenario)
- Existing undeclared-path, retirement and replacement rules for packages without removals stay unchanged: TestProtectedHistoryProblems in shape/history_test.go and TestDesignReferenceProblems in shape/designref_test.go (existing)

## Feasibility
- none
