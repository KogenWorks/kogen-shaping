# Write only the Intent for a pictured screen

Slug: screen-shape-writes-the-intent-only
Model: not applicable — the change adds fixed conditions to the linear route of submission and approval, with no interacting states
Acceptance:
- .kogen/intents/screen-shape-writes-the-intent-only/acceptance.feature
- features/steps/screen-shape-writes-the-intent-only__steps.js
- features/steps/screen-shape-writes-the-intent-only__driver/observe_test.go.txt

For a screen change with an approved picture, Shape builds the screen a second time: a reference implementation, its own step file and driver and wrong implementations, run before Build and again at approval. In the lab `halcyon-screen-in-10-min-20261224`, a path with none of that finished the whole change much sooner, and its tests and review refused the planted faults.

A picture package is a package for which all three hold: a cited picture exists under `.kogen/local/knowledge/cited/`, the checkout holds an executable file `scripts/screen`, and the package writes, changes or removes no file under the steps folder. Decide it from these facts only. It is shaped, revised and approved without `controls.json`, readiness run, configured check or contract review. In their place every step of the feature is matched to the loaded step definitions. README.md says what a picture package skips.

This gives up, for these changes: nothing shows before Build that a scenario fails on the unchanged tree or rejects wrong code, or that its values are right; no model checks that the scenarios cover the request or that request and picture agree. A wrong scenario is found after Build and is corrected by revising the Intent. Kept: the step match here, and in Build one run on the start tree, the pictured comparison and review. Earlier Intents are history and the unit tests stay green.

## Decisions
- A picture package is a package for which all three hold: a cited picture exists under `.kogen/local/knowledge/cited/`, the checkout holds an executable file `scripts/screen`, and the package writes, changes or removes no file under the steps folder; decide it from these facts only, and every other package is shaped and approved as today. (decision: D1, round 1) (constraint: A cited picture is an image file that the design reference gate counts) (constraint: scripts/screen is a regular file of the checkout with an executable bit) (constraint: A package writes, changes or removes a file under the steps folder when its proposals or its Acceptance list hold one, its protected replacements replace one or it retires one) (evidence: shape/designref.go; shape/checkpackage.go) (source: request)
- For a picture package, at submission and at approval: No `controls.json` is asked for or required, no reference or wrong implementation is run, no readiness run is made, no configured check is run, and no contract review is asked of a model. (decision: D2, round 1) (constraint: Submission is a Shape submission and a revision with --revise, including the revision's readiness check of the original package) (constraint: The gates that judge a readiness run do not apply, check_package gives no note about a missing controls.json and a submitted controls.json is not judged) (constraint: The setup, the acceptance runner check at the start of shaping and the configured fixers run as today, and none of them runs the Intent's feature or a configured check) (evidence: shape/shape.go; shape/refine.go; shape/approve.go) (source: request)
- Intent lint, the design reference block, the feature parse, the model check of a `model.qnt`, the decision checks, the request contradiction check and questions to a person stay. (decision: D3, round 1) (constraint: With no readiness run, the model check runs on its own at submission and at approval and does not write into the checkout) (constraint: The literal check, the example check and every deterministic package gate stay as they are, because the request removes none of them) (evidence: shape/shape.go; shape/checkorder.go; shape/checkpackage.go) (source: request)
- Every step of the feature must match exactly one definition among the files the acceptance command loads, found by loading them with Cucumber and matching, without running a scenario, and all unmatched and ambiguous steps are refused in one answer. (decision: D4, round 1) (constraint: The files the acceptance command loads are the .js files directly in the configured steps folder, which Kogen's step analysis already loads) (constraint: No scenario, hook or step body runs, and the configured acceptance command is not called, also not as a dry run) (constraint: The match runs at submission and at both approval calls, by card and by hash, and a step file that does not load is named in the same answer) (evidence: shape/stepcheck.go; shape/approve.go) (assumption: a project's acceptance command loads only the .js files directly in its steps folder) (source: request)
- Approval is published as today; its recorded readiness holds no scenario result, and the approval card says, verbatim: No scenario ran before Build. (decision: D5, round 1) (constraint: Shape, a revision and approval leave the readiness record of the exact package, HEAD and tree with an empty scenario list) (constraint: The sentence is one line of the card where the scenario lines stand, and approval on a moved base is not refused because scenarios already pass) (evidence: shape/onetime.go; shape/approve.go) (source: request)
- When the checkout holds `scripts/screen` and a cited picture, the shaper's task text lists the step sentences the project defines that carry no Intent name, says to write the feature in them with one scenario per acceptance item of the request, and says to write a step file only when no listed sentence can observe a requirement, in which case the package is checked as today; it does not ask for controls on a picture package. (decision: D7, round 1) (constraint: A sentence carries an Intent name when it starts with a slug and a colon, the slug being a folder under .kogen/intents/ or the part before __ in the name of the step file that defines it) (constraint: The section says that listed sentences are used as written without this Intent's prefix, that such a package has no controls.json although the instructions above ask for one, that it declares no Feasibility evidence, and that a package with a step file is checked as today, so all its sentences are its own prefixed ones) (constraint: Without scripts/screen or a cited picture the task text is byte for byte as today, and shape/prompts/shaper.md and ShaperInstructions stay unchanged) (evidence: shape/context.go; shape/stepcheck.go; shape/designref.go) (source: request)
- Intent lint gets no new refusal for a picture package; no readiness run proves Feasibility evidence for it, so the shaper's task text says to declare none, and the existing rule that a readiness record needs the proof of every declared obligation stays unchanged. (decision: D8, round 1) (evidence: shape/onetime.go) (assumption: a picture package needs no declared Feasibility evidence) (revises: D6 because the request asks for no new lint refusal and says Intent lint stays) (source: request)

