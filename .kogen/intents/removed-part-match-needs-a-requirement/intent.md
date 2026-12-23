# Match removed parts only in requirements

Slug: removed-part-match-needs-a-requirement
Model: not applicable — stateless line matching of earlier feature and step files
Acceptance:
- .kogen/intents/removed-part-match-needs-a-requirement/acceptance.feature
- features/steps/removed-part-match-needs-a-requirement__steps.js
- features/steps/removed-part-match-needs-a-requirement__driver/observe_test.go.txt

When a cited design picture removes a screen part, Shape refuses the package in `protected_history` if an earlier Intent's `acceptance.feature` or step file names one of the removal's identifiers without replacing or retiring that file. Currently `firstIdentifierMatch` in `shape/history.go` scans every line of both file types with whole-identifier matching, causing false refusals on feature titles, scenario names, descriptions, comments, and multi-word identifiers embedded in error messages.

After this change:
- In an `acceptance.feature` file, only lines that a scenario runs are searched: steps, their data tables, their doc-string text blocks, and the tables of `Examples`. Feature, rule, background, scenario and examples names, their descriptions, tags and comments are not searched.
- In a step file, an identifier containing white space matches only when it stands alone between two single quotation marks, two double quotation marks, two backquotes or two slashes.
- In a step file, an identifier without white space is searched as today (whole-identifier match with no letter, digit or underscore directly beside it).
- The refusal text, 1-indexed line number and enclosing scenario name stay unchanged.

Unchanged: which earlier files are searched, the check that each identifier occurs in a tracked file outside `.kogen/intents/`, and every rule on replaced and retired files. Earlier Intent `removed-screen-parts-name-older-scenarios` stays unchanged because its scenarios use non-whitespace identifiers inside steps.

## Decisions
- In an acceptance.feature file, search only lines that a scenario runs: steps, their tables and text blocks, and the tables of Examples (decision: D1, round 1) (constraint: Feature, Rule, Background, Scenario, Scenario Outline, Scenario Template, Example and Examples header lines, their descriptions, tags and comments are not searched) (constraint: Steps, step data table rows, step doc string content lines and Examples table rows are searched with whole-identifier matching) (evidence: shape/history.go; shape/history_test.go) (source: request)
- In a step file, an identifier containing white space matches only when it stands alone between two single quotation marks, two double quotation marks, two backquotes or two slashes (decision: D2, round 1) (constraint: A whitespace identifier embedded inside a longer string or sentence does not match) (constraint: A step file identifier without white space continues to use whole-identifier matching) (evidence: shape/history.go; shape/history_test.go) (source: request)
- Refusal text, 1-indexed line number, enclosing scenario name, searched file list, tracked-file check and replacement or retirement rules remain unchanged (decision: D3, round 1) (constraint: No earlier Intent acceptance file is modified or retired because existing scenarios in removed-screen-parts-name-older-scenarios use non-whitespace identifiers in steps) (evidence: shape/history.go; shape/history_test.go; .kogen/intents/removed-screen-parts-name-older-scenarios/acceptance.feature) (source: request)

## Proof size
A Go test-overlay driver is required because the scripted shaper and `protected_history` gate live inside the `shape` package and its tests, and the request specifies Go tests in the `shape` package with a cited picture `a.png`, one removal, a tracked app file and an earlier Intent `find-things`. It is compiled once and runs one short test per scenario.

## Source comparison
- Need 1: D1; acceptance scenarios for feature title, scenario name, description and comment not refused, and for step, step table row, step text block and Examples row refused with scenario name.
- Need 2: D2; acceptance scenarios for whitespace identifier inside longer error text not refused, and alone between double quotes, single quotes, backquotes and slashes refused with file, identifier and line.
- Need 3: D2; acceptance scenario for non-whitespace identifier inside longer text in a step file still refused.
- Need 4 and Unchanged: D3; refusal line assertions keep existing file, identifier, line number and scenario name format; existing `shape/history_test.go` and `removed-screen-parts-name-older-scenarios` scenarios remain unchanged.

## Tests
- Feature file matching searches only steps, step data tables, step doc-string text blocks and Examples table rows, ignoring feature, rule and scenario names, descriptions, tags and comments: add unit cases to `TestProtectedHistoryProblems` in `shape/history_test.go` (unit)
- Step file matching requires whitespace identifiers to stand alone between matching single quotes, double quotes, backquotes or slashes while keeping whole-identifier matching for non-whitespace identifiers: add unit cases to `TestProtectedHistoryProblems` in `shape/history_test.go` (unit)
- End-to-end scripted shaping in the `shape` package verifies all seven acceptance cases through the `protected_history` gate: the scenarios of `acceptance.feature` (scenario)
- Existing undeclared-path, replacement, retirement and non-whitespace removal checks remain unchanged: `TestProtectedHistoryProblems` in `shape/history_test.go` (existing)

## Feasibility
- none
