# Give go-test check a 40-minute timeout

Slug: go-test-check-may-take-forty-minutes
Model: not applicable — this changes one static command string in .kogen/project.yaml and has no state machine
Acceptance:
- .kogen/intents/go-test-check-may-take-forty-minutes/acceptance.feature
- features/steps/go-test-check-may-take-forty-minutes__steps.js

This change edits protected file .kogen/project.yaml: replace the command of the check go-test with the same command plus a 40-minute time guard, because Go's built-in 10 minutes stop the suite while it still makes progress.

In `.kogen/project.yaml`, the `go-test` check currently runs `GOFLAGS=-trimpath go test ./...`, which hits Go's default 10-minute `-timeout` on both Macs (including four refusals of `shape-keeps-left-alone-paths-on-request`). Replace that command with `GOFLAGS=-trimpath go test -timeout 40m ./...`, keeping `go-test` in its current position and leaving every other line of `.kogen/project.yaml` byte for byte unchanged. No test is removed, skipped, shortened or changed. Making the suite faster is separate work.

## Decisions
- Keep the check name `go-test` and its place in `.kogen/project.yaml`, and replace `GOFLAGS=-trimpath go test ./...` with `GOFLAGS=-trimpath go test -timeout 40m ./...` (evidence: .kogen/project.yaml) (source: request)
- Leave every other line of `.kogen/project.yaml` byte for byte as it is at HEAD, and do not remove, skip, shorten or change any test (evidence: .kogen/project.yaml) (source: request)
- Acceptance verifies the exact `.kogen/project.yaml` bytes against the baseline captured at Shape time instead of calling `git diff`, because verification runs in a clean snapshot where HEAD may already contain the change (evidence: .kogen/project.yaml) (source: request)
- The go-test check in .kogen/project.yaml keeps its name and position and its command is replaced with GOFLAGS=-trimpath go test -timeout 40m ./... (decision: D1, round 1) (evidence: .kogen/project.yaml) (source: request)
- Every other line of .kogen/project.yaml remains byte for byte unchanged, and no test is removed, skipped, shortened, or changed (decision: D2, round 1) (evidence: .kogen/project.yaml) (source: request)

## Source comparison
- Protected edit declaration: kept word for word in `intent.md` above so Kogen accepts replacing the `go-test` check command in `.kogen/project.yaml`.
- Literals preserved unchanged: `go-test`, `.kogen/project.yaml`, `GOFLAGS=-trimpath go test ./...`, `-timeout`, `shape-keeps-left-alone-paths-on-request`, `intent.md`, `GOFLAGS=-trimpath go test -timeout 40m ./...`.
- Acceptance item 1 (`go-test` runs `GOFLAGS=-trimpath go test -timeout 40m ./...`): covered by the first scenario in `acceptance.feature`.
- Acceptance item 2 (that line is the only changed line of `.kogen/project.yaml`): covered by the second scenario in `acceptance.feature`.
- Problem context (`shape-keeps-left-alone-paths-on-request` stopped four times by Go's default 10-minute timeout) and out-of-scope note (making the suite faster is separate work): preserved in the prose above.

## Tests
- The `go-test` check runs `GOFLAGS=-trimpath go test -timeout 40m ./...`: verify the `run` value under `- name: go-test` in `.kogen/project.yaml` (`acceptance.feature`) (scenario)
- Only the `go-test` command line changes in `.kogen/project.yaml`: compare all bytes of `.kogen/project.yaml` against the baseline with only line 16 replaced (`acceptance.feature`) (scenario)
- Existing repository tests stay unchanged and pass: configured `go-test` check (existing)

## Feasibility
- none
