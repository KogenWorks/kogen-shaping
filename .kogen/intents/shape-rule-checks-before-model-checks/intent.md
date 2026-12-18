# Run rule checks before model checks in Shape

Slug: shape-rule-checks-before-model-checks
Model: not applicable — the change runs existing deterministic rule checks before model checks on each submission and introduces no new state
Acceptance:
- .kogen/intents/shape-rule-checks-before-model-checks/acceptance.feature
- features/steps/shape-rule-checks-before-model-checks__steps.js
- features/steps/shape-rule-checks-before-model-checks__harness.js

For every Shape submission (`sh.submit`, external sessions included), run every deterministic rule-based check before any model check (decision, literal, example, contract review) and return all rule failures together in one feedback message into the same conversation rather than one at a time. The rule pass reuses the checks `lintPackage` already runs — the existing submission gates plus the `controls.json` schema check, the assumption-marker format check and the step limit check — rather than adding a second implementation. When any rule check fails, Shape makes no model call for that submission; this replaces the previous behavior where `carried_decisions`, `decision_evidence` and `decision_record` refusals still started the model checks and early gates returned one failure at a time. A submission with no rule failure behaves unchanged. Out of scope: the model checks' own prompts and logic, readiness, round limits, the native loop, new rules and proof-size feedback.

## Decisions
- Every Shape submission (`sh.submit`, external sessions included) runs all deterministic rule-based checks — existing submission gates, controls.json schema, assumption-marker format and step limit — before any model check (decision, literal, example, contract review) by reusing the rules lintPackage already runs rather than adding a second implementation. (evidence: shape/shape.go; shape/checkpackage.go; shape/checkorder.go) (source: request)
- All failing rule checks for a submission are returned together in one feedback message into the same conversation, not one at a time, and when any rule check fails Shape makes no model call for that submission. (evidence: shape/shape.go; shape/checkorder.go) (source: request)
- A submission with no rule failure proceeds through the existing model checks (decision, literal, example and contract review) and publication path unchanged. (evidence: shape/shape.go; shape/checkorder.go; shape/examples.go; shape/literal.go; shape/decision.go; shape/contract.go) (source: request)
- Out of scope items remain unchanged: the model checks' own prompts and logic, readiness, round limits, the native loop, new rules and proof-size feedback. (evidence: shape/shape.go; shape/external.go) (source: request)
- Existing tests in shape/batch_refusal_test.go that asserted model checks ran after a deterministic decision_record refusal are updated to reflect that rule failures now stop model checks, while preserving coverage of combined refusals and retry progress. (evidence: shape/batch_refusal_test.go; shape/question_test.go) (source: request)
- Acceptance exercises external Shape through a Go-overlay test harness on the scripted shapeExec fixture with an example-check wrapper, running the rules-fail and clean cases once per process and checking the recorded feedback and executor call counts. (decision: D1, round 1) (constraint: The overlay test file path never exists in the repository) (constraint: Step definition bodies never obtain an exit code through go run, npm run or npx) (evidence: shape/lineup_shape_test.go; shape/helper_test.go; shape/external_check_progress_test.go; shape/examples.go) (source: request)

## Source comparison
- Need (rule checks before model checks for every `sh.submit` submission, external included; reuse lintPackage rules for existing gates, controls.json schema, assumption-marker format and step limit; return all failures together in one message into the same conversation; zero model calls when any rule fails): addressed by Decisions and Scenario "Rules first, together".
- Need (a submission with no rule failure behaves unchanged): addressed by Decisions and Scenario "Clean package unchanged".
- Out of scope (model checks' own prompts and logic, readiness, round limits, native loop, new rules, proof-size feedback): preserved unchanged.
- Acceptance 1 (external round with untracked evidence path, controls.json missing a required key and malformed assumption marker returns one feedback message listing all three with 0 calls to decision, literal, example and contract executors; bad controls for starting model checks on carried_decisions or decision_evidence failure and for returning only the first failure): addressed by Scenario "Rules first, together" and controls.json.
- Acceptance 2 (clean package with no rule failure calls each model check once as today; bad control skipping model checks always): addressed by Scenario "Clean package unchanged" and controls.json.

## Tests
- All deterministic rule failures are reported together in one message with zero model calls: add an external Shape integration test in shape/ using newShpFx, useExternalShape and scripted executors counting decision, literal, example and contract calls (integration)
- A clean package with no rule failures runs each model check once and publishes unchanged: add an external Shape integration test in shape/ verifying each scripted model check runs once (integration)
- Combined refusals and retry progress after rule-first gating: update TestDecisionRecordRefusalIsReportedWithTheLaterGates, TestCheapGateAndReadinessRefusalsAreReportedTogether and TestFixingSomeGatesEachRoundIsNotStoppedEarly in shape/batch_refusal_test.go (regression)
- Single-gate decision_evidence feedback format and check_package behavior remain intact: run TestShapeDecisionEvidenceNative, TestShapeDecisionEvidenceExternal and TestCheckPackageReturnsEveryDeterministicProblemWithoutARound (existing)
- End-to-end external Shape rule-first gating and clean-package parity: run acceptance.feature via shape-rule-checks-before-model-checks__steps.js and shape-rule-checks-before-model-checks__harness.js (scenario)

## Feasibility
- evidence: {"id":"rule-order-observer","kind":"observer","inputs":["features/steps/shape-rule-checks-before-model-checks__steps.js","features/steps/shape-rule-checks-before-model-checks__harness.js",".kogen/intents/shape-rule-checks-before-model-checks/acceptance.feature"],"observers":["features/steps/shape-rule-checks-before-model-checks__steps.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/shape-rule-checks-before-model-checks__steps.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/shape-rule-checks-before-model-checks__steps.js bad","exit":1,"output":"rejected\n"}]}
