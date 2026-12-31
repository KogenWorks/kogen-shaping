# Give the make check test run 40 minutes

Slug: repair-main-a3286dc2
Model: not applicable — the change is one command line in the Makefile and has no state
Acceptance:
- .kogen/intents/repair-main-a3286dc2/acceptance.feature
- features/steps/repair-main-a3286dc2__steps.js

Commit `a3286dc2d4a52d581fb2f56aeb3e8a7d51b9d5ca` on `KogenWorks/kogen-shaping` `main` fails the declared check `GOFLAGS=-trimpath go test ./...`: the `shape` package is stopped by Go's default 10-minute test timeout.

```
0x2764d4635100)
	net/tcpsock.go:387 +0x2c
net/http.(*Server).Serve(0x2764d5410dc0, {0x10581aa18, 0x2764d4635100})
	net/http/server.go:3574 +0x2a8
net/http/httptest.(*Server).goServe.func1()
	net/http/httptest/server.go:586 +0x54
created by net/http/httptest.(*Server).goServe in goroutine 278855
	net/http/httptest/server.go:584 +0x8c
FAIL	github.com/KogenAI/kogen-shaping/shape	600.073s
FAIL

exit 1
```

In `Makefile`, the `check` target replaces `'GOFLAGS=-trimpath go test ./...'` with `'GOFLAGS=-trimpath go test -timeout 40m ./...'`, the command `.kogen/project.yaml` already uses for its `go-test` check. Everything else in the `Makefile` stays. No Go code and no test is changed, removed or skipped.

## Decisions
- The Makefile `check` target runs `GOFLAGS=-trimpath go test -timeout 40m ./...`, the same command as the configured `go-test` check, and keeps its format, build and vet commands (evidence: Makefile; .kogen/project.yaml) (source: request)
- The repair is the time guard and not a faster or split suite: the `shape` package passed on a four-core Linux host during shaping, so the recorded failure is the default timeout and not a failing test (assumption: the check of main that ran the command without a time guard takes it from the Makefile) (source: request)
- No test is removed, skipped, shortened or changed to make the check pass (source: request)

## Source comparison
- Addressed: commit `a3286dc2d4a52d581fb2f56aeb3e8a7d51b9d5ca`, repository `KogenWorks/kogen-shaping`, branch `main`, command `GOFLAGS=-trimpath go test ./...` and its failure output, all quoted above.
- Superseded: `GOFLAGS=-trimpath go test ./...` as the Makefile's test command, replaced by the same command with `-timeout 40m`.
- Addressed: every declared check passes on `main`; only the Go test command failed in the request.

## Tests
- `make check` runs the Go tests with `-trimpath` and a 40-minute timeout after the unchanged build and vet commands: `acceptance.feature` (scenario)
- The repository's Go tests keep passing: the `go test ./...` suite (existing)

## Feasibility
- none
