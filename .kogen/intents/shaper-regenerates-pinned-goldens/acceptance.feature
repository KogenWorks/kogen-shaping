Feature: The shaper regenerates the goldens a requested change alters
  This feature reads the shaper's instructions as Shape renders, sends and records them. No model is asked.

  Background:
    Given shaper-regenerates-pinned-goldens: the compiled tests of package shape
    And shaper-regenerates-pinned-goldens: the golden files bullet
      """
      - Golden files. When the requested behavior changes bytes that an existing golden, snapshot or recorded output pins, regenerating those files is part of the change, also when the request's scope list says that every other file is out of scope. Name the files and the command that regenerates them in the Intent's scope and in a Decision, and have Build change nothing else in them. Only a request line that names such a file keeps it unchanged. Do not design around a golden: a value the request adds to a persisted or printed form is added to that form itself, not only on a path that no golden reads. Do not ask the caller about it.
      """

  Scenario: The shaper's instructions carry the bullet once
    When shaper-regenerates-pinned-goldens: a Shape with a scripted provider has run
    Then shaper-regenerates-pinned-goldens: the text returned by ShaperInstructions() contains the bullet word for word exactly once

  Scenario: The bullet comes directly before the retired paths bullet
    When shaper-regenerates-pinned-goldens: a Shape with a scripted provider has run
    Then shaper-regenerates-pinned-goldens: in that text the line directly after the bullet starts with "- Retired paths and checks."

  Scenario: The first shaper request carries the bullet
    When shaper-regenerates-pinned-goldens: a Shape with a scripted provider has run
    Then shaper-regenerates-pinned-goldens: the instructions of the first shaper request contain the bullet

  Scenario: The recorded goldens match the new instructions
    Then shaper-regenerates-pinned-goldens: the prompt recorded in "shape/testdata/shaper_policy_golden.json" contains the bullet
    And shaper-regenerates-pinned-goldens: these tests of package shape pass without -update
      | TestShaperPolicyGolden                      |
      | TestPromptsAreByteEqualToTheElixirFunctions |
      | TestShapeForceWireCompatibility             |
