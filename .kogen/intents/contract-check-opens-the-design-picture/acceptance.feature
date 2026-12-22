Feature: The contract check opens the approved picture
  This feature runs scripted shapings whose review and confirmation are played by a script, and
  reads their tasks, the answer to the submission and the progress.

  Background:
    Given contract-check-opens-the-design-picture: an Intent that cites the picture "a.png"

  Scenario: The review and the confirmation get the picture and their question
    Given contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the section Design references of the review has the path of "a.png" and
      | Heading at the top |
      | Search button |
      | The screen has a Help link and the picture has none. |
    And contract-check-opens-the-design-picture: that section of the review has this text
      """
      Open each picture above before you answer, with view_image or with your own file reading tool. In picture_conflicts report, as {file, picture, path, quote, why}, (1) each visible part of the picture inside governs that no shows line covers and accepted_differences does not name, with path and quote empty, and (2) each sentence of the candidate intent.md or acceptance expectation that requires something visible the picture does not show or shows differently, with its path and exact text, unless accepted_differences names it. In picture say what the picture shows there. Ignore sample names, counts, dates and the device's own status bar.
      """
    And contract-check-opens-the-design-picture: the section Design references of the confirmation has this text instead
      """
      For a picture conflict, open the named picture yourself. Without a quote, answer confirmed only when the picture shows that part inside governs, no shows line covers it and accepted_differences does not name it. With a quote, answer confirmed only when the quoted text requires something visible that the picture does not show or shows differently, and accepted_differences does not name it. Sample names, counts, dates and the device's own status bar are never a conflict. When you cannot open the picture, answer refuted.
      """
    And contract-check-opens-the-design-picture: the instructions of both say "use only read_file, list_files, search_text and view_image"

  Scenario: A confirmed conflict refuses the package
    Given contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    And contract-check-opens-the-design-picture: the confirmation answers "confirmed" for a picture conflict
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | a.png |
      | a rounded icon left of the heading |
      | no shows line covers the icon |

  Scenario: A refuted conflict does not refuse the package
    Given contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    And contract-check-opens-the-design-picture: the confirmation answers "refuted" for a picture conflict
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the only finding sent to the confirmation has "a rounded icon left of the heading"
    And contract-check-opens-the-design-picture: the Intent is published

  Scenario: A quote that is not in the candidate is not sent to the confirmation
    Given contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"},
       {"picture": "a green heading", "path": "intent.md", "quote": "The heading is blue.", "why": "the colours differ"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the only finding sent to the confirmation has "a rounded icon left of the heading"

  Scenario: A quoted sentence counts whatever its white space, and the refusal quotes it
    Given contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "the heading at the bottom", "path": "intent.md", "quote": "The heading  is\nat the top.", "why": "the places differ"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | a.png |
      | the heading at the bottom |
      | The heading is at the top. |
      | the places differ |

  Scenario: A review that did not open the picture is asked once more and then counts
    Given contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review reports these conflicts without opening the picture
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the review was asked once more, with the path of "a.png"
    And contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | a.png |
      | a rounded icon left of the heading |

  Scenario: A picture that stays closed drops only its conflicts
    Given contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review reports, however often it is asked and without opening the picture, a contradiction between two texts and these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the review was asked once more, with the path of "a.png"
    And contract-check-opens-the-design-picture: the progress has the line "kogen: contract check: picture not opened:" with the path of "a.png"
    And contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | Given is-even: the number 4 |
      | calc.is_even(n) returns True for even integers. |
      | four is even |
    And contract-check-opens-the-design-picture: no refusal line has "a rounded icon left of the heading"

  Scenario: A native checker opens the picture with view_image
    Given contract-check-opens-the-design-picture: a "native checker"
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: both are offered the tool "view_image"
    And contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | a.png |
      | a rounded icon left of the heading |

  Scenario: A picture that view_image refuses drops only its conflicts
    Given contract-check-opens-the-design-picture: the picture has 140000 bytes
    And contract-check-opens-the-design-picture: a "native checker"
    And contract-check-opens-the-design-picture: the review opens the picture and reports a contradiction between two texts and these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the progress has the line "kogen: contract check: picture not opened:" with the path of "a.png"
    And contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | Given is-even: the number 4 |
      | calc.is_even(n) returns True for even integers. |
      | four is even |
    And contract-check-opens-the-design-picture: no refusal line has "a rounded icon left of the heading"

  Scenario: The check of a revision opens the picture too
    Given contract-check-opens-the-design-picture: the package is a revision of a published Intent
    And contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review opens the picture and reports these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the section Design references of the review has the path of "a.png" and
      | Heading at the top |
    And contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | a.png |
      | a rounded icon left of the heading |

  Scenario: Every review can report picture conflicts and none has to
    Given contract-check-opens-the-design-picture: the Intent cites no picture
    And contract-check-opens-the-design-picture: an "external checker that can open images"
    And contract-check-opens-the-design-picture: the review reports a contradiction between two texts and has no field picture_conflicts
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the review schema requires "picture_conflicts", objects of exactly the strings "file, picture, path, quote, why"
    And contract-check-opens-the-design-picture: the instructions of the review say
      """
      Answer picture_conflicts [] when there is none or when the input has no section Design references.
      """
    And contract-check-opens-the-design-picture: the review has no section Design references
    And contract-check-opens-the-design-picture: the review was not asked again
    And contract-check-opens-the-design-picture: the package is refused in contract_review with one line that has
      | Given is-even: the number 4 |
      | four is even |

  Scenario: A checker without images is not asked about the picture
    Given contract-check-opens-the-design-picture: an "external checker that declares no images"
    And contract-check-opens-the-design-picture: the review reports, however often it is asked and without opening the picture, a contradiction between two texts and these conflicts
      """
      [{"picture": "a rounded icon left of the heading", "path": "", "quote": "", "why": "no shows line covers the icon"}]
      """
    When contract-check-opens-the-design-picture: the shaper submits the package
    Then contract-check-opens-the-design-picture: the section Design references of the review has the path of "a.png" and
      | Heading at the top |
    And contract-check-opens-the-design-picture: that section of the review has this text
      """
      This session cannot open images. Do not judge what a picture shows. Answer picture_conflicts [].
      """
    And contract-check-opens-the-design-picture: the instructions of both say "use only read_file, list_files and search_text"
    And contract-check-opens-the-design-picture: the review was not asked again
    And contract-check-opens-the-design-picture: the confirmation has no section Design references
    And contract-check-opens-the-design-picture: no refusal line has "a rounded icon left of the heading"
    And contract-check-opens-the-design-picture: no progress line has "picture not opened"
