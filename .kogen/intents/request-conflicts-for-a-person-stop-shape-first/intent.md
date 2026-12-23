# Ask a person about request conflicts first

Slug: request-conflicts-for-a-person-stop-shape-first
Model: not applicable — one more kind of question uses the saved question round that exists; no state or transition of the shaping is added
Acceptance:
- .kogen/intents/request-conflicts-for-a-person-stop-shape-first/acceptance.feature
- features/steps/request-conflicts-for-a-person-stop-shape-first__steps.js
- features/steps/request-conflicts-for-a-person-stop-shape-first__driver/observe_test.go.txt

The shaper is never asked to compare the lines of a request, so two lines that cannot both hold are found only after a whole draft, and Shape then ends with `intent/not_ready: the request contradicts itself`. That is late and does not say whose decision it is. After this change shaping unveils such a conflict first: a decision about what the product's users get is asked, and a technical one needs no person.

1. The shaper's list "How to shape" begins with this step: before reading code for the draft, compare the request's lines. That step and the decision check's instructions hold these two sentences word for word: "Two lines conflict only when no reasonable reading lets one change satisfy both." and "A statement of fact, missing information and an open choice are not conflicts." Both say to compare above all lines that keep something unchanged with results other lines demand.
2. Both say who settles a conflict. A person does when, after the request's other lines and the code that bears on it are read, both readings remain possible and give the product's users a different result: what they see or do, the text or exit status of a command, who may do what, what the product covers. Every other conflict is technical: the difference is internal (names, files, mechanism, order, tests), the code or another line rules one reading out, or a line is left over from work already done. This is a judgement from meaning, never a word list or pattern match. A person conflict is asked even where other instructions say to decide recommended answers or to ask only about UI/UX. For a person: one line wants a list newest first and another keeps that screen as it is, oldest first. Technical: one line leaves a helper file unchanged and another asks for a result that seems to need it but can be built beside it. Not a conflict: uploads are limited, and admins upload without a limit.
3. The submission has a new optional list `request_conflicts`. Each entry has `request_quotes` (two complete request lines, word for word), `why`, `question` and `options` (at least two). It holds only person conflicts. The shaper submits it alone, at once, without files and without calling `check_package` first. A submission with a non-empty list puts the questions whatever else it holds. An absent or empty list changes nothing.
4. Kogen asks one question per entry as Shape asks today: saved questions, exit 5, the same way to answer. The question says that the request contradicts itself, gives both lines with their numbers, then the shaper's question. No option is recommended. The question check is skipped for these questions.
5. An entry whose quotes are not complete lines of the request, or which has no question or fewer than two options, is refused as an invalid submission that names the entry and what is missing.
6. Each of the decision check's `request_contradictions` also has `needs_person`, `question` and `options`. A pair with `needs_person` true, a question and two options becomes the same question, and the draft is kept as for other late questions. Any other pair is technical.
7. After the answer, shaping continues and can reach a ready Intent. Both instructions say that an answered pair is settled and that following the answer follows the request. Kogen ignores a later report of the same two lines, from the shaper or from the decision check.
8. An executor that cannot reopen a saved conversation refuses every answer today with `shape/question_custody_external_unresumable`. For a question of item 3 asked before any file was proposed, the answer instead starts a new conversation with the request, the question and the answer. All other questions keep the refusal.

Unchanged: a technical conflict the decision check reports still ends Shape with the same text. An ordinary request gets no new question and no extra model call. `CheckRequestText` is unchanged, with its instructions and the form of its answer. The line `submit takes exactly one of a non-empty questions list, a non-empty files list, or a blocked report` stays byte for byte.

The change also makes these files of `shape` false, and Build updates them:
- The goldens `prompts_golden.json`, `defs_golden.json`, `shaper_policy_golden.json` and `force_ordinary_golden.json` in `shape/testdata`. Regenerate them with the README's `-update` flag: `go test ./shape -run '^(TestPromptsAreByteEqualToTheElixirFunctions|TestDefinitionsMatchTheElixirDefinitions|TestShaperPolicyGolden|TestShapeForceWireCompatibility)$' -count=1 -update`. Nothing else in them changes.
- `isDecisionTask` in `shape/lineup_shape_test.go` knows a decision check by `request_quotes` in the schema, which the shaper's schema now has too. It uses `request_contradictions` instead.
- The section of the README about continuing external Shape questions says that an incompatible executor stops the continuation. It now also names the exception of item 8.

The Intent kogen-shaping-repairs-own-draft keeps its scenario about contradictions as it is: the pairs in it have no `needs_person`, so they are technical.

## Proof size
The fixture project, the scripted model and the scripted external executor are unexported test helpers of package `shape`, and no existing step can reach them. The driver is therefore one Go test that is laid over the package at compile time. It runs the Shape commands of one case and writes down what they left behind; the step file judges it.

