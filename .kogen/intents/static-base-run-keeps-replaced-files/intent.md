# Keep replaced files in the static base run

Slug: static-base-run-keeps-replaced-files
Model: not applicable — putting original files into the prepared copy for one command and back has no multi-step state machine
Acceptance:
- .kogen/intents/static-base-run-keeps-replaced-files/acceptance.feature
- features/steps/static-base-run-keeps-replaced-files__steps.js
- features/steps/static-base-run-keeps-replaced-files__driver/observe_test.go.txt

When a configured check fails on a package, Shape runs it again "without the shaped files" to decide who caused the failure. For a package with a row in `protected-changes.json` that base run is wrong: `staticGateRunner.run` in `shape/static.go` counts the replaced path as a shaped file and `without` deletes every shaped file, so the base run sees a repository with a tracked file missing. A check that needs the file fails there and Shape publishes files that fail the project's own check.

Observed case: a package adds `features/steps/new__driver/collect.exs`, which the check objects to, and replaces `features/steps/old__driver/observe.cjs`. The base run failed only with `Cannot find module './old__driver/observe.cjs'`, and Shape logged `static check check failed (exit 2) without the shaped files too: pre-existing failure in scripts/check.sh; the shaped files are not established by this check` and published.

After this change the base run sees the repository as it was before the package. Unchanged: the check commands, their time limit, the refusal and progress texts, when a base run is made, reuse of base results for packages without replacements, and that the checkout is never written.

This replaces one rule of Intent `static-checks-see-protected-replacements`, that a replaced path is removed during the base run. Its driver `features/steps/static-checks-see-protected-replacements__driver/observe_test.go.txt` set `round1_base_passed` only when the check saw the replaced file `absent`; the replacement submitted here recognises the passing base run by the original content. The scenario texts of that Intent stay true and unchanged.

## Proof size
A Go test-overlay driver is required because no existing step or fixture can run a scripted Shape session or approval whose check records what the base run sees for a package that both replaces an earlier Intent's file and adds one, or simulate a timed-out check without waiting 120 s per run. It compiles once and runs all cases in one process.

## Decisions
- The base run sees the repository as it was before the package: a file the package adds is absent, and a file the package replaces has its original content and mode (decision: D1, round 1) (constraint: This holds wherever Shape or approval does a base run, including the one after a timed-out check) (constraint: After the base run the prepared copy holds the package's files again) (constraint: The checkout is never written) (evidence: shape/static.go) (source: request)
- A base result recorded under the old rule in .kogen/local/static-base/<slug>.json is not reused for a package with replaced files, because the base tree key now covers the original replaced files that the base run sees (decision: D2, round 1) (constraint: The key of a package without replacements stays the same, so its recorded base results are still reused) (evidence: shape/static.go) (source: request)
- A failure that only the replacement causes stays attributable to the package and is refused naming the replaced path, so replaced paths remain among the shaped files that a failure is attributed to (decision: D3, round 1) (evidence: shape/static.go) (source: request)
- Replace only the driver of static-checks-see-protected-replacements so that it recognises a passing base run by the original content, and supersede that Intent's Decision that a replaced path is removed during the base run (decision: D4, round 1) (constraint: Every other assertion of that Intent and its scenario texts stay as strict as they are) (evidence: .kogen/intents/static-checks-see-protected-replacements/intent.md; .kogen/intents/static-checks-see-protected-replacements/acceptance.feature; features/steps/static-checks-see-protected-replacements__steps.js; features/steps/static-checks-see-protected-replacements__driver/observe_test.go.txt) (source: request)

## Source comparison
- Need 1 (original content and mode, added file absent, every base run): D1 and scenarios 1, 5 and 6.
- Need 2 (the prepared copy holds the package's files again): D1 and scenario 2.
- Need 3 (old base results not reused): D2 and scenario 4, which also shows that a package without replaced files still reuses its stored result.
- Need 4 (replacement-only failure is `attributable` and names the replaced path): D3 and scenario 3.
- Superseded: the base-run removal rule of `static-checks-see-protected-replacements`, by D1 and D4.
- The requested acceptance cases, with `observe.cjs`, `collect.exs` and the word `Alpha`, are scenarios 1 and 4.

## Tests
- A failure of an added file is refused although the package replaces an earlier file: a regression test of the gate in shape/static_test.go, which fails on the unfixed base run (regression)
- The base run sees the original content and mode of a replaced file and no added file, and the copy holds the package's files afterwards: the same regression test in shape/static_test.go (integration)
- The base run after a timed-out check and the base run of approval follow the same rule: scenarios 5 and 6 in acceptance.feature (scenario)
- A base result keyed by the tree without the replaced file is not reused: scenario 4 in acceptance.feature (scenario)
- A failure that only the replacement causes is refused naming the replaced path: scenario 3 in acceptance.feature (scenario)
- Base results of packages without replacements are reused: TestStaticBaseRunReused in shape/static_test.go (existing)

## Feasibility
- none
