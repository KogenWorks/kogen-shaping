Feature: Show and check request literals before submit
  This feature verifies that the shaper's first input lists request literals under a fixed
  heading when present, omits it when absent, and that check_package checks request literals
  without requiring them in literals, deduplicates overlapping entries, drops the stale
  notCheckedHere phrase, and records no refusal or model call.

  Scenario: First input lists request literals
    When request-literals-known-before-submit: the "first-input" case is observed
    Then request-literals-known-before-submit: the first input contains "The package states each of these request values unchanged:" followed by a line holding "--max-width 80"
    And request-literals-known-before-submit: the first input for a plain request omits "The package states each of these request values unchanged:"

  Scenario: check_package reports missing request literal without literals argument
    When request-literals-known-before-submit: the "missing-literal" case is observed
    Then request-literals-known-before-submit: the check_package answer without literals has a literal_check section naming "--max-width 80" with "status: missing"
    And request-literals-known-before-submit: passing "--max-width 80" in literals lists it once in the literal_check section
    And request-literals-known-before-submit: the last line does not contain "request literals you did not pass in literals" and keeps the other items
    And request-literals-known-before-submit: check_package recorded 0 submission_refused events, called 0 models and wrote nothing

  Scenario: check_package passes when package carries request literal
    When request-literals-known-before-submit: the "present-literal" case is observed
    Then request-literals-known-before-submit: the check_package answer returns "check_package: no deterministic problem found"
    And request-literals-known-before-submit: the last line does not contain "request literals you did not pass in literals" and keeps the other items
    And request-literals-known-before-submit: check_package recorded 0 submission_refused events, called 0 models and wrote nothing

  Scenario: Plain request without literals matches baseline except last line
    When request-literals-known-before-submit: the "plain-request" case is observed
    Then request-literals-known-before-submit: the plain-request check_package answers match the baseline before the last line
    And request-literals-known-before-submit: the last line does not contain "request literals you did not pass in literals" and keeps the other items
