Feature: Check a request for contradictions on its own
  This feature calls the exported function once per scenario in a small temporary project with a
  scripted model. The project holds an earlier Intent, a saved shaping and an uncommitted change.

  Scenario Outline: A reported contradiction is returned with both lines, their numbers and the reason
    Given request-contradictions-checked-alone: the request
      """
      # Upload limits

      Uploads are limited to 1,000 rows.

      Keep the upload page as it is.

      Uploads have no row limit.
      """
    And request-contradictions-checked-alone: the model reports "Uploads are limited to 1,000 rows." against "Uploads have no row limit." because "a limit and no limit exclude each other"
    When request-contradictions-checked-alone: the request is checked with a <route> shape role
    Then request-contradictions-checked-alone: the only finding is line 3 "Uploads are limited to 1,000 rows." against line 7 "Uploads have no row limit." because "a limit and no limit exclude each other"
    And request-contradictions-checked-alone: the model was asked 1 time

    Examples:
      | route       |
      | native      |
      | claude-code |

  Scenario: A pair with a line that is not in the request is dropped
    Given request-contradictions-checked-alone: the request
      """
      # Upload limits

      Uploads are limited to 1,000 rows.

      Keep the upload page as it is.

      Uploads have no row limit.
      """
    And request-contradictions-checked-alone: the model reports "Uploads are limited to 1,000 rows." against "Uploads are limited to 5,000 rows." because "two limits"
    And request-contradictions-checked-alone: the model reports "Uploads are limited to 1,000 rows." against "Uploads have no row limit." because "a limit and no limit exclude each other"
    When request-contradictions-checked-alone: the request is checked with a native shape role
    Then request-contradictions-checked-alone: the only finding is line 3 "Uploads are limited to 1,000 rows." against line 7 "Uploads have no row limit." because "a limit and no limit exclude each other"

  Scenario: No contradiction is an empty list
    Given request-contradictions-checked-alone: the request
      """
      Uploads are limited to 1,000 rows.
      """
    When request-contradictions-checked-alone: the request is checked with a native shape role
    Then request-contradictions-checked-alone: the result is an empty list without an error
    And request-contradictions-checked-alone: the model was asked 1 time

  Scenario: A failed model call is an error
    Given request-contradictions-checked-alone: the request
      """
      Uploads are limited to 1,000 rows.
      """
    When request-contradictions-checked-alone: the request is checked and every model call fails
    Then request-contradictions-checked-alone: the function returns an error

  Scenario: An invalid model answer is an error
    Given request-contradictions-checked-alone: the request
      """
      Uploads are limited to 1,000 rows.
      """
    When request-contradictions-checked-alone: the request is checked and the model answers without request_contradictions
    Then request-contradictions-checked-alone: the function returns an error

  Scenario: A request the model-free check refuses reaches no model
    Given request-contradictions-checked-alone: the request
      """
      Add calc.is_even(n).

      ## Acceptance
      1. Four is even. Outcome: is_even(4) returns true.
      2. Even accepted. Outcome: true is returned by is_even(4).
      """
    When request-contradictions-checked-alone: the request is checked with a native shape role
    Then request-contradictions-checked-alone: the only request finding is "scenarios 1 (request line 4) and 2 (request line 5) have the same observable outcome: merge them into one scenario or give one of them a different outcome"
    And request-contradictions-checked-alone: the model was asked 0 times

  Scenario: The project and its saved shaping stay as they were
    Given request-contradictions-checked-alone: the request
      """
      Uploads are limited to 1,000 rows.
      """
    When request-contradictions-checked-alone: the request is checked with a native shape role
    Then request-contradictions-checked-alone: git status of the project is unchanged
    And request-contradictions-checked-alone: .kogen/intents holds what it held before
    And request-contradictions-checked-alone: the saved shaping of the project is as it was
    And request-contradictions-checked-alone: the evidence of the call is under .kogen/local

  Scenario: The model gets the request as the caller gave it and no Intent
    Given request-contradictions-checked-alone: the request
      """
      Tools without actions stay as they are.
      Edit `.kogen/project.yaml` to name the tools. Keep its other lines.

      No tool has `oneOf`.
      """
    When request-contradictions-checked-alone: the request is checked with a native shape role
    Then request-contradictions-checked-alone: the model received the whole request text
    And request-contradictions-checked-alone: the model received no Intent text
    And request-contradictions-checked-alone: the model was told to "compare lines that keep something unchanged with results that other lines demand"
    And request-contradictions-checked-alone: the model was told to "check in the code where that decides the matter"

  Scenario: The model can read the project's files and cannot change them
    Given request-contradictions-checked-alone: the request
      """
      The add function stays as it is.
      Adding two numbers returns text.
      """
    And request-contradictions-checked-alone: the model reports "The add function stays as it is." against "Adding two numbers returns text." because "calc.js returns a number today"
    When request-contradictions-checked-alone: the request is checked and the model first reads "calc.js" and tries to overwrite "README.md"
    Then request-contradictions-checked-alone: the model received "function add(a, b) { return a + b }" from the file
    And request-contradictions-checked-alone: the file it tried to overwrite keeps its bytes
    And request-contradictions-checked-alone: the only finding is line 1 "The add function stays as it is." against line 2 "Adding two numbers returns text." because "calc.js returns a number today"
