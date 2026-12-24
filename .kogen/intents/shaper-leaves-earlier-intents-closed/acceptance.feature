Feature: Shaper leaves earlier Intents closed in external Shape

  This feature observes the first prompt an external executor receives on a made-up
  project with one earlier Intent `print-greeting`, whose scenario says the program
  prints "hello" and which has one step file, using the package's scripted executor
  with no model, network or sign-in.

  Scenario: External Shape leaves earlier Intents closed when the request names none
    Given shaper-leaves-earlier-intents-closed: the shape package is compiled with its scripted executor
    When shaper-leaves-earlier-intents-closed: an external Shape session starts on a project with earlier Intent "print-greeting" for the request "Print goodbye instead of hello."
    Then shaper-leaves-earlier-intents-closed: the first prompt carries this replacement text twice
      """
      Earlier Intents are history: do not open or update any file under another Intent's folder in `.kogen/intents/`, nor the step and helper files listed under its `Acceptance:`, neither to learn their form, which is stated here, nor to look for assertions. Nothing runs their scenarios. Behaviour this change alters must be covered by the repository's own tests in this change: name each such test under `## Tests`.
      """
    And shaper-leaves-earlier-intents-closed: the first prompt keeps the sentence that earlier files are never a reason to block
    And shaper-leaves-earlier-intents-closed: the first prompt carries none of "before you submit search every earlier Intent", "are not protected paths for this report" and "made false by a removal"
    And shaper-leaves-earlier-intents-closed: the Protection contract section carries none of "Files of earlier Intents (every file under another Intent's"
    And shaper-leaves-earlier-intents-closed: ShaperInstructions, native Shape and external Refine stay unchanged without the replacement text

  Scenario: External Shape keeps today's prompt when the request names an earlier Intent
    Given shaper-leaves-earlier-intents-closed: the shape package is compiled with its scripted executor
    When shaper-leaves-earlier-intents-closed: external Shape sessions start on the "print-greeting" project for requests naming the folder, one of its files, its Acceptance step file and a partial name
    Then shaper-leaves-earlier-intents-closed: each request naming "print-greeting" gets today's prompt byte for byte without the replacement text
    And shaper-leaves-earlier-intents-closed: the request with only the partial name "print-greeting-v2" still gets the replacement text

  Scenario: External Shape keeps today's prompt when an answer names an earlier Intent
    Given shaper-leaves-earlier-intents-closed: the shape package is compiled with its scripted executor
    When shaper-leaves-earlier-intents-closed: external Shape sessions restart after an answer naming "print-greeting" and after an answer naming none
    Then shaper-leaves-earlier-intents-closed: the session whose answer names "print-greeting" gets today's prompt byte for byte without the replacement text
    And shaper-leaves-earlier-intents-closed: the session whose answer names no earlier Intent gets the replacement text
