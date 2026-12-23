Feature: Earlier files are changed by patch
  This feature lets submit and propose_files accept a unified diff patch for a file of an earlier Intent instead of whole content.

  Scenario: A patch for an earlier Intent file publishes identical protected-changes.json and leaves the checkout unchanged
    Given earlier-files-are-changed-by-patch: an earlier Intent "find-things" with a 400-line step file whose line 200 contains "oldName"
    When earlier-files-are-changed-by-patch: Shape receives a submission replacing "oldName" with "newName" on line 200 by patch
    Then earlier-files-are-changed-by-patch: Shape publishes the Intent with exit 0
    And earlier-files-are-changed-by-patch: protected-changes.json is byte for byte equal to whole-content submission
    And earlier-files-are-changed-by-patch: the step file of find-things in the checkout is unchanged after Shape

  Scenario: A patch whose context lines do not match is refused while retaining the other files
    Given earlier-files-are-changed-by-patch: an earlier Intent "find-things" with a 400-line step file whose line 200 contains "oldName"
    When earlier-files-are-changed-by-patch: Shape receives a bad-context patch followed by only a corrected patch
    Then earlier-files-are-changed-by-patch: the first submission is refused naming "features/steps/find-things__steps.js" and a reason
    And earlier-files-are-changed-by-patch: the second round publishes the Intent with exit 0 using the retained files

  Scenario: A patch that changes nothing is refused while retaining the other files
    Given earlier-files-are-changed-by-patch: an earlier Intent "find-things" with a 400-line step file whose line 200 contains "oldName"
    When earlier-files-are-changed-by-patch: Shape receives a no-change patch followed by only a corrected patch
    Then earlier-files-are-changed-by-patch: the first submission is refused naming "features/steps/find-things__steps.js" and a reason
    And earlier-files-are-changed-by-patch: the second round publishes the Intent with exit 0 using the retained files

  Scenario: A patch for the new Intent's own intent.md is refused and retains nothing
    Given earlier-files-are-changed-by-patch: an earlier Intent "find-things" with a 400-line step file whose line 200 contains "oldName"
    When earlier-files-are-changed-by-patch: Shape receives a submission with a patch for ".kogen/intents/is-even/intent.md"
    Then earlier-files-are-changed-by-patch: the submission is refused naming ".kogen/intents/is-even/intent.md" and retains no files

  Scenario: An item with both content and patch is refused and retains nothing
    Given earlier-files-are-changed-by-patch: an earlier Intent "find-things" with a 400-line step file whose line 200 contains "oldName"
    When earlier-files-are-changed-by-patch: Shape receives a submission whose item for "features/steps/find-things__steps.js" has both content and patch
    Then earlier-files-are-changed-by-patch: the submission is refused naming "features/steps/find-things__steps.js" and retains no files

  Scenario: A patch whose result exceeds the replacement size limit is refused with the existing limit text
    Given earlier-files-are-changed-by-patch: an earlier Intent "find-things" with a 400-line step file whose line 200 contains "oldName"
    When earlier-files-are-changed-by-patch: Shape receives a patch whose result exceeds 65536 bytes
    Then earlier-files-are-changed-by-patch: the submission is refused with "features/steps/find-things__steps.js: a replacement of an earlier Intent's file may hold at most 65536 bytes"

  Scenario: The external shaper schema offers content and patch requiring only path, and a path-only item is refused
    Given earlier-files-are-changed-by-patch: a project configured for an external shaper
    When earlier-files-are-changed-by-patch: an external Shape session submits a file item with only a path
    Then earlier-files-are-changed-by-patch: the external submission schema offers content and patch, requires only path, and uses no alternative forms
    And earlier-files-are-changed-by-patch: the path-only item is refused with "every file needs a path and a content string"

  Scenario: One submission with patches for eighteen earlier files passes in one round
    Given earlier-files-are-changed-by-patch: eighteen earlier Intents each with a step file containing "oldName"
    When earlier-files-are-changed-by-patch: Shape receives one submission with patches for all eighteen earlier files
    Then earlier-files-are-changed-by-patch: Shape publishes the Intent in one round with 18 replacements in protected-changes.json

  Scenario: propose_files accepts a patch for an earlier Intent file
    Given earlier-files-are-changed-by-patch: an earlier Intent "find-things" with a 400-line step file whose line 200 contains "oldName"
    When earlier-files-are-changed-by-patch: the native shaper stages the patch with propose_files and submits the Intent files
    Then earlier-files-are-changed-by-patch: Shape publishes the Intent with exit 0
    And earlier-files-are-changed-by-patch: protected-changes.json is byte for byte equal to whole-content submission

  Scenario: The submission schema, shaper prompt, submit description and protection text state the patch guidance
    Given earlier-files-are-changed-by-patch: a project with no cited images
    When earlier-files-are-changed-by-patch: Shape builds the submission schema, submit description, shaper prompt and protection text
    Then earlier-files-are-changed-by-patch: the submission schema, shaper prompt and protection text state the patch guidance
    And earlier-files-are-changed-by-patch: the submit description states the patch-failure retention exception
