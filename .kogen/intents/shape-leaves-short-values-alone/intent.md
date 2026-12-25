# Leave short values unmasked in Shape

Slug: shape-leaves-short-values-alone
Model: not applicable — a dependency pin and test expectations change no meaningful state
Acceptance:
- .kogen/intents/shape-leaves-short-values-alone/acceptance.feature
- features/steps/shape-leaves-short-values-alone__steps.js
- features/steps/shape-leaves-short-values-alone__driver/main.go

The pinned kogen-verification takes any nonempty value of a secret-named variable for a secret, so a shell with KEYTIMEOUT=1 makes Shape and Approve mask every digit 1. Move `go.mod` and `go.sum` to kogen-verification `v0.0.0-20261225032939-1d975a634e6b`, the commit `1d975a634e6b8ee5b556242138dec7258d42b95d` on its main that carries the trailer `Kogen-Intent: redaction-leaves-short-values-alone`, which adds a value to the known secrets only when it is at least 8 bytes long.

Then `TestApproveRunnerFailureAfterPassingScenariosNeverSuppliesReadiness` in `shape/approve_test.go` passes with KEYTIMEOUT=1 set.

Two expectations of this repository's tests change:

- `TestNewRedactorMasksEnvironmentSecrets` in `consumes/kogen-verification/redact_test.go` states the new rule: a secret-named variable with a value of at least 8 bytes is masked, including one with a lower-case name such as `db_password`; a value of 7 bytes and KEYTIMEOUT=1 leave the text as written; longest-first masking and unmasked other variables are still checked.
- `consumes/kogen-verification/helpers_test.go`: the newer version counts a go test run flag in a failure message as a required test only when the message shows Go test output. Add a package result line, as Go prints it for a passed package (`ok`, two spaces, a tab, the package, a tab, the time), to the fixture failure message that runs TestFoo, so `TestReadinessRedObservations` still finds the same unwritten test. Its expectation stays as it is.

Shape and Approve code stay unchanged. Earlier Intents stay as they are.

## Decisions
- Require github.com/KogenAI/kogen-verification at v0.0.0-20261225032939-1d975a634e6b with its normal Go checksums. (decision: D1, round 1) (constraint: no replace directive) (constraint: no other requirement in go.mod changes; go.sum changes only as go get and go mod tidy write it) (evidence: go.mod; go.sum) (assumption: the external session saw this commit at the tip of kogen-verification main with the named trailer, and go mod tidy changed only this requirement in go.mod) (source: request)
- Only the redaction expectation and the TestFoo fixture message change in the existing tests. (decision: D2, round 1) (evidence: consumes/kogen-verification/redact_test.go; consumes/kogen-verification/helpers_test.go; consumes/kogen-verification/readiness_test.go) (assumption: in a scratch copy with the new version the consumes, contract, shape and cmd tests showed no other failure caused by it) (source: request)

## Source comparison
- Pin move found by trailer, recorded version, normal checksums, no replace: addressed; prose, D1 and the first scenario.
- KEYTIMEOUT=1 lets the named Approve test pass: addressed; second scenario.
- KEYTIMEOUT=1 and API_KEY=hunter2 leave "exit 17 with all scenarios passed" and "saw hunter2" unchanged with no home directory: addressed; scenario outline.
- New consumer test rule and the package result line in the fixture: addressed; prose and Tests.
- Any other changed expectation: addressed; D2.
- Shape and Approve code unchanged, earlier Intents unchanged, unit tests green: addressed; prose and the configured go-test check.

## Tests
- A secret-named value of at least 8 bytes is masked and a shorter one is left as written: update TestNewRedactorMasksEnvironmentSecrets in consumes/kogen-verification/redact_test.go (unit)
- A run flag counts as a required test when the failure shows Go test output: add the package result line to the fixture of TestReadinessRedObservations in consumes/kogen-verification/helpers_test.go (integration)
- Approve reports the runner's exit status under KEYTIMEOUT=1: TestApproveRunnerFailureAfterPassingScenariosNeverSuppliesReadiness in shape/approve_test.go (existing)

## Proof size
The driver `features/steps/shape-leaves-short-values-alone__driver/main.go` exists because no existing step or fixture calls the resolved redactor with one environment entry and no home directory.

## Feasibility
- none
