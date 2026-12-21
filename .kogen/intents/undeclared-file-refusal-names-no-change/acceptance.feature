Feature: Undeclared earlier-file refusal names the no-change option
  This feature exercises the undeclared earlier-file refusal in shape/history.go through the shape package harness.

  Background:
    Given undeclared-file-refusal-names-no-change: the protected-history harness has run

  Scenario: Refusal for an undeclared earlier file names the no-change option and keeps the three existing ways out
    Then undeclared-file-refusal-names-no-change: the refusal for naming "features/steps/alpha__driver.js" without a declaration starts with "belongs to an earlier Intent and is named without a declaration" and keeps all three existing ways out
    And undeclared-file-refusal-names-no-change: that refusal tells the shaper to leave the path out of the Intent text when the file needs no change

  Scenario: Omitting an unchanged earlier file path is not refused while naming it without a declaration still is
    Then undeclared-file-refusal-names-no-change: an Intent text that does not name "features/steps/alpha__driver.js" is not refused for it
    And undeclared-file-refusal-names-no-change: an Intent text that names "features/steps/alpha__driver.js" without a declaration is still refused
