Feature: Shape writes only the Intent for a pictured screen

  This feature observes Shape and Approve on a made-up screen project: an
  executable scripts/screen, one cited picture, two shared step definitions, and
  stand-in acceptance and check commands that log their calls. The model is a
  scripted executor with no network or sign-in.

  Scenario: A picture package of two files is accepted and nothing runs
    Given screen-shape-writes-the-intent-only: the shape package is compiled with its scripted executor
    When screen-shape-writes-the-intent-only: a picture package of intent.md and acceptance.feature is submitted and then revised
    Then screen-shape-writes-the-intent-only: both are accepted and published with no controls.json
    And screen-shape-writes-the-intent-only: neither runs the feature or a configured check, or asks for a contract review
    And screen-shape-writes-the-intent-only: a package with its own step file, or without an executable scripts/screen or a cited picture, is still checked as today

  Scenario: A picture package is approved by card and hash without a run
    Given screen-shape-writes-the-intent-only: the shape package is compiled with its scripted executor
    When screen-shape-writes-the-intent-only: a shaped picture package is approved by card and by hash, then again after the base moved
    Then screen-shape-writes-the-intent-only: the card holds the line "No scenario ran before Build."
    And screen-shape-writes-the-intent-only: the approval is written and its recorded readiness holds no scenario result
    And screen-shape-writes-the-intent-only: on the moved base the card is still offered with the line "No scenario ran before Build."
    And screen-shape-writes-the-intent-only: once the shared sentence 'the task list shows {string}' is removed approval is refused naming its step
    And screen-shape-writes-the-intent-only: no approval runs the feature or a configured check

  Scenario: One answer refuses every unmatched and ambiguous step
    Given screen-shape-writes-the-intent-only: the shape package is compiled with its scripted executor
    When screen-shape-writes-the-intent-only: picture packages with an unmatched and an ambiguous step, and with a failing model.qnt, are submitted
    Then screen-shape-writes-the-intent-only: one refusal names both 'the task list shows "Done"' and "the task counter shows 3"
    And screen-shape-writes-the-intent-only: no scenario and no step body ran for it
    And screen-shape-writes-the-intent-only: the package whose model breaks "staysZero" is refused without running the feature or a check

  Scenario: The shaper's task text lists the project's shared sentences
    Given screen-shape-writes-the-intent-only: the shape package is compiled with its scripted executor
    When screen-shape-writes-the-intent-only: Shape starts in the screen project and in the same project without scripts/screen
    Then screen-shape-writes-the-intent-only: the screen project's task text lists "the task screen is open" and "the task list shows {string}"
    And screen-shape-writes-the-intent-only: it does not list the Intent's own sentence "print-greeting: the program prints {string}"
    And screen-shape-writes-the-intent-only: the task text without scripts/screen lists neither "the task screen is open" nor "the task list shows {string}"
