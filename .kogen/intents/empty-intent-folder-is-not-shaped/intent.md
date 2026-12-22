# Shape a slug whose Intent folder is empty

Slug: empty-intent-folder-is-not-shaped
Model: not applicable — one condition at the start of a run changes, no state or transition does
Acceptance:
- .kogen/intents/empty-intent-folder-is-not-shaped/acceptance.feature
- features/steps/empty-intent-folder-is-not-shaped__steps.js
- features/steps/empty-intent-folder-is-not-shaped__driver/observe_test.go.txt

`kogen intent shape <slug>` refuses with `intent/exists: <slug> is already shaped` when `.kogen/intents/<slug>/` is an empty folder, although nothing was shaped. The check in `shape/shape.go` for a run with no saved question checkpoint calls `os.Stat` on the folder and returns the `exists` diagnostic without looking at what the folder holds. For example, a script moves a failed draft's files out of `.kogen/intents/add-export/` and leaves the folder; the next `kogen intent shape add-export request.md` then exits 5 without asking the model, and only deleting the folder by hand helps.

After this change an Intent folder with no entries counts as absent, and `kogen intent shape` continues as a new Shape of that slug. `kogen intent shape <slug> <request>` then asks the model, and a valid package is written into that folder.

Unchanged: a folder that holds `intent.md` of a shaped Intent still refuses with `intent/exists`, exit 5, before any model request. Draft refusals, unmatched passes, saved question checkpoints, `--revise` and `kogen intent approve` behave as they do now.

## Decisions
- An Intent folder with no entries counts as absent, so Shape continues as a new Shape of that slug (decision: D1, round 1) (constraint: Both places at the start of a run that ask whether the Intent folder exists use this one meaning) (constraint: No option or setting is added and the empty folder does not have to be deleted by hand) (evidence: shape/shape.go) (source: request)
- A folder with any entry keeps today's answers, also when intent.md is not among its entries (decision: D2, round 1) (constraint: The refusal keeps its text, its exit code 5 and its place before any model request) (constraint: An error while reading the folder is returned and not taken for an empty folder) (evidence: shape/shape.go; shape/shape_pass.go; shape/draft_refusal.go) (source: request)

## Proof size
A Go test-overlay driver is required because no existing step starts Shape with an empty Intent folder, and the scripted model and its small project live in the shape package's own tests. The driver runs the built standalone Shape command of this repository, which calls the same Shape function as `kogen intent shape`; the assembled `kogen` program is not part of this checkout.

## Source comparison
- Acceptance 1: D1, the first scenario.
- Acceptance 2: D1, the second scenario.
- Earlier scenarios, the folder that holds `intent.md`: D2, the third scenario. The fourth scenario fixes the boundary "no entries" against a check for `intent.md` alone.
- Conflicting detail: the request says that `unmatchedPass` returns false for an empty folder. When the slug has a shaping record without a recorded pass, Shape already continues today; the refusal comes for a slug without a shaping record. The requested outcome is the same for both.
- Omitted: the troubleshooting page is not in this repository, and its text stays true.

## Tests
- An empty Intent folder is shaped, and the Intent files are written into it: add a case with an empty folder and a valid package to shape/shape_test.go (regression)
- The built command asks the model, or finishes, with an empty folder and refuses a folder with any entry: the scenarios of acceptance.feature (scenario)
- A folder that holds intent.md is refused with intent/exists, exit 5 and no request: the case "already shaped" of TestShapeRefusesWhatItCannotShape in shape/shape_test.go (existing)

## Feasibility
- none
