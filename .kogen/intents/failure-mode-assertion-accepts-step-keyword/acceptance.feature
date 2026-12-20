Feature: Failure mode assertions accept step keywords and use a failure-mode headline
  This feature exercises the deferred-controls failure mode audit and refusal feedback through the shape package harness.

  Background:
    Given failure-mode-assertion-accepts-step-keyword: the failure mode audit harness has run

  Scenario: A failure mode assertion with the Then keyword is accepted
    Then failure-mode-assertion-accepts-step-keyword: the "then-keyword" case produces 0 uncovered_failure_mode lines and Shape publishes without refusal

  Scenario: Continuation step assertions with their own keyword are accepted and wrong keywords are rejected
    Then failure-mode-assertion-accepts-step-keyword: the "continuation-keywords" case accepts And, But and star with their own keywords
    And failure-mode-assertion-accepts-step-keyword: the "continuation-keywords" case reports wrong-keyword and unmatched assertions with "its assertion is not the text of a Then step of the scenario"

  Scenario: Uncovered failure mode refusals drop the contradiction headline while confirmed contradictions keep it
    Then failure-mode-assertion-accepts-step-keyword: the "uncovered-only" refusal names "uncovered_failure_mode" and "its assertion is not the text of a Then step of the scenario" without "contradict the Intent"
    And failure-mode-assertion-accepts-step-keyword: the "contradiction-only" refusal still contains "contradict the Intent"
