Feature: Shape and contract tests install the pinned Cucumber
  This feature covers how the test setup of the shape and contract packages resolves Cucumber
  into KOGEN_CUCUMBER, using a fake npm and a fresh repository root so that no real install runs.

  Scenario Outline: A KOGEN_CUCUMBER directory with the entrypoint is used without npm
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm installs Cucumber
    And shaping-tests-install-pinned-cucumber: KOGEN_CUCUMBER names a directory holding the regular file "@cucumber/cucumber/bin/cucumber.js"
    When shaping-tests-install-pinned-cucumber: the <package> test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup succeeds
    And shaping-tests-install-pinned-cucumber: KOGEN_CUCUMBER is that directory
    And shaping-tests-install-pinned-cucumber: npm was never run

    Examples:
      | package  |
      | shape    |
      | contract |

  Scenario Outline: An existing repository entrypoint is used without npm
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm installs Cucumber
    And shaping-tests-install-pinned-cucumber: the repository root already holds the Cucumber entrypoint as a regular file
    When shaping-tests-install-pinned-cucumber: the <package> test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup succeeds
    And shaping-tests-install-pinned-cucumber: KOGEN_CUCUMBER is the installed node_modules directory of the repository root
    And shaping-tests-install-pinned-cucumber: npm was never run

    Examples:
      | package  |
      | shape    |
      | contract |

  Scenario Outline: A missing entrypoint is installed once with npm ci
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm installs Cucumber
    When shaping-tests-install-pinned-cucumber: the <package> test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup succeeds
    And shaping-tests-install-pinned-cucumber: npm ran exactly once, from the repository root, as "npm ci --prefix testdata/tools/cucumber"
    And shaping-tests-install-pinned-cucumber: KOGEN_CUCUMBER is the installed node_modules directory of the repository root

    Examples:
      | package  |
      | shape    |
      | contract |

  Scenario Outline: A node_modules directory without the entrypoint is still installed
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm installs Cucumber
    And shaping-tests-install-pinned-cucumber: the repository root holds a node_modules directory without the Cucumber entrypoint
    When shaping-tests-install-pinned-cucumber: the <package> test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup succeeds
    And shaping-tests-install-pinned-cucumber: npm ran exactly once, from the repository root, as "npm ci --prefix testdata/tools/cucumber"
    And shaping-tests-install-pinned-cucumber: KOGEN_CUCUMBER is the installed node_modules directory of the repository root

    Examples:
      | package  |
      | shape    |
      | contract |

  Scenario: The installed entrypoint is reused by a later setup
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm installs Cucumber
    When shaping-tests-install-pinned-cucumber: the shape test setup runs
    And shaping-tests-install-pinned-cucumber: the contract test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup succeeds
    And shaping-tests-install-pinned-cucumber: npm ran exactly once, from the repository root, as "npm ci --prefix testdata/tools/cucumber"
    And shaping-tests-install-pinned-cucumber: KOGEN_CUCUMBER is the installed node_modules directory of the repository root

  Scenario: Concurrent shape and contract setups install once
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm installs Cucumber slowly
    When shaping-tests-install-pinned-cucumber: the shape and contract test setups run at the same time
    Then shaping-tests-install-pinned-cucumber: the setup succeeds
    And shaping-tests-install-pinned-cucumber: npm ran exactly once, from the repository root, as "npm ci --prefix testdata/tools/cucumber"
    And shaping-tests-install-pinned-cucumber: KOGEN_CUCUMBER is the installed node_modules directory of the repository root

  Scenario Outline: A failing npm install is reported
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm fails with "registry unreachable"
    When shaping-tests-install-pinned-cucumber: the <package> test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup fails
    And shaping-tests-install-pinned-cucumber: the setup error names "npm ci --prefix testdata/tools/cucumber"
    And shaping-tests-install-pinned-cucumber: the setup error names the npm failure

    Examples:
      | package  |
      | shape    |
      | contract |

  Scenario Outline: An install that leaves the entrypoint missing is reported
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm succeeds without installing anything
    When shaping-tests-install-pinned-cucumber: the <package> test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup fails
    And shaping-tests-install-pinned-cucumber: the setup error names "npm ci --prefix testdata/tools/cucumber"

    Examples:
      | package  |
      | shape    |
      | contract |

  Scenario: Shape test setup still finds an installed Quint
    Given shaping-tests-install-pinned-cucumber: a fresh repository root whose npm installs Cucumber
    And shaping-tests-install-pinned-cucumber: the repository root holds the Quint entrypoint
    When shaping-tests-install-pinned-cucumber: the shape test setup runs
    Then shaping-tests-install-pinned-cucumber: the setup succeeds
    And shaping-tests-install-pinned-cucumber: KOGEN_QUINT is the installed Quint entrypoint of the repository root

  Scenario: One shared internal helper and untouched production files
    Then shaping-tests-install-pinned-cucumber: both test main files import one internal package of the module and neither runs npm
    And shaping-tests-install-pinned-cucumber: go.mod, go.sum and the project configuration are unchanged and no production Go file changed
