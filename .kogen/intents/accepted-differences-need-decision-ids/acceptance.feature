Feature: Accepted picture differences need decision IDs
  This feature judges Intents that cite a picture, against a made-up Shape knowledge file.

  Background:
    Given accepted-differences-need-decision-ids: the Shape knowledge
      """
      # Knowledge for the Shape phase

      ## Principles

      ### Match screens (accepted decision dec-principle)

      ## Accepted decisions of product lumen

      ### Return 404 for an unknown item (accepted decision dec-product-api)

      ## Brand

      ### Dark surface palette (accepted decision brand-dark-palette)

      ## Retired omissions

      ### Old waiver (accepted decision dec-retired)

      ## Omissions SUPERSEDED

      ### Replaced waiver (accepted decision dec-superseded)

      ## Rejected omissions

      ### Denied waiver (accepted decision dec-rejected)

      ## Accepted omissions

      ### Omit Activity history on Account overview (accepted decision dec-omit-activity)
      The section waits for the feed API.
      ### Use an outlined bookmark icon (accepted decision dec.outlined_bookmark-2, revision 3)
      ### Keep compact alerts (proposed decision dec-proposed)
      ```markdown
      ### Fenced waiver (accepted decision dec-in-fence)
      ## Fenced heading
      ```
      ### One status dot per day (confirmed decision dec-single-dot)

      ## Roadmap

      ### Later screens (accepted decision dec-after-section)

      ## Product OMISSION list

      ### Hide the share button (accepted decision dec-hide-share)

      # Appendix

      ### After a top heading (accepted decision dec-after-h1)
      """

  Scenario: Request words no longer excuse a visual difference
    When accepted-differences-need-decision-ids: for the request "Make the button blue and leave everything else as it is today." the shaper submits a cited picture with these accepted_differences
      """
      [{"difference": "The card title is cut to one line and the picture shows two.", "request": "leave everything else as it is today"}]
      """
    Then accepted-differences-need-decision-ids: the Intent is not published
    And accepted-differences-need-decision-ids: the design-reference refusal has a line starting "- a.png: accepted_differences" with each of
      | The card title is cut to one line and the picture shows two. |
      | no decision ID                                               |
      | in the request                                               |
      | omissions section                                            |
      | .kogen/local/knowledge/shape.md                              |
      | questions                                                    |

  Scenario: A difference backed by an accepted omission is published
    When accepted-differences-need-decision-ids: for the request "Build the home screen as pictured." the shaper submits a cited picture with these accepted_differences
      """
      [{"difference": "The screen has no Activity history and the picture shows it.", "decision": "dec-omit-activity"}]
      """
    Then accepted-differences-need-decision-ids: the Intent is published and its approval card has the line "accepted difference: The screen has no Activity history and the picture shows it."

  Scenario: Only a decision ID of an omissions section passes
    When accepted-differences-need-decision-ids: design references are judged for one difference backed by each decision
      | decision                                  | verdict |
      | dec-omit-activity                         | passes  |
      | dec.outlined_bookmark-2                   | passes  |
      | dec-single-dot                            | passes  |
      | dec-hide-share                            | passes  |
      | dec-principle                             | refused |
      | dec-product-api                           | refused |
      | brand-dark-palette                        | refused |
      | dec-retired                               | refused |
      | dec-superseded                            | refused |
      | dec-rejected                              | refused |
      | dec-proposed                              | refused |
      | dec-in-fence                              | refused |
      | dec-after-section                         | refused |
      | dec-after-h1                              | refused |
      | dec-unknown                               | refused |
      | Omit Activity history on Account overview | refused |
    Then accepted-differences-need-decision-ids: every decision gets its verdict, and each refusal names the difference, the decision and the knowledge file

  Scenario: An entry without a decision ID or of another shape is refused
    When accepted-differences-need-decision-ids: design references are judged for each of these accepted_differences values
      | value                                                                 | difference          |
      | [{"difference":"The title is cut.","request":"as today"}]             | The title is cut.   |
      | [{"difference":"The row is clipped."}]                                | The row is clipped. |
      | [{"difference":"The icon is moved.","decision":" "}]                  | The icon is moved.  |
      | [{"difference":" ","decision":"dec-omit-activity"}]                   |                     |
      | [{"difference":"A pill.","decision":"dec-omit-activity","why":"x"}]   |                     |
      | ["A pill."]                                                           |                     |
      | {}                                                                    |                     |
    Then accepted-differences-need-decision-ids: each value is refused for a.png, and one without a decision names its difference, says it has no decision ID and what to record

  Scenario: The knowledge file is read at most once and only for a valid difference
    When accepted-differences-need-decision-ids: design references are judged while the knowledge file can be read only once
      | kind          | pictures | differences in each | reads |
      | no field      | 1        | 0                   | never |
      | empty list    | 1        | 0                   | never |
      | request field | 1        | 1                   | never |
      | decision ID   | 2        | 1                   | once  |
      | decision ID   | 2        | 25                  | once  |
    Then accepted-differences-need-decision-ids: the knowledge file is read as each row says, and every decision ID passes

  Scenario: The cited-pictures section lists the verified IDs with their titles
    When accepted-differences-need-decision-ids: Shape writes its texts about cited pictures
    Then accepted-differences-need-decision-ids: the cited-pictures section lists these IDs, each on a line with its title
      | id                      | title                                     |
      | dec-omit-activity       | Omit Activity history on Account overview |
      | dec.outlined_bookmark-2 | Use an outlined bookmark icon             |
      | dec-single-dot          | One status dot per day                    |
      | dec-hide-share          | Hide the share button                     |
    And accepted-differences-need-decision-ids: the section has none of these
      | dec-principle      |
      | dec-product-api    |
      | brand-dark-palette |
      | dec-retired        |
      | dec-superseded     |
      | dec-rejected       |
      | dec-proposed       |
      | dec-in-fence       |
      | dec-after-section  |
      | dec-after-h1       |
      | request_conflicts  |
    And accepted-differences-need-decision-ids: its rule line has each of
      | difference                      |
      | decision                        |
      | omissions section               |
      | .kogen/local/knowledge/shape.md |
      | in the request                  |
      | questions                       |
    And accepted-differences-need-decision-ids: its example accepted difference has exactly the fields difference and decision

  Scenario: Without an accepted omission the section says none
    Given accepted-differences-need-decision-ids: the project has no Shape knowledge file
    When accepted-differences-need-decision-ids: Shape writes its texts about cited pictures
    Then accepted-differences-need-decision-ids: one line of the cited-pictures section has each of
      | none                 |
      | accepted_differences |
      | omit                 |

  Scenario: The picture refusal headline asks for a decision ID
    When accepted-differences-need-decision-ids: Shape writes its texts about cited pictures
    Then accepted-differences-need-decision-ids: the picture refusal headline has each of
      | accepted decision ID            |
      | omissions section               |
      | .kogen/local/knowledge/shape.md |
    And accepted-differences-need-decision-ids: the headline does not say "when the request asks for it"
