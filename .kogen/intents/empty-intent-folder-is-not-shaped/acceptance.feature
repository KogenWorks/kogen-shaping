Feature: An empty Intent folder does not count as a shaped Intent
  This feature runs the built standalone Shape command on small temporary projects with a scripted
  model. The slug of those projects is is-even.

  Scenario: With an empty Intent folder Shape asks the model
    Given empty-intent-folder-is-not-shaped: a project with an empty Intent folder and no saved state for its slug
    When empty-intent-folder-is-not-shaped: Shape runs for that slug with a model that refuses every request
    Then empty-intent-folder-is-not-shaped: the model received a request
    And empty-intent-folder-is-not-shaped: the error does not name "intent/exists"

  Scenario: Shape finishes and writes the Intent into the folder that was empty
    Given empty-intent-folder-is-not-shaped: a project with an empty Intent folder and no saved state for its slug
    When empty-intent-folder-is-not-shaped: Shape runs for that slug with a model that submits a valid package
    Then empty-intent-folder-is-not-shaped: the exit code is 0
    And empty-intent-folder-is-not-shaped: the Intent folder holds "intent.md" and "acceptance.feature" as the model submitted them

  Scenario: A folder that holds intent.md is still refused before any model request
    Given empty-intent-folder-is-not-shaped: a project whose Intent folder holds only "intent.md"
    When empty-intent-folder-is-not-shaped: Shape runs for that slug with a model that submits a valid package
    Then empty-intent-folder-is-not-shaped: the error starts with "intent/exists: is-even is already shaped"
    And empty-intent-folder-is-not-shaped: the exit code is 5
    And empty-intent-folder-is-not-shaped: the model received no request
    And empty-intent-folder-is-not-shaped: the Intent folder still holds only "intent.md", unchanged

  Scenario: A folder that holds another file but no intent.md is still refused
    Given empty-intent-folder-is-not-shaped: a project whose Intent folder holds only "acceptance.feature"
    When empty-intent-folder-is-not-shaped: Shape runs for that slug with a model that submits a valid package
    Then empty-intent-folder-is-not-shaped: the error starts with "intent/exists: is-even is already shaped"
    And empty-intent-folder-is-not-shaped: the exit code is 5
    And empty-intent-folder-is-not-shaped: the model received no request
    And empty-intent-folder-is-not-shaped: the Intent folder still holds only "acceptance.feature", unchanged
