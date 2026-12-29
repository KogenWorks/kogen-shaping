Feature: Share shape test fixtures and stabilize clock test

  Scenario: newShpFxRun reuses a shared template repository
    Given shape-parallel-tests-and-hang-guard: the checkout contains shape fixture and clock tests
    Then shape-parallel-tests-and-hang-guard: newShpFxRun reuses a shared template repository and avoids per-fixture accept.sh writes
    And shape-parallel-tests-and-hang-guard: ".kogen/project.yaml" is unchanged

  Scenario: TestControlsTimeCapHungRunEndedAndNamed is independent of trace order
    Given shape-parallel-tests-and-hang-guard: the checkout contains shape fixture and clock tests
    Then shape-parallel-tests-and-hang-guard: TestControlsTimeCapHungRunEndedAndNamed does not rely on global Aux/trace line count
    And shape-parallel-tests-and-hang-guard: go test -count=5 -run TestControlsTimeCapHungRunEndedAndNamed ./shape passes
    And shape-parallel-tests-and-hang-guard: ".kogen/project.yaml" is unchanged
