Feature: Removed screen part match requires an executable requirement
  This feature runs scripted shapings in the shape package with one cited picture a.png,
  one removal, a tracked app file containing the removed identifier, and an earlier Intent
  find-things, checking protected_history refusals on step files and feature files.

  Background:
    Given removed-part-match-needs-a-requirement: a project with the cited picture "a.png" and an earlier Intent "find-things"

  Scenario: A whitespace identifier inside longer text in a step file is not refused
    Given removed-part-match-needs-a-requirement: the tracked app file contains "Search text"
    And removed-part-match-needs-a-requirement: the step file of "find-things" contains only
      """
      return fail("Search text field not found")
      """
    When removed-part-match-needs-a-requirement: the shaper submits the picture with removal identifier "Search text"
    Then removed-part-match-needs-a-requirement: the package is not refused in gate "protected_history"

  Scenario: A whitespace identifier alone in double quotation marks in a step file is refused
    Given removed-part-match-needs-a-requirement: the tracked app file contains "Search text"
    And removed-part-match-needs-a-requirement: the step file of "find-things" contains only
      """
      app.fields["Search text"].tap()
      """
    When removed-part-match-needs-a-requirement: the shaper submits the picture with removal identifier "Search text"
    Then removed-part-match-needs-a-requirement: the package is refused in gate "protected_history"
    And removed-part-match-needs-a-requirement: the protected_history refusal line names "features/steps/find-things__steps.js", "Search text" and line 1

  Scenario Outline: A whitespace identifier alone in other delimiters in a step file is refused: <delimiter>
    Given removed-part-match-needs-a-requirement: the tracked app file contains "Search text"
    And removed-part-match-needs-a-requirement: the step file of "find-things" contains only
      """
      <line>
      """
    When removed-part-match-needs-a-requirement: the shaper submits the picture with removal identifier "Search text"
    Then removed-part-match-needs-a-requirement: the package is refused in gate "protected_history"
    And removed-part-match-needs-a-requirement: the protected_history refusal line names "features/steps/find-things__steps.js", "Search text" and line 1

    Examples:
      | delimiter             | line                            |
      | single quotation mark | app.fields['Search text'].tap() |
      | backquote             | app.fields[`Search text`].tap() |
      | slash                 | app.fields[/Search text/].tap() |

  Scenario: A removed identifier only in the feature title is not refused
    Given removed-part-match-needs-a-requirement: the tracked app file contains "Found"
    And removed-part-match-needs-a-requirement: the acceptance feature of "find-things" is
      """
      Feature: Found things
        Scenario: Open search
          Then find-things: search opens
      """
    When removed-part-match-needs-a-requirement: the shaper submits the picture with removal identifier "Found"
    Then removed-part-match-needs-a-requirement: the package is not refused in gate "protected_history"

  Scenario Outline: A removed identifier only in non-runnable feature lines is not refused: <place>
    Given removed-part-match-needs-a-requirement: the tracked app file contains "Found"
    And removed-part-match-needs-a-requirement: the acceptance feature of "find-things" places "Found" only in "<place>"
    When removed-part-match-needs-a-requirement: the shaper submits the picture with removal identifier "Found"
    Then removed-part-match-needs-a-requirement: the package is not refused in gate "protected_history"

    Examples:
      | place           |
      | a scenario name |
      | a description   |
      | a comment       |

  Scenario Outline: A removed identifier in runnable feature lines is refused with the scenario name: <place>
    Given removed-part-match-needs-a-requirement: the tracked app file contains "Found"
    And removed-part-match-needs-a-requirement: the acceptance feature of "find-things" places "Found" in "<place>" of scenario "Open search"
    When removed-part-match-needs-a-requirement: the shaper submits the picture with removal identifier "Found"
    Then removed-part-match-needs-a-requirement: the package is refused in gate "protected_history"
    And removed-part-match-needs-a-requirement: the protected_history refusal line names ".kogen/intents/find-things/acceptance.feature", "Found" and scenario "Open search"

    Examples:
      | place                  |
      | a step                 |
      | a table row of a step  |
      | a text block of a step |
      | an Examples row        |

  Scenario: An identifier without white space inside longer text in a step file is refused
    Given removed-part-match-needs-a-requirement: the tracked app file contains "homeSearchBtn"
    And removed-part-match-needs-a-requirement: the step file of "find-things" contains only
      """
      return fail("homeSearchBtn field not found")
      """
    When removed-part-match-needs-a-requirement: the shaper submits the picture with removal identifier "homeSearchBtn"
    Then removed-part-match-needs-a-requirement: the package is refused in gate "protected_history"
    And removed-part-match-needs-a-requirement: the protected_history refusal line names "features/steps/find-things__steps.js", "homeSearchBtn" and line 1
