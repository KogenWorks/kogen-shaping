Feature: The scenario of shape-static-check-base-run-once expects one run per round
  This feature runs the scenario of the earlier Intent with the project's acceptance command and
  reads the result that Cucumber reports for it and for its steps.

  Scenario: The earlier scenario passes on the repository's code
    When base-run-scenario-counts-one-run: the scenario of Intent "shape-static-check-base-run-once" is run on the repository's code
    Then base-run-scenario-counts-one-run: its step ending with "ran with the shaped files 2 times, once in each of the two rounds" is reported as "PASSED"
    And base-run-scenario-counts-one-run: the run reports "1 scenario (1 passed)" and ends with exit 0

  Scenario Outline: With an observed count of <count> the step that says 2 times is <result>
    When base-run-scenario-counts-one-run: the scenario of Intent "shape-static-check-base-run-once" is run with an observed count of <count> runs with the shaped files
    Then base-run-scenario-counts-one-run: its step ending with "ran with the shaped files 2 times, once in each of the two rounds" is reported as "<result>"

    Examples:
      | count | result |
      | 2     | PASSED |
      | 4     | FAILED |
