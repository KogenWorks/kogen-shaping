Feature: kogen-shape command

  @CMD-1
  Scenario: Help is a successful run
    When kogen-shape runs with "--help"
    Then the command exits 0
    And stdout is one JSON result with no intent and no error
    And stderr shows the usage line
    When kogen-shape runs with "-h"
    Then the command exits 0
    And stdout is one JSON result with no intent and no error
    And stderr shows the usage line
    When kogen-shape runs with "--help" and an extra argument
    Then the command is refused with exit 2 saying "help"
    When kogen-shape runs with "-h" and an extra argument
    Then the command is refused with exit 2 saying "help"

  @CMD-2
  Scenario: A malformed invocation is refused
    When kogen-shape runs with no arguments
    Then the command is refused with exit 2 saying "usage: kogen-shape"
    When kogen-shape runs without a project
    Then the command is refused with exit 2 saying "usage: kogen-shape"
    When kogen-shape runs without a slug
    Then the command is refused with exit 2 saying "usage: kogen-shape"
    When kogen-shape runs without a request
    Then the command is refused with exit 2 saying "usage: kogen-shape"
    And an empty project and an empty request argument are refused with exit 2 saying "usage: kogen-shape"
    When kogen-shape runs with an extra argument
    Then the command is refused with exit 2 saying "usage: kogen-shape"
    When kogen-shape runs with "--nonsense"
    Then the command is refused with exit 2 saying "nonsense"
    And every malformed slug is refused with exit 2 saying "usage: kogen-shape"
    And every well-formed slug reaches shaping, refused with exit 3 saying "not_a_git_repo"

  @CMD-3
  Scenario: An unusable request is refused
    When kogen-shape reads a request file that does not exist
    Then the command is refused with exit 2 saying "read request"
    When kogen-shape reads a directory as the request file
    Then the command is refused with exit 2 saying "read request"
    And every non-UTF-8 request from stdin and from a file is refused with exit 2 saying "must be UTF-8"
    And every blank request from stdin and from a file is refused with exit 2 saying "nonempty"
    And a request between blank lines from stdin and from a file reaches shaping, refused with exit 3 saying "not_a_git_repo"

  @CMD-4
  Scenario: A revision needs the full hash
    When kogen-shape shapes a folder that is not a Git repository
    Then the command is refused with exit 3 saying "not_a_git_repo"
    And every malformed revision hash is refused with exit 2 saying "--revise requires"
    And every full revision hash reaches shaping, refused with exit 3 saying "not_a_git_repo"

  @CMD-5
  Scenario: The evidence flags go together
    When kogen-shape runs with an evidence manifest and no digest
    Then the command is refused with exit 2 saying "must be given together"
    When kogen-shape runs with an evidence digest and no manifest
    Then the command is refused with exit 2 saying "must be given together"
    And every malformed evidence digest is refused with exit 2 saying "64-character"
    And every full evidence digest reaches shaping, refused with exit 3 saying "not_a_git_repo"
    Given a signed-in project
    When kogen-shape runs with an empty evidence manifest and a valid digest
    Then the command is refused with exit 2 saying "must be given together"

  @CMD-6
  Scenario: A refused shaping keeps its exit status
    When kogen-shape shapes a folder that is not a Git repository
    Then the command is refused with exit 3 saying "not_a_git_repo"
    Given a project that is not signed in
    When kogen-shape shapes the current project
    Then the command is refused with exit 4 and an error
    Given a signed-in project
    When kogen-shape shapes a request file whose two scenarios share one outcome
    Then the command is refused with exit 1 saying "rewrite"
    Given a signed-in project
    And the shaper asks two questions before it submits
    When the request is shaped
    And kogen-shape answers one of two pending questions
    Then the command is refused with exit 5 and an error
    Given a committed draft
    When kogen-shape shapes a new request on the existing draft
    Then the command is refused with exit 5 saying "already shaped"
    When kogen-shape revises the draft under another hash
    Then the command is refused with exit 1 saying "refinement_stale"
    Given an unanswered shaping question
    When kogen-shape revises the draft under another hash
    Then the command is refused with exit 5 saying "questions_pending"
