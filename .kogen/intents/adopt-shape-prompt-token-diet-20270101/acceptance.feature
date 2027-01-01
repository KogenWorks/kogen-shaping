# model: none — trimming Shape prompt prose introduces no state, order or concurrency
# Acceptance line 1 ("Shape runs on Gemini models produce valid ready Shape packages at the same rate as the current prompt.") cannot run live Gemini calls in offline acceptance; the local scenario checks that a scripted Shape run still emits the trimmed instructions and completes with the expected Shape request structure.
Feature: Trim Shape prompt to cut token overhead
  This feature verifies that the Shape prompt sent to providers is at least 20% smaller than the 40441-byte pre-diet baseline while preserving valid Shape request handling.

  Scenario: Shape instructions are reduced by at least 20 percent
    Given adopt-shape-prompt-token-diet-20270101: a built shape test runner
    When adopt-shape-prompt-token-diet-20270101: a scripted Shape run records its first provider request
    Then adopt-shape-prompt-token-diet-20270101: the first request instructions are at most 32352 bytes
    And adopt-shape-prompt-token-diet-20270101: the reduction from the 40441-byte baseline is at least 20 percent

  Scenario: Scripted Shape run still delivers a valid request with trimmed prompt
    Given adopt-shape-prompt-token-diet-20270101: a built shape test runner
    When adopt-shape-prompt-token-diet-20270101: a scripted Shape run records its first provider request
    Then adopt-shape-prompt-token-diet-20270101: the Shape run completes with its scripted question result
    And adopt-shape-prompt-token-diet-20270101: the first request instructions contain no unreplaced template placeholders
