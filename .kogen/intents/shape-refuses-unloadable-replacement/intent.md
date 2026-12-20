# Refuse unloadable step file replacements in Shape

Slug: shape-refuses-unloadable-replacement
Model: not applicable — this adds one deterministic load check on replaced step files and changes no shaping state or transitions
Acceptance:
- .kogen/intents/shape-refuses-unloadable-replacement/acceptance.feature
- features/steps/shape-refuses-unloadable-replacement__steps.js
- features/steps/shape-refuses-unloadable-replacement__driver/run.js
- features/steps/shape-refuses-unloadable-replacement__driver/observe_test.go.txt

When a package replaces one or more step files of an earlier Intent, Shape checks the replacement bytes as Build will see them before approval. It copies the candidate tree into a scratch directory with every replacement of the package applied and requires each replaced step file with Node and the step library available, without running any scenario.

If any replaced step file fails to load (syntax error or error thrown while loading), Shape refuses the submission before approval and publishes nothing. The refusal starts with `replacement does not load:`, says that nothing was published, tells the shaper to submit the complete new content of each failing file again so that it loads, and lists one line per failing file naming the file, the failure line when reported, and the first line of the error message in the same style as the step file collision refusal. The refusal returns to the shaper as feedback for the next round through the normal refusal path, and a resubmission whose replacement loads and defines its steps ends ready without this refusal.

A package whose replaced step files all load is not refused for this reason. A package with no replaced step file is unaffected and pays no extra cost. Replacements of non-step files are applied to the scratch copy when a step file is replaced, but non-step files themselves are not loaded. When Node or the step library is unavailable, the check judges nothing. Existing tests whose replacement fixtures do not load under the real step library are updated to loadable fixtures.

Unchanged: no setting, flag, or prompt change is added; readiness, controls, approval, protection, Build, the step self-check of the Intent's own step files, the step file collision refusal, and packages without step file replacements behave as before.

## Proof size
A supplied Go observer harness (`run.js` and `observe_test.go.txt`) is required because no existing step file runs `Shape` with a scripted provider against synthetic repositories using real Node and Cucumber, and running `Shape` offline without live provider credentials requires `shape`'s package-internal `newShpFx` fixture.

## Decisions
- Run the replaced step file load check after stepSelfcheck in postSubmitChecks and in refine revision checks, reading protected-changes.json via ProtectedDiff and loading only JavaScript step files directly under the configured steps directory. (decision: D1, round 1) (evidence: shape/checkorder.go; shape/refine.go; shape/history.go; shape/stepcheck.go; shape/stepownership.go) (source: request)
- Copy the candidate working tree with verify.CopyTree into a temporary scratch directory, apply every replacement row from protected-changes.json, and require each replaced step file with Node and NODE_PATH set to Cucumber without running scenarios. (decision: D2, round 1) (evidence: shape/stepcheck.go; shape/unpassable.go; shape/history.go) (source: request)
- Return a replacement_load refusal starting with 'replacement does not load:' that states nothing was published, tells the shaper to submit the complete new content of each failing file again, and lists one '- <file>:<line>: <first error line>' item per failing file (omitting :<line> when none is reported), while judging nothing when Node or Cucumber is unavailable and adding no setting, flag or prompt change. (decision: D3, round 1) (evidence: shape/foreign_hook.go; shape/checkorder.go; shape/stepcheck.go) (source: request)
- Update existing replacement test fixtures in shape/history_replace_test.go so their step files require @cucumber/cucumber and load cleanly, and observe Shape offline through a supplied scripted Go observer without a Quint model because no shaping state transitions change. (decision: D4, round 1) (evidence: shape/history_replace_test.go; shape/helper_test.go; shape/main_test.go) (source: request)

## Source comparison
- Addressed: loading every replaced step file from its replacement bytes in a scratch copy with all package replacements applied, using Node and the step library without running scenarios.
- Addressed: refusing unloadable replacements before approval with a refusal starting with `replacement does not load:`, stating nothing was published, naming each failing file, its failure line when reported, and the first line of the error message (one line per file in the style of the step file collision refusal), telling the shaper to submit the complete new content again, and returning that refusal as next-round feedback without publishing.
- Addressed: accepting a subsequent loadable resubmission, accepting packages whose replacements all load, leaving packages without step file replacements unaffected at no extra cost, not loading non-step replacements, and judging nothing when Node or the step library is unavailable.
- Addressed: adding no setting, flag, or prompt change, updating existing replacement test fixtures that would not load under the real step library, and leaving readiness, controls, approval, protection, Build, step self-check, and step file collision refusal unchanged.
- Omitted: none. Conflicting or superseded: none.

## Tests
- Replaced step file with a syntax error is refused with `replacement does not load:`, file path, line number, and first error line, and a loadable resubmission after that feedback ends ready: add an integration test in `shape/replacement_load_test.go` and observe through acceptance (integration)
- Replaced step file that throws when loaded is refused with `replacement does not load:`, file path, line number when reported, and first error line without publishing: cover in `shape/replacement_load_test.go` and acceptance (integration)
- Replaced step file depending on a replaced helper loads in a scratch tree with all replacements applied, non-step replacements are not loaded, and unavailable Node or step library judges nothing: cover in `shape/replacement_load_test.go` and acceptance (integration)
- Existing replacement tests in `shape/history_replace_test.go` use loadable step fixtures and continue to pass: update `shape/history_replace_test.go` (existing)

## Feasibility
- evidence: {"id":"replacement-load-observer","kind":"observer","inputs":[".kogen/intents/shape-refuses-unloadable-replacement/acceptance.feature",".kogen/intents/shape-refuses-unloadable-replacement/controls.json","features/steps/shape-refuses-unloadable-replacement__driver/observe_test.go.txt","features/steps/shape-refuses-unloadable-replacement__driver/run.js"],"observers":["features/steps/shape-refuses-unloadable-replacement__driver/run.js","features/steps/shape-refuses-unloadable-replacement__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"node features/steps/shape-refuses-unloadable-replacement__driver/run.js good","exit":0,"output":"observer accepted the correct implementation\n"},{"name":"bad","command":"node features/steps/shape-refuses-unloadable-replacement__driver/run.js bad","exit":1,"output":"observer rejected all 6 wrong implementations\n"}]}
