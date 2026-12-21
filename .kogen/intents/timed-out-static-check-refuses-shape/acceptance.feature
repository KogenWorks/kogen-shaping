Feature: Timed-out static checks repeat once alone and refuse Shape if they still time out
  This feature exercises the real Shape entry point with scripted static checks, a fake clock,
  readiness and model checks. A check that times out is repeated once alone; a second timeout
  or a later-round session-memory hit refuses the submission through the static_checks gate.

  Scenario: A check that times out twice refuses the submission without publishing
    When timed-out-static-check-refuses-shape: the project for double-timeout is shaped
    Then timed-out-static-check-refuses-shape: the Intent is not published
    And timed-out-static-check-refuses-shape: check "slow" was started 2 times in total
    And timed-out-static-check-refuses-shape: the second run of "slow" ran alone
    And timed-out-static-check-refuses-shape: the round 1 refusal text is "Static check slow timed out after 120 s, alone and beside other checks; the shaped files are not established by it. Nothing was published."
    And timed-out-static-check-refuses-shape: the progress line "kogen: static check slow unavailable: timed out after 120 s" appeared 1 time
    And timed-out-static-check-refuses-shape: round 1 recorded a submission_refused event for gate "static_checks"
    And timed-out-static-check-refuses-shape: shape_time recorded static_uncharged_ms 240000

  Scenario: A check that times out first and passes alone publishes with outcome checked
    When timed-out-static-check-refuses-shape: the project for repeat-passes is shaped
    Then timed-out-static-check-refuses-shape: check "slow" was started 2 times in total
    And timed-out-static-check-refuses-shape: the second run of "slow" ran alone
    And timed-out-static-check-refuses-shape: the Intent is published
    And timed-out-static-check-refuses-shape: the round 1 static outcome is "checked"

  Scenario: A check that times out first and fails alone on a shaped file is refused with the static refusal
    When timed-out-static-check-refuses-shape: the project for repeat-fails is shaped
    Then timed-out-static-check-refuses-shape: the Intent is not published
    And timed-out-static-check-refuses-shape: the second run of "slow" ran alone
    And timed-out-static-check-refuses-shape: the round 1 refusal text contains "Static checks: the shaped files fail 1 configured static check(s); nothing was published."
    And timed-out-static-check-refuses-shape: the round 1 refusal text contains "features/steps/is-even__steps.js"
    And timed-out-static-check-refuses-shape: round 1 recorded a submission_refused event for gate "static_checks"

  Scenario: A check that is not found runs once and publishes with outcome unknown
    When timed-out-static-check-refuses-shape: the project for not-found is shaped
    Then timed-out-static-check-refuses-shape: the Intent is published
    And timed-out-static-check-refuses-shape: check "missing" was started 1 time in total
    And timed-out-static-check-refuses-shape: the round 1 static outcome is "unknown"

  Scenario: A check that timed out twice in round 1 is skipped and refused in round 2
    When timed-out-static-check-refuses-shape: the project for skipped-round-2 is shaped
    Then timed-out-static-check-refuses-shape: the Intent is not published
    And timed-out-static-check-refuses-shape: check "slow" was started 2 times in total
    And timed-out-static-check-refuses-shape: the round 2 refusal text contains "Static check slow timed out after 120 s"
    And timed-out-static-check-refuses-shape: the round 2 refusal text contains "round 1"
    And timed-out-static-check-refuses-shape: round 2 recorded a submission_refused event for gate "static_checks"
