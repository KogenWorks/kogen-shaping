# Load step module paths in the control

Slug: control-loads-step-module-paths
Model: not applicable — one stateless preload that substitutes modules and a root lookup for acceptance code; it keeps no workflow state
Acceptance:
- .kogen/intents/control-loads-step-module-paths/acceptance.feature
- features/steps/control-loads-step-module-paths__steps.js

Shape's unpassable-step control (`shape/unpassable_preload.js`, run with `shape/unpassable_support.js`) skips itself when a step file resolves a module outside the steps folder or resolves the project root while it loads. The control must load such step files and report their scenarios.

Two step files that load together must both load in the control run: a sibling step file that calls `createRequire(require.resolve('../../calc'))` at load time, and a step file that joins `fs.realpathSync(path.resolve(__dirname, '../..'))` to a child path at load time. Neither may fail with an encoded slash error, and no stand-in may reach `path.join`.

The control report tells three outcomes apart: a passing literal assertion (passed, no stand-in used), an unconditional thrown error (failed, no stand-in used) and a call on a substituted external module (failed, stand-in used). Static and dynamic module substitutions keep the requested name, including slashes and punctuation, in the failure the step reports. No external implementation is run.

Only a load-time call of `fs.realpathSync` with one string argument equal to the working directory or its real path gets the actual root from `realpathSync`. Every other lookup, and every root lookup made while a scenario runs, still yields a stand-in. The existing control checks, shared step files, hooks and phase policy stay as they are.

The acceptance steps and hooks this Intent adds that run asynchronously disable inherited deadlines for their work, including child startup and teardown, and the acceptance runs from a clean checkout of the candidate tree.

