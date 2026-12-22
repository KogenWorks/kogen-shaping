Feature: An Intent names the accepted differences from its picture
  This feature runs scripted shapings whose Intent cites one picture, and reads the answer to
  the submission and the approval card.

  Background:
    Given intent-names-accepted-picture-differences: a project with the cited picture "a.png"
    And intent-names-accepted-picture-differences: the request "Build the home screen as pictured. Keep the Search button at the top right."

  Scenario: A difference that the request asks for passes
    When intent-names-accepted-picture-differences: the shaper submits the picture with these accepted_differences
      """
      [{"difference": "The built screen has a Search button at the top right and the picture has none.", "request": "Keep the Search button at the top right"}]
      """
    Then intent-names-accepted-picture-differences: the package passes and the Intent is published

  Scenario: The approval card names the accepted difference below its picture
    When intent-names-accepted-picture-differences: the shaper submits the picture with these accepted_differences
      """
      [{"difference": "The built screen has a Search button at the top right and the picture has none.", "request": "Keep the Search button at the top right"}]
      """
    Then intent-names-accepted-picture-differences: the approval card has the line "  - a.png" followed at once by
      """
            accepted difference: The built screen has a Search button at the top right and the picture has none.
      """

  Scenario: A difference that nobody asked for is refused
    When intent-names-accepted-picture-differences: the shaper submits the picture with these accepted_differences
      """
      [{"difference": "The built screen has a green button and the picture has a blue one.", "request": "Make the button green"}]
      """
    Then intent-names-accepted-picture-differences: the design-reference refusal has a line that starts with "- a.png: accepted_differences"

  Scenario: A difference that nobody asked for is refused together with another fault of the Intent
    Given intent-names-accepted-picture-differences: the submitted Intent has the wrong slug "wrong"
    When intent-names-accepted-picture-differences: the shaper submits the picture with these accepted_differences
      """
      [{"difference": "The built screen has a green button and the picture has a blue one.", "request": "Make the button green"}]
      """
    Then intent-names-accepted-picture-differences: the design-reference refusal has a line that starts with "- a.png: accepted_differences"
    And intent-names-accepted-picture-differences: the same refusal has the "intent" list

  Scenario Outline: A malformed accepted difference is refused: <fault>
    When intent-names-accepted-picture-differences: the shaper submits the picture with these accepted_differences
      """
      [<item>]
      """
    Then intent-names-accepted-picture-differences: the design-reference refusal has a line that starts with "- a.png: accepted_differences"

    Examples:
      | fault               | item                                                                                                                                                 |
      | difference is blank | {"difference": "  ", "request": "Keep the Search button at the top right"}                                                                           |
      | request is blank    | {"difference": "The built screen has a Search button and the picture has none.", "request": "  "}                                                    |
      | a third field       | {"difference": "The built screen has a Search button and the picture has none.", "request": "Keep the Search button at the top right", "why": "Asked"} |

  Scenario: A line break in place of a space does not matter
    When intent-names-accepted-picture-differences: the shaper submits the picture with these accepted_differences
      """
      [{"difference": "The built screen has a Search button at the top right and the picture has none.", "request": "Keep the Search button\nat the top right"}]
      """
    Then intent-names-accepted-picture-differences: the package passes and the Intent is published

  Scenario: Words of an answer count and the card names every accepted difference
    Given intent-names-accepted-picture-differences: the shaper asked "Which status does the home screen show?" and the answer was "Show a status pill below the title"
    When intent-names-accepted-picture-differences: the shaper submits the picture with these accepted_differences
      """
      [
        {"difference": "The built screen has a Search button at the top right and the picture has none.", "request": "Keep the Search button at the top right"},
        {"difference": "The built screen has a status pill and the picture has none.", "request": "Show a status pill below the title"}
      ]
      """
    Then intent-names-accepted-picture-differences: the package passes and the Intent is published
    And intent-names-accepted-picture-differences: the approval card has the line "  - a.png" followed at once by
      """
            accepted difference: The built screen has a Search button at the top right and the picture has none.
            accepted difference: The built screen has a status pill and the picture has none.
      """

  Scenario: The rule line tells the shaper what the picture decides and how to name a difference
    When intent-names-accepted-picture-differences: designReferenceProblems judges a package without a block
    Then intent-names-accepted-picture-differences: the first line ends with "Review compares that file with the picture)" and then this text
      """
      . governs names the whole screen unless the request limits the picture to a part of it. The picture decides everything visible in that part, and the built screen adds nothing to it. When the request asks for something that the picture does not show or shows differently, add the optional field accepted_differences to the entry: an array of objects with difference (one sentence: what the built screen shows and what the picture shows) and request (the words of the request that ask for it, copied exactly). Never add a difference the request does not ask for. Review refuses every difference that is not listed. Open the picture and the current screen's code before you write the entry. In shows list every visible part of the picture inside governs: each element, icon, colour, text style, place and divider, with now (same, different or missing on the current screen) and the words of this Intent that require it. In removes list everything the current screen shows inside governs that the picture does not show, with the words of this Intent that remove it. Something the request asks to keep although the picture does not show it is an accepted difference, not a removal. A sentence such as "unchanged" or "as today" about something visible is right only when now is same. Each object in removes also has identifiers: the names of the removed part in the code, or its exact visible text. An earlier scenario that requires a removed part must be changed or retired by this package
      """
