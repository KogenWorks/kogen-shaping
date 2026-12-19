# Scale controls time allowance to measured run

Slug: wrong-implementation-time-follows-measured-run
Model: not applicable — one arithmetic allowance update and message format inside the existing wrong-implementation check, with no state that outlives a check
Acceptance:
- .kogen/intents/wrong-implementation-time-follows-measured-run/acceptance.feature
- features/steps/wrong-implementation-time-follows-measured-run__steps.js
- features/steps/wrong-implementation-time-follows-measured-run__driver/harness_test.go.txt

Shape's wrong-implementation check (`shape/controls.go`) currently shares one fixed time allowance across all runs of a candidate: the larger of 300 seconds and 60 seconds per planned run, plus 900 seconds for each configured-check run. A project whose acceptance run takes well over 60 seconds cannot complete all planned runs, stopping with output such as:

```
wrong-implementation check: run 1 of 7 (correct implementation)
- time cap: the runs exceeded the total time cap of 420 seconds per candidate (7 planned runs; the cap is the larger of 300 seconds and 60 seconds per planned run) after 4 of 7 runs completed; the check stopped.
- wrong implementation "omits bearer token header": no completed result before the deadline
- wrong implementation "does not reconnect on relaunch": no completed result before the deadline
- wrong implementation "allows arbitrary plain HTTP loads": no completed result before the deadline
```

After this change:
1. The initial time cap on the correct implementation's own run stays as it is (`controlsCandidateCap`: the larger of 300 seconds and 60 seconds per planned run, plus 900 seconds per configured-check run).
2. Once the correct implementation's run completes and its elapsed time `correctTook` is measured on `sh.ev.clock()`, the candidate's total time allowance is updated to the larger of that initial cap and `correctTook + 2 * correctTook * remainingAcceptance + 900s * checkRuns`, where `remainingAcceptance` is the number of acceptance-witnessed wrong implementations and `checkRuns` is the number of configured-check runs. The deadline and `plan.seconds` (recorded as `time_cap_seconds` in `wrong_implementation_check`) update to this allowance. No new setting, per-project value, per-platform value or list of known slow platforms is added.
3. A run whose elapsed time on the injected clock passes the candidate deadline is treated as cut off (`res.cutOff = true`), and any cut-off wrong implementation is reported by name (`- wrong implementation "<name>": no completed result before the deadline`) in both serial and parallel execution while finished runs keep their verdicts.
4. When the check stops on time after the correct run completed, the time-cap line gives the whole seconds the correct run took and the allowance in whole seconds that followed from it:
   - without configured-check runs: `- time cap: the runs exceeded the total time cap of <S> seconds per candidate (<n> planned runs; the correct implementation's run took <R> seconds, giving an allowance of <S> seconds) after <C> of <n> runs completed; the check stopped.`
   - with configured-check runs: `- time cap: the runs exceeded the total time cap of <S> seconds per candidate (<n> planned runs, <K> configured-check runs; the correct implementation's run took <R> seconds, giving an allowance of <S> seconds) after <C> of <n> runs completed; the check stopped.`
   When the correct run itself does not finish within the initial cap, the line states that the correct implementation's run did not finish within `<S>` seconds. Parallel runs still omit the average seconds per run.

Update `shape/controls_time_cap_test.go` and the time-cap subtest of `TestWrongImplementationCaps` in `shape/controls_test.go` for the measured-run allowance and new time-cap message.

## Decisions
- After the correct implementation's run finishes, the candidate's total time allowance is the larger of its initial cap and correctTook plus 2 times correctTook for each remaining acceptance run plus 900 seconds for each configured-check run, with no new setting, flag or environment variable. (decision: D1, round 1) (constraint: No new setting, per-project value, per-platform value or list of known slow platforms is added.) (constraint: The initial cap on the correct implementation's own run stays unchanged.) (evidence: shape/controls.go; shape/controls_check_witness_test.go) (assumption: The 2x multiplier per remaining acceptance run is chosen here to give headroom over the measured correct run while bounding hung runs; the user confirms it.) (source: request)
- A run whose elapsed time on the injected clock passes the candidate deadline is treated as cut off, and any cut-off wrong implementation is named as having no completed result before the deadline in both serial and parallel runs while finished runs keep their verdicts. (decision: D2, round 1) (constraint: Finished wrong implementations keep their verdicts when the check stops on time.) (evidence: shape/controls.go; shape/controls_time_cap_test.go) (source: request)
- When the check stops on time after the correct run completed, the time-cap message states the measured whole seconds the correct run took and the allowance in whole seconds that followed from it, while preserving the parallel-run omission of average seconds per run. (decision: D3, round 1) (evidence: shape/controls.go; features/steps/shape-wrong-impl-trials-run-in-parallel__steps.js) (assumption: The exact phrasing of the time-cap message is chosen here; the user confirms it.) (source: request)
- Earlier Intent assertions and deadline fixtures that pinned the old fixed cap or jumped the clock at the end of the correct run are updated via protected-changes replacements for shape-controls-time-cap-scales-with-runs, shape-wrong-impl-trials-run-in-parallel and shape-qualify-parallel-wrong-controls. (decision: D4, round 1) (evidence: .kogen/intents/shape-controls-time-cap-scales-with-runs/acceptance.feature; features/steps/shape-wrong-impl-trials-run-in-parallel__steps.js; features/steps/shape-wrong-impl-trials-run-in-parallel__driver/observe_test.go.txt; features/steps/shape-qualify-parallel-wrong-controls__driver/observe_test.go.txt) (source: request)

## Proof size
A small Go test-overlay driver (`features/steps/wrong-implementation-time-follows-measured-run__driver/harness_test.go.txt`) is required because `wrongImplementationCheck` and `NewEvidenceWithClock` are unexported/internal to package `shape` and cannot be driven with the package's injected test clock through the `kogen-shape` CLI without waiting real minutes.

## Source comparison
- Addressed: slow project (>60 s per run, correct + 4 wrong implementations) completes all planned runs cleanly with each wrong implementation rejected and no time-cap problem (acceptance scenario 1).
- Addressed: hung wrong run is ended, named as having no completed result, and finished runs keep their verdicts (acceptance scenario 2).
- Addressed: fast project (a few seconds per run) ends a hung run no later than today's 300 s cap (acceptance scenario 3).
- Addressed: time-cap message states the measured time the correct run took and the allowance that followed from it (acceptance scenario 4).
- Addressed: no new setting, per-project value, per-platform value or list of known slow platforms; initial cap on the correct run unchanged (D1).
- Addressed: earlier Intents `shape-controls-time-cap-scales-with-runs`, `shape-wrong-impl-trials-run-in-parallel` and `shape-qualify-parallel-wrong-controls` updated via protected-changes replacements (D4).

## Tests
- A slow project with runs well over 60 seconds completes every planned run and rejects each wrong implementation with no time-cap problem: TestControlsTimeCapSlowProjectCompletesAllRuns (integration)
- A wrong implementation that hangs far past the measured correct run is ended, named as having no completed result, and finished runs keep their verdicts: TestControlsTimeCapHungRunEndedAndNamed (integration)
- A fast project whose runs take a few seconds ends a hung run no later than today's 300 second cap: TestControlsTimeCapFastProjectUnchanged (integration)
- A time-cap refusal states the measured correct run time and the allowance that followed from it: TestControlsTimeCapMessageStatesMeasuredAllowance (integration)
- Configured-check initial cap calculation stays unchanged: TestControlsCandidateCapAddsCheckRuns (existing)

## Feasibility
- none
