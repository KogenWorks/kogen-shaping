# Run configured checks in Shape until done

Slug: shape-checks-run-until-done
Model: not applicable — one fixed time limit replaces another; no state or transition changes
Acceptance:
- .kogen/intents/shape-checks-run-until-done/acceptance.feature
- features/steps/shape-checks-run-until-done__steps.js
- features/steps/shape-checks-run-until-done__driver/observe_test.go.txt

Shape and approval run the project's configured checks (such as `go-test` or `suite`) on the shaped files, but `staticGateRunner.run` in `shape/static.go` cuts each run off at `verify.StepTimeout`, which is 120 s. That constant is the limit of one acceptance step. A project's whole test suite often needs longer, so the check gives no result in any of its three runs, Shape publishes with static outcome `unknown`, and Build then fails on a file it may not edit.

The owner's rule is that a check runs until it is done, bounded only by a generous limit that ends a hung process. After this change:

1. Every run of a configured check in Shape and in approval has a limit of 30 minutes: the first run, the repeat alone and the base run.
2. Every text that names the limit for a configured check names the limit in force, `timed out after 1800 s`. These are the recorded reason, the reason of a check not run again in the session, the progress lines and the refusal text.
3. The time of a timed-out check stays uncharged to the shaping (`static_uncharged_ms`), up to the new limit instead of up to 120 s.

Unchanged: the 120 s limit of an acceptance step (`verify.StepTimeout`), its refusal and its prompt text; what happens after a time-out (repeat alone, base run, refusal or outcome `unknown`, not run again in the session); reuse of passes and base results; the check commands. This adds no setting.

Five earlier Intents hold the old limit in their acceptance. Only the limit and the figures that follow from it change there:

- `timed-out-static-check-refuses-shape`: the progress line `timed out after 120 s` becomes `timed out after 1800 s`. Update .kogen/intents/timed-out-static-check-refuses-shape/acceptance.feature.
- `shape-static-timeout-not-repeated-in-session`: the reason and the progress line `timed out after 120 s in round 1; not run again in this session` name 1800 s. Update .kogen/intents/shape-static-timeout-not-repeated-in-session/acceptance.feature.
- `check-too-long-for-shape-is-not-a-refusal`: the refusal text `Static check slow timed out after 120 s, ...` in two scenarios and the limit in the description name 1800 s. Update .kogen/intents/check-too-long-for-shape-is-not-a-refusal/acceptance.feature.
- `shape-time-excludes-timed-out-static-checks`: the scenario on the most time one timed-out check excludes uses 1800 s, with stand-in checks that run past and up to that limit. Update .kogen/intents/shape-time-excludes-timed-out-static-checks/acceptance.feature and features/steps/shape-time-excludes-timed-out-static-checks__steps.js.
- `static-base-run-keeps-replaced-files`, which the request does not list but the search for `120 s` found: the refusal text after a timed-out check names 1800 s. Update .kogen/intents/static-base-run-keeps-replaced-files/acceptance.feature.

Open limit: the feature of `shape-time-excludes-timed-out-static-checks` already fails on the unchanged tree for reasons outside this change. Its driver expects a budget refusal that Shape no longer makes, and its first scenario counts only one run of a timed-out check. Those assertions stay as they are. The replaced scenario states the figures the program gives with the new limit.

## Proof size
A Go test-overlay driver is needed because no existing step or fixture can see the limit handed to a check command: the existing stand-ins receive only a context. It compiles once and runs all cases in one process on the fake clock, with no real waiting.

## Decisions
- Shape and approval run each configured check with a limit of 30 minutes, and this applies to every run of the check: the first, the repeat alone and the base run (decision: D1, round 1) (constraint: The limit is one fixed value in the shape package; no setting, flag or environment variable is added) (constraint: The limit of an acceptance step stays verify.StepTimeout, 120 s, with its refusal and its prompt text) (evidence: shape/static.go; shape/steplimit.go; shape/unpassable.go; consumes/kogen-verification/steps_test.go) (source: request)
- Every text that names the limit for a configured check names the limit in force, as in timed out after 1800 s (decision: D2, round 1) (constraint: The rest of each text stays as it is) (evidence: shape/static.go) (source: request)
- The time of a timed-out check stays uncharged to the shaping, up to the new limit instead of up to 120 s (decision: D3, round 1) (evidence: shape/static.go; shape/budget_static_timeout_test.go) (source: request)
- Reuse of base results stays unchanged, so a base time-out that was recorded under the old limit is still reused for the same Intent, check, command and base tree (decision: D4, round 1) (evidence: shape/static.go) (assumption: the user must confirm that such an older base time-out may stand until the base tree changes) (source: request)
- Replace the old limit in the five earlier acceptance features that name it for a configured check, including static-base-run-keeps-replaced-files, which the request does not list (decision: D5, round 1) (constraint: Every other assertion of those features stays as strict as it is) (constraint: Texts about acceptance steps, and scenarios where 120 s is only how long a scripted check ran, stay as they are) (evidence: .kogen/intents/timed-out-static-check-refuses-shape/acceptance.feature; .kogen/intents/shape-static-timeout-not-repeated-in-session/acceptance.feature; .kogen/intents/check-too-long-for-shape-is-not-a-refusal/acceptance.feature; .kogen/intents/shape-time-excludes-timed-out-static-checks/acceptance.feature; features/steps/shape-time-excludes-timed-out-static-checks__steps.js; .kogen/intents/static-base-run-keeps-replaced-files/acceptance.feature) (source: request)

## Source comparison
- Need 1 (30 minutes for the first run, the repeat alone and the base run, in Shape and approval): addressed by D1 and by scenarios 1, 2 and 4.
- Need 2 (every text names the limit in force): addressed by D2 and by scenarios 2 and 3.
- Need 3 (uncharged up to the new limit): addressed by D3, by scenario 2 and by the replaced scenario of `shape-time-excludes-timed-out-static-checks`.
- The four requested acceptance cases: the failing check given 30 minutes in both runs and the late failure are scenario 1; the check that times out in every run and its uncharged time are scenario 2.
- Superseded: the 120 s limit for configured checks in the four earlier Intents the request lists and in `static-base-run-keeps-replaced-files`, by D5.
- Omitted: nothing. The profile of check durations is background and sets no requirement.

## Tests
- A late failure of an added file is refused naming that file, with the same limit in the run with the package and the base run: a new regression test in shape/static_timeout_memory_test.go that records the limit given to the stand-in (regression)
- All three runs of a check that times out have the new limit and the reasons name it: TestStaticTimeoutRetriedInSession and its neighbours in shape/static_timeout_memory_test.go, updated to the new limit (integration)
- The refusal of a check that times out only with the package names the new limit: TestStaticTimeoutAttributableRefused in shape/static_timeout_memory_test.go, updated (integration)
- The reason of a timed-out check names the new limit: TestStaticCheckUnavailable in shape/static_test.go, updated (unit)
- A timed-out check is uncharged up to the new limit and not beyond: TestShapeTimeStaticTimeoutsSummed in shape/budget_static_timeout_test.go, updated with a stand-in that runs past the new limit (integration)
- Approval gives the check the same limit: scenario 4 in acceptance.feature (scenario)
- The acceptance step limit is unchanged: TestStepLimitItemFollowsStepTimeout in shape/steplimit_test.go and TestStepTimeout in consumes/kogen-verification/steps_test.go (existing)

## Feasibility
- none
