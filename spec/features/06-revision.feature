Feature: Revising a ready package

  @REV-1
  Scenario: A revision of the current package changes it and needs a new approval
    Given a ready draft
    And approval runs with the full hash
    And the reviser tries an unowned path before rewriting the intent
    When the package is revised under its current hash
    Then shaping exits 0
    And the intent holds the revised text
    And the feature and step file are unchanged
    And calc.js is unchanged
    And no approval exists
    And no pending revision journal remains
    And one refine context receipt carries the digest of the correction
    And one refine response budget of "30 minutes" is recorded
    When approval runs with the full hash
    Then approval exits 1
    And approval is refused as "hash_mismatch"
    When preflight runs
    Then preflight is blocked by "approval_changed"
    When approval runs with the current package hash
    Then approval exits 0
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker
    Given a ready draft
    And approval runs with the full hash
    And another commit lands
    And the reviser rewrites the intent
    And the correction is given as a file
    When the package is revised under its current hash
    Then shaping exits 0
    And the intent holds the revised text
    And the feature and step file are unchanged
    And no approval exists

  @REV-2
  Scenario: A revision under another hash changes nothing
    Given a ready draft
    And approval runs with the full hash
    Given pending shaping questions are cleared and a standalone questions file exists
    When the package is revised under its current hash
    Then shaping exits 5
    And shaping is refused in class "shape" as "questions_pending"
    And the package hash is unchanged
    And the model was never asked
    Given a ready draft
    When the package is revised under another hash
    Then shaping exits 1
    And shaping is refused in class "intent" as "refinement_stale"
    And the package hash is unchanged
    And the model was never asked
    Given a ready draft
    And approval runs with the full hash
    And the package changes
    Then the hash before the change is refused from text and from a file, before and after a commit, with package and approval as they were
    Given a ready draft
    And approval runs with the full hash
    Then every refused revision leaves package and approval as they were and asks no model, from text and from a file
