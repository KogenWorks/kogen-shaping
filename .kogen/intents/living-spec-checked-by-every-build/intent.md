# Add living spec checked by every build

Slug: living-spec-checked-by-every-build
Model: not applicable — adds a standalone behavioral specification suite and check entry with no new application state
Acceptance:
- .kogen/intents/living-spec-checked-by-every-build/acceptance.feature
- features/steps/living-spec-checked-by-every-build__steps.js

Add a living behavioral specification under `spec/` and register a `spec` check in `.kogen/project.yaml` so every Build runs the specification offline and catches broken promises.

Fetch branch `lab/living-spec` of this repository (its single commit is recorded with tree `684c69509eef9399e045ff03f60d23070283c872`) and apply that commit's files under `spec/` to the working tree, uncommitted. Whether or not the branch is reachable, the delivered `spec/` folder must add no new Go module dependencies, make no changes outside `spec/` and `.kogen/project.yaml`, contain no comments, docstrings, or TODOs in Go code beyond the `//go:build spec` line, and include:

- `spec/README.md` with the layout, `sh spec/check.sh`, and what is not covered.
- Seven prose files in `spec/prose/` (command, shaping, evidence, approval, request check, revision, model), where every `@` ID names a scenario.
- 54 Gherkin scenarios in `spec/features/`, one feature file per prose file: `@CMD-1`..`@CMD-6`, `@SHP-1`..`@SHP-14`, `@EVD-1`..`@EVD-9`, `@APR-1`..`@APR-9`, `@PRE-1`..`@PRE-8`, `@REQ-1`..`@REQ-5`, `@REV-1`, `@REV-2` and `@MOD-1`.
- `spec/model/approval.qnt` with committed ITF traces in `spec/model/traces/` that `@MOD-1` replays against the real approval and preflight.
- A Go runner tagged `//go:build spec` and executable `spec/check.sh` (mode 0755) that resolves the real Go and Node binaries before isolating `HOME` and `TMPDIR` under its own temporary folder (reusing `GOCACHE` when set, falling back to a temporary cache when unset), builds `cmd/kogen-shape`, vets `./spec` when `GOCACHE` is set, and runs every scenario offline with `-count=1` and an in-process model provider, failing on a parse error, a scenario without `Then`, an unbound step, an unused binding, a promise without a scenario, or a broken assertion.

Wire the `spec` check through `.kogen/intents/living-spec-checked-by-every-build/protected-changes.json` (a JSON array of `path`, `before`, `after` padded base64 entries) so `.kogen/project.yaml` keeps every existing line byte for byte and inserts only `- name: spec` and `run: 'sh spec/check.sh'` directly after `run: 'GOFLAGS=-trimpath go test ./...'` of `go-test`.

Shaping, approval, and preflight behavior, existing unit and contract tests, existing files under `features/steps`, and every existing configured check remain unchanged.

## Decisions
- Deliver the living behavioral specification under spec/ from branch lab/living-spec at tree 684c69509eef9399e045ff03f60d23070283c872 without adding Go module dependencies or changing behavior outside spec/ and .kogen/project.yaml (decision: D1, round 1) (constraint: No new dependencies in go.mod) (constraint: No comments, docstrings, or TODOs in spec/ Go code beyond //go:build spec) (constraint: Do not change shaping, approval, preflight, existing tests, or existing files under features/steps) (evidence: go.mod; .kogen/project.yaml) (source: request)
- Register the spec check in .kogen/project.yaml via .kogen/intents/living-spec-checked-by-every-build/protected-changes.json directly after the go-test check line without modifying any other line (decision: D2, round 1) (constraint: Insert only - name: spec and run: 'sh spec/check.sh' after run: 'GOFLAGS=-trimpath go test ./...' of go-test) (constraint: Keep every existing line of .kogen/project.yaml byte for byte) (evidence: .kogen/project.yaml) (source: request)
- Defer controls.json because the 30 files under spec/ from lab/living-spec total 259,993 bytes, exceeding Shape's 8-file and 65,536-byte limit, with every scenario marked unproven needing .kogen/project.yaml (decision: D3, round 1) (evidence: .kogen/project.yaml) (source: request)

## Source comparison
- Living specification under `spec/` from `lab/living-spec` (`684c69509eef9399e045ff03f60d23070283c872`) including `spec/README.md`, seven `spec/prose/` files, 54 scenarios in `spec/features/` (`@CMD-1`..`@CMD-6`, `@SHP-1`..`@SHP-14`, `@EVD-1`..`@EVD-9`, `@APR-1`..`@APR-9`, `@PRE-1`..`@PRE-8`, `@REQ-1`..`@REQ-5`, `@REV-1`, `@REV-2`, `@MOD-1`), `spec/model/approval.qnt`, `spec/model/traces/`, `//go:build spec` runner, and executable `spec/check.sh`: addressed in Intent prose, Decisions D1, and `acceptance.feature`.
- Protected `.kogen/project.yaml` update adding `- name: spec` and `run: 'sh spec/check.sh'` after `go-test` via `.kogen/intents/living-spec-checked-by-every-build/protected-changes.json`: addressed in `protected-changes.json`, Decisions D2, and `acceptance.feature`.
- Deferred `controls.json` for the 30 files (259,993 bytes) from `lab/living-spec`: addressed in `controls.json` and Decisions D3.
- Unchanged shaping, approval, preflight behavior, existing tests, `features/steps`, and existing configured checks: preserved in Intent prose, Decisions D1–D2, and `## Tests`.

## Tests
- Executable offline living spec runner executes all 54 scenarios: acceptance scenario runs `spec/check.sh` offline (scenario)
- Living spec layout, prose files, 54 scenario IDs, and model traces are present: acceptance scenario verifies `spec/README.md`, `spec/prose/`, `spec/features/`, `spec/model/approval.qnt`, and `spec/model/traces/` (scenario)
- Project check configuration registers the `spec` check: acceptance scenario verifies `.kogen/project.yaml` registers `spec` running `sh spec/check.sh` (scenario)
- Existing shaping, approval, preflight, unit, and contract behavior remain unchanged: existing configured `format`, `compile`, `vet`, and `go-test` checks pass unchanged (existing)

## Feasibility
- none
