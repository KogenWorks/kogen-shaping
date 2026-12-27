Feature: Checking a request on its own

  @REQ-1
  Scenario: Defects found without a model are returned without asking one
    Given a project that is not signed in
    When the text of a request whose two scenarios share one outcome is checked
    Then the check finds "same observable outcome"
    And the check reports no contradictions
    And one request_text_check event is recorded
    When the text of a request with a scenario name over 200 characters is checked
    Then the check finds "character name"
    When the text of a request that depends on an Intent that never landed is checked
    Then the check finds "Depends-on: missing-intent"
    When the text of a request with a malformed silencing permission is checked
    Then the check finds "malformed silencing permission"
    And the model was never asked
    Given a signed-in project
    And the checking model reports no contradictions
    When the text of a request whose two scenarios share one outcome is checked
    Then the check finds "same observable outcome"
    And the check reports no contradictions
    And the model was never asked
    Given a signed-in project with a landed prerequisite and origin "calc"
    And an Intent landed only on another branch
    Then every defective request is returned as one finding with no contradictions and no error
    Given the checkout is not signed in
    Then every defective request is returned as one finding with no contradictions and no error
    And the model was never asked

  @REQ-2
  Scenario: Contradicting lines are reported with their line numbers
    Given a signed-in project
    And the checking model reads a file and reports two contradicting pairs plus invalid pairs
    When a six line request with a duplicate line is checked
    Then the check reports the two contradicting pairs with their first line numbers
    Given a signed-in project
    And the checking model reports no contradictions
    When a two line request is checked
    Then the check reports no findings and no contradictions
    Given a signed-in project
    And the checking model quotes a later line before an earlier one
    When a request with blank lines is checked
    Then the check reports the quoted lines in the model's order with their line numbers

  @REQ-3
  Scenario: A failing model is an error
    Given a signed-in project
    When a two line request is checked
    Then the check fails with exit 4 in class "provider" with empty results and error event
    Given a project that is not signed in
    When a two line request is checked
    Then the check fails with exit 4 in class "provider" as "login"
    And the model was never asked
    And every provider failure of the check is an error with exit 4 in class "provider" and no result

  @REQ-4
  Scenario: An answer that is not a valid report is an error
    Given a signed-in project
    And the checking model repeatedly omits request_contradictions
    When a two line request is checked
    Then the check is refused with exit 1 as "request_check_invalid"
    Given a signed-in project
    And the checking model repeatedly answers without a tool call
    When a two line request is checked
    Then the check is refused with exit 1 as "request_check_invalid"
    Given a signed-in project
    And the checking model repeatedly makes two submit_request_check calls at once
    When a two line request is checked
    Then the check is refused with exit 1 as "request_check_invalid"
    Given a signed-in project
    And the checking model repeatedly stalls on the same file read
    When a two line request is checked
    Then the check is refused with exit 1 as "request_check_invalid"
    Given a signed-in project
    And the checking model answers with three quotes once and then reports no contradictions
    When a two line request is checked
    Then the check reports no findings and no contradictions
    Given a signed-in project
    And the checking model answers with a null list of contradictions
    When a two line request is checked
    Then the check reports no findings and no contradictions
    And every invalid report is refused with exit 1 as "request_check_invalid"

  @REQ-5
  Scenario: Checking leaves tracked files alone
    Given a signed-in project
    And the checking model reads a file and reports two contradicting pairs plus invalid pairs
    When a six line request with a duplicate line is checked with snapshot
    Then the working tree and files outside request checks have no change
    Given a signed-in project
    And the provider fails
    When a two line request is checked with snapshot
    Then the check fails with exit 4 in class "provider" with empty results and error event
    And the working tree and files outside request checks have no change
    Given a signed-in project
    And the checking model reports no contradictions
    When a two line request is checked with snapshot
    Then the working tree and files outside request checks have no change
    Given a project that is not signed in
    When the text of a request whose two scenarios share one outcome is checked with snapshot
    Then the working tree and files outside request checks have no change
