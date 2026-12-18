Feature: Size Shape proof to the change
  This feature verifies that the shaper instructions guide proof sizing, driver justification and
  intent.md non-duplication with regenerated prompt goldens, and that external Shape sends at most
  one non-refusing advisory finding per package for a driver program or large package size when
  intent.md lacks a `## Proof size` section.

  Scenario: The shaper instructions state proof sizing, driver justification and non-duplication guidance
    When shape-proof-proportion: the "small" case is shaped externally
    Then shape-proof-proportion: the first shaper request instructions include the sizing, driver and non-duplication guidance
    And shape-proof-proportion: the prompt golden tests pass and shaper_policy_golden.json records the guidance

  Scenario: A driver program gets one finding without Proof size, proceeds on identical resubmission, and gets no finding with Proof size
    When shape-proof-proportion: the "driver" case is shaped externally
    Then shape-proof-proportion: the first submission gets one finding naming "features/steps/is-even__driver/main.go" and "## Proof size"
    And shape-proof-proportion: no refusal is recorded and the identical resubmission publishes
    When shape-proof-proportion: the "driver-with-reason" case is shaped externally
    Then shape-proof-proportion: no finding is sent and the first submission publishes with no refusal

  Scenario: A small package gets no finding
    When shape-proof-proportion: the "small" case is shaped externally
    Then shape-proof-proportion: no finding is sent and the first submission publishes with no refusal

  Scenario: A large package gets one finding without Proof size, proceeds on identical resubmission, and gets no finding with Proof size
    When shape-proof-proportion: the "large" case is shaped externally
    Then shape-proof-proportion: the first submission gets one finding naming the package line count and "## Proof size"
    And shape-proof-proportion: no refusal is recorded and the identical resubmission publishes
    When shape-proof-proportion: the "large-with-reason" case is shaped externally
    Then shape-proof-proportion: no finding is sent and the first submission publishes with no refusal

  Scenario: A package with both a driver program and large size gets one finding message
    When shape-proof-proportion: the "driver-and-large" case is shaped externally
    Then shape-proof-proportion: the first submission gets one combined finding naming "features/steps/is-even__driver/main.go", the package line count and "## Proof size" once
    And shape-proof-proportion: no refusal is recorded and the identical resubmission publishes
