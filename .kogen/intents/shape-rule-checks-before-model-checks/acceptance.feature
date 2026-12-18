Feature: Run rule checks before model checks in Shape
  This feature verifies that Shape runs its deterministic rule checks before any model check,
  returns all rule failures together in one feedback message without calling any model check,
  and leaves a clean package's model checks unchanged.

  Scenario: Rules first, together
    When shape-rule-checks-before-model-checks: the "rules-fail" case is shaped externally
    Then shape-rule-checks-before-model-checks: one feedback message in the same conversation lists the untracked evidence path, the controls.json missing key, and the malformed assumption marker
    And shape-rule-checks-before-model-checks: the scripted decision, literal, example and contract executors are called 0 times

  Scenario: Clean package unchanged
    When shape-rule-checks-before-model-checks: the "clean" case is shaped externally
    Then shape-rule-checks-before-model-checks: the scripted decision, literal, example and contract executors are each called 1 time
    And shape-rule-checks-before-model-checks: the clean Intent publishes with no refusal
