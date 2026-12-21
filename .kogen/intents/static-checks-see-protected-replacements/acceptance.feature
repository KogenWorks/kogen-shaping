Feature: Static checks see protected replacements
  This feature verifies that configured static checks run with every replacement row from protected-changes.json applied to the prepared check copy, attribute replacement-only failures without writing the checkout, keep diff-based copy reuse clean across rounds, enforce the same check on unrecorded approval, and ignore missing or undecodable rows.

  Scenario: A failing replacement is refused in round 1 and passes on the kept copy in round 2
    Given static-checks-see-protected-replacements: the scripted Shape harness is ready
    When static-checks-see-protected-replacements: round 1 submits a failing replacement of "features/steps/old__driver/check.exs" with "Alpha" on 3 lines and round 2 updates it to "Alpha" once
    Then static-checks-see-protected-replacements: round 1 is refused naming check "alpha-lint" and "features/steps/old__driver/check.exs" with output 'check.exs:2:2 String "Alpha" appears 3 times' and publishes nothing
    And static-checks-see-protected-replacements: round 1 records check "alpha-lint" as "attributable" with a passing base run
    And static-checks-see-protected-replacements: the checkout file "features/steps/old__driver/check.exs" still has its original bytes after round 1
    And static-checks-see-protected-replacements: round 2 passes on the kept copy and publishes the Intent with outcome "checked"

  Scenario: Removing a replacement in round 2 restores the original file on the kept copy
    Given static-checks-see-protected-replacements: the scripted Shape harness is ready
    When static-checks-see-protected-replacements: round 1 runs static checks with the failing replacement of "features/steps/old__driver/check.exs" and round 2 removes protected-changes.json
    Then static-checks-see-protected-replacements: round 1 records check "alpha-lint" as "attributable"
    And static-checks-see-protected-replacements: round 2 reuses the kept copy and records check "alpha-lint" as "passed"

  Scenario: Approving a package with no recorded static result refuses a failing replacement
    Given static-checks-see-protected-replacements: the scripted Shape harness is ready
    When static-checks-see-protected-replacements: Approve runs with no recorded static result on the round 1 failing replacement package
    Then static-checks-see-protected-replacements: approval is refused with output 'check.exs:2:2 String "Alpha" appears 3 times' and writes no approval

  Scenario: A passing replacement is published after starting the check once
    Given static-checks-see-protected-replacements: the scripted Shape harness is ready
    When static-checks-see-protected-replacements: Shape runs with the same replacement row and a passing scripted check
    Then static-checks-see-protected-replacements: the Intent is published with outcome "checked" and the check started 1 time

  Scenario: An undecodable protected-changes.json does not break static checks
    Given static-checks-see-protected-replacements: the scripted Shape harness is ready
    When static-checks-see-protected-replacements: static checks run on a package whose protected-changes.json rows are not decodable
    Then static-checks-see-protected-replacements: static checks complete without error with outcome "checked"
