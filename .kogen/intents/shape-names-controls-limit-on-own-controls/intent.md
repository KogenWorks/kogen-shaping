# Name the controls limit for own controls.json

Slug: shape-names-controls-limit-on-own-controls
Model: not applicable — a fixed choice of output lines from one accepted blocked report
Acceptance:
- .kogen/intents/shape-names-controls-limit-on-own-controls/acceptance.feature
- features/steps/shape-names-controls-limit-on-own-controls__steps.js

A shaper that cannot fit one implementation of controls.json within its limits (`shape/controls.go:41-42`, `:188-229`: at most 8 files and 65,536 content and patch bytes, text strings only) can end with a blocked report naming the current Intent's own `.kogen/intents/<slug>/controls.json`. An earlier submission of the same run that passes the early gates writes that draft to disk (`shape/checkorder.go:283-291`, `shape/shape.go:2561-2562`, `:3097-3115`). `project.Baseline` includes files under `.kogen/intents/<slug>/`, while `recoveryOwnedPaths` (`shape/draft_refusal.go:81-85`) is empty without a `not-ready.json` latch, so `validateBlocked` (`shape/shape.go:3330-3354`) accepts the path as protected and `printBlocked` (`shape/shape.go:3780-3817`) prints `shape/protected_conflict` with a next step (`:3813-3816`) no caller can follow for Shape's own unapproved draft.

Change only what `printBlocked` says and its refusal code. It reuses the unconfigured draft-owned path check of `recoveryOwnedPaths` (`shape/draft_refusal.go:81-120`, excluding paths matched by configured `protect` patterns or shared with another Intent) without requiring `not-ready.json`.

