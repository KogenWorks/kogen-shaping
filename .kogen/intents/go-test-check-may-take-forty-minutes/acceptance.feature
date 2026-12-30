Feature: go-test check runs with a 40-minute timeout
  This feature updates only the go-test command line in .kogen/project.yaml so Go uses a 40-minute timeout instead of its default 10 minutes.

  Scenario: go-test check runs with a 40-minute timeout
    Given go-test-check-may-take-forty-minutes: the project configuration file is read
    Then go-test-check-may-take-forty-minutes: the go-test check command includes the 40-minute timeout

  Scenario: Only the go-test command line changes in project.yaml
    Given go-test-check-may-take-forty-minutes: the project configuration file is read
    Then go-test-check-may-take-forty-minutes: every other line of the project configuration file is byte for byte unchanged
