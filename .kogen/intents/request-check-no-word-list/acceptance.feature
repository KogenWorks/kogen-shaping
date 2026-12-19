Feature: Remove word-list refusal from request check
  This feature verifies that the request check never refuses a numbered acceptance item for lacking
  a word-list match, passes items without an Outcome clause to the shaper in context, leaves
  contexts with all outcomes byte-identical, keeps the long-name, unlanded-dependency and
  same-outcome refusals, and keeps the retained request-check tests passing.

  Scenario: Quoted lines pass
    When request-check-no-word-list: the "quoted-lines" case is observed
    Then request-check-no-word-list: requestFindings returns 0 findings
    And request-check-no-word-list: the fake shaper client records 1 call

  Scenario: No-outcome item reaches the shaper
    When request-check-no-word-list: the "no-outcome" case is observed
    Then request-check-no-word-list: no "request/needs_rewrite" refusal is printed
    And request-check-no-word-list: the shaper context includes a note naming item "2" and "The flag." to state its outcome or ask a question

  Scenario: Items with an outcome add no note
    When request-check-no-word-list: the "all-outcomes" case is observed
    Then request-check-no-word-list: the shaper context matches the baseline byte-for-byte with no extra note

  Scenario: Long name still refuses
    When request-check-no-word-list: the "long-name" case is observed
    Then request-check-no-word-list: requestFindings returns a finding containing "has a 249-character name"
    And request-check-no-word-list: the fake shaper client records 0 calls

  Scenario: Unlanded dependency still refuses
    When request-check-no-word-list: the "unlanded-dep" case is observed
    Then request-check-no-word-list: requestFindings returns a finding containing "`Depends-on: product-index` names a prerequisite that is not in this checkout's history"
    And request-check-no-word-list: the fake shaper client records 0 calls

  Scenario: Same outcome still refuses
    When request-check-no-word-list: the "same-outcome" case is observed
    Then request-check-no-word-list: requestFindings returns a finding containing "have the same observable outcome"
    And request-check-no-word-list: the fake shaper client records 0 calls

  Scenario: Retained tests pass
    When request-check-no-word-list: the retained shape request-check tests are run
    Then request-check-no-word-list: the retained tests pass with long-name, Depends-on, same-outcome, wrapped and note-after-list cases intact
