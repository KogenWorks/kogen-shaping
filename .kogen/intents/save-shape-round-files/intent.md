# Save shape round files

Slug: save-shape-round-files
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### save-shape-round-files

### Problem
When `kogen intent shape` runs multiple rounds, each round's submitted files are applied or checked in memory or in the working tree and overwritten by the next round. Only the final `shape.log` and the last round's state remain on disk. When a Shape hits the round limit or takes many rounds, there is no saved record of what earlier rounds submitted, so it is impossible to replay later checks against earlier rounds' files to see whether later findings were already present earlier.

### Need
Save each Shape round's submitted files under `shape-rounds/<round>/` in the shaping work directory before advancing to the next round, so every round's exact files can be inspected or re-checked after the run ends.

### Acceptance
1. When `kogen intent shape` runs an external round that submits files, those submitted files are written to `shape-rounds/<round>/` (1-indexed, matching the round number in `kogen: shaping (external round N, ...)`), preserving their relative paths.
2. When round 2 or later runs, round 1's saved files under `shape-rounds/1/` remain intact and are not overwritten by later rounds.
3. Saving round files does not break existing `kogen intent shape` behavior or static checks (the `shape-rounds/` directory is ignored by git/static checks or excluded from the published intent).
