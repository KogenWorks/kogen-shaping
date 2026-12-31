# Shape Quint models into spec/quint/

Slug: shaping-quint-into-spec-quint-v2
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Shape Quint models into spec/quint/

Slug: shaping-quint-into-spec-quint-v2

### Problem

`kogen-shaping` currently directs the shaper and refiner to write Quint models as `.kogen/intents/<slug>/model.qnt` and `intentscore` typechecks `.kogen/intents/<slug>/model.qnt`, instead of authoring and updating canonical Quint models under `spec/quint/*.qnt` and feature specs under `spec/features/*.feature` in place.

### Need

Update `kogen-shaping` so that:
- `shape/prompts/shaper.md` and `shape/prompts/refine.md` instruct the shaper and refiner to author and update `spec/quint/*.qnt` and `spec/features/*.feature` in place.
- `shape/shape.go` accepts and validates `spec/quint/*.qnt` and `spec/features/*.feature` edits in place during shaping and refinement.
- `intentscore/score.go` typechecks `spec/quint/*.qnt` instead of `.kogen/intents/<slug>/model.qnt`.

### Acceptance

- Shaping a stateful change writes or updates `spec/quint/<name>.qnt` and `spec/features/<name>.feature` in place, and `shape/shape.go` accepts those paths.
- `intentscore/score.go` runs `quint typecheck` on `spec/quint/*.qnt` files rather than `.kogen/intents/<slug>/model.qnt`.
- `shape/prompts/shaper.md` and `shape/prompts/refine.md` reference `spec/quint/*.qnt` and `spec/features/*.feature` instead of `.kogen/intents/<slug>/model.qnt`.
- Existing `.kogen/intents/<slug>/acceptance.feature` commit behavior remains unchanged (owned by `kogen-coordinator`).
