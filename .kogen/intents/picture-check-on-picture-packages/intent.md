# Check cited pictures once on picture packages

Slug: picture-check-on-picture-packages
Model: not applicable — one more check on the submission and revision routes, whose only state is an in-run cache of clean and refused package hashes
Acceptance:
- .kogen/intents/picture-check-on-picture-packages/acceptance.feature
- features/steps/picture-check-on-picture-packages__steps.js
- features/steps/picture-check-on-picture-packages__driver/observe_test.go.txt

Shaping a picture package skips `controls.json`, readiness, configured checks and contract review, so no gate has to open a cited picture, and omissions or contradictions in `intent.md` or `acceptance.feature` reach ready unchecked. One read-only image-capable `picture_check` turn closes that.

The change is written and proven: one commit, `cbeb5c02f44c056104e46592cbf49c4a2801db3e`, on branch `lab/picture-check-20261225` of origin. Fetch that branch and apply the commit's diff to the working tree, uncommitted. It changes `README.md` and, under `shape/`, `checkorder.go`, `contract_picture.go`, `lineup_shape_test.go`, `picture_check.go`, `picture_check_test.go`, `record.go`, `refine.go` and `shape.go`.

## Behaviour
- A picture package is a cited image in `.kogen/local/knowledge/cited/`, an executable `scripts/screen` and no steps-folder change.
- On one, `picture_check` runs on submission, in parallel with the decision, literal and example checks after the rules and step match, and on revise after the step match and model check.
- The instructions are the text block of the first scenario, verbatim.
- The result is submitted with `submit_picture_check`. Its strict schema requires only `picture_conflicts`: objects with exactly the string fields `file`, `picture`, `path`, `quote`, `why`.
- The input is only the slug, `intent.md`, `acceptance.feature` (omitted on one-time-only packages), the request if present, and the Design references: cited path, shows, removes, accepted_differences.
- The existing opening and evidence rules apply: a conflict counts only if the picture was opened, `picture` and `why` are non-blank, and either `path` and `quote` are empty or `quote` matches the named file with white space normalized. Bare `intent.md` and a present `acceptance.feature` are normalized to their paths.
- An untried picture is asked for once more in the same session, naming the untried paths and `submit_picture_check`. If still unopened, print `kogen: picture check: picture not opened: ` plus the path and drop its conflicts.
- An external executor that declares no images skips `picture_check`, and the event records the result `skipped`.
- Evidenced conflicts refuse in `picture_check` and record the event. Clean and refused hashes are cached in the run, so unchanged resubmits refuse without a model call. A Shape refusal of a `picture_check`-refused hash writes `contract-contradictions.json`, so approval rejects it.
- Round gates record `picture_check` after `example_check` when it runs; non-picture rounds are unchanged. The Shape usage line includes external `picture_check` rounds.
- On `incomplete` (protocol or invalid payload), log and continue. On model failure or timeout, stop Shape without publishing.
- `README.md` under Pictured screens notes `picture_check` on submission and revise, while `controls.json`, readiness, checks and contract review stay skipped.

Build also runs the request's two checks:
- `go test -count=1 ./shape -run '^TestPicturePackageSingleTurnPictureCheck$' -v | grep -q '^--- PASS: TestPicturePackageSingleTurnPictureCheck '`
- `grep -n 'picture_check' README.md`

