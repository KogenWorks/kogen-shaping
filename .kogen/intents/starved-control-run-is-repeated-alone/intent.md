# Repeat a starved control run alone

Slug: starved-control-run-is-repeated-alone
Model: not applicable — one added pass over finished runs inside a single wrong-implementation check, with no state that outlives the check
Acceptance:
- .kogen/intents/starved-control-run-is-repeated-alone/acceptance.feature
- features/steps/starved-control-run-is-repeated-alone__steps.js
- features/steps/starved-control-run-is-repeated-alone__driver/harness_test.go.txt

The wrong-implementation check starts wrong implementations together. A project may have one resource that only one run can hold, such as a device or a lock file, so a run that waits too long for it fails before the step that was meant to reject it, and today `controlsJudge` in `shape/controls.go` reports that as a weak control. Readiness already repeats a timed-out observation alone (`repeatReadiness` in `shape/readiness_overlap.go`, event `readiness_repeated`); the wrong-implementation check gets the same remedy.

A wrong implementation's run is starved when it ran while other runs of the same batch were running and it failed with its target step never run: a Before hook, or a step that comes before the target step in that scenario, was the first that did not pass. A timed-out step counts as failed.

When a starved run would put a line into the refusal, that same implementation is run once more, alone, after every run of every batch has ended. Only the solo result counts, for the refusal and for the recorded control evidence. The `wrong_implementation_check` event records, for each repeated control, both the batch result and the solo result. A starved run whose result would not put a line into the refusal, because another control already covers its property, is not repeated.

Unchanged: a run that passes; a run that fails at its target step without an assertion or with one thrown outside the Intent's step files; a run whose target step passed and a later step failed; a property no control names; the correct implementation's run; a setup command that fails; a run stopped by the time cap; a configured check's run; a run that did not report every scenario and has no failed step before its target; a patch that does not apply; the limit on the number of runs. A batch of one is never repeated. What the shaper is told does not change: the refusal sentences are today's, built from the solo result.

The change is in `shape/controls.go`, with a new Go test in `shape/`. No simulator, setting or new event type is added.

## Decisions
- A run is starved when it ran while other runs of its batch ran, no witness scenario of it failed at its target step, and in at least one of them the first step that did not pass is a failed hook or step before the target step in the case's own step order; a timed-out step counts as failed, and a configured check's run is never starved. (decision: D1, round 1) (evidence: shape/controls.go) (source: request)
- Starved runs are repeated one at a time, each alone, after every run of every batch has ended, in controls.json order; just before each repeat it is decided from the results then held, solo results included, whether it would still put a line into the refusal through a checked property that no run covers or a required executable control it does not qualify, and a starved run whose result would not put a line into the refusal is not repeated. (decision: D2, round 1) (evidence: shape/controls.go) (source: request)
- Only the solo result counts, for the refusal and for the recorded control evidence; the wrong_implementation_check event records for each repeated control both the batch result and the solo result, its runs count includes each repeat, and the run limit and the refusal sentences stay as today. (decision: D3, round 1) (evidence: shape/controls.go; shape/controls_time_cap_test.go) (source: request)
- A solo run's deadline is the shared deadline, as it stands after the correct run, moved later by the time on the check's clock that the batches of wrong implementations used; this is the one run not held to the deadline the batches share, the batches keep it, and a repeat cut off by its own deadline ends the check with the time-cap refusal. (decision: D4, round 1) (evidence: shape/controls.go; shape/controls_time_cap_test.go) (source: request)
- A batch of one is never repeated, and when the check already ends on the time cap, a patch or a setup command, nothing is repeated and its lines are today's. (decision: D5, round 1) (evidence: shape/controls.go) (source: request)
- A cut-off repeat gives today's time-cap line, names the cut-off run and each run still awaiting its repeat as having no completed result before the deadline, and lets no batch result of those runs into a line or the evidence; a solo run whose setup fails ends the check with today's setup line. (decision: D6, round 1) (evidence: shape/controls.go) (source: request)
- A Go test on the Build's own host decides these rules with a small parcel-label fixture whose acceptance steps take a lock file kept outside the run's copy and order the runs with marker files, so which run is starved never varies, with GOMAXPROCS above 1 and at least the number of wrong implementations except in the GOMAXPROCS 1 case. (decision: D7, round 1) (constraint: No simulator.) (constraint: The new test declares neither TestStarvedControlRepeatAcceptance nor any name starting with scr, which the acceptance driver adds to the package.) (evidence: shape/controls_test.go) (source: request)

## Proof size
The acceptance needs a Go driver compiled into package `shape` with a test overlay: the check runs only inside shaping after a model's contract review, and its clock is injectable only inside the package, so no command or existing step can reach it.

## Source comparison
- Starved definition, timed-out step included: D1; scenarios "Only the solo result of a starved run counts" and "A run that fails a Before hook is repeated only when it had company".
- Fixture `parcel-label` with `drops-postcode` and `swaps-name` is clean, with the run counter, overlap and repeat order: the first two scenarios.
- Event shows the batch and solo result of `swaps-name`: "The event keeps the batch result and the solo result".
- `never-boots` run twice with company and once with GOMAXPROCS 1, refused with today's hook sentence: "A run that fails a Before hook is repeated only when it had company".
- `late-label` refused as passing and solo runs not overlapping: "A starved run that passes alone is refused as passing and solo runs do not overlap".
- `drops-country` run once: "A starved run whose property is already covered is not repeated".
- Repeat after every batch and no repeat for a batch of one: "Repeats wait for every batch and a batch of one is not repeated".
- Deadline moved by the batch time and the time-cap refusal of a cut-off repeat: "A batch near the time cap does not cut the repeat off".
- Unchanged cases: D5 and the Tests lines.

## Tests
- A starved run that would refuse is run again alone after every batch and only its solo result decides the refusal and the evidence, which also keeps the batch result: a new test in shape/controls_starved_test.go with the parcel-label fixture (integration)
- A starved run covered by another control and a run in a batch of one are not repeated: the same new test (integration)
- A repeat has the shared deadline moved later by the batch time, and a cut-off repeat ends with the time-cap refusal: the same new test with a faked clock (integration)
- A run that passes, fails at its target step, fails after a passed target step or has no failed step before its target is not starved: a table test of the starved rule in shape/controls_starved_test.go (unit)
- A check ending on the time cap, a patch or a setup command repeats nothing and keeps today's lines: TestControlsTimeCapHungRunEndedAndNamed and TestWrongImplementationCheckRefusesAWrongImplementationWhoseSetupFails (existing)

## Feasibility
- none
