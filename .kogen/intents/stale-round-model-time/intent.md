# Report only a round's own model time

Slug: stale-round-model-time
Model: not applicable — the change guards one file read per round; there are no interacting states or rules to model
Acceptance:
- .kogen/intents/stale-round-model-time/acceptance.feature
- features/steps/stale-round-model-time__steps.js
- features/steps/stale-round-model-time__driver/observe_test.go.txt

Shape can report a model time that an earlier session produced, and a negative tool time. After an external round, `extSession.round` in `shape/external.go` takes `duration_api_ms` from the last result line of `round-<n>.jsonl` in the role's session directory (`roundModelMS`). That directory is kept per Intent slug, so a later Shape of the same slug finds the files an earlier one left, and an executor that writes no such file gets the old numbers.

Observed: an earlier session left `round-1.jsonl` to `round-6.jsonl`. A later session of the same slug, on another executor, ran three rounds lasting 360197 ms in total and reported `shaper_model_ms` 466204, the value in the old `round-3.jsonl`; `shape_time` then carried `shaper_tools_ms` -106007. The `model_ms` of those `executor_round` events and of the `round` events was wrong in the same way.

After this change a round's model time comes only from output that this round wrote. When it wrote none, the model time is unknown: `model_ms` of the round, `shaper_model_ms` and `shaper_tools_ms` are null. Nothing is estimated or clamped. This replaces the use of the round's measured span as `model_ms` of a `round` record event of an external round without a model time. The change applies to every external session of `shape`, Refine included.

## Decisions
- When an external round wrote no model time, model_ms is null on its executor_round event and on its round record event, and shaper_model_ms and shaper_tools_ms are null; the measured round span no longer stands in as model_ms, the round record event keeps its wall_ms, and native provider rounds are unchanged (decision: D2, round 1) (evidence: shape/external.go; shape/record.go; shape/shape.go; shape/refine.go) (source: request)
- Cumulative model time totals of a session that does report them are still turned into per-round values by the difference between successive reports (decision: D3, round 1) (evidence: shape/external.go; shape/external_test.go) (source: request)
- A round's model time comes only from output that this round wrote; a round that writes its own stream over a file an earlier session left reports its own value (decision: D4, round 1) (constraint: Nothing is estimated or clamped.) (evidence: shape/external.go) (revises: D1 because the request fixes no mechanism, so deleting the earlier file and a new round error are not required, and how a left file is told from this round's output is the Build's choice) (source: request)

## Source comparison
- Addressed: a model time from an earlier session's `round-<n>.jsonl` and the resulting negative `shaper_tools_ms` (request Problem; D4, D2; acceptance scenario).
- Addressed: `model_ms` of `executor_round` events and of `round` events, `shaper_model_ms` and `shaper_tools_ms` null when the round wrote no model time (request Need; D2; acceptance scenario).
- Addressed: nothing estimated or clamped (request Need; D4 constraint, D2).
- Addressed: cumulative totals still become per-round values (request Need; D3; Tests).
- Addressed: the three numbered acceptance items (request Acceptance; the scenario's first Given, When and Then steps) and a `shape` test run alone in under a minute with a fake executor and no provider (Tests).

## Tests
- A round that wrote no stream reports an unknown model time on every surface although an earlier session left one: a new test in shape/external_test.go or beside it in `shape`, with a fake executor and no provider, that runs alone in under a minute and fails on the current code (regression)
- A round that writes its own stream over a left file reports its own value: the acceptance scenario (scenario)
- Cumulative totals become per-round values: TestOwnModelMSIsPerRound in shape/external_test.go and TestExecutorRoundTiming in shape/lineup_shape_test.go (existing)

## Proof size
No existing step can run a Shape session over a session directory that already holds a stream and read its events and run record, so the steps compile one observer test into the `shape` package through a Go overlay. The observer uses the package's existing test fixtures (`newShpFx`, `useExternalShape`, `shapeExec`, `shapeWith`, `result`, `shpQuestion`, `shpNamed`, `readAllRunRecords`, `recordEventsOf`); keep them.

## Feasibility
- none
