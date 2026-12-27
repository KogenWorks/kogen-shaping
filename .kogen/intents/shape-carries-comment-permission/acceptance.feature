Feature: Shape carries comment permissions from requests and prompts
  This feature verifies the comment permission instructions, Shape and approval handling
  (including request-intent packages), and living spec promise @SHP-15.

  Scenario: Shaper, Refine and Revise instructions carry the comment permission rule
    Given shape-carries-comment-permission: the shape package is compiled with its scripted shaper
    When shape-carries-comment-permission: the "prompt-rule" journey runs
    Then shape-carries-comment-permission: shaping, refine and revise instructions each contain the comment permission rule

  Scenario: Shape accepts a comment permission it writes and lists it under Permitted comments
    Given shape-carries-comment-permission: the shape package is compiled with its scripted shaper
    When shape-carries-comment-permission: the "shape-writes-comment-perm" journey runs
    Then shape-carries-comment-permission: the shaping publishes with exit 0
    And shape-carries-comment-permission: the approval card shows "Permitted comments" with "This change adds comments in lib/a.ex: the request asks for a @doc."
    And shape-carries-comment-permission: the approval card does not contain "Silenced checks"

  Scenario: A comment permission does not permit silencing and a request comment permission must be carried
    Given shape-carries-comment-permission: the shape package is compiled with its scripted shaper
    When shape-carries-comment-permission: the "comment-perm-no-silence" journey runs
    Then shape-carries-comment-permission: round 1 feedback contains "added eslint silence for rule no-undef"
    And shape-carries-comment-permission: the shaping publishes with exit 0
    When shape-carries-comment-permission: the "request-comment-perm-carried" journey runs
    Then shape-carries-comment-permission: round 1 feedback contains "Permission line from the request is missing from intent.md: This change adds comments in lib/a.ex: the request asks for a @doc."
    And shape-carries-comment-permission: the shaping publishes with exit 0

  Scenario: Malformed comment permissions are refused on request and request-intent approval
    Given shape-carries-comment-permission: the shape package is compiled with its scripted shaper
    When shape-carries-comment-permission: the "malformed-request" journey runs
    Then shape-carries-comment-permission: the request refusal contains "malformed comment permission" and "exact repository-relative file path"
    When shape-carries-comment-permission: the "malformed-request-intent-approve" journey runs
    Then shape-carries-comment-permission: approval fails with class "intent/silencing" and message containing "malformed comment permission"
    When shape-carries-comment-permission: the "valid-request-intent-card" journey runs
    Then shape-carries-comment-permission: the approval card shows "Permitted comments" with "This change adds comments in lib/a.ex: the request asks for a @doc."

  Scenario: Living spec includes promise SHP-15 and passes
    Given shape-carries-comment-permission: the repository checkout is ready
    Then shape-carries-comment-permission: the living spec defines "@SHP-15" in prose and feature files
    And shape-carries-comment-permission: the living spec script succeeds
