Feature: Skip readiness repeat when another gate refuses
  This feature checks that an overlapped readiness acceptance timeout is neither repeated nor reported when another gate has already refused the submission.

  Scenario: Overlapped timeout is not repeated or reported when a static check refuses
    Given skip-readiness-repeat-when-refused: a scripted readiness that times out on its first call, with a static check beside it that refuses
    When skip-readiness-repeat-when-refused: the submission is checked
    Then skip-readiness-repeat-when-refused: the scripted readiness was called 1 time
    And skip-readiness-repeat-when-refused: no repeat event or progress line was written
    And skip-readiness-repeat-when-refused: the feedback contains only the held refusal and no readiness refusal

  Scenario: Overlapped timeout is not repeated or reported when a literal check refuses
    Given skip-readiness-repeat-when-refused: a scripted readiness that times out on its first call, with a scripted literal check beside it that refuses and a static check that passes
    When skip-readiness-repeat-when-refused: the submission is checked
    Then skip-readiness-repeat-when-refused: the scripted readiness was called 1 time
    And skip-readiness-repeat-when-refused: no repeat event or progress line was written
    And skip-readiness-repeat-when-refused: the feedback contains only the held refusal and no readiness refusal
