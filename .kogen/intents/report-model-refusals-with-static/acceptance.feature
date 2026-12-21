Feature: Report model refusals alongside static check failures
  This feature exercises postSubmitChecks with a local configured static check and the local scripted provider.

  Scenario: Static failure with literal refusal reports both and counts once
    Given report-model-refusals-with-static: the local scripted fixture is available
    When report-model-refusals-with-static: one "literal" submission runs through postSubmitChecks
    Then report-model-refusals-with-static: the submission refusal matches
      """
      {
        "decision_calls": 1,
        "events": [
          "static_checks"
        ],
        "example_calls": 0,
        "feedback": "Static checks: the shaped files fail 1 configured static check(s); nothing was published. Each check ran unchanged on the final submitted bytes in a fresh copy of the candidate; repair the named files so that every check passes. Resubmitting this package unchanged is refused again.\n- check steps: exit 1; files: .kogen/intents/is-even/acceptance.feature, .kogen/intents/is-even/intent.md, features/steps/is-even__steps.js; command: ! grep -q BAD features/steps/is-even__steps.js\n  | (no output)\n\nLiteral check: 1 required literal values are not carried exactly by the package; copy each value byte for byte into the Intent or its acceptance where the Intent uses it (descriptive text may stay paraphrased), or restore the substituted value:\nliteral: 4242 | source: request | source_quote: \"4242\" | status: missing | why: the request writes this as code",
        "gates": [
          "static_checks",
          "literal_check"
        ],
        "literal_calls": 1,
        "mode": "literal",
        "notes": 0,
        "pending_marks": 0,
        "refused_statements": 0,
        "totals": [
          1,
          1
        ]
      }
      """

  Scenario: Static failure with decision refusal reports both and keeps model effects unpublished
    Given report-model-refusals-with-static: the local scripted fixture is available
    When report-model-refusals-with-static: one "decision" submission runs through postSubmitChecks
    Then report-model-refusals-with-static: the submission refusal matches
      """
      {
        "decision_calls": 1,
        "events": [
          "static_checks"
        ],
        "example_calls": 0,
        "feedback": "Static checks: the shaped files fail 1 configured static check(s); nothing was published. Each check ran unchanged on the final submitted bytes in a fresh copy of the candidate; repair the named files so that every check passes. Resubmitting this package unchanged is refused again.\n- check steps: exit 1; files: .kogen/intents/is-even/acceptance.feature, .kogen/intents/is-even/intent.md, features/steps/is-even__steps.js; command: ! grep -q BAD features/steps/is-even__steps.js\n  | (no output)\n\nDecision check: 1 stated decisions are not supported by the request; resolve each explicit conflict using the requirement below:\nstatement: - Non-integers raise TypeError. (source: request) | request_quotes: \"Non-integers raise TypeError.\" | verdict: contradicts | intent_value: TypeError | request_value: raise TypeError | difference: they differ | why: because\nfix for intent.md line 12: Replace \"TypeError\" with the request's requirement \"raise TypeError\". Align the acceptance expectations with that requirement.",
        "gates": [
          "static_checks",
          "decision_check"
        ],
        "literal_calls": 1,
        "mode": "decision",
        "notes": 0,
        "pending_marks": 0,
        "refused_statements": 0,
        "totals": [
          1,
          1
        ]
      }
      """

  Scenario: Static failure with decision, literal and example refusals keeps fixed gate order
    Given report-model-refusals-with-static: the local scripted fixture is available
    When report-model-refusals-with-static: one "all" submission runs through postSubmitChecks
    Then report-model-refusals-with-static: the submission refusal matches
      """
      {
        "decision_calls": 1,
        "events": [
          "static_checks"
        ],
        "example_calls": 1,
        "feedback": "Static checks: the shaped files fail 1 configured static check(s); nothing was published. Each check ran unchanged on the final submitted bytes in a fresh copy of the candidate; repair the named files so that every check passes. Resubmitting this package unchanged is refused again.\n- check steps: exit 1; files: .kogen/intents/is-even/acceptance.feature, .kogen/intents/is-even/intent.md, features/steps/is-even__steps.js; command: ! grep -q BAD features/steps/is-even__steps.js\n  | (no output)\n\nDecision check: 1 stated decisions are not supported by the request; resolve each explicit conflict using the requirement below:\nstatement: - Non-integers raise TypeError. (source: request) | request_quotes: \"Non-integers raise TypeError.\" | verdict: contradicts | intent_value: TypeError | request_value: raise TypeError | difference: they differ | why: because\nfix for intent.md line 12: Replace \"TypeError\" with the request's requirement \"raise TypeError\". Align the acceptance expectations with that requirement.\n\nLiteral check: 1 required literal values are not carried exactly by the package; copy each value byte for byte into the Intent or its acceptance where the Intent uses it (descriptive text may stay paraphrased), or restore the substituted value:\nliteral: 4242 | source: request | source_quote: \"4242\" | status: missing | why: the request writes this as code\n\nExamples contradict the rules:\nEven numbers: expected true, rules give false | why: 3 is odd",
        "gates": [
          "static_checks",
          "decision_check",
          "literal_check",
          "example_check"
        ],
        "literal_calls": 1,
        "mode": "all",
        "notes": 0,
        "pending_marks": 0,
        "refused_statements": 0,
        "totals": [
          1,
          1,
          1,
          1
        ]
      }
      """

  Scenario: Static failure with no model refusal gives static-only feedback
    Given report-model-refusals-with-static: the local scripted fixture is available
    When report-model-refusals-with-static: one "static-only" submission runs through postSubmitChecks
    Then report-model-refusals-with-static: the submission refusal matches
      """
      {
        "decision_calls": 1,
        "events": [
          "static_checks"
        ],
        "example_calls": 0,
        "feedback": "Static checks: the shaped files fail 1 configured static check(s); nothing was published. Each check ran unchanged on the final submitted bytes in a fresh copy of the candidate; repair the named files so that every check passes. Resubmitting this package unchanged is refused again.\n- check steps: exit 1; files: .kogen/intents/is-even/acceptance.feature, .kogen/intents/is-even/intent.md, features/steps/is-even__steps.js; command: ! grep -q BAD features/steps/is-even__steps.js\n  | (no output)",
        "gates": [
          "static_checks"
        ],
        "literal_calls": 1,
        "mode": "static-only",
        "notes": 0,
        "pending_marks": 0,
        "refused_statements": 0,
        "totals": [
          1
        ]
      }
      """

  Scenario: Step self-check refusal runs no model checks
    Given report-model-refusals-with-static: the local scripted fixture is available
    When report-model-refusals-with-static: one "selfcheck" submission runs through postSubmitChecks
    Then report-model-refusals-with-static: the submission refusal matches
      """
      {
        "decision_calls": 0,
        "events": [
          "static_checks"
        ],
        "example_calls": 0,
        "gates": [
          "step_selfcheck"
        ],
        "literal_calls": 0,
        "mode": "selfcheck",
        "notes": 0,
        "pending_marks": 0,
        "refused_statements": 0,
        "totals": [
          1
        ]
      }
      """
