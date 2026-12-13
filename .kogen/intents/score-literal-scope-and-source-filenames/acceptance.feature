Feature: Score literal scope boundaries and source filenames
  This feature runs the public Score function through the standalone kogen-intent-score command on real temporary Intent files with valid matching acceptance, and checks the exact misses it reports.

  Scenario: Whole mentions of an excluded area are flagged
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "ui"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Keep the UI.         |
      | UI: submit.          |
      | Use a UI-based tool. |
    Then score-literal-scope-and-source-filenames: every run reported exactly one miss with rule "out-of-scope-requirement" and detail 'requirement "R1" mentions "ui"'

  Scenario: Letters inside other words do not mention an excluded area
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "ui"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Require a build.   |
      | Run the suite.     |
      | Check quick mode.  |
    Then score-literal-scope-and-source-filenames: no run reported a miss

  Scenario: An underscore joins an excluded area to a longer word
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "ui"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Keep build_ui. |
    Then score-literal-scope-and-source-filenames: no run reported a miss

  Scenario: A Unicode letter joins an excluded area to a longer word
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "ui"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Avoid éui. |
    Then score-literal-scope-and-source-filenames: no run reported a miss

  Scenario: An excluded area with regular expression characters is matched literally
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "c++"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Use C++. |
    Then score-literal-scope-and-source-filenames: every run reported exactly one miss with rule "out-of-scope-requirement" and detail 'requirement "R1" mentions "c++"'

  Scenario: A longer word ending in the excluded literal is clean
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "c++"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Use abc++. |
    Then score-literal-scope-and-source-filenames: no run reported a miss

  Scenario: A multi-word excluded area matches at a word boundary
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "new api"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Use the new API. |
    Then score-literal-scope-and-source-filenames: every run reported exactly one miss with rule "out-of-scope-requirement" and detail 'requirement "R1" mentions "new api"'

  Scenario: A multi-word excluded area inside a longer word is clean
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "new api"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | renew API. |
    Then score-literal-scope-and-source-filenames: no run reported a miss

  Scenario: Area qualifiers, case and spacing are normalized before matching
    Given score-literal-scope-and-source-filenames: an Intent that excludes the area "New   API: public routes"
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these requirements
      | Use the   new   api. |
    Then score-literal-scope-and-source-filenames: every run reported exactly one miss with rule "out-of-scope-requirement" and detail 'requirement "R1" mentions "new api"'

  Scenario: Misses keep their order across requirements and areas
    When score-literal-scope-and-source-filenames: the Score function runs on this Intent
      """
      ## Requirements
      - R1: Keep the UI and the API.
      - R2: Use the API.
      ## Scope
      - router.ex
      ## Out of scope
      - ui
      - api
      """
    Then score-literal-scope-and-source-filenames: the misses are exactly these in order
      | rule                     | detail                                  |
      | out-of-scope-requirement | requirement "R1" mentions "ui"          |
      | out-of-scope-requirement | requirement "R1" mentions "api"         |
      | out-of-scope-requirement | requirement "R2" mentions "api"         |
      | scope-path               | scope item "router.ex" names a path     |

  Scenario: Source filenames in Scope are flagged as paths
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these items in the "Scope" section
      | router.ex   |
      | runner.exs  |
      | rank.rs     |
      | install.sh  |
      | context.py  |
      | client.ts   |
      | app.TS      |
      | notes.md    |
      | data.json   |
      | main.go     |
      | app.js      |
      | cmd/tool    |
    Then score-literal-scope-and-source-filenames: each run reported exactly the miss in its row
      | item       | rule       | detail                                 |
      | router.ex  | scope-path | scope item "router.ex" names a path    |
      | runner.exs | scope-path | scope item "runner.exs" names a path   |
      | rank.rs    | scope-path | scope item "rank.rs" names a path      |
      | install.sh | scope-path | scope item "install.sh" names a path   |
      | context.py | scope-path | scope item "context.py" names a path   |
      | client.ts  | scope-path | scope item "client.ts" names a path    |
      | app.TS     | scope-path | scope item "app.TS" names a path       |
      | notes.md   | scope-path | scope item "notes.md" names a path     |
      | data.json  | scope-path | scope item "data.json" names a path    |
      | main.go    | scope-path | scope item "main.go" names a path      |
      | app.js     | scope-path | scope item "app.js" names a path       |
      | cmd/tool   | scope-path | scope item "cmd/tool" names a path     |

  Scenario: Source filenames in Out of scope are flagged as paths
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these items in the "Out of scope" section
      | router.ex  |
      | runner.exs |
      | app.TS     |
    Then score-literal-scope-and-source-filenames: each run reported exactly the miss in its row
      | item       | rule       | detail                               |
      | router.ex  | scope-path | scope item "router.ex" names a path  |
      | runner.exs | scope-path | scope item "runner.exs" names a path |
      | app.TS     | scope-path | scope item "app.TS" names a path     |

  Scenario: Ordinary scope items are not flagged as paths
    When score-literal-scope-and-source-filenames: the Score function runs once for each of these items in the "Scope" section
      | normal scope      |
      | example.extended  |
      | docs.example      |
    Then score-literal-scope-and-source-filenames: no run reported a miss

  Scenario: The backtick missing-path check is unchanged
    When score-literal-scope-and-source-filenames: the Score function runs on this Intent
      """
      ## Requirements
      - R1: Print output.
      ## Scope
      - normal scope
      ## Other
      See `missing.go` and `router.ex`.
      """
    Then score-literal-scope-and-source-filenames: the misses are exactly these in order
      | rule         | detail                           |
      | missing-path | path "missing.go" does not exist |
