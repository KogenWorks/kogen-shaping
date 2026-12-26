# Write the request as the Intent on opt-in

Slug: write-the-request-as-the-intent
Model: not applicable — one environment value routes a single Shape run; there are no interacting states to model
Acceptance:
- .kogen/intents/write-the-request-as-the-intent/acceptance.feature
- features/steps/write-the-request-as-the-intent__steps.js
- features/steps/write-the-request-as-the-intent__driver/main.go

A caller can opt one run in with `KOGEN_SHAPE_REQUEST_INTENT=1`, and Shape then writes the request itself as the Intent without a model. Apply the source commit f455229ad45e33b2b63fdca5f9d1fb0dc957485c (branch `lab/tiny-kogen-shape` of origin, tree 6e1121eb122dd4a16dc60b9a37eb6020053d3c70). It is one commit on top of db50cf8 and includes the named tests below. The one change to it: `kogen-executor` main has moved since, so re-run `go get` and `go mod tidy` for the pins.

## Module pins

`go.mod` and `go.sum` pin the landed main commits of `kogen-build`, `kogen-verification`, `kogen-executor` and `kogen-review`, with `kogen-review` a direct requirement. Observed main at shaping: `kogen-build` d2c9991e480b, `kogen-verification` f40ef2070e1e, `kogen-executor` e5b1f7dfaaff (the source commit pins c8650ee652c8), `kogen-review` 7fc199ba3f0f. Re-run `go get` and `go mod tidy` if any moved again. The `kogen-build` pin is required so a release never takes this change without a Build that accepts its Intents.

## Behaviour

- By default (`KOGEN_SHAPE_REQUEST_INTENT` unset, empty or `0`), Shape runs a model as on main. Any other value exits 3 (`environment/shape_request_intent`) before calling a model or writing files, including with `--revise`.
- Shape and Approve strip `KOGEN_SHAPE_REQUEST_INTENT` from `s.Env` before running Git or project commands. `cmd/kogen-shape` unsets it from the process environment after `sys.New()`. Project commands never receive it.
- Test helpers, including `contract/fixture_test.go`, strip it from the parent environment so the whole suite passes with it set.
- With `KOGEN_SHAPE_REQUEST_INTENT=1` on fresh shaping without an executable `scripts/screen` or a live pending-question checkpoint (`state.json` with rounds), Shape checks whether the request names any path Build guards: `project.Baseline`, `project.ModelsPath` (even when absent), `project.LocalModelsPath`, `project.LocalChecksPath`, bare `project.yaml` or `models.yaml`, `protect:` entries and globs for existing or new files, path globs matching protected files (such as `.kogen/*.yaml`), and earlier Intents' folders (`.kogen/intents/<slug>/`), listed acceptance files, and `<slug>__` or `<slug_with_underscores>_` step files (under `features/steps` or a custom `steps_dir`, from `HEAD` and disk). Matching handles a leading `@`, `./`, a leading `/`, directory prefixes, sentence punctuation and Markdown emphasis (`*`, `_`) in any combination, with no verb list or backtick requirement.
- Forms not detected include shell brace expressions (such as `.kogen/{project,models}.yaml`), a protected folder named only as a word without a trailing slash (such as "the `third_party` directory" or "the `rules` folder"), and a request naming no path.
- If a fresh request names a protected or historical path, Shape prints a stderr notice naming the path and `shaping with model`, then falls through to model Shape in the same run without writing a request Intent. An executable `scripts/screen` or live pending-question checkpoint also falls through.
- Otherwise fresh shaping calls no model and needs no login: it writes `intent.md` with a title, `Model: not applicable — the request is the whole contract`, an empty `Acceptance:` list and the request under `## Request`, with top headings demoted outside fenced code. The file also carries the `## Feasibility` (`- none`) and `## Source comparison` sections that source capture and approval expect.
- Refused without writing an Intent: in `shape.Shape`, an empty or whitespace request as `request/empty` (exit 2; `kogen intent shape` rejects blank inputs earlier as `intent/request_unavailable`); answers-only input without pending questions as `request/answers_file` (exit 2); request-check contradictions as `request/needs_rewrite` (exit 1).
- Fresh request Intents clear stale shaping state, retire a stale approval and write valid package facts. A tracked or model-written Intent under the slug is refused (`intent/exists`, exit 5); an uncommitted request Intent is replaced.
- `--revise` on a request Intent checks the hash, appends under `### Correction` with top headings demoted outside fenced code, keeps the existing approval, and refuses (`request/protected_file`, exit 1) without editing `intent.md` if the correction names a protected or historical path. Revising a model-written Intent uses the model even with `KOGEN_SHAPE_REQUEST_INTENT=1`.
- Approval accepts a request Intent without scenarios or one-time proofs and records valid package facts; model Intents keep their one-time proof parsing and historical-file checks.
- `README.md` describes the opt-in behaviour.

