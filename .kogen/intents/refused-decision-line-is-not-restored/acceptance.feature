Feature: A decision line refused by the protected-file check is not restored
  This feature runs scripted Shape sessions in a small temporary project. The package is otherwise
  valid and its checks pass. In a table, "records" is a sourced decision of the submission, "writes"
  is a Decisions line of the shaper's own draft, and a submission sends the whole package unless it
  "sends only" one file or "asks" a question.

  Background:
    Given refused-decision-line-is-not-restored: an earlier Intent owns "features/steps/old.js"

  Scenario: A corrected decision replaces the refused one and other decisions stay
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does    | what |
      | 1          | records | {"decision":"Add two prompts.","constraints":["Preserve features/steps/old.js"],"uncertainty":"no test covers the prompts"} |
      | 1          | records | {"decision":"Keep add as it is.","uncertainty":"no test covers add"} |
      | 1          | writes  | - Add two prompts. (constraint: Preserve features/steps/old.js) (source: request) |
      | 2          | records | {"decision":"Add two prompts.","constraints":["Preserve the old Intent"],"uncertainty":"no test covers the prompts"} |
      | 2          | writes  | - Add two prompts. (constraint: Preserve the old Intent) (source: request) |
    Then refused-decision-line-is-not-restored: submission 1 is refused with "features/steps/old.js belongs to an earlier Intent and is named without a declaration"
    And refused-decision-line-is-not-restored: Shape publishes the Intent
    And refused-decision-line-is-not-restored: the published Intent does not contain "features/steps/old.js"
    And refused-decision-line-is-not-restored: the published Decisions hold one recorded line of "Add two prompts." with "(constraint: Preserve the old Intent)"
    And refused-decision-line-is-not-restored: the published Decisions hold one recorded line of "Keep add as it is." with "(assumption: no test covers add)"

  Scenario: A decision that names the path in its text can be left out
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does    | what |
      | 1          | records | {"decision":"Leave features/steps/old.js alone.","uncertainty":"no test covers it"} |
      | 2          | writes  | - Zero is even. (source: request) |
    Then refused-decision-line-is-not-restored: submission 1 is refused with "features/steps/old.js belongs to an earlier Intent and is named without a declaration"
    And refused-decision-line-is-not-restored: Shape publishes the Intent
    And refused-decision-line-is-not-restored: the published Intent does not contain "features/steps/old.js"

  Scenario: A decision that only cites the path as evidence keeps standing
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does    | what |
      | 1          | records | {"decision":"Add two prompts.","constraints":["Preserve features/steps/old.js"],"uncertainty":"no test covers the prompts"} |
      | 1          | records | {"decision":"Use one step per rule.","evidence":["features/steps/old.js"]} |
      | 2          | writes  | - Add two prompts. (source: request) |
    Then refused-decision-line-is-not-restored: submission 1 is refused with "features/steps/old.js belongs to an earlier Intent and is named without a declaration"
    And refused-decision-line-is-not-restored: Shape publishes the Intent
    And refused-decision-line-is-not-restored: the published Intent does not contain "Preserve features/steps/old.js"
    And refused-decision-line-is-not-restored: the published Decisions hold one recorded line of "Use one step per rule." with "(evidence: features/steps/old.js)"

  Scenario: A corrected line that still carries the refused identity is accepted
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does    | what |
      | 1          | records | {"decision":"Add two prompts.","constraints":["Preserve features/steps/old.js"],"uncertainty":"no test covers the prompts"} |
      | 2          | writes  | - Add two prompts. (decision: D1, round 1) (constraint: Preserve the old Intent) (source: request) |
    Then refused-decision-line-is-not-restored: Shape publishes the Intent
    And refused-decision-line-is-not-restored: the published Intent does not contain "features/steps/old.js"

  Scenario: A correction that does not send the draft again is enough when only Kogen's line named the path
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does       | what |
      | 1          | records    | {"decision":"Add two prompts.","constraints":["Preserve features/steps/old.js"],"uncertainty":"no test covers the prompts"} |
      | 2          | records    | {"decision":"Add two prompts.","constraints":["Preserve the old Intent"],"uncertainty":"no test covers the prompts"} |
      | 2          | sends only | the feature file |
    Then refused-decision-line-is-not-restored: Shape publishes the Intent
    And refused-decision-line-is-not-restored: the published Intent does not contain "features/steps/old.js"
    And refused-decision-line-is-not-restored: the published Decisions hold one recorded line of "Add two prompts." with "(constraint: Preserve the old Intent)"

  Scenario: The refused decision stays withdrawn after a question and its answer
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does    | what |
      | 1          | records | {"decision":"Add two prompts.","constraints":["Preserve features/steps/old.js"],"uncertainty":"no test covers the prompts"} |
      | 2          | asks    | Which wording should the prompts use? |
      | 3          | writes  | - Add two prompts. (source: request) |
    Then refused-decision-line-is-not-restored: Shape publishes the Intent
    And refused-decision-line-is-not-restored: the published Intent does not contain "features/steps/old.js"

  Scenario: A correction that states its revision is still recorded as a revision
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does    | what |
      | 1          | records | {"decision":"Add two prompts.","constraints":["Preserve features/steps/old.js"],"uncertainty":"no test covers the prompts"} |
      | 2          | records | {"decision":"Add two prompts.","constraints":["Preserve the old Intent"],"evidence":["calc.js"],"revises":"D1","why":"the path needs no mention"} |
    Then refused-decision-line-is-not-restored: Shape publishes the Intent
    And refused-decision-line-is-not-restored: the published Decisions hold one recorded line of "Add two prompts." with "(revises: D1 because the path needs no mention)"

  Scenario: A draft in which the shaper still names the path is refused each time
    When refused-decision-line-is-not-restored: the shaper makes these submissions
      | submission | does    | what |
      | 1          | records | {"decision":"Add two prompts.","constraints":["Preserve features/steps/old.js"],"uncertainty":"no test covers the prompts"} |
      | 2          | writes  | - Add two prompts. (constraint: Preserve features/steps/old.js) (source: request) |
      | 3          | writes  | - Add two prompts. (decision: D1, round 1) (constraint: Preserve features/steps/old.js) (source: request) |
    Then refused-decision-line-is-not-restored: submission 2 is refused with "features/steps/old.js belongs to an earlier Intent and is named without a declaration"
    And refused-decision-line-is-not-restored: Shape ends with "shape/invalid_output" and publishes nothing
