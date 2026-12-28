# Shape a proven commit with no model

Slug: shape-a-proven-commit-with-no-model
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-a-proven-commit-with-no-model

### Problem

Build will apply a commit that a request names in a `kogen-commit` block. On main (ce4c346b) Shape can still send such a request to a model, which may drop the block, and then a builder runs.

### Need

Fetch branch `lab/proven-commit-request-needs-no-model` (one commit on ce4c346b8fe0b43a7c07cac1358774c66ca80459, root tree `270d46b870004e951254ced68085d5cfbde723bc`) and apply its changes to the working tree, uncommitted, with `git diff --binary ce4c346b8fe0b43a7c07cac1358774c66ca80459 FETCH_HEAD | git apply`; write nothing else. A request with that fenced block is written as the Intent with no model call, whatever its sections and even when it names a protected file. A block quoted inside another code fence does not count, and a live or unreadable question checkpoint is still kept.

It changes these 5 files:

- `shape/request_intent.go`
- `shape/request_intent_test.go`
- `spec/features/02-shaping.feature`
- `spec/prose/02-shaping.md`
- `spec/steps_test.go`

Unchanged: every other request is shaped as before. Earlier Intents are history; the unit tests stay green.

### Acceptance

Each fails on main and passes after, run from the repository root. `make check` stays green.

- The behaviour is specified: `grep -qF '@SHP-16' spec/prose/02-shaping.md`
- Shape recognises the block: `grep -qF 'func namesProvenCommit(' shape/request_intent.go`
