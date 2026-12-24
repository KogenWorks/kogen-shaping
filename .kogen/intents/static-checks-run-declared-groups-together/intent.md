# Run grouped static checks together

Slug: static-checks-run-declared-groups-together
Model: not applicable — one start and one wait per group leave no state that outlives a gate run
Acceptance:
- .kogen/intents/static-checks-run-declared-groups-together/acceptance.feature
- features/steps/static-checks-run-declared-groups-together__steps.js
- features/steps/static-checks-run-declared-groups-together__driver/harness_test.go.txt

The static checks of Shape and of approval, the loop over the configured checks in `shape/static.go`, honour the `parallel_group` a project declares in `.kogen/project.yaml`, as Build does. Today each check starts only after the one before it has ended.

Adjacent checks that share a `parallel_group` and are due to run, that is neither reused nor skipped after an earlier timeout, are started together on the prepared copy, each as its own process like every check today. Once every check of the group has ended, their results are judged, recorded and reported one by one in the configured order, with the statuses, refusal text, progress lines and recorded event that a run one after another would give, apart from the times. Checks that share nothing with the group are not part of it and stay as they are.

A run of a check on the repository without the shaped files changes the copy, so it starts only after every command of the group has ended, and the base runs follow one after another in the configured order as today. A check that timed out is still repeated alone after every run has ended. The wall time of timed-out checks that overlapped counts once toward the time not charged to the shaping budget.

Checks with no group, a project with no group, reused passes and skipped checks behave as today: the same progress lines and the same event, byte for byte. There is no new setting. Whether the checks of a group can really share a checkout is the declaring project's responsibility, and this change adds no detection.

## Proof size
The Go harness `features/steps/static-checks-run-declared-groups-together__driver/harness_test.go.txt` is needed because no existing step or fixture shapes a made-up project with grouped check commands through the scripted shaper and reads its first `static_checks` event, its progress lines and its uncharged time.

## Decisions
- Adjacent due checks that share a parallel_group are started together on the prepared copy, each as its own process, and once every check of the group has ended their results are judged, recorded and reported one by one in the configured order (decision: D1, round 1) (constraint: The statuses, refusal text, progress lines and recorded event are those a run one after another would give, apart from the times) (constraint: Checks with no group, a project with no group, reused passes and skipped checks behave as today: the same progress lines and the same event, byte for byte) (constraint: There is no new setting) (evidence: shape/static.go; shape/static_input_reuse.go) (source: request)
- A run of a check on the repository without the shaped files changes the copy, so it starts only after every command of the group has ended, and the base runs follow one after another in the configured order (decision: D2, round 1) (constraint: Every started command of a group is waited for before the gate run returns, also when one of them returns an error) (evidence: shape/static.go) (source: request)
- A check that timed out is still repeated alone after every run has ended, and the wall time of timed-out checks that overlapped counts once toward the time not charged to the shaping budget (decision: D3, round 1) (constraint: The overlapped time runs from the start of the group to the end of its last timed-out command, capped at the static check timeout) (evidence: shape/static.go; shape/evidence.go) (source: request)
- Grouping is read from project.Check.ParallelGroup of the loaded configuration and consumes/kogen-coordinator pins this new use, while whether the checks of a group can share a checkout is the declaring project's responsibility, as for Build, and this change adds no detection (decision: D4, round 1) (constraint: This repository declares no group, so its own checks run as today) (evidence: consumes/kogen-coordinator/README.md; go.mod; .kogen/project.yaml) (source: request)

## Source comparison
- Problem, static checks of Shape and approval ignore `parallel_group`: addressed by D1; both reach the same `run` function in `shape/static.go`.
- Due checks start together, results judged in configured order with the same statuses, refusal text, progress lines and event: addressed by D1, scenario 1.
- Base runs start only after every command of the group has ended and follow one another: addressed by D2, scenario 2.
- Timed-out checks repeated alone, overlapped time counted once: addressed by D3, scenario 3.
- No group, reused passes and skipped checks unchanged, no new setting, no detection, this repository declares no group: preserved by D1 and D4.
- Literals `static_checks`, `passed`, `kogen: static check first passed`, `kogen: static check second passed`, `attributable`: stated unchanged in `acceptance.feature`.

## Tests
- Due checks of one group start together on the prepared copy and are judged and reported in configured order: acceptance scenario 1 (scenario)
- A run without the shaped files starts only after every command of the group has ended: acceptance scenario 2 (scenario)
- Timed-out checks of a group are repeated alone, their overlapped time counts once, and a check outside the group runs beside none of them: acceptance scenario 3 (scenario)
- Checks with no group, reused passes and skipped checks keep their progress lines and event: `shape/static_test.go`, `shape/static_input_reuse_test.go` and `shape/static_timeout_memory_test.go` pass unchanged (existing)
- The use of `project.Check.ParallelGroup` is pinned: add it to `consumes/kogen-coordinator` in the signature test, a `LoadConfig` behaviour check and the README inventory (integration)

## Feasibility
- none
