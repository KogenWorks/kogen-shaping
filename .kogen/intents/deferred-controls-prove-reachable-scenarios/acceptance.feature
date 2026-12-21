Feature: Deferred controls prove reachable scenarios
  This feature verifies that a deferred controls.json runs its correct reference implementation
  across the whole acceptance, validates each unproven scenario's needs path against tracked
  files larger than 65,536 bytes or protected-changes.json, refuses unlisted failures, passing
  unproven scenarios, and bare deferrals with scenarios, reports the reference pass count and
  unproven failures in the offered notice, and allows omitting correct only when every scenario
  is listed in unproven.

  Background:
    Given deferred-controls-prove-reachable-scenarios: the scripted Shape harness is ready

  Scenario: Deferred controls run correct once and offer the package with unproven summary
    When deferred-controls-prove-reachable-scenarios: Shape runs with deferred controls where correct passes A and B, fails C with "needs large generated file", and C is listed unproven with a 70000-byte tracked file
    Then deferred-controls-prove-reachable-scenarios: Shape offers the package
    And deferred-controls-prove-reachable-scenarios: the control record shows 1 acceptance run and result "deferred"
    And deferred-controls-prove-reachable-scenarios: the offered notice states "2 of 3" passed and names scenario "C" with failure line "needs large generated file"

  Scenario: Deferred controls refuse a failing scenario not listed in unproven
    When deferred-controls-prove-reachable-scenarios: Shape runs with deferred controls where correct passes A and B, fails C, and C is not listed in unproven
    Then deferred-controls-prove-reachable-scenarios: Shape offers no package
    And deferred-controls-prove-reachable-scenarios: the refusal output names scenario "C" and step "Then is-even: check C passes"

  Scenario: Deferred controls refuse an unproven path that is neither large nor protected
    When deferred-controls-prove-reachable-scenarios: Shape runs with deferred controls where C is listed unproven needing a 1000-byte unprotected tracked file "small.dat"
    Then deferred-controls-prove-reachable-scenarios: Shape offers no package
    And deferred-controls-prove-reachable-scenarios: the refusal output contains "small.dat"

  Scenario: Deferred controls accept an unproven path listed in protected-changes.json
    When deferred-controls-prove-reachable-scenarios: Shape runs with deferred controls where C is listed unproven needing a path listed in protected-changes.json
    Then deferred-controls-prove-reachable-scenarios: Shape offers the package
    And deferred-controls-prove-reachable-scenarios: the control record shows 1 acceptance run and result "deferred"

  Scenario: Deferred controls refuse an unproven scenario that passes in the reference run
    When deferred-controls-prove-reachable-scenarios: Shape runs with deferred controls where correct passes A, B and C while C is listed unproven
    Then deferred-controls-prove-reachable-scenarios: Shape offers no package
    And deferred-controls-prove-reachable-scenarios: the refusal output names scenario "C"

  Scenario: Bare deferral with scenarios is refused naming unproven
    When deferred-controls-prove-reachable-scenarios: Shape runs on a 3-scenario package with bare deferred controls
    Then deferred-controls-prove-reachable-scenarios: Shape offers no package
    And deferred-controls-prove-reachable-scenarios: the refusal output contains "unproven"

  Scenario: Fully unproven deferral without correct is offered with 0 acceptance runs
    When deferred-controls-prove-reachable-scenarios: Shape runs on a 3-scenario package with all scenarios listed unproven and no correct implementation
    Then deferred-controls-prove-reachable-scenarios: Shape offers the package
    And deferred-controls-prove-reachable-scenarios: the control record shows 0 acceptance runs and result "deferred"