## Decisions
- Resolving a module for acceptance code never fails with an encoded slash error, and the substituted module keeps the requested name, including slashes and punctuation. (constraint: the name in the failure message is the requested specifier, unchanged) (evidence: shape/unpassable_preload.js; shape/unpassable_test.go) (source: request)
- A load-time `fs.realpathSync` call whose only argument is a string equal to the working directory or its real path returns the real result; any other `realpathSync` call (more than one argument, another path, `realpathSync.native`) and every call while a scenario runs yields a stand-in. (constraint: only a load-time single string argument equal to the working directory or its real path gets the actual root) (evidence: shape/unpassable_preload.js) (source: request)
- No external implementation is run: a substituted module's own code never executes. (constraint: no external implementation is run) (evidence: shape/unpassable_preload.js) (source: request)
- The acceptance drives the real `shape/unpassable_preload.js` and `shape/unpassable_support.js` from a Node and Cucumber control command built the way the control builds it, over a fixture generated in a scratch directory, because a Node-only run keeps each control well inside the check budget; Go's embedded copy is the same file. The asynchronous steps and the hook of the acceptance disable inherited deadlines. (constraint: asynchronous steps and hooks disable inherited deadlines for their work) (evidence: shape/unpassable.go) (assumption: a Node-only run of the preload file equals the control run Go performs, since Go only embeds that file and passes the same environment and arguments) (source: request)
- The change adds no comments, fallbacks, options or settings. (constraint: nothing beyond the outcomes above) (source: request)
- A stand-in module's URL keeps the requested name in its query, not in its path, so a resolved name with slashes never produces an encoded slash in a file URL and the load hook recovers the exact name from the query. (decision: D1, round 1) (constraint: the name in the failure message is the requested specifier, unchanged) (evidence: shape/unpassable_preload.js; shape/unpassable_test.go) (assumption: Observed in an external scratch run only: require.resolve of an outside module failed with ERR_INVALID_FILE_URL_PATH on the unchanged preload and loaded with the query form; Kogen's own readiness has not run it.) (source: request)
- A load-time fs.realpathSync call whose only argument is a string equal to the working directory or its real path returns the real result; any other realpathSync call (more than one argument, another path, realpathSync.native) and every call while a scenario runs yields a stand-in. (decision: D2, round 1) (constraint: only a load-time single string argument equal to the working directory or its real path gets the actual root) (evidence: shape/unpassable_preload.js) (assumption: realpathSync.native is kept as a stand-in because the existing wrapper treats it separately; the request does not name it.) (source: request)
- No external implementation is run: a substituted module's own code never executes. (decision: D3, round 1) (constraint: no external implementation is run) (evidence: shape/unpassable_preload.js) (assumption: none beyond the scratch run in which a marker written by the outside module was never created.) (source: request)
- The acceptance drives the real shape/unpassable_preload.js and shape/unpassable_support.js from a Node and Cucumber control command built the way the control builds it, over a fixture generated in a scratch directory, because a Node-only run keeps each control well inside the check budget; Go's embedded copy is the same file. (decision: D4, round 1) (constraint: the asynchronous steps and the hook disable inherited deadlines with {timeout: -1}) (evidence: shape/unpassable.go; features/steps/k_unpassable_step_steps.js) (assumption: A Node-only run of the preload file equals the control run Go performs, since Go only embeds that file and passes the same environment and arguments; not exercised through the Go control in this session beyond the existing TestUnpassable* tests passing with the corrected file via an overlay.) (source: request)
- The change adds no comments, fallbacks, options or settings. (decision: D5, round 1) (constraint: nothing beyond the outcomes above) (assumption: none) (source: request)
- Resolving a module for acceptance code never fails with an encoded slash error, and the substituted module keeps the requested name, including slashes and punctuation. (decision: D6, round 1) (constraint: the name in the failure message is the requested specifier, unchanged) (evidence: shape/unpassable_preload.js; shape/unpassable_test.go) (assumption: Observed in an external scratch run only: require.resolve of an outside module failed with ERR_INVALID_FILE_URL_PATH on the unchanged preload; Kogen's own readiness has not run it.) (source: request)
- The acceptance drives the real shape/unpassable_preload.js and shape/unpassable_support.js from a Node and Cucumber control command built the way the control builds it, over a fixture generated in a scratch directory, because a Node-only run keeps each control well inside the check budget; Go's embedded copy is the same file. The asynchronous steps and the hook of the acceptance disable inherited deadlines. (decision: D7, round 1) (constraint: asynchronous steps and hooks disable inherited deadlines for their work) (evidence: shape/unpassable.go) (assumption: A Node-only run of the preload file equals the control run Go performs, since Go only embeds that file and passes the same environment and arguments; not exercised through the Go control in this session beyond the existing TestUnpassable* tests passing with the corrected file via an overlay.) (source: request)

## Source comparison
- Request item 1 (sibling `createRequire(require.resolve('../../calc'))` step file and a load-time `realpathSync` root join load together, no encoded slash error, no stand-in in `path.join`): addressed by the first scenario of `.kogen/intents/control-loads-step-module-paths/acceptance.feature`.
- Request item 2 (report tells a passing literal assertion, an unconditional thrown error and a call on a substituted module apart; static and dynamic substitutions keep the name; no external implementation is run): addressed by the second to fourth scenarios.
- Request item 3 (only a load-time single string argument equal to the working directory or its real path is real; other and scenario-time lookups stay stand-ins; existing checks, shared step files, hooks and phase policy intact): addressed by the fifth scenario and by the existing checks named in Tests.
- Request item 4 (new asynchronous steps and hooks disable inherited deadlines, behavior proved in a clean checkout): addressed by D4 and by the fixture living in a scratch directory.
- Request "Not wanted" (no comments, fallbacks, options): addressed by D5.
- Request decisions (shape never stops as not ready; modules before library; no AGENTS.md or GEMINI.md; no hard limits): no conflict; the Intent adds no limit, no library and no guidance file.

## Tests
- Sibling step files resolving an outside module and the project root load together: first scenario, the control runs a fixture with both step files and reports every scenario (scenario)
- The control tells a passing literal assertion, a thrown error and a call on a substituted module apart: second scenario (scenario)
- Static and dynamic substitutions keep the requested name: third scenario (scenario)
- No external implementation is run: fourth scenario (scenario)
- Only the load-time single string working directory lookup gets the actual root: fifth scenario (scenario)
- The existing control checks keep their behavior: TestUnpassableControlStandIns and TestUnpassableControlLoadTimeFixtureRead in shape/unpassable_test.go (existing)

## Feasibility
- none
