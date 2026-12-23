Feature: Request conflicts for a person stop Shape first
  This feature runs real shapings in package shape with its fixture project and a scripted model.
  The request holds "Print even." on line 3 and "Print yes." on line 4. No real model is called.

  Background:
    Given request-conflicts-for-a-person-stop-shape-first: the shape package is compiled with its scripted shaper

  Scenario: A first submission with a person conflict is asked at once, and its answer leads to a ready Intent
    When request-conflicts-for-a-person-stop-shape-first: the "first" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: run 1 ends with exit 5 and one saved question
    And request-conflicts-for-a-person-stop-shape-first: the question says the request contradicts itself, gives line 3 "Print even." and line 4 "Print yes.", then asks "Which word should a caller see?"
    And request-conflicts-for-a-person-stop-shape-first: the options are "Keep even" and "Change to yes"
    And request-conflicts-for-a-person-stop-shape-first: no option is recommended
    And request-conflicts-for-a-person-stop-shape-first: the model was asked exactly once in run 1
    And request-conflicts-for-a-person-stop-shape-first: the project holds no Intent files after run 1
    And request-conflicts-for-a-person-stop-shape-first: the shaper of run 2 receives "1: Keep even (answer: 1: a)"
    And request-conflicts-for-a-person-stop-shape-first: run 2 ends ready with exit 0 and no question

  Scenario: A person conflict is asked whatever else the submission holds
    When request-conflicts-for-a-person-stop-shape-first: the "first-with-files" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: run 1 ends with exit 5 and one saved question
    And request-conflicts-for-a-person-stop-shape-first: the project holds no Intent files after run 1

  Scenario Outline: An incomplete entry is refused and named
    When request-conflicts-for-a-person-stop-shape-first: the "<case>" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: the refusal of the first submission names "entry 1" and "<missing>"
    And request-conflicts-for-a-person-stop-shape-first: run 1 ends ready with exit 0 and no question

    Examples:
      | case         | missing        |
      | partial-line | request_quotes |
      | one-option   | options        |
      | no-question  | question       |

  Scenario: The decision check reports the pair as needing a person
    When request-conflicts-for-a-person-stop-shape-first: the "late-person" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: run 1 ends with exit 5 and one saved question
    And request-conflicts-for-a-person-stop-shape-first: the question says the request contradicts itself, gives line 3 "Print even." and line 4 "Print yes.", then asks "Which word should a caller see?"
    And request-conflicts-for-a-person-stop-shape-first: the options are "Keep even" and "Change to yes"
    And request-conflicts-for-a-person-stop-shape-first: no option is recommended
    And request-conflicts-for-a-person-stop-shape-first: the project holds no Intent files after run 1
    And request-conflicts-for-a-person-stop-shape-first: the draft is kept in the shaping folder

  Scenario Outline: The decision check reports a technical pair
    When request-conflicts-for-a-person-stop-shape-first: the "<case>" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: run 1 ends with exit 1, "intent/not_ready" and "the request contradicts itself"
    And request-conflicts-for-a-person-stop-shape-first: run 1 saved no question

    Examples:
      | case           |
      | late-technical |
      | late-unmarked  |

  Scenario Outline: A package without request conflicts is shaped as before
    When request-conflicts-for-a-person-stop-shape-first: the "<case>" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: run 1 ends ready with exit 0 and no question

    Examples:
      | case   |
      | absent |
      | empty  |

  Scenario: The answer starts a new conversation when the executor cannot reopen the first
    When request-conflicts-for-a-person-stop-shape-first: the "external-first" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: run 1 ends with exit 5 and one saved question
    And request-conflicts-for-a-person-stop-shape-first: the executor started 2 sessions
    And request-conflicts-for-a-person-stop-shape-first: the brief of session 2 contains the request, the saved question and the answer "1: a"
    And request-conflicts-for-a-person-stop-shape-first: run 2 ends ready with exit 0 and no question

  Scenario Outline: Other questions keep the refusal when the executor cannot reopen the conversation
    When request-conflicts-for-a-person-stop-shape-first: the "<case>" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: run 1 ends with exit 5 and one saved question
    And request-conflicts-for-a-person-stop-shape-first: run 2 ends with exit 1, "shape/question_custody_external_unresumable" and "cannot reopen the saved conversation"

    Examples:
      | case              |
      | external-ordinary |
      | external-late     |

  Scenario: Both instructions say what a conflict is
    When request-conflicts-for-a-person-stop-shape-first: the "instructions" shaping runs
    Then request-conflicts-for-a-person-stop-shape-first: the first step of "How to shape" says to compare the request's lines
    And request-conflicts-for-a-person-stop-shape-first: that step and the decision check's instructions contain "Two lines conflict only when no reasonable reading lets one change satisfy both."
    And request-conflicts-for-a-person-stop-shape-first: that step and the decision check's instructions contain "A statement of fact, missing information and an open choice are not conflicts."
    And request-conflicts-for-a-person-stop-shape-first: the check of a request text on its own still asks only for "request_quotes" and "why"
