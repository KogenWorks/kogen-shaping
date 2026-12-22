Feature: Invalid question-check answers are asked once more and recorded
  This feature exercises the real Shape question-check flow in package shape with its scripted
  external executor and scripted local provider (no real model). When a question-check answer is
  invalid, Kogen records an event in events.ndjson (with attempt number, reason, and redacted
  answer cut to 2,000 bytes) and asks once more with the same questions and an added line quoting
  what was wrong. Only when the second answer is also invalid does Shape end with
  shape/question_check_invalid saying two answers were invalid.

  Scenario: External route recovers when first question-check answer has no items and second is valid
    When invalid-question-check-is-asked-again: the external-recover case is shaped
    Then invalid-question-check-is-asked-again: the question reaches the user
    And invalid-question-check-is-asked-again: exactly 2 question-check calls were made
    And invalid-question-check-is-asked-again: the second question-check call includes the question text "Which wording?"
    And invalid-question-check-is-asked-again: the second question-check call quotes the questionInvalid reason for 1 question
    And invalid-question-check-is-asked-again: events.ndjson has 1 invalid question-check event
    And invalid-question-check-is-asked-again: invalid question-check event 1 has attempt 1 and reason containing "expected one item for each question 1 to 1"

  Scenario: Native route recovers when first question-check answer has no items and second is valid
    When invalid-question-check-is-asked-again: the native-recover case is shaped
    Then invalid-question-check-is-asked-again: the question reaches the user
    And invalid-question-check-is-asked-again: exactly 2 question-check calls were made
    And invalid-question-check-is-asked-again: the second question-check call includes the question text "Which wording?"
    And invalid-question-check-is-asked-again: the second question-check call quotes the questionInvalid reason for 1 question
    And invalid-question-check-is-asked-again: events.ndjson has 1 invalid question-check event
    And invalid-question-check-is-asked-again: invalid question-check event 1 has attempt 1 and reason containing "expected one item for each question 1 to 1"

  Scenario: External route fails when both question-check answers are invalid and redacts and truncates recorded answers
    When invalid-question-check-is-asked-again: the external-both-invalid case is shaped
    Then invalid-question-check-is-asked-again: Shape fails with "shape/question_check_invalid" and nothing is asked
    And invalid-question-check-is-asked-again: the error message says two answers were invalid
    And invalid-question-check-is-asked-again: exactly 2 question-check calls were made
    And invalid-question-check-is-asked-again: events.ndjson has 2 invalid question-check events
    And invalid-question-check-is-asked-again: invalid question-check event 1 has attempt 1 and reason containing "expected one item for each question 1 to 1"
    And invalid-question-check-is-asked-again: invalid question-check event 1 has the answer cut to at most 2000 bytes and credentials redacted
    And invalid-question-check-is-asked-again: invalid question-check event 2 has attempt 2 and reason containing "an item is malformed"

  Scenario: Native route fails when both question-check answers are invalid and redacts and truncates recorded answers
    When invalid-question-check-is-asked-again: the native-both-invalid case is shaped
    Then invalid-question-check-is-asked-again: Shape fails with "shape/question_check_invalid" and nothing is asked
    And invalid-question-check-is-asked-again: the error message says two answers were invalid
    And invalid-question-check-is-asked-again: exactly 2 question-check calls were made
    And invalid-question-check-is-asked-again: events.ndjson has 2 invalid question-check events
    And invalid-question-check-is-asked-again: invalid question-check event 1 has attempt 1 and reason containing "expected one item for each question 1 to 1"
    And invalid-question-check-is-asked-again: invalid question-check event 1 has the answer cut to at most 2000 bytes and credentials redacted
    And invalid-question-check-is-asked-again: invalid question-check event 2 has attempt 2 and reason containing "an item is malformed"

  Scenario: External route makes one call and records no invalid event when the first answer is valid
    When invalid-question-check-is-asked-again: the external-valid-first case is shaped
    Then invalid-question-check-is-asked-again: the question reaches the user
    And invalid-question-check-is-asked-again: exactly 1 question-check call was made
    And invalid-question-check-is-asked-again: events.ndjson has 0 invalid question-check events

  Scenario: Native route makes one call and records no invalid event when the first answer is valid
    When invalid-question-check-is-asked-again: the native-valid-first case is shaped
    Then invalid-question-check-is-asked-again: the question reaches the user
    And invalid-question-check-is-asked-again: exactly 1 question-check call was made
    And invalid-question-check-is-asked-again: events.ndjson has 0 invalid question-check events
