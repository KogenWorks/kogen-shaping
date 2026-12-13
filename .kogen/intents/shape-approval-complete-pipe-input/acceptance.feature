Feature: Complete pipe input for the step ownership scan
  This feature checks that the step ownership scan reads a large batch of step pairs through EOF
  when it arrives through a pipe in separate writes, and keeps its existing behavior.

  Scenario: Same matches for separate writes
    Given shape-approval-complete-pipe-input: the Node and Cucumber tools and the step ownership source are available
    Then shape-approval-complete-pipe-input: every pair of a batch of 60 step pairs larger than 65536 bytes, written in separate chunks, has the same ordered matches as when the whole input is available

  Scenario: First collision in Intent order
    Given shape-approval-complete-pipe-input: the Node and Cucumber tools and the step ownership source are available
    Then shape-approval-complete-pipe-input: the two planted collisions in that batch refuse the first pair in Intent order, Intent "p03", with reason "step_ownership_collision"

  Scenario: Clean large batch
    Given shape-approval-complete-pipe-input: the Node and Cucumber tools and the step ownership source are available
    Then shape-approval-complete-pipe-input: a clean large batch passes with 1 Node loader

  Scenario: Isolation of throwing and exiting modules
    Given shape-approval-complete-pipe-input: the Node and Cucumber tools and the step ownership source are available
    Then shape-approval-complete-pipe-input: a throwing module and an exiting module lose only their own pairs and the collision with Intent "p03" is still refused

  Scenario: Existing checks
    Given shape-approval-complete-pipe-input: the Node and Cucumber tools and the step ownership source are available
    Then shape-approval-complete-pipe-input: the existing step ownership tests run and pass
