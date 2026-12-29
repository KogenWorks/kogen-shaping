# Shape shares host check ledger

Slug: shape-shares-host-check-ledger
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-shares-host-check-ledger

### Problem

In `shape/static.go`, Shape runs every configured project check on the shaped Git tree and writes only a local Shape record, never reading or writing the host check ledger. Moments later, Build runs every configured check again on the exact same tree during its baseline. In addition, `shape/static.go` runs static checks without `tools.Env()` and overlaps only explicit `ParallelGroup` checks, leaving adjacent independent Go checks (`gofmt`, `go build`, `go vet`) sequential.

### Need

Update `go.mod` and `go.sum` to use the landed `kogen-verification` revision providing `verify.HostCheckLedger*`, `verify.Tools.Env`, and `verify.IndependentGo`, and update `shape/static.go`:

- Normalize static-check execution and ledger keys in `shape/static.go` so that whenever `FORCE_COLOR` is absent from the session environment, static checks execute and hash with `tools.Env()` plus `NO_COLOR=1` (matching `kogen` CLI's noninteractive Build environment without mutating the shared session); when `FORCE_COLOR` is set, execute and hash with the caller's exact session environment plus `tools.Env()`.
- Pass the real checkout path (`ledgerRoot`) from `refine.acceptanceChecks()` (`shape/refine.go` via `shape/shape.go`) to `staticGateRunner` so `shape --revise` shares the checkout's host ledger bucket instead of creating an orphan scratch bucket.
- Before copying the tree or running setup, check `verify.HostCheckLedgerFind` for each non-reused check when `HOME` is an absolute path, `KOGEN_BASELINE_REUSE != "off"`, and the tree is known. Compute `verify.NewReuseSnapshot` lazily only when a candidate ledger file exists on disk. On hit, mark the check passed and reused (`WallMS = 0`, `BaseWallMS = 0`), populate `g.passes`, and report progress `kogen: static check <name> reused from host ledger`.
- Overlap adjacent ungrouped checks recognized by `verify.IndependentGo(cmd, g.s)` in one concurrent cohort alongside existing explicit `ParallelGroup` blocks, never merging explicit groups with ungrouped checks and never grouping `go test` or arbitrary commands.
- After running checks, write newly passed non-reused checks (`Status == staticPassed`) to `verify.HostCheckLedgerWrite` only when no base attribution run invoked `without(...)` (which restores shaped files), post-run `CheckEnvironment` still equals pre-run `hostEnvs`, and `g.verifyKeptCopy(dir, entries) == nil`, snapshotting `dir` (where the checks actually ran). Never cache failing, preexisting, attributable, unavailable, timed-out, or mutating checks.
- Add `shape/static_host_reuse_test.go` proving Shape host-ledger reuse across sessions with `KOGEN_SHAPE_REQUEST_INTENT=1` vs `NO_COLOR=1`, `KOGEN_BASELINE_REUSE=off` bypass, cache misses and fault detection on env changes, source edits, failed checks, mutating checks (including before a later check triggers `without(...)`), and real `staticGateRunner.run()` cohort overlap of `gofmt`/`go build`/`go vet` with sequential `go test` and planted format fault detection.

```kogen-commit
lab/shape-shares-host-check-ledger 54f4d12e348510993e77daa2a572fe5b05d1ab2a
```

### Acceptance

1. A passing static check run in Shape with `KOGEN_SHAPE_REQUEST_INTENT=1` writes to `$HOME/.cache/kogen/check-ledger/...` and is reused by a subsequent session without `KOGEN_SHAPE_REQUEST_INTENT` (with `CopyMS == 0` and zero command re-executions).
2. Changing a non-session env var, editing a tracked file, having a failing check, or running a check that mutates a candidate file never returns a stale pass and catches planted faults.
3. Adjacent `gofmt`, `go build ./...`, and `go vet ./...` checks overlap in Shape while `go test ./...` runs alone.
4. `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test ./...`, and `sh spec/check.sh` pass.
