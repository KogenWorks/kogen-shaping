Feature: Shape writes run records
  This feature exercises Shape through a temporary repository and scripted shapers in package shape
  to verify per-run record creation, round and gate reporting, feedback sidecar storage,
  check_package tool accounting, native and external token totals including cache writes, and
  question-answer person waits.

  Scenario: Four-round Shape run records run_start, rounds, gate order, feedback sidecar and run_end
    Given shape-writes-run-record: the local scripted Shape fixture is available
    When shape-writes-run-record: a four-round Shape run is observed
    Then shape-writes-run-record: one run record exists with run_start command "shape" and run_end outcome "ready"
    And shape-writes-run-record: the run record has 4 round events
    And shape-writes-run-record: round 2 gates show every gate before the refusing gate passed, the refusing gate refused and every gate after it skipped
    And shape-writes-run-record: round 3 feedback names a sidecar file whose bytes equal the multi-line feedback received by the shaper
    And shape-writes-run-record: the existing events.ndjson file is still written

  Scenario: check_package tool call is recorded and counted once under role shape
    Given shape-writes-run-record: the local scripted Shape fixture is available
    When shape-writes-run-record: a Shape run with one check_package call and a run without it are observed
    Then shape-writes-run-record: the run with check_package records 1 tool_use named "check_package" and run_end counts it once under role "shape"
    And shape-writes-run-record: the run without check_package records 0 tool_use events named "check_package" and run_end has no count for it under role "shape"

  Scenario: run_end usage for shape sums model_turn figures including write for native and external runs
    Given shape-writes-run-record: the local scripted Shape fixture is available
    When shape-writes-run-record: a native Shape run and an external Shape run with cache writes are observed
    Then shape-writes-run-record: for the native run, run_end usage for role "shape" equals the sum of its model_turn figures including write
    And shape-writes-run-record: for the external run, run_end usage for role "shape" equals the sum of its model_turn figures including write

  Scenario: Questions stop closes with outcome questions and answering records a person wait
    Given shape-writes-run-record: the local scripted Shape fixture is available
    When shape-writes-run-record: a Shape run stops on questions and a second run continues from answers
    Then shape-writes-run-record: the first run record closes with run_end outcome "questions"
    And shape-writes-run-record: the second run record has a wait event of kind "person"
