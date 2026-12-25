Feature: One picture check on a picture package

  This feature runs Shape, revision and approval on a made-up screen project: an executable
  scripts/screen, one cited picture and shared step definitions. The executor is scripted, with no
  model, network or sign-in.

  Background:
    Given picture-check-on-picture-packages: the shape package is compiled with its scripted executor

  Scenario: A matching picture package passes after one picture check turn
    When picture-check-on-picture-packages: a picture package that matches its picture is submitted, and one with its own step file
    Then picture-check-on-picture-packages: it is published after 1 picture_check turn with no contract review, feature run, configured check or controls.json
    And picture-check-on-picture-packages: the picture_check instructions are verbatim:
      """
      You check one candidate picture Intent against its approved design pictures before Build.
      Read-only: use only read_file, list_files, search_text and view_image, then call submit_picture_check once.
      Open each picture listed under Design references before you answer, with view_image or with your own file reading tool.
      In picture_conflicts report, as {file, picture, path, quote, why}, only clear, unambiguous conflicts:
      (1) a distinct visible UI element, section, control, badge, tab, button, banner, icon, header, or footer of the picture inside governs that no shows line covers and accepted_differences does not name, with path and quote empty;
      (2) a sentence of the candidate intent.md or a step of acceptance.feature that requires something visible (a label, title, button, tab, element presence or absence, count of tabs/cards/controls, color, or layout) that the picture does not show or shows differently, with path set to that candidate file's exact repository path and quote set to the exact text copied from that file, unless accepted_differences names it.
      In picture say concisely what the picture actually shows there. In why explain what is omitted or contradicted.
      Do not report sample or placeholder text, fixture names, counts, dates, status bar items, minor styling granularity already covered by a broader shows line, or non-visual behavior (data wiring, navigation targets, state transitions) that does not contradict the picture.
      When unsure, or when everything visible inside governs is covered and consistent with the picture, answer picture_conflicts [].
      """
    And picture-check-on-picture-packages: the result schema requires only picture_conflicts, with items of exactly the string fields "file", "picture", "path", "quote" and "why"
    And picture-check-on-picture-packages: the check is given the slug, intent.md, acceptance.feature, the request and the design references
    And picture-check-on-picture-packages: the round gates list picture_check as "passed" right after example_check
    And picture-check-on-picture-packages: the Shape usage line counts the picture_check round
    And picture-check-on-picture-packages: the package with its own step file runs no picture_check and lists no picture_check gate
    When picture-check-on-picture-packages: a one-time-only picture package is submitted
    Then picture-check-on-picture-packages: it is published after 1 picture_check turn that is given intent.md and no acceptance.feature
    Then picture-check-on-picture-packages: README.md under "Pictured screens" names picture_check for submission and revision and keeps controls.json, readiness, checks and contract review skipped

  Scenario: An omission and a quoted contradiction are refused until fixed
    When picture-check-on-picture-packages: packages with an omitted button, with quoted contradictions and with unbacked reports are submitted
    Then picture-check-on-picture-packages: the omission is refused naming "Blue Add button at bottom" and the fixed package is published
    And picture-check-on-picture-packages: the contradictions are refused naming "Heading says Tasks" and "No title per task" with their quotes, and the fixed package is published
    And picture-check-on-picture-packages: a report whose quote the named file does not hold, or whose why is blank, refuses nothing

  Scenario: An unchanged refused package is refused again and cannot be approved
    When picture-check-on-picture-packages: a refused picture package is resubmitted unchanged, with and without a decision_check refusal beside it
    Then picture-check-on-picture-packages: the unchanged package is refused after 1 picture_check turn and nothing is published
    And picture-check-on-picture-packages: contract-contradictions.json names "Blue Add button at bottom" and approval of that hash is refused
    And picture-check-on-picture-packages: the same record names "Blue Add button at bottom" when a decision_check refusal comes with it

  Scenario: An unopened picture, missing images and failures are handled
    When picture-check-on-picture-packages: the picture check reports a conflict without opening the picture
    Then picture-check-on-picture-packages: it is asked once more in the same session, naming ".kogen/local/knowledge/cited/tasks.png" and "submit_picture_check"
    And picture-check-on-picture-packages: stderr says "kogen: picture check: picture not opened: .kogen/local/knowledge/cited/tasks.png" and the package is published
    When picture-check-on-picture-packages: a picture package is submitted with an executor that declares no images
    Then picture-check-on-picture-packages: the package is published with no picture_check turn and its event says "skipped"
    When picture-check-on-picture-packages: the picture check answers with an invalid payload, and in another run its model fails
    Then picture-check-on-picture-packages: the invalid answer is recorded as "incomplete" and the package is published
    And picture-check-on-picture-packages: the model failure stops Shape with nothing published

  Scenario: A revision is checked too
    When picture-check-on-picture-packages: a published picture package is revised with a change the check refuses, resubmitted unchanged, then changed again
    Then picture-check-on-picture-packages: the revision is refused naming "Blue Add button at bottom" and the last change is published
    And picture-check-on-picture-packages: its three submissions take 2 picture_check turns, with no contract review, feature run or configured check
    And picture-check-on-picture-packages: a revision with an unmatched step or a failing model.qnt takes no picture_check turn

  Scenario: The picture check runs beside the decision check, after the rules and the step match
    When picture-check-on-picture-packages: packages that break a rule or match no step are fixed, and the decision_check and picture_check wait for each other
    Then picture-check-on-picture-packages: the picture_check and the decision_check are in flight at the same time
    And picture-check-on-picture-packages: a submission that breaks a rule or has an unmatched step takes no picture_check turn

  Scenario: A request contradiction is still asked first
    When picture-check-on-picture-packages: the request contradicts itself and the picture check also finds an omission
    Then picture-check-on-picture-packages: Shape asks its question with exit 5 after 1 picture_check turn and publishes nothing
