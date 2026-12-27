Feature: Approval model

  @MOD-1
  Scenario: Approval and preflight follow the model on every recorded trace
    When the recorded approval traces are replayed
    Then approval and preflight agreed with the model at every step
