# Leave earlier Intents closed in external Shape

Slug: shaper-leaves-earlier-intents-closed
Model: not applicable — deterministic prompt selection and text substitution with no state transitions
Acceptance:
- .kogen/intents/shaper-leaves-earlier-intents-closed/acceptance.feature
- features/steps/shaper-leaves-earlier-intents-closed__steps.js
- features/steps/shaper-leaves-earlier-intents-closed__driver/observe_test.go.txt

In the first prompt of a Shape session run through an external executor, when neither the request nor any answer names an earlier Intent, three passages about searching and updating earlier Intents are replaced or left out.

"Names" is an exact lookup in data without interpreting request wording: the request or any resolved answer holds, as a whole name, the folder name of another Intent under `.kogen/intents/`, the path of one of its files, or the path of a file under its `Acceptance:`. When the request or an answer names an earlier Intent, the external executor receives today's first prompt byte for byte.

When neither the request nor an answer names an earlier Intent, the replacement text below appears word for word once in place of each of the first two passages, and the third sentence is left out:

Earlier Intents are history: do not open or update any file under another Intent's folder in `.kogen/intents/`, nor the step and helper files listed under its `Acceptance:`, neither to learn their form, which is stated here, nor to look for assertions. Nothing runs their scenarios. Behaviour this change alters must be covered by the repository's own tests in this change: name each such test under `## Tests`.

The three passages:
- From `shape/prompts/shaper.md`: from "When the requested change removes or changes behavior, before you submit search every earlier Intent's" through "cite an earlier Intent by its slug when you only refer to it." The sentence before it, that earlier files are never a reason to block, stays.
- From the protection text built in `shape/context.go`: from "Files of earlier Intents (every file under another Intent's" through the sentence that ends with how to write "This change retires".
- In the one-time proofs rule of `shape/prompts/shaper.md`, the last sentence, about earlier acceptance tests made false by a removal, is left out.

Unchanged: the text of `shape/prompts/shaper.md` and what `ShaperInstructions` returns (keeping the recorded prompt goldens unchanged); everything in `shape/history.go`, including the refusal of an undeclared file that names a removed screen part and of a file named in the Intent prose without a declaration; how a declared replacement or retirement is validated, recorded and shown on the approval card; the native shaper's and the Refine prompt; Build; and old scenario files that a change makes false (accepted loss). When a Kogen refusal names an earlier file and says how to declare it, the shaper follows that refusal.

## Decisions
- Transform only the external Shape session's first prompt in converseExternal when neither the request nor any answer names an earlier Intent, leaving shape/prompts/shaper.md, ShaperInstructions, native Shape, external Refine, and shape/history.go unchanged (decision: D1, round 1) (constraint: Keep shape/prompts/shaper.md and ShaperInstructions byte-for-byte unchanged so the policy goldens stay unchanged) (constraint: Keep native Shape, external Refine, Build, and shape/history.go unchanged) (evidence: shape/shape.go; shape/context.go; shape/prompts/shaper.md; shape/history.go; shape/policy_test.go) (source: request)
- Check exact whole-name matches against every other Intent folder name under .kogen/intents/, every file under its folder, and every path under its Acceptance: across the request and all resolved answers, returning today's external Shape prompt byte for byte on any match (decision: D2, round 1) (constraint: Do not interpret request wording; match only exact whole names) (constraint: Exclude the current Intent slug from earlier-Intent lookup) (evidence: shape/history.go; shape/literal.go; shape/shape.go) (source: request)
- Leave old scenario files made false by a change as they are, and keep saved external question guidance hash tied to ShaperInstructions so existing question continuation stays compatible (decision: D3, round 1) (constraint: Do not modify earlier Intents' scenario files as part of this change) (evidence: shape/shape.go; shape/context.go; shape/designref_test.go) (source: request)

## Source comparison
- Request background (`climb-tokens-context-20261222` lab experiment) and problem statement about searching earlier `acceptance.feature` and step files: addressed as rationale and scope boundary; no experiment numbers or tuning knobs added.
- Replacement text carrying `.kogen/intents/`, `Acceptance:`, and `## Tests` verbatim in place of the `shape/prompts/shaper.md` and `shape/context.go` passages, and omitting the one-time-proofs removal sentence: addressed in prose, D1, and Scenario 1.
- Exact whole-name lookup in request and answers for another Intent folder under `.kogen/intents/`, any of its files, or any file under its `Acceptance:`, returning today's prompt byte for byte on match: addressed in prose, D2, Scenario 2, and Scenario 3.
- Unchanged boundaries (`shape/prompts/shaper.md`, `ShaperInstructions`, `shape/history.go`, declared replacement/retirement validation and approval card, native Shape, Refine, Build, and old scenario files as accepted loss): addressed in prose, D1, D3, and Scenario 1.
- Acceptance fixture (`print-greeting` earlier Intent with scenario printing "hello" and one step file, request "Print goodbye instead of hello.", scripted executor with no model, network or sign-in): addressed in `acceptance.feature` and the driver.

## Tests
- Replace and omit the three earlier-Intent passages in external Shape's first prompt when neither request nor answer names an earlier Intent: focused unit test of the external prompt builder and acceptance scenario on the print-greeting fixture (unit)
- Keep today's external Shape prompt byte for byte when the request or an answer names an earlier Intent folder, file, or Acceptance path as a whole name, while ignoring partial-name substrings: table-driven unit tests of whole-name lookup and acceptance scenarios (unit)
- Preserve shape/prompts/shaper.md, ShaperInstructions, native Shape prompt, external Refine prompt, and shape/history.go unchanged: existing policy golden and task-text tests plus acceptance scenario (existing)

## Proof size
Observing the first prompt an external executor receives requires running `package shape`'s unexported scripted executor (`shapeExec` and `newShpFx`) with no model, network, or sign-in. No existing step file exposes that observation for this request, so `features/steps/shaper-leaves-earlier-intents-closed__driver/observe_test.go.txt` compiles `./shape` with a small test overlay following the repository's existing driver pattern.

## Feasibility
- none
