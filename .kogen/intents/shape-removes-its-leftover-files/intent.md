# Remove new repositories left by a Shape round

Slug: shape-removes-its-leftover-files
Model: not applicable — the cleanup is one pass after a round and keeps no state between rounds
Acceptance:
- .kogen/intents/shape-removes-its-leftover-files/acceptance.feature
- features/steps/shape-removes-its-leftover-files__steps.js
- features/steps/shape-removes-its-leftover-files__driver/observe_test.go.txt

After each external Shape or Refine round, `afterRound` in `shape/external.go` deletes the untracked paths the round created, one `os.Remove` call per path of `git ls-files --others --exclude-standard`. Git lists a new folder that is itself a Git repository as one entry ending in a slash. `os.Remove` cannot delete a folder that is not empty, so the round stops with `shape_untracked_remove_failed` and the finished proposal is not published.

It happened when a shaper's `cd` into a temporary folder never ran and the rest of the line ran in the checkout: `git init` made `chk/`, `cp` then failed, and `chk/` held only `.git`. The same shows with `git init chk` inside a repository, after which `rmdir chk` answers that the directory is not empty.

The outcome: such a new repository is removed and the round goes on. A folder that existed before the round is never removed with its contents, and a path that cannot be removed still stops the round, now with the system's error. The `shape_untracked_removed` event names what was removed.

The acceptance driver compiles into package `shape` through a Go overlay as `shape/sril_observe_test.go` with `TestSRILObserve`, `srilObs` and `srilFiles`; Build must not define a file or identifiers with those names in package `shape`.

## Proof size
The scripted executor and the fixture project (`shapeExec`, `newShpFx`) exist only as unexported test helpers of package `shape`, and no existing step file may be reused. The driver is one Go test that runs one scripted shaping per case and writes what it left behind; the step file makes every assertion.

## Decisions
- A Git repository that a round created in a new folder inside the checkout is removed with everything in it, like any other file the round created, and the round then goes on; the `shape_untracked_removed` event names it. (decision: D10, round 1) (constraint: in shape/external.go, an entry of `git ls-files --others --exclude-standard` that ends in a slash and whose folder is new is removed with os.RemoveAll, and no other folder is removed with its contents) (evidence: shape/external.go) (revises: D1 because its constraint fixed how every other entry is handled, which would have required an older folder to stop the round) (source: request)
- A folder is removed with its contents only when the folder itself was not there before the round. (decision: D2, round 1) (constraint: record the folders of the checkout from the file system before each round, ignored and empty ones included, because Git's listing and the before-round file list cannot tell whether a folder is new) (constraint: that read follows the checkout root even when it is a symlink and follows no symlink below it) (evidence: shape/external.go) (assumption: the time this read adds on a very large checkout is not measured) (source: request)
- Such an older folder and what it held before the round stay, and the round may stop. (decision: D11, round 1) (evidence: shape/external.go) (revises: D3 because it required the stop, while the request only allows it) (source: request)
- A path that really cannot be removed still stops the round with `shape_untracked_remove_failed`, naming it and showing the system's error. (decision: D4, round 1) (constraint: no permission is changed to force a removal) (evidence: shape/external.go; shape/lineup_shape_test.go) (source: request)
- A symlink inside a removed folder is removed as a link. What it points to is left alone. (decision: D5, round 1) (evidence: shape/external.go) (source: request)
- A folder that the read before the round cannot list is no new stop, and nothing below it counts as new, so it is never removed with its contents. (decision: D6, round 1) (evidence: shape/external.go) (source: request)
- Folders that only held a removed repository, such as tmp and tmp/try, are left in place, as the parent folders of removed files are today. (decision: D7, round 1) (evidence: shape/external.go) (source: request)
- What the shaper is told, the checks on HEAD, the Git index and tracked files, and every other stop stay unchanged. (decision: D8, round 1) (evidence: shape/external.go) (source: request)
- Acceptance items 7 and 8 are covered by the configured check go-test, which runs the existing removal failure test; no scenario repeats them. (decision: D9, round 1) (evidence: .kogen/project.yaml; shape/lineup_shape_test.go) (source: request)

## Source comparison
- A new repository is removed with everything in it, the round goes on and the event names it: addressed in D10 and the scenarios for `scratch-copy`, `tmp/try/repo` and `old-copy` (acceptance 1, 2 and 3).
- Removal with contents only for a folder that was not there before; older folders `notes`, `cache` and `spare` stay: addressed in D2, D11, D6 and one scenario each (acceptance 4).
- A symlink inside a removed folder is removed as a link: addressed in D5 and the symlink scenario (acceptance 5).
- A path that cannot be removed stops the round, is named and shows the system's error: addressed in D4 and the permission scenario (acceptance 6).
- The existing permission-failure test still passes and `go test ./...` passes (acceptance 7 and 8): addressed in D9 and the configured check `go-test`.
- Unchanged behaviour: addressed in D8.
- Omitted, conflicting or superseded: none.

## Tests
- A repository a round created in a new folder, at the root, two folders down or beside an older repository, is removed with its contents, the round goes on and the event names it: add cases to `TestClaudeLineupShapeCheckoutGuard` in `shape/lineup_shape_test.go` (integration)
- A folder that was there before the round, holding an untracked file, only an ignored file or nothing, keeps what it held: add cases to the same test (integration)
- A symlink inside a removed repository is removed as a link and its target is left alone: add a case to the same test (integration)
- A removal that fails stops with `shape_untracked_remove_failed` and shows the system's error: add a case to the same test (integration)
- The existing failed removal for lack of permission still names the file and publishes nothing: the case `a failed removal names the files and publishes nothing` of the same test (existing)

## Feasibility
- A scratch repository with git 2.53.0 listed a folder holding `git init` as one entry ending in a slash, also for a folder with an untracked file, with only an ignored file, or empty, and for one two folders down. (probe 1: exit 0)
- The driver made every repository on the unchanged tree; with the reference change in a scratch copy the removal cases published and `TestClaudeLineupShapeCheckoutGuard` passed. (probe 2: exit 0)
