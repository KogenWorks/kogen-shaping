Feature: Correct implementation setup failures become shaper feedback
  This feature checks that a setup command failure caused by the correct implementation
  in controls.json is returned as a single-line problem line for the shaper (for both
  acceptance runs and configured check runs), while a setup failure on the untouched
  candidate tree remains a single-line internal error carrying the bounded output tail.

  Background:
    Given control-setup-failure-repair: the control setup failure harness has run

  Scenario: Correct implementation breaking setup returns a problem line
    Then control-setup-failure-repair: the "correct_setup" run returns no error
    And control-setup-failure-repair: the "correct_setup" problem line is one line naming the correct implementation, the setup command, status 1 and "compile error in added module"
    And control-setup-failure-repair: the "correct_setup" run reports 1 control run

  Scenario: Repaired correct implementation completes the check in a second round
    Then control-setup-failure-repair: round 1 of "round2_repaired" returns a problem line and no error
    And control-setup-failure-repair: round 2 of "round2_repaired" completes with no problem line, no error and no extra setup run

  Scenario: Setup failing on the untouched tree stays an internal error with output
    Then control-setup-failure-repair: the "untouched_setup" error is one line starting with the setup command and status and containing "host dependency missing"
    And control-setup-failure-repair: the "untouched_setup" run returns no problem line and reports 1 control run

  Scenario: Setup output in a problem line keeps only the last five non-blank lines on one line
    Then control-setup-failure-repair: the "eight_lines" problem line is one line with only the last five lines

  Scenario: Configured check setup failure with the correct implementation returns a problem line
    Then control-setup-failure-repair: the "check_setup" run returns no error
    And control-setup-failure-repair: the "check_setup" problem line is one line naming the correct implementation, the setup command, status 1 and "check setup compile error"
    And control-setup-failure-repair: the "check_setup" run reports 2 control runs

  Scenario: Wrong implementation setup failure and no-output setup error stay unchanged
    Then control-setup-failure-repair: the "wrong_setup" run keeps the existing wrong-implementation setup problem line
    And control-setup-failure-repair: the "no_output_setup" error is exactly 'setup command "exit 3" exited with status 3' with 1 control run
