Feature: Write the request as the Intent on opt-in
  This feature lets one run opt in, with KOGEN_SHAPE_REQUEST_INTENT=1, to Shape writing the
  request itself as the Intent without a model.

  Background:
    Given write-the-request-as-the-intent: the built Shape command
    And write-the-request-as-the-intent: a fixture project without a provider login

  Scenario: An opted-in ordinary request becomes the Intent without a model or a login
    When write-the-request-as-the-intent: Shape runs with opt-in "1" for slug "demo-req" and the request:
      """
      Add an is-even helper.

      ## Request

      Keep add unchanged.

      ```sh
      # keep this comment
      ```
      """
    Then write-the-request-as-the-intent: the request is the Intent, written without a model, ending in:
      """
      Add an is-even helper.

      ### Request

      Keep add unchanged.

      ```sh
      # keep this comment
      ```
      """
    And write-the-request-as-the-intent: the package facts of slug "demo-req" say valid
    And write-the-request-as-the-intent: Shape itself starts no Git process with the opt-in variable

  Scenario: Without the opt-in, with a screen script or with pending questions Shape runs a model
    Then write-the-request-as-the-intent: these settings still shape with a model and write no Intent:
      | value | project       |
      | unset | ordinary      |
      | empty | ordinary      |
      | 0     | ordinary      |
      | 1     | screen script |
    And write-the-request-as-the-intent: a pending question checkpoint keeps the model route and stays as it was

  Scenario: Shape refuses unknown opt-in values and inputs only a model could use
    Then write-the-request-as-the-intent: every other opt-in value is refused before a model or a write:
      | value  |
      | "yes"  |
      | "true" |
      | " 1"   |
      | "01"   |
      | "2"    |
      | "1\\n" |
    And write-the-request-as-the-intent: an invalid value is refused with --revise and leaves the Intent unchanged
    And write-the-request-as-the-intent: answers, contradictions and a blank request are refused without an Intent

  Scenario: A request that names a protected or earlier-Intent path is shaped by the model
    Given write-the-request-as-the-intent: the project protects "calc.js vendor/ config/v?.yaml"
    And write-the-request-as-the-intent: earlier Intents are committed
    Then write-the-request-as-the-intent: each request falls through to the model, naming the path:
      | request                                                          | path                                      |
      | Wire the living spec into `.kogen/project.yaml`.                 | .kogen/project.yaml                       |
      | ./.kogen/project.yaml should gain a race check.                  | .kogen/project.yaml                       |
      | The file at /.kogen/project.yaml should gain a race check.       | .kogen/project.yaml                       |
      | Add a race check to **_.kogen/project.yaml_.**                   | .kogen/project.yaml                       |
      | Raise the timeout in @.kogen/project.yaml.                       | .kogen/project.yaml                       |
      | fixture/.kogen/project.yaml should gain a race check.            | .kogen/project.yaml                       |
      | The unit entry of project.yaml should run with race.             | .kogen/project.yaml                       |
      | Change the review model in models.yaml.                          | .kogen/models.yaml                        |
      | Change the review model in `.kogen/models.yaml`.                 | .kogen/models.yaml                        |
      | Point `.kogen/local/models.yaml` at the new model.               | .kogen/local/models.yaml                  |
      | Add a check in `.kogen/local/checks.yaml`.                       | .kogen/local/checks.yaml                  |
      | The timeout in .kogen/*.yaml should double.                      | .kogen/*.yaml                             |
      | Wire the helper into `calc.js`.                                  | calc.js                                   |
      | Put a copy in vendor/new.txt.                                    | vendor/new.txt                            |
      | Put defaults in config/v2.yaml.                                  | config/v2.yaml                            |
      | The wording under .kogen/intents/old-work/ should say twelve.    | .kogen/intents/old-work/                  |
      | test/old_check.sh should print 12.                               | test/old_check.sh                         |
      | Adjust @features/steps/old-work__steps.js.                       | features/steps/old-work__steps.js         |
      | The program in features/steps/old-work__driver/main.go is wrong. | features/steps/old-work__driver/main.go   |
      | features/steps/old_work_helper.js should give 12.                | features/steps/old_work_helper.js         |
      | custom/steps/old-work__driver/main.go should print 12.           | custom/steps/old-work__driver/main.go     |
      | features/steps/gone-work__driver/main.go should print 12.        | features/steps/gone-work__driver/main.go  |
    And write-the-request-as-the-intent: no Git process of the command received the opt-in variable

  Scenario: Text that only resembles a protected path stays a request Intent
    Given write-the-request-as-the-intent: the project protects "calc.js vendor/ third_party/ rules/"
    When write-the-request-as-the-intent: Shape runs with opt-in "1" for slug "plain-req" and the request:
      """
      Handle **a**, *in* and **web/page.txt** with `mycalc.js`, `calc.js.bak`, `my_calc.js`,
      `project.yaml.example`, `not_project.yaml`, `vendor`, `.kogen/intents/unknown/intent.md`,
      `features/steps/unrelated_helper.js`, `.kogen/{project,models}.yaml`, the `third_party`
      directory, the `rules` folder, user@example.invalid and `@deprecated` without failing.
      """
    Then write-the-request-as-the-intent: the request is written as the Intent with no notice

  Scenario: A fresh request replaces only an uncommitted request Intent
    Then write-the-request-as-the-intent: a fresh request replaces an uncommitted request Intent, its stale state and approval
    And write-the-request-as-the-intent: a tracked or model-written Intent under the slug is kept

  Scenario: A correction is appended to a request Intent
    Given write-the-request-as-the-intent: earlier Intents are committed
    Then write-the-request-as-the-intent: a correction of an approved request Intent needs the current hash and no protected path
    And write-the-request-as-the-intent: the correction "Accept negative numbers." heading "Edge cases" is appended and the approval kept
    And write-the-request-as-the-intent: a correction of a model-written Intent goes to the model even when opted in

  Scenario: Approval accepts a request Intent and keeps the model Intent checks
    Given write-the-request-as-the-intent: earlier Intents are committed
    When write-the-request-as-the-intent: Shape runs with opt-in "1" for slug "demo-req" and the request:
      """
      Add a helper.

      ## One-time proofs
      - Not a proof command
      """
    Then write-the-request-as-the-intent: the request Intent "demo-req" is approved without scenarios or proofs
    And write-the-request-as-the-intent: approving a model-written Intent that edits an earlier step file is still refused
    And write-the-request-as-the-intent: approve runs setup and Git without the opt-in variable

  Scenario: The module pins a Build that accepts request Intents and the suite ignores the variable
    Then write-the-request-as-the-intent: go.mod requires these modules directly, at these versions or later:
      | module             | version                            |
      | kogen-build        | v0.0.0-20261226052248-d2c9991e480b |
      | kogen-verification | v0.0.0-20261226040224-f40ef2070e1e |
      | kogen-executor     | v0.0.0-20261226160743-e5b1f7dfaaff |
      | kogen-review       | v0.0.0-20261226042956-7fc199ba3f0f |
    And write-the-request-as-the-intent: the file "contract/fixture_test.go" contains "KOGEN_SHAPE_REQUEST_INTENT="
    And write-the-request-as-the-intent: the existing test "TestShapeBudgetRolesShape" of package "./contract" passes with the opt-in set
    And write-the-request-as-the-intent: the existing test "TestShapeOneShotWritesThePackageAndPrintsTheLines" of package "./shape" passes with the opt-in set
