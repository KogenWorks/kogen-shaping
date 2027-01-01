# Trim Shape prompt to cut token overhead

Slug: adopt-shape-prompt-token-diet-20270101
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Trim Shape prompt to cut token overhead

### Problem
The Shape prompt carries redundant guidance and verbose framing that inflates input context on every Shape run without improving package validity.

### Need
Use a leaner Shape prompt that preserves ready Shape package validity while cutting total Shape input context by at least 20%.

### Acceptance
1. Shape runs on Gemini models produce valid ready Shape packages at the same rate as the current prompt.
2. Total Shape input context (input plus cache read tokens) is reduced by at least 20% on matched Shape tasks.
