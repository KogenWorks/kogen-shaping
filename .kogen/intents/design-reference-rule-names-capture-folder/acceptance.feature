Feature: Design-reference rule line names the capture folder
  This feature exercises designReferenceProblems in shape/designref.go and Shape's
  design-reference refusal feedback through the shape package harness.

  Background:
    Given design-reference-rule-names-capture-folder: the design-reference harness has run

  Scenario: Missing block returns a first rule line naming KOGEN_CAPTURE_DIR, acceptance and Review
    Then design-reference-rule-names-capture-folder: for a package citing "listening.png" with no kogen-design-reference block, the first line returned by designReferenceProblems contains "KOGEN_CAPTURE_DIR", "acceptance" and "Review" and states the capture PNG contract
    And design-reference-rule-names-capture-folder: Shape returns that same rule line in its refusal feedback to the shaper

  Scenario: Valid block returns no lines
    Then design-reference-rule-names-capture-folder: for a package citing "listening.png" with a valid kogen-design-reference block, designReferenceProblems returns no lines

  Scenario: Existing refusal lines are unchanged apart from the first rule line
    Then design-reference-rule-names-capture-folder: for missing entry, wrong sha256, blank governs, capture with a path, two blocks and unclosed block, every refusal line after the first rule line matches the existing line verbatim
    And design-reference-rule-names-capture-folder: every refusal case shares that same first rule line
