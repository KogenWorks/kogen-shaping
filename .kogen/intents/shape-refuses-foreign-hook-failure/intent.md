# Refuse foreign step hook failures during Shape

Slug: shape-refuses-foreign-hook-failure
Model: not applicable — this adds one readiness refusal check on the Cucumber Messages report and changes no shaping state or transitions
Acceptance:
- .kogen/intents/shape-refuses-foreign-hook-failure/acceptance.feature
- features/steps/shape-refuses-foreign-hook-failure__steps.js
- features/steps/shape-refuses-foreign-hook-failure__driver/run.js
- features/steps/shape-refuses-foreign-hook-failure__driver/observe_test.go.txt

Shape refuses a candidate package when, in the readiness run of the new Intent's scenarios against the unbuilt tree, any hook (`Before`, `After`, `BeforeAll`, `AfterAll`, `BeforeStep`, `AfterStep`) declared in a step file outside the new Intent fails, whatever else failed in that scenario. The refusal returns to the shaper through the ordinary readiness-refusal path, starts with `step file collision:`, names the colliding file, the hook's line number, and the first line of the error, and tells the shaper to keep the new package's state out of keys other files use so it can rename its state and submit again. When the same hook fails in more than one scenario, the refusal names that file and line once.

Whether a step file belongs to the new Intent is decided solely from the paths listed in the Intent's `Acceptance:` section, never by searching source text for key names. Only hooks are judged: a failing step reused from an older step file stays ordinary missing-feature red, and a failing hook in the new Intent's own step file or in another step file listed in its `Acceptance:` section keeps today's outcome without a `step file collision:` refusal. Hooks without a reported source file URI are not treated as foreign.

Unchanged: no shaper instruction text, prompt or policy golden changes; approval, protection, Build, and every existing test and acceptance scenario stay unchanged, including the generated-driver audit tests that classify a failed cleanup hook of the new Intent's own driver as report-only. No new configuration, flag or setting is added.

## Proof size
A supplied Go observer harness (`run.js` and `observe_test.go.txt`) is required because no existing step file runs `Shape` with a scripted provider against synthetic repositories using real Cucumber, and running `Shape` offline without live provider credentials requires `shape`'s package-internal `newShpFxRun` fixture.

## Decisions
- Detect foreign hook failures from the Cucumber Messages NDJSON report already captured during readiness in certify, checking both scenario/step hooks (testStepFinished linked via testCase testSteps.hookId) and run hooks (testRunHookFinished linked via testRunHookStarted.hookId). (decision: D1, round 1) (evidence: shape/readiness_overlap.go; shape/generated_driver_audit.go; shape/unpassable.go) (source: request)
- Decide whether a hook belongs to the new Intent solely by matching the normalized hook sourceReference.uri against the paths listed in the Intent's Acceptance section, never by searching step source text for World key names, and judge only hooks so reused steps from older files remain ordinary red. (decision: D2, round 1) (evidence: shape/stepownership.go; shape/stepcheck.go; shape/readiness_overlap.go) (source: request)
- Run the foreign hook check ahead of preparation and unpassable gates inside readiness and also when readiness returns an error (such as Before or BeforeAll failure), return a step_file_collision readiness refusal whose text starts with `step file collision:`, deduplicates by file and line, names the first line of the error, and tells the shaper to keep its state out of keys other files use, while leaving generated_driver_audit report-only and leaving shaper prompts, policy goldens, approval, protection and Build unchanged. (decision: D3, round 1) (evidence: shape/readiness_overlap.go; shape/shape.go; shape/preparation.go; shape/generated_driver_audit.go; shape/generated_driver_audit_test.go) (source: request)
- No Quint model is needed because this adds one readiness refusal check without changing shaping state transitions, and acceptance observes Shape offline through a supplied scripted Go observer using real Cucumber. (decision: D4, round 1) (evidence: shape/helper_test.go; shape/main_test.go) (source: request)

## Source comparison
- Addressed: refusing a candidate when a foreign `After`, `Before`, `BeforeAll` (and `AfterAll`, `BeforeStep`, `AfterStep`) hook fails during readiness against the unbuilt tree, whatever else failed in the scenario, returning a refusal starting with `step file collision:` naming the colliding file, hook line, first line of the error, and guidance to keep state out of keys other files use.
- Addressed: accepting the package with unchanged scenario statuses once the colliding World key is renamed; deduplicating repeated failures of the same foreign hook across multiple scenarios so the file and line appear once.
- Addressed: judging ownership from the paths listed in `Acceptance:` (never by source search), judging only hooks, preserving today's outcome without `step file collision:` for hooks in the new Intent's own or listed `Acceptance:` step files and for reused failing steps in older files.
- Addressed: preserving shaper prompts, policy goldens, approval, protection, Build, and all existing tests including the report-only generated-driver audit tests.
- Omitted: none. Conflicting or superseded: none.

## Tests
- Foreign After hook failure during readiness refuses with `step file collision:`, file path, hook line, and error first line, while renaming the colliding World key is accepted with unchanged scenario statuses: add an integration test in `shape/foreign_hook_test.go` using real Cucumber and observe through acceptance (integration)
- Foreign hook failing in multiple scenarios is named once per file and line: cover deduplication in `shape/foreign_hook_test.go` and acceptance (integration)
- Foreign Before and BeforeAll hook failures are refused with `step file collision:` naming file, line, and error first line: cover both in `shape/foreign_hook_test.go` and acceptance (integration)
- Failing hooks in the new Intent's own step file or another step file listed in `Acceptance:`, and failing reused steps in older files, keep today's outcome without `step file collision:`: cover all three in `shape/foreign_hook_test.go` and acceptance (integration)
- Existing generated-driver audit tests keep classifying a failed cleanup hook of the new Intent's own driver as report-only: keep existing tests in `shape/generated_driver_audit_test.go` (existing)

## Feasibility
- evidence: {"id":"foreign-hook-observer","kind":"observer","inputs":[".kogen/intents/shape-refuses-foreign-hook-failure/acceptance.feature",".kogen/intents/shape-refuses-foreign-hook-failure/controls.json","features/steps/shape-refuses-foreign-hook-failure__driver/observe_test.go.txt","features/steps/shape-refuses-foreign-hook-failure__driver/run.js"],"observers":["features/steps/shape-refuses-foreign-hook-failure__driver/run.js","features/steps/shape-refuses-foreign-hook-failure__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"node features/steps/shape-refuses-foreign-hook-failure__driver/run.js good","exit":0,"output":"observer accepted the correct implementation\n"},{"name":"bad","command":"node features/steps/shape-refuses-foreign-hook-failure__driver/run.js bad","exit":1,"output":"observer rejected all 6 wrong implementations\n"}]}
