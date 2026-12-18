# Size Shape proof to the change

Slug: shape-proof-proportion
Model: not applicable — prompt text and a single-bit per-package advisory feedback check; no multi-step state machine
Acceptance:
- .kogen/intents/shape-proof-proportion/acceptance.feature
- features/steps/shape-proof-proportion__steps.js
- features/steps/shape-proof-proportion__harness.js

Shape's instructions guide the shaper to size the Intent proof package to the change, and external Shape sends one advisory (never refusing) finding when a submitted package adds a hand-written driver program or exceeds a documented typical-size threshold without a `## Proof size` section in `intent.md`. Out of scope: model checks, readiness, round limits, the order or set of rule checks, the native loop, and any numeric cap that refuses.

## Decisions
- The shaper instructions in `shape/prompts/shaper.md` state plain guidance with no quotas on sizing the proof to the change: write the fewest scenarios that decide each requested behavior; a package far larger than the change is a signal to cut, not to extend; a hand-written driver program is justified only when no existing step or fixture can observe the behavior and the reason must be stated in `intent.md` in a `## Proof size` section; and do not copy into `intent.md` what the request, the repository or the acceptance already hold. (evidence: shape/prompts/shaper.md) (source: request)
- The prompt goldens (`shape/testdata/shaper_policy_golden.json`, `shape/testdata/prompts_golden.json`, and `shape/testdata/force_ordinary_golden.json`) are regenerated from the updated prompt with `go test ./shape -update`. (evidence: shape/policy_test.go; shape/policy_golden_test.go; shape/testdata/shaper_policy_golden.json; shape/testdata/prompts_golden.json; shape/testdata/force_ordinary_golden.json) (source: request)
- Proportion and driver findings are feedback with a way through, never a refusal. Nothing refuses on size or on a driver. (evidence: shape/shape.go) (source: request)
- The size trigger uses one documented constant in the code derived from the measured 451 landed items from 11-17 Dec 2026 (median 229 package lines; packages of 500 or more lines landed 55% on the first attempt); it is not a cap and only triggers the advisory finding. (source: request)
- A finding names the driver program file or the package line count (or both when both triggers apply) and states that the shaper may keep the proof by stating the reason in `intent.md` in a `## Proof size` section; with that section present, no finding is sent. (source: request)
- Without a `## Proof size` section, the finding is sent once per package into the same conversation and records no refusal; an identical resubmission proceeds. The Build chooses whether the finding uses a round toward the round limit and states its choice in its commit message. (evidence: shape/shape.go; shape/external.go) (source: request)
- A package that has both a driver program and a large size gets one finding message, not one per trigger or per file. (source: request)
- The stated reason lives in `intent.md` only; no other surface changes, and the native loop, model checks, readiness, round limits and the order or set of rule checks remain unchanged. (evidence: shape/shape.go) (source: request)
- Acceptance drives external Shape through a Go-overlay harness on the scripted shapeExec fixture of shape/helper_test.go and shape/lineup_shape_test.go, one subtest per case run once per process, and the steps judge recorded observations. (decision: D1, round 1) (constraint: The overlay test file path never exists in the repository) (constraint: Step definition bodies never obtain an exit code through go run, npm run or npx) (evidence: shape/helper_test.go; shape/lineup_shape_test.go; shape/external_check_progress_test.go) (source: request)
- A hand-written driver program is any file under the configured steps folder that is not a top-level JavaScript step definition file directly under that folder. (decision: D2, round 1) (evidence: shape/stepownership.go; shape/shape.go) (assumption: Helper modules directly under the steps folder are distinguished from subdirectory program files such as features/steps/<slug>__driver/main.go; the Build may refine non-step detection if needed while recognizing program files under the steps folder) (source: request)

## Source comparison
- Need (a) (shaper instructions for sizing proof to the change, fewest scenarios, signal to cut, driver justification stated in `intent.md`, non-duplication of request/repo/acceptance, plain guidance with no quotas): addressed by the prompt Decision and verified by Scenario 1 against both the first external shaper request and `shape/testdata/shaper_policy_golden.json`.
- Need (b) (advisory feedback never refusing, driver trigger under steps folder, documented size threshold constant from 451 landed items / median 229 / 500+ at 55%, naming file/line count and `## Proof size` section, suppressed when section present, sent once per package into the same conversation, identical resubmission proceeds, round-limit choice in commit message, `intent.md` only): addressed by the Decisions and verified by the driver, size and combined acceptance scenarios.
- Out of scope (model checks, readiness, round limits, order or set of rule checks, native loop, any numeric cap that refuses): preserved unchanged by scoping the advisory check to external Shape without altering readiness, model checks, round limits or refusal gates.
- Acceptance 1 (Prompt + regenerated `shaper_policy_golden.json` and prompt goldens + old prompt bad control): addressed by Scenario 1 and the `old-prompt` control in `controls.json`.
- Acceptance 2 (Driver without/with `## Proof size`, no refusal, identical resubmission proceeds + bad controls refusing resubmission and ignoring section): addressed by Scenario 2 and the `refuse-driver-resubmission` and `ignore-proof-size-section` controls in `controls.json`.
- Acceptance 3 (Small ~150 lines no finding, large ~900 lines one finding, proceed and `## Proof size` rules + bad control refusing large package): addressed by Scenarios 3 and 4 and the `refuse-large-package` control in `controls.json`.
- Acceptance 4 (Both driver and large size get one finding message, not one per trigger or per file + bad control sending two): addressed by Scenario 5 and the `two-findings-per-package` control in `controls.json`.

## Tests
- Shaper instructions include sizing, driver justification and `intent.md` non-duplication guidance: extend `shape/policy_test.go` to assert the guidance in `ShaperInstructions()` (unit)
- Prompt goldens match the updated `shape/prompts/shaper.md`: regenerate goldens so `TestShaperPolicyGolden`, `TestPromptsAreByteEqualToTheElixirFunctions` and `TestShapeForceWireCompatibility` pass (existing)
- Driver program and package line-count triggers, `## Proof size` suppression, single combined finding per package, zero refusals and identical resubmission proceeding: add external Shape tests using `newShpFx`, `useExternalShape` and `shapeExec` in `shape/` (integration)
- End-to-end external Shape prompt, driver, size and combined-finding behavior: run the acceptance feature via `shape-proof-proportion__harness.js` and `shape-proof-proportion__steps.js` (scenario)

## Feasibility
- Observer control verified outside the checkout with Node: `good` exited 0 with `accepted\n` and `bad` exited 1 with `rejected\n`.
- evidence: {"id":"proportion-observer","kind":"observer","inputs":["features/steps/shape-proof-proportion__steps.js","features/steps/shape-proof-proportion__harness.js",".kogen/intents/shape-proof-proportion/acceptance.feature"],"observers":["features/steps/shape-proof-proportion__steps.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/shape-proof-proportion__steps.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/shape-proof-proportion__steps.js bad","exit":1,"output":"rejected\n"}]}
