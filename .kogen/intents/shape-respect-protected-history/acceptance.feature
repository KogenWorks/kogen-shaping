Feature: Respect Build protected history in Shape
  This feature verifies that Shape and approval respect Build a70bf6c3 protected-history rules
  using offline fixtures for explicit deletion, mixed coverage, declared and undeclared edits and unaffected
  normal work, without altering Build, weakening checks or retiring actual repository history.

  Scenario: The shaper instructions and protection contract enforce Build protected history rules
    When shape-respect-protected-history: the "normal-work" fixture runs
    Then shape-respect-protected-history: the first shaper request instructions include the historical retirement and conflict guidance
    And shape-respect-protected-history: the prompt golden test passes for the updated shaper instructions

  Scenario: Explicit deletion requires standalone retirement sentences and allows authorized whole deletion
    When shape-respect-protected-history: the "explicit-unexpressed" fixture runs
    Then shape-respect-protected-history: Shape and Approve refuse the unexpressed deletion naming the historical file and standalone retirement sentence
    When shape-respect-protected-history: the "explicit-authorized" fixture runs
    Then shape-respect-protected-history: Shape publishes and Approve approves the authorized whole deletion

  Scenario: Mixed historical coverage is retired by its sentence and a blocked report for it is turned back
    When shape-respect-protected-history: the "mixed-blocked" fixture runs
    Then shape-respect-protected-history: Shape turns back the blocked report for the mixed historical file and writes no Intent or approval
    When shape-respect-protected-history: the "mixed-retire-accepted" fixture runs
    Then shape-respect-protected-history: Shape publishes and Approve approves retiring the mixed historical file by its sentence

  Scenario: Edits to historical step files are declared by their new content, not blocked
    When shape-respect-protected-history: the "edit-blocked" fixture runs
    Then shape-respect-protected-history: Shape turns back the blocked report for the historical step file and writes no Intent or approval
    When shape-respect-protected-history: the "edit-undeclared" fixture runs
    Then shape-respect-protected-history: Shape and Approve refuse the undeclared edit naming the historical step file
    When shape-respect-protected-history: the "edit-declared" fixture runs
    Then shape-respect-protected-history: Shape publishes and Approve approves the declared replacement of the historical step file

  Scenario: Unaffected normal work succeeds alongside historical Intents
    When shape-respect-protected-history: the "normal-work" fixture runs
    Then shape-respect-protected-history: Shape and Approve succeed normally and unprotected paths still fail blocked validation
