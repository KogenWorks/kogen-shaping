Feature: Shape flags undeclared scoped step helpers before publication
  This feature verifies that Shape's retainedProblems check flags undeclared and dropped helper files inside the slug's scoped step directory in both package lint and final submission, preserves helper bytes when the declaration is added, and leaves clean packages and files outside the scoped step directory unaffected.

  Scenario: Package lint flags an initially undeclared scoped helper
    Given shape-keeps-helper-declarations-v2: a candidate package proposes helper "features/steps/is-even__driver/main.go" with content "package main" without declaring it in Acceptance
    When shape-keeps-helper-declarations-v2: Shape runs package lint
    Then shape-keeps-helper-declarations-v2: the lint output reports the retained gate with missing path "features/steps/is-even__driver/main.go"

  Scenario: Final submission flags a nested non-JavaScript helper dropped on a later turn
    Given shape-keeps-helper-declarations-v2: a scripted Shape conversation declares nested helper "features/steps/is-even__driver/nested/fixture.json" with content "nested-json-bytes" on turn 1 and omits it from Acceptance on turn 2 before restoring it on turn 3
    When shape-keeps-helper-declarations-v2: Shape runs the scripted conversation
    Then shape-keeps-helper-declarations-v2: turn 2 is refused before publication with missing path "features/steps/is-even__driver/nested/fixture.json"
    And shape-keeps-helper-declarations-v2: the published Intent declares "features/steps/is-even__driver/nested/fixture.json" and preserves its exact submitted content

  Scenario: Scripted Shape conversation corrects an initially undeclared helper and preserves its bytes
    Given shape-keeps-helper-declarations-v2: a scripted Shape conversation proposes helper "features/steps/is-even__driver/sub/data.txt" with content "preserved-helper-bytes" undeclared on turn 1 and adds only the Acceptance declaration on turn 2
    When shape-keeps-helper-declarations-v2: Shape runs the scripted conversation
    Then shape-keeps-helper-declarations-v2: turn 1 is refused before publication with missing path "features/steps/is-even__driver/sub/data.txt"
    And shape-keeps-helper-declarations-v2: the published Intent declares "features/steps/is-even__driver/sub/data.txt" and preserves its exact submitted content

  Scenario: Clean packages, declared helpers, and files outside the scoped step directory pass unchanged
    Given shape-keeps-helper-declarations-v2: a candidate package declares helper "features/steps/is-even__driver/main.go" and also proposes data file ".kogen/intents/is-even/fixtures/sample.json" outside the scoped step directory
    When shape-keeps-helper-declarations-v2: Shape runs package lint and direct retainedProblems check with an extra path "features/steps/other-slug__driver/main.go"
    Then shape-keeps-helper-declarations-v2: package lint reports no deterministic problem
    And shape-keeps-helper-declarations-v2: retainedProblems reports no missing paths
