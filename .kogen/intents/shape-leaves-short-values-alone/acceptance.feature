Feature: Shape leaves short values alone

  This feature covers the kogen-verification version the repository resolves and what its redactor leaves as written.

  Scenario: The pin is the version that leaves short values alone
    Then shape-leaves-short-values-alone: kogen-verification resolves to "v0.0.0-20261225032939-1d975a634e6b" without a replacement

  Scenario: The runner failure test passes with KEYTIMEOUT set
    Then shape-leaves-short-values-alone: the test "TestApproveRunnerFailureAfterPassingScenariosNeverSuppliesReadiness" in "./shape" passes with the environment entry "KEYTIMEOUT=1"

  Scenario Outline: A short value is left as written
    Then shape-leaves-short-values-alone: the resolved redactor given the environment entry "<entry>" and no home directory returns "<text>" unchanged

    Examples:
      | entry           | text                              |
      | KEYTIMEOUT=1    | exit 17 with all scenarios passed |
      | API_KEY=hunter2 | saw hunter2                       |
