# Accept step keywords in failure mode assertions

Slug: failure-mode-assertion-accepts-step-keyword
Model: not applicable — stateless matching of parsed Gherkin steps and refusal headline selection
Acceptance:
- .kogen/intents/failure-mode-assertion-accepts-step-keyword/acceptance.feature
- features/steps/failure-mode-assertion-accepts-step-keyword__steps.js

When a package defers `controls.json`, Shape audits failure modes in `shape/audit.go` (`auditFailureLines`). Today `auditThenSteps` returns only `st.Text` without the step keyword and `containsNormalized(stepText, assertion)` rejects a failure mode assertion that copies a Then-group line with its keyword (such as `Then <slug>: ...` or `And <text>`), refusing it with `its assertion is not the text of a Then step of the scenario`. In addition, uncovered failure mode lines (`uncovered_failure_mode | ...`) are appended to `contractConfirmed.contradictions`, so an uncovered-failure-mode-only refusal is headed by `contractHeadline` ("contradict the Intent").

After this change:
1. A failure mode assertion counts as the text of a Then step when it equals or is contained in that step's text, with or without the step's own keyword in front (`Then`, or `And`, `But`, `*` for a step that follows a `Then`, such as `And <text>`), compared by parsed step structure (`project.Step` keyword plus text) rather than a text-pattern prefix strip. An assertion that matches no Then step of the scenario is still reported with `its assertion is not the text of a Then step of the scenario`.
2. A refusal consisting of uncovered failure modes is headed by a sentence stating that a requested guarantee has a failure mode with no Then step that rejects it and what to submit instead, and does not contain "contradict the Intent". Refusals for confirmed contradictions keep `contractHeadline` containing "contradict the Intent".
3. Every other audit rule (wrong implementation described, scenario declared, scenario fails on the unchanged tree, all required directions reported) is unchanged.

## Decisions
- Compare a failure mode assertion against each parsed Then-group project.Step (Then, and And, But, * following a Then) by structure: the normalized assertion matches when it is non-empty and contained in st.Text, or when it starts with the step's own trimmed keyword plus a space and the non-empty remainder is contained in st.Text (decision: D1, round 1) (constraint: Use the parsed project.Step keyword and text rather than a text-pattern prefix strip) (constraint: Keep all other audit rules unchanged: wrong implementation described, scenario declared, scenario fails on the unchanged tree, and every required direction reported) (evidence: shape/audit.go; shape/decisions.go) (source: request)
- Store uncovered failure mode refusal lines and their fix lines separately from confirmed contradictions on contractConfirmed, so contractFeedback heads an uncovered-failure-mode refusal with a dedicated failure-mode headline stating that a requested guarantee has a failure mode with no Then step rejecting it and what to submit instead, without containing "contradict the Intent", while confirmed contradictions keep contractHeadline (decision: D2, round 1) (constraint: Confirmed contradictions keep contractHeadline containing "contradict the Intent") (constraint: Uncovered failure mode refusals do not contain "contradict the Intent") (evidence: shape/audit.go; shape/contract.go; shape/contract_check_test.go) (source: request)
- Update ksaidRun.refused() in features/steps/shape-audit-invented-contract-and-deferrals__harness.js from checking the old "Contract check:" headline string to checking len(ccRefused(f)) > 0, because uncovered-failure-mode-only refusals no longer use the contract contradiction headline (decision: D3, round 1) (constraint: Keep every other assertion in shape-audit-invented-contract-and-deferrals unchanged and equally strict) (evidence: features/steps/shape-audit-invented-contract-and-deferrals__harness.js; .kogen/intents/shape-audit-invented-contract-and-deferrals/intent.md) (source: request)

## Proof size
Acceptance uses a small Go test harness compiled into package `shape` via `go test -overlay` (the same mechanism used by `shape-invented-contract-converges` and `shape-audit-invented-contract-and-deferrals`) because `auditFailureLines` and scripted-provider Shape contract-audit runs are internal to package `shape` and cannot be observed through the standalone CLI without live provider calls.

## Source comparison
- Addressed: structural matching of `Then`, `And`, `But` and `*` step keywords in `auditFailureLines` without rejecting copied step lines (D1; Need 1; Acceptance bullets 1-3).
- Addressed: dedicated failure-mode refusal headline without "contradict the Intent", keeping the contradiction headline for confirmed contradictions (D2; Need 2; Acceptance bullet 4).
- Addressed: preserving every other audit rule (D1; Need).
- Addressed: updating the earlier Intent `shape-audit-invented-contract-and-deferrals` harness assertion that checked `"Contract check:"` on uncovered-failure-mode refusals (D3).
- Addressed: repository configured checks pass (Acceptance bullet 5).
- Preserved non-secret literals: `containsNormalized(stepText, assertion)`, `Then <slug>: ...`, `uncovered_failure_mode | ...`, `And <text>`, `Then x: the endpoint is started exactly 1 time`, `uncovered_failure_mode`, `its assertion is not the text of a Then step of the scenario`, `contradict the Intent`.
- Omitted: none.

## Tests
- Failure mode assertion with a Then keyword accepted: scenario 1 of acceptance.feature and table-driven case in shape/audit_test.go (unit)
- Continuation step assertions with And, But and star keywords accepted and wrong keyword rejected: scenario 2 of acceptance.feature and table-driven cases in shape/audit_test.go (unit)
- Unmatched assertion still reported as not matching a Then step: scenarios 2 and 3 of acceptance.feature and shape/audit_test.go (regression)
- Uncovered failure mode refusal omits the contradiction headline while confirmed contradictions keep it: scenario 3 of acceptance.feature and shape/contract_check_test.go (integration)

## Feasibility
- none
