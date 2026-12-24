Feature: Shape removes the repositories a round leaves behind
  This feature runs real shapings in package shape with a sample Git project and a scripted
  executor whose round makes files and returns a valid proposal.

  Background:
    Given shape-removes-its-leftover-files: the shape package is compiled with its scripted shaper

  Scenario: A new empty repository at the checkout root is removed
    When shape-removes-its-leftover-files: a round runs git init in a new folder at the checkout root and leaves it empty
    Then shape-removes-its-leftover-files: the package is published
    And shape-removes-its-leftover-files: "scratch-copy" is gone
    And shape-removes-its-leftover-files: the removal event names "scratch-copy"

  Scenario: A new repository two folders down is removed with its files
    When shape-removes-its-leftover-files: a round makes a repository two folders down holding a committed file and a read-only file
    Then shape-removes-its-leftover-files: the package is published
    And shape-removes-its-leftover-files: "tmp/try/repo" is gone

  Scenario: An older repository stays while the new one is removed
    When shape-removes-its-leftover-files: a round makes a new repository beside a repository that was there before
    Then shape-removes-its-leftover-files: the package is published
    And shape-removes-its-leftover-files: "scratch-copy" is gone
    And shape-removes-its-leftover-files: "old-copy" is still there with the same files

  Scenario: An older folder with an untracked file stays
    When shape-removes-its-leftover-files: a round runs git init in an older folder holding an untracked file
    Then shape-removes-its-leftover-files: the folder "notes" is still there with everything it held

  Scenario: An older folder with only an ignored file stays
    When shape-removes-its-leftover-files: a round runs git init in an older folder holding only an ignored file
    Then shape-removes-its-leftover-files: the folder "cache" is still there with everything it held

  Scenario: An older empty folder stays
    When shape-removes-its-leftover-files: a round runs git init in an older empty folder
    Then shape-removes-its-leftover-files: the folder "spare" is still there with everything it held

  Scenario: A symlink in a removed repository is removed as a link
    When shape-removes-its-leftover-files: the new repository of a round holds a symlink to a folder outside the checkout
    Then shape-removes-its-leftover-files: the package is published
    And shape-removes-its-leftover-files: "scratch-copy" is gone
    And shape-removes-its-leftover-files: the folder outside the checkout is unchanged

  Scenario: A repository that cannot be removed stops the round with the system error
    When shape-removes-its-leftover-files: the new repository of a round holds a file in a folder without write permission
    Then shape-removes-its-leftover-files: the round stops with "shape_untracked_remove_failed"
    And shape-removes-its-leftover-files: the stop names "scratch-copy" and shows "permission denied"
    And shape-removes-its-leftover-files: nothing is published
