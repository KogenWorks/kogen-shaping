# Kogen shaping wrong impl batch problems

Slug: kogen-shaping-wrong-impl-batch-problems
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-shaping-wrong-impl-batch-problems

### Problem

When `kogen shape` checks a candidate's `controls.json` and property coverage, it can refuse a round with `Wrong-implementation check: 1 problem(s)` and then refuse subsequent rounds one problem at a time (e.g. `force-push-without-rebase` in one round and `clean-copy-checks` in the next), costing an extra full shaping round (~1,100 s) per problem. Across the last 7 days of `shape.log` files, 1-problem wrong-implementation refusals cost 4 rounds (72.1 minutes).

### Need

Report all wrong-implementation and property-coverage problems found in a shaping candidate in a single round's feedback so the shaper can fix them together, without weakening any check.

### Acceptance

1. When a shaping candidate has multiple wrong-implementation or property-coverage problems, `kogen shape` lists all of them in that round's refusal feedback instead of refusing with one problem at a time.
2. No check is weakened: every wrong implementation and property requirement that previously caused a refusal still causes a refusal.
