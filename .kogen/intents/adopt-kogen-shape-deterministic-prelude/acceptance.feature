# model: none — the prelude is one read-only computation before the first model turn, with no state, order or concurrency of its own
Feature: Shaping runs a deterministic prelude before the model turn

  Scenario: Shaping prepares repository context before the model turn
    Given adopt-kogen-shape-deterministic-prelude: a checkout with a tracked source directory and an untracked scratch file
    When adopt-kogen-shape-deterministic-prelude: Shape runs with a scripted model
    And adopt-kogen-shape-deterministic-prelude: Shape runs with a scripted model
    Then adopt-kogen-shape-deterministic-prelude: the first model request already lists the tracked source directory
    And adopt-kogen-shape-deterministic-prelude: the prepared context leaves out the untracked file
    And adopt-kogen-shape-deterministic-prelude: progress reports the prelude before the first model request
    And adopt-kogen-shape-deterministic-prelude: both runs prepare identical context

  # "Existing shaping outputs and contract checks remain valid when the prelude runs."
  # The contract test suite itself is run by the configured go-test check.
  Scenario: Existing shaping outputs stay valid when the prelude runs
    Given adopt-kogen-shape-deterministic-prelude: a checkout with a tracked source directory and an untracked scratch file
    When adopt-kogen-shape-deterministic-prelude: Shape runs with a scripted model
    Then adopt-kogen-shape-deterministic-prelude: Shape succeeds and writes the submitted Intent and acceptance feature
