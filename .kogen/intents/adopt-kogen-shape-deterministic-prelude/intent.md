# Add deterministic prelude to kogen-shaping

Slug: adopt-kogen-shape-deterministic-prelude
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Add deterministic prelude to kogen-shaping
### Problem
Shaping runs spend model turns gathering standard repository context that can be computed deterministically upfront.

### Need
`kogen-shaping` runs a deterministic prelude before invoking the shaper model so standard repository context is already prepared.

### Acceptance
1. Shaping runs a deterministic prelude step before the model turn.
2. Existing shaping outputs and contract checks remain valid when the prelude runs.
