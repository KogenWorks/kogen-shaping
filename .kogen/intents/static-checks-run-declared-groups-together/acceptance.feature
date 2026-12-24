Feature: Static checks of a declared parallel group run together
  This feature shapes made-up projects with the package's scripted shaper and no model, network or sign-in.

  Scenario: Checks of one group start together and are reported in configured order
    Given static-checks-run-declared-groups-together: the scripted shaper harness is built
    When static-checks-run-declared-groups-together: the paired project is shaped
    Then static-checks-run-declared-groups-together: the first "static_checks" event shows check "first" with status "passed"
    And static-checks-run-declared-groups-together: the first "static_checks" event shows check "second" with status "passed"
    And static-checks-run-declared-groups-together: the static check progress lines are "kogen: static check first passed" and then "kogen: static check second passed"

  Scenario: A run without the shaped files waits for the whole group
    Given static-checks-run-declared-groups-together: the scripted shaper harness is built
    When static-checks-run-declared-groups-together: the base-run project is shaped
    Then static-checks-run-declared-groups-together: the first "static_checks" event shows check "bad" with status "attributable"
    And static-checks-run-declared-groups-together: slow.saw-shaped exists afterwards

  Scenario: Timed-out checks of a group are repeated alone and their overlapped time counts once
    Given static-checks-run-declared-groups-together: the scripted shaper harness is built
    When static-checks-run-declared-groups-together: the overlapped-timeouts project is shaped
    Then static-checks-run-declared-groups-together: check "solo" ran once, beside no other check
    And static-checks-run-declared-groups-together: checks "one" and "two" ran together first and each was then repeated alone
    And static-checks-run-declared-groups-together: the time not charged to the shaping budget is 120000 ms
