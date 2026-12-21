Feature: Intent lists design references
  This feature verifies that Shape requires a kogen-design-reference block when
  cited image files exist under .kogen/local/knowledge/cited/, validates their
  SHA-256 hashes, leaves shaping unchanged without cited images, and lists the
  referenced file names on the approval card.

  Scenario: Proposal without block is refused naming all cited images
    Given intent-lists-design-references: a fixture checkout with cited images "a.png" and "b.png"
    When intent-lists-design-references: standalone Shape runs with a proposal without a design-reference block
    Then intent-lists-design-references: standalone Shape refuses and the feedback names "a.png" and "b.png"

  Scenario: Proposal with valid block is accepted and persisted
    Given intent-lists-design-references: a fixture checkout with cited images "a.png" and "b.png"
    When intent-lists-design-references: standalone Shape runs with a proposal carrying valid design references for "a.png" and "b.png"
    Then intent-lists-design-references: standalone Shape accepts and intent.md contains both file names and both hashes

  Scenario: Proposal with wrong hash for one file names only that file
    Given intent-lists-design-references: a fixture checkout with cited images "a.png" and "b.png"
    When intent-lists-design-references: standalone Shape runs with a proposal whose hash for "a.png" is wrong and "b.png" is right
    Then intent-lists-design-references: standalone Shape refuses and the feedback names "a.png" and not "b.png"

  Scenario: Proposal without block is accepted when no cited folder exists
    Given intent-lists-design-references: a fixture checkout with no cited folder
    When intent-lists-design-references: standalone Shape runs with a proposal without a design-reference block
    Then intent-lists-design-references: standalone Shape accepts the proposal without a design-reference block

  Scenario: Approval card lists cited design-reference file names
    Given intent-lists-design-references: a fixture checkout with cited images "a.png" and "b.png"
    When intent-lists-design-references: standalone Shape runs with a proposal carrying valid design references for "a.png" and "b.png"
    And intent-lists-design-references: the approval card is rendered for the accepted Intent
    Then intent-lists-design-references: the approval card lists "a.png" and "b.png"