## Decisions
- The first step of "How to shape" and the decision check's instructions hold both sentences word for word, the comparison rule, the rule about who settles a conflict and the rule about an answered pair. (evidence: shape/prompts/shaper.md; shape/decision.go) (source: request)
- `options` of an entry is a list of label texts, in `request_conflicts` and in `request_contradictions`, as the decision check's `alternatives` are today. (evidence: shape/decision.go) (source: request)
- An empty or repeated label does not count as an option, as in the rule for ordinary questions. (evidence: shape/shape.go) (source: request)
- A refusal names an entry by its place in the list as `entry <n>`, and one refusal lists what is missing in every entry. (assumption: the wording of the refusal) (source: request)
- A submission with a non-empty `request_conflicts` list puts the questions whatever else it holds; the rest of that submission is neither checked nor retained. (assumption: files sent beside a request conflict are sent again after the answer) (source: request)
- The saved question gives each line as `line <n>` with its text, the first line first, and then the shaper's question. (assumption: the wording around the two lines) (source: request)
- The question check is skipped for these questions, and no option is recommended. (evidence: shape/question.go; shape/shape.go) (source: request)
- `needs_person`, `question` and `options` are required fields of the decision check's schema, because its tool is strict; an answer without them is still read, and its pair is technical. (evidence: shape/strict_schema_test.go; shape/decision.go) (source: request)
- The schema `CheckRequestText` sends keeps only `request_quotes` and `why`, so the new fields are added for the decision check alone. (evidence: shape/request_text.go; shape/decision.go) (source: request)
- When one decision check reports a technical pair beside a pair for a person, Shape ends as today and lists both pairs. (assumption: the request must be rewritten anyway, so no question is asked first) (source: request)
- The two lines are kept with the saved question in the shaping state, and Kogen ignores a later report of the same two lines in either order, from the shaper or the decision check. (evidence: shape/shape.go) (source: request)
- The answer starts a new conversation only when the executor saved none, every pending question is about a request conflict and no file was proposed; every other case keeps `shape/question_custody_external_unresumable`. (evidence: shape/question_checkpoint.go; shape/external_question.go) (source: request)
- An ordinary request gets no new question and no extra model call. (evidence: shape/shape.go) (source: request)
- The four goldens in `shape/testdata` are regenerated with the command named above and nothing else in them changes. (evidence: README.md; shape/policy_golden_test.go; shape/policy_test.go; shape/force_test.go) (source: request)

## Source comparison
- Need 1 and the last acceptance item: addressed in items 1 and 2 and the scenario "Both instructions say what a conflict is". What item 2 asks the instructions to say beyond the two sentences is judged by Review from the text.
- Need 3 and 4: addressed in the scenarios "A first submission with a person conflict is asked at once, and its answer leads to a ready Intent" and "A person conflict is asked whatever else the submission holds".
- Need 5: addressed in "An incomplete entry is refused and named", with a missing question added to the two cases the acceptance names.
- Need 6: addressed in "The decision check reports the pair as needing a person" and "The decision check reports a technical pair".
- Need 7: addressed in run 2 of the first scenario; there the shaper and the decision check both report the pair again.
- Need 8: addressed in "The answer starts a new conversation when the executor cannot reopen the first" and "Other questions keep the refusal when the executor cannot reopen the conversation".
- Unchanged behavior: "A package without request conflicts is shaped as before", and the unchanged form of `CheckRequestText` in the scenario about the instructions.
- Files made false: all named above. Nothing is omitted, superseded or in conflict.

## Tests
- A first submission of only a person conflict saves one question with both lines, their numbers, the question and both options, asks the model once and writes no Intent files: add a Go test in package shape (integration)
- A quote that is part of a line, a missing question and missing options are refused and entry 1 is named: add a table test in package shape (integration)
- A pair the decision check marks for a person becomes the same question and the draft is kept: add a Go test in package shape (integration)
- A pair marked technical, a pair without `needs_person` and a mix with a technical pair end Shape as today: add a table test in package shape (integration)
- A package with `request_conflicts` absent or empty is shaped with no question and the same number of model calls: add a Go test in package shape (integration)
- An answered pair is settled for the shaper and the decision check, in either order of its lines: add a Go test in package shape (integration)
- The answer to a request conflict starts a new conversation when the executor cannot reopen the first, and a later question keeps the refusal: add a Go test in package shape (integration)
- An ordinary question keeps the refusal of an executor that cannot reopen it: TestExternalShapeQuestionCheckpointRefusesStartOnContinuation in shape/question_checkpoint_test.go (existing)
- The comparison step is first and both instructions hold both sentences: add a Go test in package shape (unit)
- The prompts, tool definitions and wire bytes are recorded: the four golden tests of package shape after regeneration (existing)
- The decision check's schema stays valid for a strict tool: TestStrictToolSchemasAreValid in shape/strict_schema_test.go (existing)
- The check of a request text on its own is unchanged: TestCheckRequestTextReportsLinesNumbersAndReason and TestCheckRequestTextAnswers in shape/request_contradictions_test.go (existing)

## Feasibility
- none
