Feature: The run record names why a Shape run failed
  This feature makes scripted runs in a small temporary project and reads the run_end event of the
  run record afterwards. The printed error is the error the run returns, as a command line prints it.

  Background:
    Given run-record-names-shape-refusal: the scripted project is available

  Scenario: A shaping refused three times records the refused problem
    When run-record-names-shape-refusal: the shaper submits three times an Intent that names "features/steps/old.js", a file of an earlier Intent, without a declaration
    Then run-record-names-shape-refusal: run_end has "outcome" "refused"
    And run-record-names-shape-refusal: run_end has "failed_stage" "protected_history"
    And run-record-names-shape-refusal: the run ends with exit code 1
    And run-record-names-shape-refusal: line 1 of the printed error is "shape/invalid_output: the shaper's output was not a valid Intent after 3 attempts"
    And run-record-names-shape-refusal: line 2 of the printed error starts with "  features/steps/old.js belongs to an earlier Intent and is named without a declaration"
    And run-record-names-shape-refusal: run_end has "error_class" "shape/invalid_output"
    And run-record-names-shape-refusal: first_error starts with "shape/invalid_output: the shaper's output was not a valid Intent after 3 attempts: features/steps/old.js belongs to an earlier Intent"
    And run-record-names-shape-refusal: first_error is one line of at most 240 characters

  Scenario: Of several problems the first is recorded, without the checkout path
    When run-record-names-shape-refusal: the shaper submits three times "calc.js" and "other.js" by their absolute paths in the checkout
    Then run-record-names-shape-refusal: run_end has "first_error" "shape/invalid_output: the shaper's output was not a valid Intent after 3 attempts: ./calc.js: paths must be relative and normal"

  Scenario: A failed round of the external agent records class and reason, an interrupted one stays interrupted
    When run-record-names-shape-refusal: the round of the external agent is interrupted
    Then run-record-names-shape-refusal: run_end has "error_class" "interrupted"
    And run-record-names-shape-refusal: run_end has "outcome" "interrupted"
    When run-record-names-shape-refusal: the round of the external agent fails with "executor/failed"
    Then run-record-names-shape-refusal: run_end has "failed_stage" "failed"
    And run-record-names-shape-refusal: first_error is only the headline of the printed error
    And run-record-names-shape-refusal: run_end has "error_class" "executor/failed"

  Scenario: Another Shape error with detail lines keeps its headline as first_error
    When run-record-names-shape-refusal: the shaper asks an empty list of questions until the shaping stops
    Then run-record-names-shape-refusal: first_error is only the headline of the printed error
    And run-record-names-shape-refusal: error_class is the class and reason of the printed error

  Scenario: Approve and recheck record class and reason
    When run-record-names-shape-refusal: an Intent that does not exist is approved
    Then run-record-names-shape-refusal: first_error is only the headline of the printed error
    And run-record-names-shape-refusal: error_class is the class and reason of the printed error
    When run-record-names-shape-refusal: a draft is rechecked in a project whose configuration is invalid
    Then run-record-names-shape-refusal: error_class is the class and reason of the printed error
