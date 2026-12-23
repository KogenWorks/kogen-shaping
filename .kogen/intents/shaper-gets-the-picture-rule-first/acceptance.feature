Feature: The shaper gets the picture rule first
  This feature gives a new Shape session what the gate design_references asks of an Intent with cited pictures.

  Scenario: An external session with a cited picture starts with the rule
    Given shaper-gets-the-picture-rule-first: a project with these cited files
      | file | content |
      | a.png | A |
    And shaper-gets-the-picture-rule-first: the sentence that intent.md must state outside the block
      """
      An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.
      """
    When shaper-gets-the-picture-rule-first: an external Shape session starts
    Then shaper-gets-the-picture-rule-first: its task text has the rule line that refuses a package without the block
    And shaper-gets-the-picture-rule-first: its task text has that sentence
    And shaper-gets-the-picture-rule-first: one line of its task text has each of
      | words |
      | copied character by character |
      | intent.md outside the block |
      | code marks included |
      | runs of white space count as one space |
    And shaper-gets-the-picture-rule-first: its task text names each picture with its SHA-256
      | file | sha256 |
      | a.png | 559aead08264d5795d3909718cdd05abd49572e84fe55590eef31a88a08fdffd |

  Scenario: The first request of the native shaper has the same
    Given shaper-gets-the-picture-rule-first: a project with these cited files
      | file | content |
      | a.png | A |
    And shaper-gets-the-picture-rule-first: the sentence that intent.md must state outside the block
      """
      An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.
      """
    When shaper-gets-the-picture-rule-first: a native Shape session starts
    Then shaper-gets-the-picture-rule-first: its task text has the rule line that refuses a package without the block
    And shaper-gets-the-picture-rule-first: its task text has that sentence
    And shaper-gets-the-picture-rule-first: one line of its task text has each of
      | words |
      | copied character by character |
      | intent.md outside the block |
      | code marks included |
      | runs of white space count as one space |
    And shaper-gets-the-picture-rule-first: its task text names each picture with its SHA-256
      | file | sha256 |
      | a.png | 559aead08264d5795d3909718cdd05abd49572e84fe55590eef31a88a08fdffd |

  Scenario: The example block passes the judgment of the gate
    Given shaper-gets-the-picture-rule-first: a project with these cited files
      | file | content |
      | a.png | A |
    And shaper-gets-the-picture-rule-first: the sentence that intent.md must state outside the block
      """
      An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.
      """
    When shaper-gets-the-picture-rule-first: an external Shape session starts
    Then shaper-gets-the-picture-rule-first: its example block has one entry with these fields, each list with one object
      | field | object |
      | file | |
      | sha256 | |
      | governs | |
      | capture | |
      | accepted_differences | difference, request |
      | shows | part, now, words |
      | removes | part, words, identifiers |
    And shaper-gets-the-picture-rule-first: its task text says beside the rule, in one line, that "accepted_differences" is "optional"
    And shaper-gets-the-picture-rule-first: the example, fitted to "a.png" with its quotations in place, has no design-reference problem

  Scenario: Two cited pictures are both named
    Given shaper-gets-the-picture-rule-first: a project with these cited files
      | file | content |
      | a.png | A |
      | b.png | B |
    When shaper-gets-the-picture-rule-first: an external Shape session starts
    Then shaper-gets-the-picture-rule-first: its task text names each picture with its SHA-256
      | file | sha256 |
      | a.png | 559aead08264d5795d3909718cdd05abd49572e84fe55590eef31a88a08fdffd |
      | b.png | df7e70e5021544f4834bbee64a9e3789febc4be81470df629cad6ddb03320a5c |

  Scenario: The task text without a cited image stays as it was
    Given shaper-gets-the-picture-rule-first: a project with these cited files
      | file | content |
      | notes.txt | x |
    When shaper-gets-the-picture-rule-first: an external Shape session starts
    Then shaper-gets-the-picture-rule-first: its task text is, with the testing rules and the navigation left out
      """
      # Request

      Build the home screen as pictured.


      # The Intent to write

      Slug: is-even
      Write `.kogen/intents/is-even/intent.md`, `.kogen/intents/is-even/acceptance.feature`, optionally `.kogen/intents/is-even/model.qnt`, and step files under `features/steps/`.

      New step files must be named `is-even__<suffix>.js` (nonempty suffix) directly under the steps directory. Prefix every step sentence and definition with `is-even: `; do not use other Intents' step files or bindings.

      Acceptance helpers in other languages belong under `features/steps/is-even__<suffix>/`, for example `features/steps/is-even__driver/main.go` or `features/steps/is-even__driver/check.exs`. List each helper under Acceptance and submit its contents with the step files. Files under the Intent directory may hold data, but cannot be listed as Acceptance step artifacts.

      # Project instructions (README.md)

      # Calc

      A tiny calculator.


      # Testing rules (docs/testing-rules.md)

      (testing rules)

      # Configured commands (.kogen/project.yaml)

      setup: []
      fix: []
      checks: unit: true
      acceptance: sh accept.sh
        (it runs with KOGEN_ACCEPTANCE_FEATURES set to the Intent's feature path and KOGEN_ACCEPTANCE_REPORT to the report path)

      # Protection contract

      configured protect patterns: []
      paths currently matched by those patterns: []
      automatic baseline: every file in `.kogen/intents/is-even/`, every path listed under the Intent's `Acceptance:` (including step files), `.kogen/project.yaml` and `.kogen/models.yaml`.
      automatic paths currently present or listed: [".kogen/project.yaml", ".kogen/models.yaml"]
      Approval freezes this baseline. It is not an exception or authorization to change a protected path. Inspect the implementation edits required to deliver the requested outcome; do not infer a conflict by scanning request prose. If a required protected edit cannot be avoided without changing the requested outcome, submit the exclusive `blocked` report with actual protected paths and a reason. Never submit a ready package conditional on a protected-edit approval mechanism for such a path: no such override exists. Files of earlier Intents (every file under another Intent's `.kogen/intents/<other-slug>/` directory and every path listed under another Intent's `Acceptance:` section) are not protected paths for this report: when the request makes an earlier Intent's assertion false, change only those assertions by submitting the file at its own path as `patch` (a small change of an earlier file is best sent as a patch) or as its complete new content, send all changes of earlier files in the same submission as the Intent that names them, and keep every other assertion as strict as it is; delete a file only when everything it tests is removed, with a standalone sentence `This change retires <exact repository-relative path>.`.

      Full contract inclusions: exact request, Q&A, README, testing rules and protection/automatic baseline are authoritative and are not clipped.


      Context navigation: (navigation)
      """
    When shaper-gets-the-picture-rule-first: a native Shape session starts
    Then shaper-gets-the-picture-rule-first: its task text is that text too

  Scenario: A package without the block is refused as before
    Given shaper-gets-the-picture-rule-first: a project with these cited files
      | file | content |
      | a.png | A |
    When shaper-gets-the-picture-rule-first: an external Shape session starts
    Then shaper-gets-the-picture-rule-first: a package without the block is refused with exactly these lines
      """
      design references: intent.md must carry one ```kogen-design-reference fenced block holding a JSON array with one object per image file in .kogen/local/knowledge/cited/, each with file, sha256 (lowercase hex SHA-256 of the file bytes), governs (a non-blank sentence) and capture (the name of a PNG file, no path, that an acceptance scenario of this Intent leaves in the directory named by the environment variable KOGEN_CAPTURE_DIR during the acceptance run; Review compares that file with the picture). governs names the whole screen unless the request limits the picture to a part of it. The picture decides everything visible in that part, and the built screen adds nothing to it. When the request asks for something that the picture does not show or shows differently, add the optional field accepted_differences to the entry: an array of objects with difference (one sentence: what the built screen shows and what the picture shows) and request (the words of the request that ask for it, copied exactly). Never add a difference the request does not ask for. Review refuses every difference that is not listed. Open the picture and the current screen's code before you write the entry. In shows list every visible part of the picture inside governs: each element, icon, colour, text style, place and divider, with now (same, different or missing on the current screen) and the words of this Intent that require it. In removes list everything the current screen shows inside governs that the picture does not show, with the words of this Intent that remove it. Something the request asks to keep although the picture does not show it is an accepted difference, not a removal. A sentence such as "unchanged" or "as today" about something visible is right only when now is same. Each object in removes also has identifiers: the names of the removed part in the code, or its exact visible text. An earlier scenario that requires a removed part must be changed or retired by this package
      - a.png: no entry (the block is missing)
      - intent.md must state outside the kogen-design-reference block: An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions.
      """
