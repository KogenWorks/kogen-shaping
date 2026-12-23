Feature: Shape carries silencing permissions from requests and guards package silences
  This feature runs real shapings, revisions, approvals and check_package calls in package
  shape with a sample Git repository and a scripted shaper.

  Background:
    Given shape-carries-silencing-permission: the shape package is compiled with its scripted shaper

  Scenario: Permission line only in Intent or in recommended answer is refused
    When shape-carries-silencing-permission: the "unpermitted-intent" journey runs
    Then shape-carries-silencing-permission: the submission is refused with nothing published
    And shape-carries-silencing-permission: the refusal contains "This change silences SampleRule in lib/a.ex: the sample contract fixes this order."
    And shape-carries-silencing-permission: the refusal contains "Only the request can permit a silenced check. Remove this line and plan the repair instead."
    When shape-carries-silencing-permission: the "unpermitted-answer" journey runs
    Then shape-carries-silencing-permission: the submission is refused with nothing published
    And shape-carries-silencing-permission: the refusal contains "This change silences SampleRule in lib/a.ex: the sample contract fixes this order."
    And shape-carries-silencing-permission: the refusal contains "Only the request can permit a silenced check. Remove this line and plan the repair instead."

  Scenario: Permission line in request is published and shown on approval card
    When shape-carries-silencing-permission: the "permitted-request" journey runs
    Then shape-carries-silencing-permission: the shaping publishes with exit 0
    And shape-carries-silencing-permission: the approval card shows "Silenced checks" with "This change silences SampleRule in lib/a.ex: the sample contract fixes this order."

  Scenario: Mismatched permission lines between request and Intent name both lines
    When shape-carries-silencing-permission: the "mismatched-lines" journey runs
    Then shape-carries-silencing-permission: the submission is refused with nothing published
    And shape-carries-silencing-permission: the refusal contains "This change silences SampleRule in lib/a.ex: the sample contract fixes this order."
    And shape-carries-silencing-permission: the refusal contains "This change silences SampleRule in lib/b.ex: the sample contract fixes this order."

  Scenario: Missing permission line in Intent and malformed line in request are refused
    When shape-carries-silencing-permission: the "missing-in-intent" journey runs
    Then shape-carries-silencing-permission: the submission is refused with nothing published
    And shape-carries-silencing-permission: the refusal contains "This change silences SampleRule in lib/a.ex: the sample contract fixes this order."
    When shape-carries-silencing-permission: the "malformed-request" journey runs
    Then shape-carries-silencing-permission: the request check refuses with line number 2 and 0 model requests

  Scenario: Added silence in an Elixir driver is refused and its removal publishes
    When shape-carries-silencing-permission: the "driver-silence" journey runs
    Then shape-carries-silencing-permission: round 1 is refused with "features/steps/sample__driver/sample_test.exs" and line "2"
    And shape-carries-silencing-permission: the shaping publishes with exit 0

  Scenario: Silence comment in a JavaScript string and in acceptance.feature is published
    When shape-carries-silencing-permission: the "string-and-feature" journey runs
    Then shape-carries-silencing-permission: the shaping publishes with exit 0

  Scenario: Replaced protected file keeping one silence publishes and adding a second is refused
    When shape-carries-silencing-permission: the "replaced-keep" journey runs
    Then shape-carries-silencing-permission: the shaping publishes with exit 0
    When shape-carries-silencing-permission: the "replaced-add" journey runs
    Then shape-carries-silencing-permission: the submission is refused with nothing published
    And shape-carries-silencing-permission: the refusal contains "features/steps/old-sample__driver/old_test.exs"

  Scenario: Package without permission lines omits Silenced checks on the approval card
    When shape-carries-silencing-permission: the "no-permissions-card" journey runs
    Then shape-carries-silencing-permission: the shaping publishes with exit 0
    And shape-carries-silencing-permission: the approval card does not contain "Silenced checks"

  Scenario: Revise carries a correction permission line through approval and hand-added lines fail approval
    When shape-carries-silencing-permission: the "revise-and-hand-edit" journey runs
    Then shape-carries-silencing-permission: the revision publishes with exit 0 and approval passes
    And shape-carries-silencing-permission: approval refuses the hand-added permission line

  Scenario: Blocked report for an unprotected path with a valid permission line ends shaping and prints it
    When shape-carries-silencing-permission: the "blocked-permitted" journey runs
    Then shape-carries-silencing-permission: shaping ends blocked with exit 1, writes nothing, and prints "This change silences SampleRule in lib/a.ex: the sample contract fixes this order." without protected-files text
    When shape-carries-silencing-permission: the "blocked-without-line" journey runs
    Then shape-carries-silencing-permission: round 1 is refused with "blocked path lib/a.ex is not protected by the current contract"
    And shape-carries-silencing-permission: the shaping publishes with exit 0

  Scenario: check_package reports permission and driver silence problems without calling a model
    When shape-carries-silencing-permission: the "check-package" journey runs
    Then shape-carries-silencing-permission: check_package reports "Only the request can permit a silenced check. Remove this line and plan the repair instead." and "features/steps/sample__driver/sample_test.exs"

  Scenario: Shaping and revise instructions carry the silencing rule
    When shape-carries-silencing-permission: the "prompt-rule" journey runs
    Then shape-carries-silencing-permission: shaping and revise instructions contain "Never plan or write a comment that silences a check, and never plan a change of a lint configuration that the request does not ask for. If the request cannot be met without one, submit a blocked report with the path and, as its reason, the exact permission line the request would need."
