Feature: Reference implementation run covers every scenario
  This feature checks that when controls.json supplies a correct implementation, Shape runs the
  whole acceptance with it before offering the package, even when the contract review returned no
  checked property, and refuses the package when any scenario fails, including a scenario outside
  the reviewed properties.

  Background:
    Given reference-run-covers-every-scenario: the scripted Shape harness is ready

  Scenario: The correct implementation is run when the review checked nothing
    When reference-run-covers-every-scenario: Shape runs on a sample repo whose review returns no checked property and whose controls.json has a passing correct implementation and one wrong implementation
    Then reference-run-covers-every-scenario: Shape offers the package
    And reference-run-covers-every-scenario: Shape's control record shows 1 acceptance run for the correct implementation and 0 wrong implementations tested

  Scenario: A correct implementation that fails a scenario stops the package
    When reference-run-covers-every-scenario: Shape runs on a sample repo whose review returns no checked property and whose correct implementation fails scenario "Second scenario" at step "Then is-even: second check passes" with error line "Finding already exists: c-001"
    Then reference-run-covers-every-scenario: Shape offers no package
    And reference-run-covers-every-scenario: Shape's refusal output names scenario "Second scenario", step "Then is-even: second check passes", and error line "Finding already exists: c-001"

  Scenario: Every scenario has to pass, not only the checked ones
    When reference-run-covers-every-scenario: Shape runs on a sample repo whose review checks only scenario "First scenario" and whose correct implementation passes "First scenario" but fails "Second scenario"
    Then reference-run-covers-every-scenario: Shape offers no package
    And reference-run-covers-every-scenario: Shape's refusal output names scenario "Second scenario"
