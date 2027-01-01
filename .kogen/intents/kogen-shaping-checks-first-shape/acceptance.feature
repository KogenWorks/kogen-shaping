# Acceptance line 3 ("Existing shaping tests pass (go test ./...).") is verified by the configured go-test check instead of recursively invoking the Go test suite from Cucumber.
Feature: Checks-first Shape in kogen-shaping

  Scenario: Shape produces and validates acceptance checks before finalizing prose
    Given a kogen-shaping-checks-first-shape project checkout
    When I run kogen-shape with a shaped request containing checkable acceptance criteria
    Then kogen-shape exits 0 and writes intent.md
    And the validated checks-first record exists before intent.md and lists the derived checks
    And stderr reports that checks-first validated the acceptance checks

  Scenario: Missing acceptance criteria fail early during Shape
    Given a kogen-shaping-checks-first-shape project checkout
    When I run kogen-shape with a structured request missing the Acceptance section
    Then kogen-shape exits 1 with checks_first_invalid and mentions missing Acceptance section
    And no intent.md or checks-first record is written

  Scenario: Uncheckable acceptance criteria fail early during Shape
    Given a kogen-shaping-checks-first-shape project checkout
    When I run kogen-shape with a structured request containing uncheckable acceptance criteria
    Then kogen-shape exits 1 with checks_first_invalid and mentions uncheckable
    And no intent.md or checks-first record is written
