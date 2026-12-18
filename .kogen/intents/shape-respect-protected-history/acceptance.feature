Feature: Respect Build protected history in Shape
  This feature verifies that Shape and approval respect Build a70bf6c3 protected-history rules
  using offline fixtures for explicit deletion, mixed coverage, forbidden edits and unaffected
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

  Scenario: Mixed historical coverage surfaces a conflict before approval and rejects discarding retained coverage
    When shape-respect-protected-history: the "mixed-blocked" fixture runs
    Then shape-respect-protected-history: Shape accepts the blocked report for the mixed historical file and writes no Intent or approval
    When shape-respect-protected-history: the "mixed-retire-refused" fixture runs
    Then shape-respect-protected-history: Shape and Approve refuse retiring the mixed historical file to protect retained coverage

  Scenario: Forbidden edits to protected historical step files surface a conflict before approval
    When shape-respect-protected-history: the "forbidden-edit-blocked" fixture runs
    Then shape-respect-protected-history: Shape accepts the blocked report for the historical step file and writes no Intent or approval
    When shape-respect-protected-history: the "forbidden-edit-refused" fixture runs
    Then shape-respect-protected-history: Shape and Approve refuse the forbidden edit naming the historical step file

  Scenario: Unaffected normal work succeeds alongside historical Intents
    When shape-respect-protected-history: the "normal-work" fixture runs
    Then shape-respect-protected-history: Shape and Approve succeed normally and unprotected paths still fail blocked validation
