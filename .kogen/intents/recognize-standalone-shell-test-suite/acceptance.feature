Feature: The static gate skips the standalone shell test suite
  This feature runs Shape's static gate with a recording command seam. The command sh test/suite.sh
  on its own, with optional surrounding whitespace, is a test suite check: the gate never runs it and
  reports it not_run with no exit. Any other command line is still run, and a failing check that names
  a shaped file and line still refuses the candidate with that location.

  Scenario: The standalone command is never run
    When recognize-standalone-shell-test-suite: the static gate runs each of these commands as the check "suite" next to a failing check "privacy":
      """
      sh test/suite.sh
      """
    Then recognize-standalone-shell-test-suite: no command was given to the command seam
    And recognize-standalone-shell-test-suite: the check "suite" is reported not_run with no exit and the progress line "kogen: static check suite not run: it runs the test suite" for every command

  Scenario: Surrounding whitespace does not matter
    When recognize-standalone-shell-test-suite: the static gate runs the command "   sh test/suite.sh   " as the check "suite" next to a failing check "privacy"
    Then recognize-standalone-shell-test-suite: no command was given to the command seam
    And recognize-standalone-shell-test-suite: the check "suite" is reported not_run with no exit and the progress line "kogen: static check suite not run: it runs the test suite" for every command

  Scenario: A failing privacy check still refuses the candidate with its location
    When recognize-standalone-shell-test-suite: the static gate runs each of these commands as the check "suite" next to a failing check "privacy":
      """
      sh test/suite.sh
      """
    Then recognize-standalone-shell-test-suite: the check "privacy" is attributable to "features/steps/fixture_steps.js:3:5" and the gate outcome is "refused" for every command

  Scenario: Commands that only resemble the standalone suite still run
    When recognize-standalone-shell-test-suite: the static gate runs each of these commands as the check "suite" next to a failing check "privacy":
      """
      echo 'sh test/suite.sh'
      sh test/suite.sh --verbose
      sh test/suite.sh.bak
      sh test/suites.sh
      sh test/other.sh
      sh test/suite.sh && gofmt -l .
      gofmt -l . && sh test/suite.sh
      sh test/suite.sh; false
      sh test/suite.sh || false
      """
    Then recognize-standalone-shell-test-suite: every command was given to the command seam
    And recognize-standalone-shell-test-suite: the check "suite" is not reported not_run for any command
    And recognize-standalone-shell-test-suite: the check "privacy" is attributable to "features/steps/fixture_steps.js:3:5" and the gate outcome is "refused" for every command

  Scenario: Independently recognized suites stay skipped
    When recognize-standalone-shell-test-suite: the static gate runs each of these commands as the check "suite" next to a failing check "privacy":
      """
      GOFLAGS=-trimpath go test ./...
      sh test/suite.sh && go test ./...
      pytest -q
      make test
      python3 reproduce/validate_repo.py
      """
    Then recognize-standalone-shell-test-suite: no command was given to the command seam
    And recognize-standalone-shell-test-suite: the check "suite" is reported not_run with no exit and the progress line "kogen: static check suite not run: it runs the test suite" for every command
