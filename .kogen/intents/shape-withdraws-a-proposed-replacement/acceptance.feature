Feature: Shape withdraws a proposed replacement
  This feature lets the author take back a replacement of an earlier Intent's file that an earlier round proposed.

  Background:
    Given shape-withdraws-a-proposed-replacement: a scripted author and a repository with the earlier Intents "list-items" and "add-item"

  Scenario: The original content of a file withdraws its replacement
    When shape-withdraws-a-proposed-replacement: round 1 replaces the step file of "list-items" and is refused, and round 2 sends that file's original content with the repair
    Then shape-withdraws-a-proposed-replacement: round 1 kept a replacement of "features/steps/list-items__steps.js"
    And shape-withdraws-a-proposed-replacement: Shape publishes the Intent
    And shape-withdraws-a-proposed-replacement: neither the published Intent nor the kept proposal has "protected-changes.json"

  Scenario: Withdrawing one of two replacements keeps the other
    When shape-withdraws-a-proposed-replacement: round 1 replaces the step files of "list-items" and "add-item" and is refused, and round 2 sends the original content of the "list-items" step file with the repair
    Then shape-withdraws-a-proposed-replacement: Shape publishes the Intent
    And shape-withdraws-a-proposed-replacement: the published "protected-changes.json" holds only the replacement of "features/steps/add-item__steps.js"

  Scenario: An empty array withdraws every replacement
    When shape-withdraws-a-proposed-replacement: round 1 replaces the step file of "list-items" and is refused, and round 2 sends [] as "protected-changes.json" with the repair
    Then shape-withdraws-a-proposed-replacement: round 1 kept a replacement of "features/steps/list-items__steps.js"
    And shape-withdraws-a-proposed-replacement: Shape publishes the Intent
    And shape-withdraws-a-proposed-replacement: neither the published Intent nor the kept proposal has "protected-changes.json"

  Scenario: Empty content withdraws every replacement
    When shape-withdraws-a-proposed-replacement: round 1 replaces the step file of "list-items" and is refused, and round 2 sends empty content as "protected-changes.json" with the repair
    Then shape-withdraws-a-proposed-replacement: round 1 kept a replacement of "features/steps/list-items__steps.js"
    And shape-withdraws-a-proposed-replacement: Shape publishes the Intent
    And shape-withdraws-a-proposed-replacement: neither the published Intent nor the kept proposal has "protected-changes.json"

  Scenario: A replacement proposed after a withdrawal is the only one published
    When shape-withdraws-a-proposed-replacement: round 1 replaces the step file of "list-items" and is refused, round 2 proposes empty content as "protected-changes.json", and round 3 replaces the step file of "add-item" with the repair
    Then shape-withdraws-a-proposed-replacement: round 1 kept a replacement of "features/steps/list-items__steps.js"
    And shape-withdraws-a-proposed-replacement: the kept proposal has no "protected-changes.json" after round 2
    And shape-withdraws-a-proposed-replacement: Shape publishes the Intent
    And shape-withdraws-a-proposed-replacement: the published "protected-changes.json" holds only the replacement of "features/steps/add-item__steps.js"
