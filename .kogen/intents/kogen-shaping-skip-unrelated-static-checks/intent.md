# Kogen shaping skip unrelated static checks

Slug: kogen-shaping-skip-unrelated-static-checks
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-shaping-skip-unrelated-static-checks

### Problem

During shaping, static checks run every configured repository check on a fresh copy of the repository even when the shaped files are only acceptance step definitions and their driver programs. In item `150e0bbc` on `kogen-shaping`, shaping took 1390.4 s total, of which 1274.0 s (91.6%) was spent in static checks: `go-test` ran the full Go unit-test suite twice (once with the shaped files and once on the base tree without them) and failed with pre-existing errors both times, establishing nothing about the draft, and `spec` ran the full spec suite. Across all `shape.log` runs since 23 Dec on the five hosts, static checks are the largest non-model part of shaping time (9575.3 s total and 87.7% median share in `kogen-shaping`; 3831.4 s and 55.5% median share in `kogen`; 2124.4 s and 48.0% median share in `kogen-build`).

### Need

When shaping only produces or modifies acceptance step files and their driver programs, Shape should not run repository-wide test or spec checks that cannot test or establish anything about those shaped files, while continuing to run checks that actually inspect or compile the shaped files (such as formatting, compilation, and static analysis).

### Acceptance

- Given a shaping run whose shaped files are only acceptance step files and their driver programs, when static checks are selected for the shaped files, checks that run repository-wide unit tests or spec suites that do not exercise those shaped files are skipped rather than executed.
- Given the same shaping run, checks that format, compile, or statically analyze the shaped files still run and report their actual results.
- No check is weakened and no unmeasured result is reported as passed.
