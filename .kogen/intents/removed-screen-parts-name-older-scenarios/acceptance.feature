Feature: Removed screen parts name conflicting older scenarios
  This feature runs scripted shapings in the shape package with one cited picture a.png,
  a tracked app file home.txt containing homeSearchBtn, and an earlier Intent find-things,
  checking protected_history, design_references and designReferenceProblems.

  Background:
    Given removed-screen-parts-name-older-scenarios: a project with the cited picture "a.png" and tracked app file "home.txt" containing "homeSearchBtn"
    And removed-screen-parts-name-older-scenarios: an earlier Intent "find-things" with scenario "Open search" referencing "homeSearchBtn" in its acceptance feature

  Scenario: An undeclared older feature file matching a removed identifier is refused
    When removed-screen-parts-name-older-scenarios: the shaper submits the picture with removal identifier "homeSearchBtn"
    Then removed-screen-parts-name-older-scenarios: the package is refused in gate "protected_history"
    And removed-screen-parts-name-older-scenarios: the protected_history refusal line names "homeSearchBtn", ".kogen/intents/find-things/acceptance.feature", line 3 and scenario "Open search"
    And removed-screen-parts-name-older-scenarios: the protected_history refusal explains how to replace, retire or list as an accepted difference

  Scenario: Replacing the older feature file passes even when the new content keeps the identifier
    When removed-screen-parts-name-older-scenarios: the shaper submits the picture with removal identifier "homeSearchBtn" and a replacement of ".kogen/intents/find-things/acceptance.feature" that still contains "homeSearchBtn"
    Then removed-screen-parts-name-older-scenarios: the package passes and the Intent is published

  Scenario: An undeclared older step file matching a removed identifier is refused
    Given removed-screen-parts-name-older-scenarios: the earlier Intent "find-things" only mentions "homeSearchBtn" in its step file "features/steps/find-things__steps.js"
    When removed-screen-parts-name-older-scenarios: the shaper submits the picture with removal identifier "homeSearchBtn"
    Then removed-screen-parts-name-older-scenarios: the package is refused in gate "protected_history"
    And removed-screen-parts-name-older-scenarios: the protected_history refusal line names "homeSearchBtn" and "features/steps/find-things__steps.js"

  Scenario: A longer identifier in an older feature file gives no refusal
    Given removed-screen-parts-name-older-scenarios: the earlier Intent "find-things" only mentions "homeSearchBtnLarge" in its acceptance feature
    When removed-screen-parts-name-older-scenarios: the shaper submits the picture with removal identifier "homeSearchBtn"
    Then removed-screen-parts-name-older-scenarios: the package passes and the Intent is published

  Scenario: An older controls.json containing the identifier gives no refusal
    Given removed-screen-parts-name-older-scenarios: the earlier Intent "find-things" only mentions "homeSearchBtn" in its controls.json
    When removed-screen-parts-name-older-scenarios: the shaper submits the picture with removal identifier "homeSearchBtn"
    Then removed-screen-parts-name-older-scenarios: the package passes and the Intent is published

  Scenario Outline: A removal without valid identifiers is refused: <fault>
    When removed-screen-parts-name-older-scenarios: the shaper submits the picture with these removes
      """
      <removes>
      """
    Then removed-screen-parts-name-older-scenarios: the design-reference refusal has a line that starts with "- a.png: removes"

    Examples:
      | fault              | removes |
      | no identifiers     | [{"part": "Search button", "words": "The Search button goes away."}] |
      | an empty array     | [{"part": "Search button", "words": "The Search button goes away.", "identifiers": []}] |
      | a blank identifier | [{"part": "Search button", "words": "The Search button goes away.", "identifiers": ["  "]}] |

  Scenario: An identifier found in no tracked file outside .kogen/intents/ is refused
    When removed-screen-parts-name-older-scenarios: the shaper submits the picture with removal identifier "noSuchThing"
    Then removed-screen-parts-name-older-scenarios: the refusal has a line that names "noSuchThing"

  Scenario: The rule line tells the shaper about removes identifiers and earlier scenarios
    When removed-screen-parts-name-older-scenarios: designReferenceProblems judges a package without a block
    Then removed-screen-parts-name-older-scenarios: the first line ends with this text
      """
      . Each object in removes also has identifiers: the names of the removed part in the code, or its exact visible text. An earlier scenario that requires a removed part must be changed or retired by this package
      """
