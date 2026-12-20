Feature: Refuse foreign hook failures during Shape
  This feature verifies that Shape refuses a package when a hook in a step file outside the new Intent fails during readiness, while keeping today's behavior for the new Intent's own hooks, listed Acceptance step files, and reused older steps.

  Scenario: Older After hook collision is refused and renaming the World key is accepted
    Given shape-refuses-foreign-hook-failure: the supplied scripted Shape observer is available
    When shape-refuses-foreign-hook-failure: the scripted shapings run with real Cucumber
    Then shape-refuses-foreign-hook-failure: the "after-collision" refusal starts with "step file collision:" and names "features/steps/old_steps.js", line 2, and "object is not iterable"
    And shape-refuses-foreign-hook-failure: the "after-collision" case accepts the renamed World key with exit 0 and "2 fail now, 0 pass now"

  Scenario: Older hook failing in two scenarios is named once
    Given shape-refuses-foreign-hook-failure: the supplied scripted Shape observer is available
    When shape-refuses-foreign-hook-failure: the scripted shapings run with real Cucumber
    Then shape-refuses-foreign-hook-failure: the "after-collision" refusal names "features/steps/old_steps.js" and line 2 once

  Scenario: Older Before and BeforeAll hook failures are refused
    Given shape-refuses-foreign-hook-failure: the supplied scripted Shape observer is available
    When shape-refuses-foreign-hook-failure: the scripted shapings run with real Cucumber
    Then shape-refuses-foreign-hook-failure: the "before-hook" refusal starts with "step file collision:" and names "features/steps/old_steps.js", line 2, and "before hook collided"
    And shape-refuses-foreign-hook-failure: the "before-all" refusal starts with "step file collision:" and names "features/steps/old_steps.js", line 3, and "beforeall hook collided"

  Scenario: Own hooks, listed Acceptance hooks, and reused older steps keep today's outcome
    Given shape-refuses-foreign-hook-failure: the supplied scripted Shape observer is available
    When shape-refuses-foreign-hook-failure: the scripted shapings run with real Cucumber
    Then shape-refuses-foreign-hook-failure: the "own-hook" and "listed-hook" cases finish with exit 0 and no "step file collision:" text
    And shape-refuses-foreign-hook-failure: the "reused-step" case is accepted as ordinary red with 2 failed scenarios, 0 passed, and no "step file collision:" text
