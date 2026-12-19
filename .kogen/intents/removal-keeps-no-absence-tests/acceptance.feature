Feature: A removal keeps no tests that only assert absence
  This feature verifies that Shape places absence-only removal proofs in intent.md as one-time
  proofs instead of kept acceptance scenarios or step files, allows pure removals with zero kept
  scenarios, evaluates one-time proofs and remaining checks, keeps normal scenarios for kept
  behaviour in mixed changes, and never decides by matching words in the request.

  Scenario: A pure removal adds no kept scenarios
    When removal-keeps-no-absence-tests: a pure removal request is shaped and approved
    Then removal-keeps-no-absence-tests: the approved package has zero kept scenarios and zero step files and lists one-time proofs

  Scenario: The one-time proofs are checked
    When removal-keeps-no-absence-tests: the pure removal one-time proofs are evaluated before and after removal
    Then removal-keeps-no-absence-tests: evaluation fails naming the proof while present and succeeds once removed with passing checks

  Scenario: Kept behaviour still gets scenarios
    When removal-keeps-no-absence-tests: a mixed removal and behaviour-change request is shaped and approved
    Then removal-keeps-no-absence-tests: the approved package keeps scenarios only for the changed behaviour and lists one-time proofs for the removal

  Scenario: The decision does not come from wording
    When removal-keeps-no-absence-tests: two differently worded requests for the same pure removal are shaped and approved
    Then removal-keeps-no-absence-tests: both produce approved packages with zero kept absence scenarios
