Feature: An Intent lists the parts of its picture
  This feature runs scripted shapings whose Intent cites one picture, and reads the answer to
  the submission, the contract review and the approval card.

  Background:
    Given design-picture-parts-are-listed: a project with the cited picture "a.png"
    And design-picture-parts-are-listed: the Intent has the sentence "The heading has a rounded icon on its left."
    And design-picture-parts-are-listed: the Intent has this text outside the design-reference block
      """
      An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.
      """

  Scenario: A picture whose parts the Intent requires passes
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": []}
      """
    Then design-picture-parts-are-listed: the package passes and the Intent is published

  Scenario: Line breaks in the Intent count as spaces
    Given design-picture-parts-are-listed: the Intent breaks these sentences after every word
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": []}
      """
    Then design-picture-parts-are-listed: the package passes and the Intent is published

  Scenario Outline: A wrong list of visible parts is refused: <fault>
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      <fields>
      """
    Then design-picture-parts-are-listed: the design-reference refusal has a line that starts with "- a.png: shows"

    Examples:
      | fault                            | fields |
      | no shows                         | {"removes": []} |
      | an empty array                   | {"shows": [], "removes": []} |
      | words that are not in the Intent | {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading is blue."}], "removes": []} |
      | words only inside the block      | {"shows": [{"part": "A rounded icon beside the heading", "now": "missing", "words": "A rounded icon beside the heading"}], "removes": []} |
      | a blank part                     | {"shows": [{"part": "  ", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": []} |
      | an unknown value of now          | {"shows": [{"part": "Rounded icon left of the heading", "now": "unknown", "words": "The heading has a rounded icon on its left."}], "removes": []} |
      | a fourth field                   | {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left.", "why": "Seen"}], "removes": []} |

  Scenario Outline: A wrong list of removed parts is refused: <fault>
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      <fields>
      """
    Then design-picture-parts-are-listed: the design-reference refusal has a line that starts with "- a.png: removes"

    Examples:
      | fault                            | fields |
      | no removes                       | {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}]} |
      | words that are not in the Intent | {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": [{"part": "Search button", "words": "The Search button goes away.", "identifiers": ["homeSearchBtn"]}]} |
      | a blank part                     | {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": [{"part": " ", "words": "The heading has a rounded icon on its left.", "identifiers": ["homeSearchBtn"]}]} |

  Scenario: A wrong list is named together with another fault of the Intent
    Given design-picture-parts-are-listed: the submitted Intent has the wrong slug "wrong"
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      {"removes": []}
      """
    Then design-picture-parts-are-listed: the design-reference refusal has a line that starts with "- a.png: shows"
    And design-picture-parts-are-listed: the same refusal has the "intent" list

  Scenario: An Intent that does not say that the picture decides is refused
    Given design-picture-parts-are-listed: the Intent leaves out the text that the picture decides
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": []}
      """
    Then design-picture-parts-are-listed: the design-reference refusal has a line below the rule line that quotes
      """
      An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.
      """

  Scenario: The approval card names a removed part below its picture
    Given design-picture-parts-are-listed: the Intent has the sentence "The Search button goes away."
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": [{"part": "Search button", "words": "The Search button goes away.", "identifiers": ["homeSearchBtn"]}]}
      """
    Then design-picture-parts-are-listed: the approval card has the line "  - a.png" followed at once by
      """
            removed from the screen: Search button
      """

  Scenario Outline: The contract review cannot call the required text invented: <reported>
    Given design-picture-parts-are-listed: the contract review reports this sentence of the Intent as invented
      """
      <literal>
      """
    When design-picture-parts-are-listed: the shaper submits the picture with these fields
      """
      {"shows": [{"part": "Rounded icon left of the heading", "now": "missing", "words": "The heading has a rounded icon on its left."}], "removes": []}
      """
    Then design-picture-parts-are-listed: the contract review ran and its report refused and dropped nothing
    And design-picture-parts-are-listed: the package passes and the Intent is published

    Examples:
      | reported     | literal |
      | all of it    | An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions. |
      | a part of it | Only its accepted differences are exceptions. |

  Scenario: The rule line tells the shaper how to list the parts
    When design-picture-parts-are-listed: designReferenceProblems judges a package without a block
    Then design-picture-parts-are-listed: the first line ends with this text
      """
      . Open the picture and the current screen's code before you write the entry. In shows list every visible part of the picture inside governs: each element, icon, colour, text style, place and divider, with now (same, different or missing on the current screen) and the words of this Intent that require it. In removes list everything the current screen shows inside governs that the picture does not show, with the words of this Intent that remove it. Something the request asks to keep although the picture does not show it is an accepted difference, not a removal. A sentence such as "unchanged" or "as today" about something visible is right only when now is same. Each object in removes also has identifiers: the names of the removed part in the code, or its exact visible text. An earlier scenario that requires a removed part must be changed or retired by this package
      """