## Decisions
- Build applies the diff of commit cbeb5c02f44c056104e46592cbf49c4a2801db3e on branch lab/picture-check-20261225 to the working tree, uncommitted, with both of its test files. (decision: D1, round 1) (constraint: The commit's parent is aabfecea0c29b9bf89d3be5be5b4f6835521fc09, the base this Intent was shaped on) (evidence: shape/lineup_shape_test.go; shape/picture_package_test.go) (assumption: the commit applied cleanly and its named test and the golden tests of package shape passed in a scratch copy, but the whole suite was not run at Shape time) (source: request)
- One read-only image-capable picture_check turn on a picture package is submitted with submit_picture_check, whose strict schema requires only picture_conflicts, with no confirmation turn or contract review fields. (decision: D2, round 1) (constraint: The follow-up in the same session for an unopened picture or an invalid answer belongs to the same check) (evidence: shape/contract_picture.go) (source: request)
- Non-picture packages, full contract review and confirmation, approval with no model call and its existing no-scenario line, step match, model check and rule checks stay unchanged. (decision: D3, round 1) (constraint: picture_check runs on submission parallel with the decision, literal and example checks after the rules and the step match, and on revise after the step match and the model check) (evidence: shape/checkorder.go; shape/refine.go) (source: request)
- Unchanged resubmits of a refused package refuse without a model call, and a Shape refusal of a picture_check-refused hash writes contract-contradictions.json so approval rejects it. (decision: D4, round 1) (constraint: Clean and refused package hashes are cached only within the run) (evidence: shape/contract.go) (source: request)
- On incomplete, a protocol or invalid payload, Shape logs and continues; on model failure or timeout it stops without publishing; an external executor that declares no images skips picture_check with the result skipped. (decision: D5, round 1) (evidence: shape/contract.go; shape/contract_picture.go) (source: request)
- Studio rules text is appended after the verbatim picture_check instructions, as for the other model checks. (decision: D6, round 1) (constraint: Without .kogen/studio-rules.yaml the instructions are exactly the verbatim text) (evidence: README.md) (assumption: Studio rules should reach picture_check too) (source: request)
- Acceptance observes the behaviour through its own driver, because TestPicturePackageSingleTurnPictureCheck does not exist before Build; Build runs the request's two checks after applying the diff. (decision: D7, round 1) (evidence: shape/picture_package_test.go) (source: request)

## Source comparison
- Addressed: the fetched commit applied uncommitted; D1.
- Addressed: one turn, the tool, the strict schema and the fields file, picture, path, quote, why of picture_conflicts, verbatim instructions, the limited input, the round gate and the usage line; D2, the first scenario.
- Addressed: one-time-only packages without acceptance.feature and README.md under Pictured screens; the first scenario.
- Addressed: omission, quoted contradiction and the evidence rules; the second scenario.
- Addressed: the refusal cache and contract-contradictions.json, solo and with a trailing decision_check; D4, the third scenario.
- Addressed: the unopened follow-up, no-images skipped, incomplete and model failure; D5, the fourth scenario.
- Addressed: revise, after its step match and model check; D3, the fifth scenario.
- Addressed: parallel with the other model checks, after rules and step match; D3, the sixth scenario, which observes the overlap with the decision_check.
- Addressed: request-contradiction question precedence; the seventh scenario.
- Addressed: non-picture packages unchanged and compatibility with screen-shape-writes-the-intent-only, whose package expects no contract, feature or check run and no controls.json; D3, the first scenario, the existing tests.
- Added: D6, Studio rules, which the request does not mention.
- Background only: the lab experiment picture-check-in-fast-shape-20261225 and its figures.

## Tests
- A picture package, one-time-only included, gets one picture_check turn with the stated instructions, schema and input, a round gate and a usage line round: TestPicturePackageSingleTurnPictureCheck and the first scenario (integration)
- Only evidenced omissions and quoted contradictions refuse: TestPicturePackageSingleTurnPictureCheck and the second scenario (integration)
- An unchanged refused package is refused from the cache and cannot be approved: TestPicturePackageSingleTurnPictureCheck and the third scenario (integration)
- An unopened picture is asked for once more, no images skips the check, an invalid answer goes on and a model failure stops Shape: the fourth scenario (integration)
- A revision is checked after its step match and model check: TestPicturePackageSingleTurnPictureCheck and the fifth scenario (integration)
- The check runs beside the decision_check, after the rules and the step match: the sixth scenario (integration)
- A request contradiction is asked first: TestPicturePackageSingleTurnPictureCheck and the seventh scenario (integration)
- README.md names picture_check under Pictured screens: the first scenario (scenario)
- Non-picture packages behave as before: the existing tests of package shape (existing)

## Proof size
A driver is needed because no existing step runs Shape with a picture check session. It reuses the shape package's fixtures through a Go overlay and answers the picture check with its own sessions, so it does not depend on the test support the Build adds.

## Feasibility
- none
