Feature: The controls time cap scales with the planned runs
  This feature checks the wrong-implementation check of a candidate whose runs take a faked amount
  of time on the injected clock. After the correct implementation's run is timed, the candidate's
  allowance scales with the measured correct run (at least the larger of 300 seconds and 60 seconds
  per planned run), so slow projects complete all planned runs and report verdicts normally.

  Background:
    Given shape-controls-time-cap-scales-with-runs: the time cap harness has run

  Scenario: Eight planned runs of fifty seconds are all judged under the 480 second cap
    Then shape-controls-time-cap-scales-with-runs: the observation of "eight-at-fifty" includes:
      """
      {"error":"","refusal":[],"runs":8,"event_result":"clean","event_runs":8,"time_cap_seconds":750,"planned_runs":8}
      """

  Scenario: A small candidate keeps the base cap of 300 seconds
    Then shape-controls-time-cap-scales-with-runs: the observation of "small" includes:
      """
      {"error":"","refusal":[],"runs":3,"event_result":"clean","event_runs":3,"time_cap_seconds":500,"planned_runs":3}
      """

  Scenario: A slow correct run is named as the project's own slow run
    Then shape-controls-time-cap-scales-with-runs: the observation of "slow" includes:
      """
      {"error":"","refusal":[],"runs":8,"event_result":"clean","event_runs":8,"time_cap_seconds":4500,"planned_runs":8}
      """

  Scenario: A wrong implementation that passed before the cap stopped the check is still reported
    Then shape-controls-time-cap-scales-with-runs: the observation of "verdicts" includes:
      """
      {"error":"","runs":6,"event_result":"refused","time_cap_seconds":880,"planned_runs":6,"refusal":["- add keeps working (kept) | request: add | problem: wrong implementation \"add loose\" passes scenario \"Add keeps working\""]}
      """
