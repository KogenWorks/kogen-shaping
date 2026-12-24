Feature: stale-round-model-time: a round's model time comes only from output that round wrote

  This feature covers a Shape run that finds, in its session directory, the raw stream an earlier session of the same slug left.

  Scenario: stale-round-model-time: a stream an earlier session left is not read as this round's model time
    Given stale-round-model-time: an earlier session left "round-1.jsonl" in the main session directory with a result line whose duration_api_ms is 466204
    When stale-round-model-time: one Shape round runs whose executor writes no raw stream file
    Then stale-round-model-time: the executor_round event has model_ms null
    And stale-round-model-time: shape_time has shaper_model_ms null and shaper_tools_ms null
    And stale-round-model-time: the round record event has model_ms null
    When stale-round-model-time: a Shape round over the same left file writes its own stream with duration_api_ms 1200
    Then stale-round-model-time: the executor_round event, the round record event and shape_time report a model time of 1200