## Source comparison
- Addressed: the three facts of a picture package and every other package as today; D1, the first scenario.
- Addressed: no `controls.json`, implementation run, readiness run, configured check or contract review at submission and approval; D2, the first two scenarios.
- Addressed: the checks that stay; D3, the failing model in the third scenario.
- Addressed: the step match and one answer; D4, the second and third scenarios.
- Addressed: publication, the record without a scenario result and the card sentence No scenario ran before Build.; D5, the second scenario.
- Addressed: the shaper's task text; D7, the fourth scenario.
- Addressed: acceptance items 1 to 4 are the four scenarios in order.
- Addressed: what the change gives up and keeps, in the prose; the run on the start tree and the pictured comparison belong to Build and are not changed here.
- Added: D8, what becomes of Feasibility evidence, a case the request does not mention.
- Addressed: `halcyon-screen-in-10-min-20261224`, `.kogen/local/knowledge/cited/`, `scripts/screen`, `controls.json`, `model.qnt`, `intent.md` and `acceptance.feature` kept unchanged.

## Tests
- A picture package of intent.md and acceptance.feature is accepted and revised with no controls.json, feature run, configured check or contract review: add one focused test in shape with a stand-in model and logging acceptance and check commands (integration)
- Approval by card and hash writes the approval with no feature run or configured check, and the card says that no scenario ran: add one focused test in shape (integration)
- A feature with one unmatched and one ambiguous step is refused in one answer: add one focused test in shape (integration)
- The task text of a screen project lists the shared sentences and no sentence with an Intent name: add one focused test in shape (integration)
- A package that misses one of the three facts is checked as today: cases for a step file, a script that is not executable and no cited picture in shape (integration)
- The task text of a project without scripts/screen or a cited picture, and the recorded prompts, stay as they are: the existing task text and policy golden tests in shape (existing)

## Proof size
A driver is needed because no existing step runs Shape and Approve on a screen project. It reuses the shape package's own fixtures and scripted executor through a Go overlay, as earlier drivers of this repository do.

## Feasibility
- none