## Decisions
- By default (`KOGEN_SHAPE_REQUEST_INTENT` unset, empty or `0`), Shape runs a model as on main. Any other value exits 3 before calling a model or writing files, including with `--revise`; `1` is the opt-in the request defines. (evidence: shape/shape.go) (source: request)
- Project commands never receive `KOGEN_SHAPE_REQUEST_INTENT`: Shape and Approve strip it from `s.Env` before running Git or project commands and `cmd/kogen-shape` unsets it after `sys.New()`. (evidence: shape/approve.go; cmd/kogen-shape/main.go) (source: request)
- With `KOGEN_SHAPE_REQUEST_INTENT=1`, an executable `scripts/screen` or live pending-question checkpoint also falls through. Without either, fresh shaping of a request that names no guarded path calls no model and needs no login. (evidence: shape/shape.go) (source: request)
- A request naming any guarded path, including `project.ModelsPath` even when absent, falls through to model Shape with no verb list or backtick requirement. (source: request)
- Pin the observed main commits, taking `kogen-executor` e5b1f7dfaaff instead of the source commit's c8650ee652c8 because main moved. (evidence: go.mod) (source: request)
- The acceptance does not run the request's named tests, because they do not exist before the Build; the Build adds them from the source commit and the commands below must exit 0. (evidence: contract/fixture_test.go; shape/helper_test.go) (source: request)

## Acceptance commands

Each command exits 0.

```sh
test "$(go test ./shape -run '^TestDefaultWithoutOptInUsesModelShape$|^TestRequestIntentIsTheRequest$|^TestRequestIntentKeepsAnotherOrTrackedIntentAndRetiresStaleApproval$|^TestRequestIntentReviseAppendsCorrectionAndChecksHash$|^TestReviseModelIntentRoutesToModelWithoutScreen$|^TestScreenScriptUsesModelShapeAndApproveSurvivesClearedCitedDir$|^TestApprovedRequestIntentRecordsValidPackageFacts$|^TestRequestIntentFallsThroughToModelForProtectedPaths$|^TestRequestIntentIgnoresNonMatchingPathSubstrings$|^TestRequestIntentRefusesAnswersContradictionsAndContinuesPendingQuestions$|^TestReviseRequestIntentRefusesProtectedFile$|^TestModelIntentKeepsOneTimeProofsAndHistoryCheck$|^TestRequestIntentEnvNotPassedToProjectCommands$' -v | grep -c '^--- PASS')" -eq 13
test "$(go test ./cmd/kogen-shape -run '^TestCommandRequestIntentOptIn$' -v | grep -c '^--- PASS')" -eq 1
! grep -q f4089f53711e go.mod
grep -q 'KOGEN_SHAPE_REQUEST_INTENT=' contract/fixture_test.go
```

## One-time proofs
- the old Build pin is gone: `! grep -q f4089f53711e go.mod`

## Source comparison
- Addressed: every Need line of the request is under Module pins and Behaviour; its four commands are under Acceptance commands.
- Superseded: the source commit's `kogen-executor` pin, by the request's own instruction to re-run `go get` when a main commit moved.
- Nothing from the request is omitted. `README.md` wording is documentation and is checked by review, not by a scenario.

## Proof size
The steps drive the built `kogen-shape` command. Approval has no command in this repository and the command rejects a blank request before `shape.Shape`, so a small driver of the public `shape.Shape` and `shape.Approve` API is needed for those two.

## Tests
- unset, empty and `0` use the model and other values are refused: `TestDefaultWithoutOptInUsesModelShape` in shape/request_intent_test.go (integration)
- the request is written as the Intent: `TestRequestIntentIsTheRequest` (integration)
- tracked and model-written Intents are kept and a stale approval is retired: `TestRequestIntentKeepsAnotherOrTrackedIntentAndRetiresStaleApproval` (integration)
- a correction is appended after a hash check: `TestRequestIntentReviseAppendsCorrectionAndChecksHash` (integration)
- revising a model-written Intent uses the model: `TestReviseModelIntentRoutesToModelWithoutScreen` (integration)
- a screen script uses the model: `TestScreenScriptUsesModelShapeAndApproveSurvivesClearedCitedDir` (integration)
- approval records valid package facts: `TestApprovedRequestIntentRecordsValidPackageFacts` (integration)
- guarded paths fall through to the model: `TestRequestIntentFallsThroughToModelForProtectedPaths` (integration)
- a request that names no path Build guards is written as the Intent: `TestRequestIntentIgnoresNonMatchingPathSubstrings` (integration)
- answers, contradictions and pending questions: `TestRequestIntentRefusesAnswersContradictionsAndContinuesPendingQuestions` (integration)
- a correction naming a guarded path is refused: `TestReviseRequestIntentRefusesProtectedFile` (integration)
- model Intents keep proof parsing and historical-file checks: `TestModelIntentKeepsOneTimeProofsAndHistoryCheck` (integration)
- project commands never receive the variable: `TestRequestIntentEnvNotPassedToProjectCommands` (integration)
- the command opts in, refuses bad values and falls through: `TestCommandRequestIntentOptIn` in cmd/kogen-shape/main_test.go (scenario)
- the suite passes with the variable set: strip it in contract/fixture_test.go, shape/helper_test.go, shape/approve_test.go and cmd/kogen-shape/main_test.go (integration)

## Feasibility
- none
