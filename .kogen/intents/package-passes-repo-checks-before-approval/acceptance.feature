Feature: Shape ensures a package passes configured repo checks before approval
  This feature exercises Shape on a sample repository with a scripted shaper and a configured repo check.

  Scenario: A package file that fails a repo check is repaired before approval
    When package-passes-repo-checks-before-approval: the sample repo is shaped with a shaper that writes the rejected marker in round 1 and leaves it out in round 2
    Then package-passes-repo-checks-before-approval: Shape ends with a package to approve
    And package-passes-repo-checks-before-approval: the repo check passes on the resulting package
    And package-passes-repo-checks-before-approval: the round record shows the check output was given to the shaper

  Scenario: A package that keeps failing a repo check is not offered for approval
    When package-passes-repo-checks-before-approval: the sample repo is shaped with a shaper that writes the rejected marker in every round
    Then package-passes-repo-checks-before-approval: Shape ends with no package to approve
    And package-passes-repo-checks-before-approval: Shape output names the failing check and the package file

  Scenario: A check that already fails without the package does not stop Shape
    When package-passes-repo-checks-before-approval: the sample repo whose check fails on the untouched tree is shaped
    Then package-passes-repo-checks-before-approval: Shape ends with a package to approve
    And package-passes-repo-checks-before-approval: Shape output says the check was failing before the package

  Scenario: A package that passes is offered as it is today
    When package-passes-repo-checks-before-approval: the sample repo with a passing check is shaped
    Then package-passes-repo-checks-before-approval: Shape ends with a package to approve
    And package-passes-repo-checks-before-approval: Shape offered the package with no extra round
    And package-passes-repo-checks-before-approval: the check ran once for that package
