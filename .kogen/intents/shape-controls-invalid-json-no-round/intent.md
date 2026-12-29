# Shape controls invalid json no round

Slug: shape-controls-invalid-json-no-round
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-controls-invalid-json-no-round

### Problem

When a shaper submits `controls.json` with invalid JSON during Shape, `parseControls` in `shape/controls.go` returns `- controls.json: it is not valid JSON` without a line or column number, and `checkSubmission` in `shape/shape.go` records it as a `contractGate` refusal that spends a shaping round. In queue item `3ed38c46-8bac-4f73-a97b-e5039a1c0b27` (attempt 4 on `macbook-pro`), two of six rounds (205 seconds) were lost to `- controls.json: it is not valid JSON`.

### Need

When `controls.json` is not valid JSON, return the JSON parse error with its 1-based line and column to the shaper immediately in the same turn, and do not count that submission as a shaping round.

### Acceptance

1. When `controls.json` fails JSON parsing, the refusal message names `controls.json` and includes the 1-based line and column of the syntax error.
2. A submission refused because `controls.json` is not valid JSON does not consume a shaping round; the round counter does not advance and the shaper can fix `controls.json` and resubmit.
3. Valid `controls.json` and syntactically valid but structurally invalid `controls.json` keep their existing behaviour.
