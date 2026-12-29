# Kogen shaping no round cap

Slug: kogen-shaping-no-round-cap
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-shaping-no-round-cap

### Problem

External (`claude-code`) Shape and Refine sessions stop after 6 rounds (`candidate/executor_round_limit: the executor used its 6 rounds without a verified, reviewed candidate; the candidate is left in place`) even when every round fixes reported issues and the findings change. When a new Shape attempt starts for the same request, it starts from nothing instead of continuing from the candidate left in place.

### Need

1. Remove the 6-round hard cap on external Shape and Refine sessions. Allow rounds to continue as long as the findings change from round to round.
2. Stop the session with `candidate/executor_round_limit` (leaving the candidate in place) when the same finding returns unchanged for a third time.
3. When a new Shape attempt starts for the same request and a candidate from a previous attempt was left in place, continue from that candidate instead of starting from nothing.

### Acceptance

- An external Shape or Refine session whose findings change from round to round continues past 6 rounds and completes when the candidate passes all gates.
- An external Shape or Refine session where the same finding returns unchanged a third time stops with `candidate/executor_round_limit` and leaves the candidate in place.
- Starting a new Shape attempt for the same request with a candidate left in place continues from that candidate.
