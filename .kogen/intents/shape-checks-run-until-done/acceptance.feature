Feature: Configured checks run until they are done
  This feature runs Shape and approval on scripted packages with one configured check. A stand-in on
  a fake clock takes the place of the check command. It records the limit it was given and reports a
  time-out when that limit is shorter than the time the check needs.

  Scenario: A check that fails after 336 s because of an added file is refused naming that file
    When shape-checks-run-until-done: Shape runs on a package whose check needs 336 s and fails only with the added file "features/steps/is-even__steps.js"
    Then shape-checks-run-until-done: the static checks refuse the submission naming only "features/steps/is-even__steps.js"
    And shape-checks-run-until-done: the run with the package and the base run were each given 1800 s

  Scenario: A check that never ends is cut off after 1800 s in each of its three runs
    When shape-checks-run-until-done: Shape runs on two packages in one session whose check never ends
    Then shape-checks-run-until-done: the first run, the repeat alone and the base run were each given 1800 s and no other run was made
    And shape-checks-run-until-done: the Intent is published with static outcome "unknown"
    And shape-checks-run-until-done: the recorded reason of the check is "timed out after 1800 s" in round 1 and "timed out after 1800 s in round 1; not run again in this session" in round 2
    And shape-checks-run-until-done: every progress line about the time-out names "timed out after 1800 s"
    And shape-checks-run-until-done: shape_time reports static_uncharged_ms 5400000

  Scenario: A check that never ends only with the package is refused naming the limit in force
    When shape-checks-run-until-done: Shape runs on a package whose check never ends with the package and passes without it
    Then shape-checks-run-until-done: the submission is refused with "Static check slow timed out after 1800 s, alone and beside other checks; the shaped files are not established by it. Nothing was published."

  Scenario: Approval gives the check the same limit
    When shape-checks-run-until-done: approval runs on a package without a recorded static result whose check needs 336 s and fails only with the added file "features/steps/fixture_steps.js"
    Then shape-checks-run-until-done: the static checks refuse the submission naming only "features/steps/fixture_steps.js"
    And shape-checks-run-until-done: the run with the package and the base run were each given 1800 s
