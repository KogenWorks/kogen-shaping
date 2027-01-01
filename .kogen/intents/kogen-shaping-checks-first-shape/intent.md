# Checks-first Shape in kogen-shaping

Slug: kogen-shaping-checks-first-shape
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Checks-first Shape in kogen-shaping

### Problem
Shaping currently writes narrative intent files before establishing executable checks, which allows ambiguous or uncheckable acceptance criteria to reach Build.

### Need
Implement the checks-first Shape workflow (Lab #9) in `KogenWorks/kogen-shaping` so acceptance checks and contract requirements are derived and validated before generating the full intent prose.

### Acceptance
1. Shape produces and validates acceptance checks before finalizing prose.
2. Missing or uncheckable acceptance criteria fail early during Shape.
3. Existing shaping tests pass (`go test ./...`).
