Feature: Static checks that time out on the unchanged repository do not refuse Shape
  This feature exercises the real Shape entry point with fake static checks and the shaping clock.
  If a configured static check times out twice in a submission, Shape runs it once without the
  shaped files under the same 1800 s limit before judging. A check that also times out without the
  shaped files is recorded as preexisting with static outcome unknown and does not refuse Shape.

  Scenario: A check that times out twice with the shaped files and also without them publishes with outcome unknown
    When check-too-long-for-shape-is-not-a-refusal: the project for preexisting-timeout is shaped
    Then check-too-long-for-shape-is-not-a-refusal: the Intent is published in session 1
    And check-too-long-for-shape-is-not-a-refusal: after session 1 check "slow" was started 3 times in total
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 check "slow" has status "preexisting"
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 the static outcome is "unknown"
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 no submission_refused event was recorded for gate "static_checks"
    And check-too-long-for-shape-is-not-a-refusal: the progress reports that check "slow" cannot finish within the limit on the unchanged repository
    And check-too-long-for-shape-is-not-a-refusal: session 1 shape_time recorded static_uncharged_ms 360000

  Scenario: A check that times out twice with the shaped files and passes without them is refused with the timeout text
    When check-too-long-for-shape-is-not-a-refusal: the project for attributable-pass is shaped
    Then check-too-long-for-shape-is-not-a-refusal: the Intent is not published in session 1
    And check-too-long-for-shape-is-not-a-refusal: after session 1 check "slow" was started 3 times in total
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 the refusal text is "Static check slow timed out after 1800 s, alone and beside other checks; the shaped files are not established by it. Nothing was published."
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 a submission_refused event was recorded for gate "static_checks"
    And check-too-long-for-shape-is-not-a-refusal: session 1 shape_time recorded static_uncharged_ms 270000

  Scenario: A check that times out twice with the shaped files and fails without them is refused with the timeout text
    When check-too-long-for-shape-is-not-a-refusal: the project for attributable-fail is shaped
    Then check-too-long-for-shape-is-not-a-refusal: the Intent is not published in session 1
    And check-too-long-for-shape-is-not-a-refusal: after session 1 check "slow" was started 3 times in total
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 the refusal text is "Static check slow timed out after 1800 s, alone and beside other checks; the shaped files are not established by it. Nothing was published."
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 a submission_refused event was recorded for gate "static_checks"
    And check-too-long-for-shape-is-not-a-refusal: session 1 shape_time recorded static_uncharged_ms 260000

  Scenario: In round 2 of the same session a pre-existing timed-out check is not started and does not refuse
    When check-too-long-for-shape-is-not-a-refusal: the project for round-2-skip is shaped
    Then check-too-long-for-shape-is-not-a-refusal: the Intent is published in session 1
    And check-too-long-for-shape-is-not-a-refusal: after session 1 check "slow" was started 3 times in total
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 1 check "slow" has status "preexisting"
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 2 check "slow" has status "preexisting" with wall_ms 0
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 2 the static outcome is "unknown"
    And check-too-long-for-shape-is-not-a-refusal: in session 1 round 2 no submission_refused event was recorded for gate "static_checks"

  Scenario: A new session on the same base tree reuses the recorded base timeout
    When check-too-long-for-shape-is-not-a-refusal: the project for base-reuse is shaped
    Then check-too-long-for-shape-is-not-a-refusal: the Intent is published in session 1
    And check-too-long-for-shape-is-not-a-refusal: the Intent is published in session 2
    And check-too-long-for-shape-is-not-a-refusal: after session 1 check "slow" was started 3 times in total
    And check-too-long-for-shape-is-not-a-refusal: after session 2 check "slow" was started 5 times in total
    And check-too-long-for-shape-is-not-a-refusal: in session 2 round 1 check "slow" has status "preexisting" with base_wall_ms 0
    And check-too-long-for-shape-is-not-a-refusal: in session 2 round 1 the static outcome is "unknown"
