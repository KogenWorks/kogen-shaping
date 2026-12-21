Feature: Contract review runs beside cheap refusals
  This feature exercises checkSubmission in package shape with the local scripted provider and
  replayed acceptance reports when a submission has held cheap refusals.

  Scenario: Literal refusal with clean readiness reports contract review refusal together
    Given contract-review-runs-beside-cheap-refusals: the local scripted fixture is available
    When contract-review-runs-beside-cheap-refusals: the "literal-contract" draft is checked
    Then contract-review-runs-beside-cheap-refusals: the first feedback contains "Literal check: " before "Contract check: "
    And contract-review-runs-beside-cheap-refusals: round 1 records 1 contract_review event and 0 wrong_implementation_check events
    And contract-review-runs-beside-cheap-refusals: both submission_refused events of round 1 share the same total
    And contract-review-runs-beside-cheap-refusals: resubmitting the same package records no second contract_review event

  Scenario: Static refusal with clean readiness and clean review reports failing reference run and caches the review
    Given contract-review-runs-beside-cheap-refusals: the local scripted fixture is available
    When contract-review-runs-beside-cheap-refusals: the "static-wrong-impl" draft is checked
    Then contract-review-runs-beside-cheap-refusals: the first feedback contains "Static checks: " before "Wrong-implementation check: "
    And contract-review-runs-beside-cheap-refusals: round 1 records 1 contract_review event and 1 wrong_implementation_check event
    And contract-review-runs-beside-cheap-refusals: the second round with unchanged review input reuses the cached review

  Scenario: Literal refusal with readiness refusal runs no contract review
    Given contract-review-runs-beside-cheap-refusals: the local scripted fixture is available
    When contract-review-runs-beside-cheap-refusals: the "literal-readiness" draft is checked
    Then contract-review-runs-beside-cheap-refusals: no contract_review event is recorded
    And contract-review-runs-beside-cheap-refusals: the first feedback contains "Literal check: " and "not ready:"

  Scenario: Literal refusal with a held rule refusal runs no contract review
    Given contract-review-runs-beside-cheap-refusals: the local scripted fixture is available
    When contract-review-runs-beside-cheap-refusals: the "literal-rule" draft is checked
    Then contract-review-runs-beside-cheap-refusals: no contract_review event is recorded
