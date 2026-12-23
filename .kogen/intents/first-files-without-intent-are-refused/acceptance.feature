Feature: First files without intent.md are refused
  This feature runs real shapings in package shape with its fixture project and a scripted
  external shaper. No model is called.

  Background:
    Given first-files-without-intent-are-refused: the shape package is compiled with its scripted shaper

  Scenario: A step file sent first is refused, kept and published in round 2
    When first-files-without-intent-are-refused: the "step-first" shaping runs
    Then first-files-without-intent-are-refused: the feedback of round 1 contains "intent.md does not exist"
    And first-files-without-intent-are-refused: the feedback of round 1 contains "Earlier well-formed proposals are retained"
    And first-files-without-intent-are-refused: the events hold 1 submission_refused for round 1, with the gate "intent"
    And first-files-without-intent-are-refused: the run record shows the gate "intent" of round 1 as "refused"
    And first-files-without-intent-are-refused: the checkout had no Intent folder and no step file when round 2 started
    And first-files-without-intent-are-refused: round 2 publishes intent.md, acceptance.feature and the step file of round 1 with exit 0

  Scenario: A replacement of an earlier Intent's file sent first is refused and writes nothing
    When first-files-without-intent-are-refused: the "replacement-first" shaping runs
    Then first-files-without-intent-are-refused: the feedback of round 1 contains "intent.md does not exist"
    And first-files-without-intent-are-refused: the events hold 1 submission_refused for round 1, with the gate "intent"
    And first-files-without-intent-are-refused: the checkout had no Intent folder and no step file when round 2 started

  Scenario: Another refusal of the same submission is reported with it
    When first-files-without-intent-are-refused: the "decision-and-step" shaping runs
    Then first-files-without-intent-are-refused: the feedback of round 1 contains "nothing.rb is not a file tracked at HEAD"
    And first-files-without-intent-are-refused: the feedback of round 1 contains "intent.md does not exist"
    And first-files-without-intent-are-refused: the checkout had no Intent folder and no step file when round 2 started

  Scenario: Only step files in every round end with a named Shape refusal
    When first-files-without-intent-are-refused: the "steps-only" shaping runs
    Then first-files-without-intent-are-refused: the shaping ends with "shape/incomplete_package" and exit 1 after 3 refused submissions

  Scenario: A retained draft in the checkout supplies intent.md
    When first-files-without-intent-are-refused: the "retained-draft" shaping runs
    Then first-files-without-intent-are-refused: no submission is refused with "intent.md does not exist"
    And first-files-without-intent-are-refused: the retained draft is published with the repaired step file and exit 0

  Scenario: check_package without arguments keeps its note
    When first-files-without-intent-are-refused: the "check-package" shaping runs
    Then first-files-without-intent-are-refused: check_package answers with no problem and the note "no intent.md is proposed yet"