- Own unconfigured `controls.json` and no project-protected file (other unconfigured own draft files may be listed beside it): Shape exits 1 (`err == nil`), does not print `shape/protected_conflict`, and prints in this order, each at the start of its own line: a line beginning `shape/controls_limit:` naming the limits of one implementation (`8 files`, `65,536` content and patch bytes, `text only`); the shaper's reason (`res.reason`); a `Next:` line telling the caller to split the request into smaller ones, or commit large or binary inputs to the repository first, then shape again.
- A project-protected file (configured `protect` match or automatic project baseline file outside the current Intent's unconfigured draft files): Shape exits 1 (`err == nil`) with today's three-line `shape/protected_conflict` output naming only the project-protected file(s), omitting own unconfigured `controls.json` and any other unconfigured own draft files, and without `shape/controls_limit`.
- `outside_checkout` or `silencing_permission_required` paths mixed with own unconfigured `controls.json` and no project-protected file: those blocks stay as today, and `shape/controls_limit` is printed instead of `shape/protected_conflict` for the `controls.json` part.

Unchanged: `validateBlocked`, when Shape accepts or refuses a blocked report, the controls limits (`controlsMaxFiles = 8`, `controlsMaxBytes = 65536`), deferral rules, approval rules, existing blocked and recovery tests, and earlier Intents' files and steps. Out of scope, a separate change in `KogenWorks/kogen`: SHP-4 in its `spec/prose/02-shaping.md` still says every valid blocked report ends as `shape/protected_conflict`. The Factory needs no change: `bin/deliver.py` in `KogenWorks/factory` already holds any `shape/` code as a request refusal.

## Decisions
- `printBlocked` finds the current Intent's own draft files with the draft-owned check of `recoveryOwnedPaths`, split out so that it runs without the `not-ready.json` latch; `recoveryOwnedPaths` keeps requiring the latch, so `validateBlocked` is unchanged. (decision: D1, round 1) (evidence: shape/draft_refusal.go; shape/shape.go) (source: request)
- Configured `protect` patterns always win: if a configured `protect` pattern matches `.kogen/intents/<slug>/controls.json`, it stays project-protected (`shape/protected_conflict`). (decision: D2, round 1) (evidence: shape/draft_refusal.go) (source: request)
- A report that names only other unconfigured own draft files, without `controls.json` and without a project-protected file, keeps today's `shape/protected_conflict` output. (decision: D3, round 1) (evidence: shape/shape.go) (assumption: the request defines new output only for reports that name controls.json or a project-protected file) (source: request)
- The two new lines are the fixed sentences `shape/controls_limit: one implementation of controls.json holds at most 8 files and 65,536 content and patch bytes, text only.` and `Next: split the request into smaller ones, or commit large or binary inputs to the repository first, then shape again.`, with the shaper's reason between them; they add no setting or flag. (decision: D4, round 1) (assumption: the request states what the lines name, not their exact wording) (source: request)
- Blocks print in the order outside_checkout, silencing_permission_required, then controls_limit, which takes the place protected_conflict has today. (decision: D5, round 1) (evidence: shape/shape.go) (source: request)

## Source comparison
- Addressed: request items 1 to 5 (the draft-owned check in `printBlocked`, `shape/controls_limit`, the protected-file case, configured `protect`, mixed blocks); acceptance.feature scenarios.
- Addressed: item 6, `shape/blocked_controls_limit_test.go` with the made-up Intent `add-garden-map` (a map page plus ten plant pictures); Tests below.
- Preserved: item 7 (unchanged behaviour). Omitted as out of scope: item 8 (`KogenWorks/kogen` spec text and the Factory).
- The two request acceptance commands name tests the Build adds, so acceptance.feature states their outcomes as behaviour and the Build makes each command exit 0:
  - `test "$(go test -count=1 -v ./shape -run '^TestShapeBlockedOnOwnControlsNamesControlsLimit$' | grep -c '^--- PASS: TestShapeBlockedOnOwnControlsNamesControlsLimit ')" -eq 1`
  - `test "$(go test -count=1 -v ./shape -run '^TestShapeBlockedWithProtectedFileOmitsOwnControls$' | grep -c '^--- PASS: TestShapeBlockedWithProtectedFileOmitsOwnControls ')" -eq 1`

## Tests
- Own `controls.json` on disk, alone or beside `intent.md`, gives `shape/controls_limit`; before it is on disk the report is still refused: add `TestShapeBlockedOnOwnControlsNamesControlsLimit` in `shape/blocked_controls_limit_test.go`, cases (a) after a first submission writes `.kogen/intents/add-garden-map/controls.json`, a report on it with reason `"the pictures cannot be written as text"` exits 1 (`err == nil`), prints `shape/controls_limit`, that reason, `8 files`, `65,536`, `text only` and `split the request`, and omits `shape/protected_conflict`; (b) the same with `.kogen/intents/add-garden-map/intent.md` listed beside it; (c) before it is written, `validateBlocked` rejects the report as unprotected (integration)
- A project-protected file is named alone under `shape/protected_conflict`: add `TestShapeBlockedWithProtectedFileOmitsOwnControls` in the same file, cases (a) `settings/check.cfg` matched by `protect: ['settings/*.cfg']` keeps today's output without `shape/controls_limit`; (b) naming both `controls.json` (on disk) and `settings/check.cfg` names only `settings/check.cfg`; (c) `controls.json` matched by `protect: ['.kogen/intents/add-garden-map/controls.json']` stays `shape/protected_conflict` (integration)
- The earlier submission in both tests passes the early gates (valid `add-garden-map` intent.md, acceptance.feature and step file) and is refused only later, for example by a `controls.json` holding an empty JSON object: the shared setup of `shape/blocked_controls_limit_test.go` (integration)
- Outside-checkout and silencing blocks are kept and followed by `shape/controls_limit`: the two mixed-block scenarios of acceptance.feature (scenario)
- Blocked and recovery behaviour stays: the existing tests in `shape/` pass unchanged (existing)

## Proof size
The step file compiles a small Go journey into the `shape` test binary with `go test -overlay`: no existing step can run Shape with a scripted shaper for these reports, and the named tests of the request do not exist before the Build.

## Feasibility
- none
