# model: none — a pure reading of request sentences, without state, order or concurrency
# "Which checks a Build may add, change or remove, and the approval a person gives, stay as they are."
# SETTINGS stands for .kogen/project.yaml.
Feature: Shape accepts a request that adds a check and keeps the rest

  Scenario: 1. The acceptance sentence that keeps existing check lines is no ban
    Given a request with the settings declaration and the sentence "SETTINGS gains a check named `spec` running `sh spec/check.sh`, and every existing check line is unchanged."
    When the person shapes the settings request
    Then the Intent is ready and shows the allowed protected edit

  Scenario: 2. Keeping every existing line while adding a check is no ban
    Given a request with the settings declaration and the sentence "Add a check to SETTINGS and keep every existing line unchanged."
    When the person shapes the settings request
    Then the Intent is ready and shows the allowed protected edit

  Scenario Outline: 3. A real ban is still refused
    Given a request whose words about the settings file are "<words>"
    When the person shapes the settings request
    Then Shape refuses the edit because the request forbids changing the file

    Examples:
      | words                      |
      | Do not edit SETTINGS.      |
      | SETTINGS stays unchanged.  |

  Scenario: 4. A ban in another sentence still refuses the asked check
    Given a request whose words about the settings file are "Add a check named spec to SETTINGS. Do not edit SETTINGS."
    When the person shapes the settings request
    Then Shape refuses the edit because the request forbids changing the file
