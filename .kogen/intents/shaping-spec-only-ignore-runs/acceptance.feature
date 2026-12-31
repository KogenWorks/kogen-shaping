Feature: Shaping uses the runs folder
  This feature moves the preflight allowance and the draft recovery advice to the runs folder.

  Scenario: Git ignores the runs folder
    Then shaping-spec-only-ignore-runs: the repository's ".gitignore" ignores ".kogen/runs/example/state.json"
    And shaping-spec-only-ignore-runs: the command "go test -run=^$ ./..." succeeds
    And shaping-spec-only-ignore-runs: the command "go test ./cmd/kogen-shape ./cmd/shapebench ./consumes/..." succeeds

  Scenario: Preflight allows an uncommitted file under the runs folder
    Given shaping-spec-only-ignore-runs: a checkout with an uncommitted file ".kogen/runs/other/draft.md"
    When shaping-spec-only-ignore-runs: preflight runs
    Then shaping-spec-only-ignore-runs: preflight reports no uncommitted path

  Scenario: Preflight blocks another folder under the intents folder
    Given shaping-spec-only-ignore-runs: a checkout with an uncommitted file ".kogen/intents/other/draft.md"
    When shaping-spec-only-ignore-runs: preflight runs
    Then shaping-spec-only-ignore-runs: preflight reports exactly the uncommitted path ".kogen/intents/other/draft.md"

  Scenario: Draft recovery advice names the runs folder
    Given shaping-spec-only-ignore-runs: a checkout with a draft that Shape refused
    When shaping-spec-only-ignore-runs: approval of the draft is refused
    Then shaping-spec-only-ignore-runs: the recovery advice is "Retry Shape on the retained draft, or delete .kogen/runs/fixture/ and shape again."
