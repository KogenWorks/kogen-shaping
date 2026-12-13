# Match scope areas literally and flag source files

Slug: score-literal-scope-and-source-filenames
Model: not applicable — the scorer is a pure function of the Intent files it reads and keeps no workflow state
Acceptance:
- .kogen/intents/score-literal-scope-and-source-filenames/acceptance.feature
- features/steps/score-literal-scope-and-source-filenames__steps.js

The standalone scorer `intentscore.Score` reports `out-of-scope-requirement` when a requirement merely contains the letters of an excluded area inside another word, and its `scope-path` check misses source filenames of languages it does not list. This Intent makes the scorer match an excluded area as a whole literal name in the requirement text, and makes `scope-path` recognize the missing source filenames. The change is limited to the standalone scorer (`intentscore/score.go`) and its tests; Shape, approval and every other rule of the scorer stay unchanged.

An Out of scope area is the normalized area name the scorer already derives (text before a colon, trimmed, lowercased, whitespace collapsed). A requirement mentions it only when that name occurs literally, ignoring case, with a non-word character or the text boundary on both sides. Unicode letters, digits and underscores are word characters. The name is matched literally, never as a pattern. Each area's matcher is built once, not once per requirement.

For the Scope and Out of scope sections, `scope-path` additionally flags items naming a file with the extension ex, exs, rs, sh, py or ts, in any letter case, next to the extensions it already flags. The separate backtick `missing-path` check keeps its current behavior and extension list.

## Decisions
- An excluded area is matched against the whitespace-normalized requirement text as a case-insensitive literal with a non-word character or text boundary on both sides, where Unicode letters, digits and underscores are word characters; the flagged and clean mentions of the request are pinned in the acceptance. (decision: D1, round 1) (constraint: the area is escaped, so characters such as + are literal) (constraint: the existing area qualifier, lowercasing, whitespace normalization, empty-area skip and requirement-then-area ordering stay) (evidence: intentscore/score.go) (source: request)
- Each excluded area's matcher is compiled once when the area is read, and reused for every requirement. (decision: D2, round 1) (constraint: no pattern is compiled per requirement) (evidence: intentscore/score.go) (assumption: no acceptance step can observe compile counts, so this is verified by review of the change rather than by a scenario) (source: request)
- `scope-path` for the Scope and Out of scope sections flags the extensions ex, exs, rs, sh, py and ts case-insensitively with a whole-extension boundary, so normal scope text and names whose extension merely begins with ex are not flagged. (decision: D3, round 1) (constraint: existing flagged paths stay flagged) (constraint: the miss name and detail text stay unchanged) (evidence: intentscore/score.go; intentscore/score_test.go) (source: request)
- The separate backtick `missing-path` check and its extension list are not changed. (decision: D4, round 1) (constraint: only the scope-path extension pattern gains extensions) (evidence: intentscore/score.go) (source: request)
- Tests exercise the public `Score` function with real temporary Intent files and matching acceptance, asserting exact miss rules, details and order; the acceptance drives it through the standalone `cmd/kogen-intent-score` command built from the checkout. (decision: D5, round 1) (constraint: exact miss names and their ordering are preserved) (evidence: intentscore/score_test.go; cmd/kogen-intent-score/main.go) (source: request)
- The acceptance uses its declared step file as the only helper, sets `{timeout: -1}` on every asynchronous step and hook, and gives no child process a deadline. The Build adds Go tests in `intentscore/score_test.go` for the same behavior and runs `go test ./intentscore ./cmd/kogen-intent-score`. (decision: D6, round 1) (constraint: scope is the standalone scorer and its tests only) (evidence: .kogen/project.yaml; intentscore/score_test.go) (source: request)
- The change adds no comments, fallbacks, options or settings. (decision: D7, round 1) (constraint: nothing beyond the outcomes above) (source: request)

## Source comparison
- Request item 1 (whole literal case-insensitive boundaries, Unicode word characters, C++ and multi-word names, qualifiers and ordering kept, no per-requirement recompiling): addressed by D1 and D2 and the first nine scenarios of `.kogen/intents/score-literal-scope-and-source-filenames/acceptance.feature`; the recompiling clause is review-checked, not scenario-checked.
- Request item 2 (scope-path for the listed source filenames and existing paths; normal scope, example.extended and docs.example clean; backtick missing-path check preserved): addressed by D3 and D4 and the last five scenarios.
- Request item 3 (public Score with real temporary Intent files and valid matching acceptance, exact miss names and ordering, standalone scope, declared helpers, no inherited deadlines, go test of both packages): addressed by D5 and D6, the ordering scenario and the configured `go-test` check.
- Request "Not wanted" (no comments, fallbacks, options): addressed by D7.
- Request decisions (modules before library; no AGENTS.md or GEMINI.md; no hard limits): no conflict; the Intent adds no library, guidance file or limit.

## Tests
- Excluded areas match whole literal names case-insensitively and leave letters inside longer words clean: new unit test of `Score` over temporary Intent files in `intentscore/score_test.go`, and the first nine scenarios of the acceptance (unit)
- Scope and Out of scope items naming the listed source filenames report scope-path and ordinary scope text does not: same unit test and the scope-path scenarios (unit)
- Exact miss names and order are preserved and the backtick missing-path check is unchanged: the ordering and backtick scenarios (scenario)
- The scorer packages keep passing: `go test ./intentscore ./cmd/kogen-intent-score` through the configured `go-test` check (existing)

## Feasibility
- none
