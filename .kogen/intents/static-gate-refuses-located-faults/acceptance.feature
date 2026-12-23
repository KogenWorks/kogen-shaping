Feature: The static gate refuses faults located only with the package
  This feature shapes or approves a package that adds one step file to a sample repository whose
  only check fails with and without the package.

  Background:
    Given static-gate-refuses-located-faults: a sample repository whose check always exits 2 and always prints "app.txt:1: old"

  Scenario: A step file located only with the package refuses it
    Given static-gate-refuses-located-faults: the check also prints the path of the step file followed by ":3:5: repeated" while that file contains "BAD"
    When static-gate-refuses-located-faults: the scripted shaper submits the package, in each round with this text in the step file
      | BAD |
    Then static-gate-refuses-located-faults: round 1 records the check as "attributable" with the outcome "refused"
    And static-gate-refuses-located-faults: the answer to round 1 contains these lines together
      """
      - check repo-check: exit 2; files: features/steps/is-even__steps.js:3:5; command: sh check.sh
        This check fails without the shaped files too. Repair only what it reports in the files named here; its other failures are not yours.
        | app.txt:1: old
        | features/steps/is-even__steps.js:3:5: repeated
      """
    And static-gate-refuses-located-faults: the progress contains the line "kogen: static check repo-check failed (exit 2) because of the shaped files: features/steps/is-even__steps.js:3:5; it fails without the shaped files too"
    And static-gate-refuses-located-faults: nothing is published

  Scenario: The repaired package is published although the check still fails
    Given static-gate-refuses-located-faults: the check also prints the path of the step file followed by ":3:5: repeated" while that file contains "BAD"
    When static-gate-refuses-located-faults: the scripted shaper submits the package, in each round with this text in the step file
      | BAD      |
      | repaired |
    Then static-gate-refuses-located-faults: round 1 records the check as "attributable" with the outcome "refused"
    And static-gate-refuses-located-faults: round 2 records the check as "preexisting" with the outcome "unknown"
    And static-gate-refuses-located-faults: the Intent is published

  Scenario: A second faulty round is refused from the stored base result
    Given static-gate-refuses-located-faults: the check also prints the path of the step file followed by ":3:5: repeated" while that file contains "BAD"
    When static-gate-refuses-located-faults: the scripted shaper submits the package, in each round with this text in the step file
      | BAD       |
      | still BAD |
    Then static-gate-refuses-located-faults: round 2 records the check as "attributable" with the outcome "refused"
    And static-gate-refuses-located-faults: the progress contains the line "kogen: static check repo-check failed (exit 2) because of the shaped files (base result reused): features/steps/is-even__steps.js:3:5; it fails without the shaped files too"
    And static-gate-refuses-located-faults: the check was started without the shaped files 1 time in total
    And static-gate-refuses-located-faults: nothing is published

  Scenario: Only newly located files are listed, from the full outputs
    Given static-gate-refuses-located-faults: the check also prints 40 other lines
    And static-gate-refuses-located-faults: the check also prints the path of the feature file followed by ":1: old"
    And static-gate-refuses-located-faults: the check also prints the path of the step file followed by ":3:5: repeated" while that file contains "BAD"
    And static-gate-refuses-located-faults: the check also prints 40 other lines
    When static-gate-refuses-located-faults: the scripted shaper submits the package, in each round with this text in the step file
      | BAD |
    Then static-gate-refuses-located-faults: round 1 records the check as "attributable" with the outcome "refused"
    And static-gate-refuses-located-faults: round 1 lists only "features/steps/is-even__steps.js:3:5" for the check

  Scenario: Approval without a recorded static result refuses the located fault
    Given static-gate-refuses-located-faults: the check also prints the path of the step file followed by ":3:5: repeated" while that file contains "BAD"
    When static-gate-refuses-located-faults: a package with no recorded static result whose step file contains "BAD" is approved
    Then static-gate-refuses-located-faults: the approval is refused with the path of the step file followed by ":3:5"

  Scenario: A step file named without a line number does not refuse the package
    Given static-gate-refuses-located-faults: the check also prints the path of the step file followed by ": also scanned"
    When static-gate-refuses-located-faults: the scripted shaper submits the package, in each round with this text in the step file
      | plain |
    Then static-gate-refuses-located-faults: round 1 records the check as "preexisting" with the outcome "unknown"
    And static-gate-refuses-located-faults: the Intent is published

  Scenario: A step file located with and without the package does not refuse it
    Given static-gate-refuses-located-faults: the check also prints the path of the step file followed by ":3:5: repeated"
    When static-gate-refuses-located-faults: the scripted shaper submits the package, in each round with this text in the step file
      | plain |
    Then static-gate-refuses-located-faults: round 1 records the check as "preexisting" with the outcome "unknown"
    And static-gate-refuses-located-faults: the Intent is published

  Scenario: A check that cannot run without the step file is not compared
    Given static-gate-refuses-located-faults: the check exits 127 at once when the step file is absent
    And static-gate-refuses-located-faults: the check also prints the path of the step file followed by ":3:5: repeated" while that file contains "BAD"
    When static-gate-refuses-located-faults: the scripted shaper submits the package, in each round with this text in the step file
      | BAD |
    Then static-gate-refuses-located-faults: round 1 records the check as "preexisting" with the outcome "unknown"
    And static-gate-refuses-located-faults: the Intent is published
