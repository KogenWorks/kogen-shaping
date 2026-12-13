Feature: Locate the intentscore model stubs on PATH
  This feature runs TestCoverageAndModel with a PATH that holds only stub executables named true and false, so the test shows where it finds the commands it runs as the model checker.

  Scenario: The success and failure stubs are the true and false executables found on PATH
    Given locate-intentscore-model-stubs-on-path: a PATH directory with a "true" stub that exits 0
    And locate-intentscore-model-stubs-on-path: a PATH directory with a "false" stub that exits 1
    When locate-intentscore-model-stubs-on-path: TestCoverageAndModel runs with that directory as its only PATH
    Then locate-intentscore-model-stubs-on-path: the test passed with its four subtests passing
    And locate-intentscore-model-stubs-on-path: the "true" stub was executed
    And locate-intentscore-model-stubs-on-path: the "false" stub was executed

  Scenario: The success stub is really run and its failing exit is judged by the rule assertion
    Given locate-intentscore-model-stubs-on-path: a PATH directory with a "true" stub that exits 1
    And locate-intentscore-model-stubs-on-path: a PATH directory with a "false" stub that exits 1
    When locate-intentscore-model-stubs-on-path: TestCoverageAndModel runs with that directory as its only PATH
    Then locate-intentscore-model-stubs-on-path: the test failed in the subtest "model_success"

  Scenario: A missing true executable fails the setup
    Given locate-intentscore-model-stubs-on-path: a PATH directory with a "false" stub that exits 1
    When locate-intentscore-model-stubs-on-path: TestCoverageAndModel runs with that directory as its only PATH
    Then locate-intentscore-model-stubs-on-path: the test failed during setup naming the missing "true" executable

  Scenario: A missing false executable fails the setup
    Given locate-intentscore-model-stubs-on-path: a PATH directory with a "true" stub that exits 0
    When locate-intentscore-model-stubs-on-path: TestCoverageAndModel runs with that directory as its only PATH
    Then locate-intentscore-model-stubs-on-path: the test failed during setup naming the missing "false" executable

  Scenario: The test source needs no hardcoded bin directory binary and no operating system branch
    Then locate-intentscore-model-stubs-on-path: the test source names no hardcoded bin directory path and no operating system branch
