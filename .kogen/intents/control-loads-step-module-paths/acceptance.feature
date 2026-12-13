Feature: Control loads step files that resolve module and root paths
  This feature runs Shape's unpassable-step control over a fixture of sibling step files and
  checks which assertions the control lets pass, which it fails and which it substitutes.

  Scenario: Sibling step files resolving an outside module and the project root load together
    When control-loads-step-module-paths: the control runs the fixture step files
    Then control-loads-step-module-paths: the control reported every fixture scenario

  Scenario: The control tells a passing literal assertion, a thrown error and a call on a substituted module apart
    When control-loads-step-module-paths: the control runs the fixture step files
    Then control-loads-step-module-paths: scenario "literal" passed without using a stand-in
    Then control-loads-step-module-paths: scenario "throws" failed with "unconditional stub" without using a stand-in
    Then control-loads-step-module-paths: scenario "called" failed on a stand-in for the module "../../calc"

  Scenario: Static and dynamic module substitutions keep the requested name
    When control-loads-step-module-paths: the control runs the fixture step files
    Then control-loads-step-module-paths: scenario "static named" failed on a stand-in for the module "no-such/static@1.2+x~y!z (q)"
    Then control-loads-step-module-paths: scenario "dynamic named" failed on a stand-in for the module "no-such/dynamic@1.2+x~y!z (q)"
    Then control-loads-step-module-paths: scenario "dynamic file" failed on a stand-in for the module "../../calc.js"

  Scenario: Substituting an external module runs none of its implementation
    When control-loads-step-module-paths: the control runs the fixture step files
    Then control-loads-step-module-paths: no external module implementation was run

  Scenario: Only a load-time lookup of the working directory gets the actual root
    When control-loads-step-module-paths: the control runs the fixture step files
    Then control-loads-step-module-paths: scenario "root child" passed without using a stand-in
    Then control-loads-step-module-paths: scenario "cwd" passed without using a stand-in
    Then control-loads-step-module-paths: scenario "other path" failed with "AssertionError" without using a stand-in
    Then control-loads-step-module-paths: scenario "options" failed with "AssertionError" without using a stand-in
    Then control-loads-step-module-paths: scenario "scenario lookup" failed with "AssertionError" without using a stand-in
