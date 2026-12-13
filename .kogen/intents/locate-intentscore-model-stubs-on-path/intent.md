# Locate intentscore model stubs on PATH

Slug: locate-intentscore-model-stubs-on-path
Model: not applicable — a test fixture lookup of two executables keeps no workflow state
Acceptance:
- .kogen/intents/locate-intentscore-model-stubs-on-path/acceptance.feature
- features/steps/locate-intentscore-model-stubs-on-path__steps.js

TestCoverageAndModel in `intentscore/more_test.go` uses the fixed paths `/bin/true` and `/bin/false` as the success and failure model checker stubs. These do not exist on macOS, so the test fails with `fork/exec /bin/true: no such file or directory` there. The test must instead locate the actual `true` and `false` executables on PATH and use them for the success and failure stubs. If either executable is absent, the test fails in setup with a message naming the missing command; a missing command is not a failed model check.

The four subtests (coverage, out of scope, model failure, model success), their exact rule assertions and the real child execution of the stubs stay as they are. The test has no `/bin` path and no operating system branch, edits no installed tool, and the production code and the other repository checks stay unchanged. This is solely Go fixture portability; no typechecker changes.

The acceptance is portable and offline: it runs `go test` for this one test with a PATH made of a scratch directory of stub scripts, so it observes which executables the test really runs without relying on a `/bin` directory. Every asynchronous acceptance step and hook disables inherited deadlines, and no child process gets a deadline.

## Decisions
- The success and failure stubs are found with `exec.LookPath("true")` and `exec.LookPath("false")` at the start of TestCoverageAndModel, before the subtests run, and a lookup error fails the test with `t.Fatalf` naming the missing command. (decision: D1, round 1) (constraint: a missing command is a setup failure, never a failed model check) (evidence: intentscore/more_test.go) (source: request)
- All four subtests, their rule assertions and the real child execution of the stubs stay unchanged; only the `node` values of the two model rows change from the fixed paths to the located executables. (decision: D2, round 1) (constraint: no `/bin` binaries and no OS-specific branches) (evidence: intentscore/more_test.go) (source: request)
- No production file, tool installation or other repository check is changed; the change is confined to `intentscore/more_test.go`. (decision: D3, round 1) (constraint: no production changes) (evidence: intentscore/more_test.go; .kogen/project.yaml) (source: request)
- The acceptance runs `go test -count=1 -v -run '^TestCoverageAndModel$' ./intentscore` with `GOTOOLCHAIN=local` and `GOPROXY=off` and a PATH holding only a scratch directory of `true` and `false` stub scripts (written with `#!/bin/sh`, which exists on macOS and Linux), and finds `go` itself by searching the acceptance process PATH. The stubs record each run in a scratch marks directory, so the acceptance observes which executables the test ran and their effect on the subtests. (decision: D4, round 1) (constraint: portable and offline; no `/bin` binaries) (evidence: intentscore/more_test.go; .kogen/project.yaml) (assumption: observed in an external scratch run only that the test builds and runs with a PATH holding only the stubs and the already-cached modules; Kogen's own readiness has not run it.) (source: request)
- Every asynchronous step and hook of the acceptance sets `{timeout: -1}` and the spawned `go test` child has no deadline. (decision: D5, round 1) (constraint: disable inherited deadlines on asynchronous steps and hooks, including setup and cleanup; omit child deadlines) (evidence: features/steps/control-loads-step-module-paths__steps.js) (source: request)
- The change adds no comments, fallbacks, options or settings. (decision: D6, round 1) (constraint: nothing beyond the outcomes above) (source: request)

## Source comparison
- Request item 1 (locate true and false on PATH; explicitly fail setup if either is absent): addressed by the first, third and fourth scenarios of `.kogen/intents/locate-intentscore-model-stubs-on-path/acceptance.feature`.
- Request item 2 (four subtests, exact assertions, real child execution, pass on macOS and Linux, no `/bin` binaries or OS branches, no tool edits, no production or other check changes): addressed by the first, second and fifth scenarios and D3; the pass on both systems follows from the PATH-only run.
- Request item 3 (portable, offline acceptance; declared helpers; no inherited deadlines on asynchronous steps and hooks; no child deadlines): addressed by D4 and D5; the only helper is the declared step file.
- Request "Not wanted" (no comments, fallbacks, options): addressed by D6.
- Request decisions (modules before library; no AGENTS.md or GEMINI.md; no hard limits): no conflict; the Intent adds no library, guidance file or limit.

## Tests
- The success and failure stubs are the located true and false executables and are really run: first scenario, a PATH-only run lists four passing subtests and both stubs ran (scenario)
- The success stub's real exit decides the model success rule assertion: second scenario (scenario)
- A missing true or false executable fails the setup naming it, not a model subtest: third and fourth scenarios (scenario)
- The test source has no `/bin` path and no OS branch: fifth scenario (scenario)
- The other subtests and production behavior of intentscore keep their coverage: `go test ./...` of the configured `go-test` check (existing)

## Feasibility
- none
