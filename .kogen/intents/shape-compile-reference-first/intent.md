# Shape compile reference first

Slug: shape-compile-reference-first
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-compile-reference-first

### Problem

Since 15 Dec 2026, 5 Shapes across `kogen-runner@localhost` and the Mac Studio (6 rounds total) hit a round whose only fault was that the `correct` reference implementation in `controls.json` did not compile:
- `studio` (`20261229T122736.055897Z-f43630f0`, item `3ed38c46`): round 6 of 6 spent 323.6s before failing on a Go assignment mismatch in `correct`, ending the Shape.
- `studio` (`20261225T172135.817059Z-5793df15`): round 1 of 3 failed on a Go syntax error in `correct`.
- `halcyon-ios` (`20261225T124149.744885Z-162781f8`): round 2 of 4 spent 273.6s before failing on a Swift compile error in `correct`.
- `halcyon-ios` (`20261226T095255.577270Z-ff8d6b51`): rounds 1 and 2 of 3 (332.3s in round 2) failed on a Swift compile error in `correct`.
- `kogen-credo` (`20261223T212609.485486Z-e44215e5`): round 1 of 3 failed on an Elixir `mix compile` error in `correct`.

Currently, `controlsCheck` applies `correct` and runs the full acceptance command without compiling first, and a compile failure of `correct` consumes one of the Shape's rounds.

### Need

Compile or build the `correct` reference implementation first, before running acceptance scenarios or other checks, so a non-compiling `correct` implementation is caught within seconds and does not consume one of the Shape's rounds.

### Acceptance

1. **Compile-first check for `correct`**: When Shape checks a candidate that has a `correct` implementation in `controls.json`, it runs the project's build/compile step on `correct` first, before running acceptance scenarios.
2. **Fast failure**: If `correct` fails to compile, Shape stops checking that candidate immediately and reports the compile error, without running acceptance scenarios or wrong-implementation runs.
3. **Does not consume a round**: A candidate rejected solely because `correct` failed to compile does not use up one of the Shape's rounds.
4. **Passing compile proceeds normally**: When `correct` compiles cleanly, Shape proceeds to acceptance and wrong-implementation checks as before.
