Feature: Approval and preflight

  @APR-1
  Scenario: Without a hash approval only shows the card
    Given a ready draft
    When approval runs without a hash
    Then approval exits 5
    And the card shows the package hash, its files and the approving command
    And no approval exists
    Given a committed draft
    When approval runs without a hash from the working directory
    Then approval exits 5
    And the card shows the package hash, its files and the approving command
    And no approval exists
    Given a ready draft
    And approval runs with the full hash
    When the card is requested
    Then approval exits 5
    And the approval file is as it was before the card
    And the card names no stale approval

  @APR-2
  Scenario: The full hash approves the package
    Given a ready draft
    When approval runs with the full hash
    Then approval exits 0
    And the approval names the slug, hash, approver and base commit
    And the user is told "Next: kogen intent build is-even"
    When approval runs with the full hash
    Then approval exits 0
    And no earlier approval was archived in history
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker
    When approval runs with the full hash and no approver
    Then approval exits 0
    And the approval names the Git identity as approver
    And re-approval by another name, by a prefix and by the Git identity archives nothing

  @APR-3
  Scenario: A six character prefix of the hash approves
    Given a ready draft
    When approval runs with the first 6 characters of the hash
    Then approval exits 0
    And the approval names the slug, hash, approver and base commit
    When approval runs with the first 12 characters of the hash
    Then approval exits 0
    And the approval names the slug, hash, approver and base commit
    And prefixes of 6, 7, 12, 40 and 63 characters each approve the package
    Given the package changes
    And the earlier approval is noted
    When approval runs with the first 6 characters of the current hash
    Then approval exits 0
    And approval records exactly the slug, hash, approver and base commit
    And the archived approval is the earlier one byte for byte
    Given another commit lands
    When approval runs with the first 12 characters of the current hash
    Then approval exits 0
    And approval records exactly the slug, hash, approver and base commit
    And two earlier approvals were archived in history

  @APR-4
  Scenario: Another hash does not approve
    Given a committed draft
    When approval runs with another hash
    Then approval exits 1
    And approval is refused as "hash_mismatch"
    And no approval exists
    And every wrong hash is refused as "hash_mismatch" and leaves the approval file as it was
    Given a ready draft
    And approval runs with the full hash
    Then approval exits 0
    And every wrong hash is refused as "hash_mismatch" and leaves the approval file as it was
    Given the package changes
    Then every wrong hash is refused as "hash_mismatch" and leaves the approval file as it was
    Given a ready draft
    And approval runs with the full hash
    And another commit lands
    Then every wrong hash is refused as "hash_mismatch" and leaves the approval file as it was

  @APR-5
  Scenario: A changed package does not approve under the old hash
    Given a committed draft
    And the package changes
    Then the old full hash and its prefixes are refused as "hash_mismatch" and leave the approval file as it was
    Given the package is restored and the feature file changes
    Then the old full hash and its prefixes are refused as "hash_mismatch" and leave the approval file as it was
    Given the package is restored and the step file changes
    Then the old full hash and its prefixes are refused as "hash_mismatch" and leave the approval file as it was
    Given a ready draft
    And approval runs with the full hash
    And the package changes
    Then the old full hash and its prefixes are refused as "hash_mismatch" and leave the approval file as it was
    Given the package is restored and the feature file changes
    Then the old full hash and its prefixes are refused as "hash_mismatch" and leave the approval file as it was
    Given the package is restored and the step file changes
    Then the old full hash and its prefixes are refused as "hash_mismatch" and leave the approval file as it was

  @APR-6
  Scenario: Approval needs a named approver
    Given a committed draft without a Git identity
    When approval runs without a hash
    Then approval exits 2
    And approval is refused as "approval_identity_unavailable"
    When approval runs with the full hash and no approver
    Then approval exits 2
    And approval is refused as "approval_identity_unavailable"
    And no approval exists
    When approval runs with the first 6 characters of the hash and no approver
    Then approval exits 2
    And approval is refused as "approval_identity_unavailable"
    And no approval exists
    When approval runs with the full hash
    Then approval exits 0
    Given a committed draft without a Git identity
    And only Git user name is set without email
    When approval runs with the full hash and no approver
    Then approval exits 2
    And approval is refused as "approval_identity_unavailable"
    And no approval exists
    Given a committed draft without a Git identity
    And only Git user email is set without name
    When approval runs with the full hash and no approver
    Then approval exits 2
    And approval is refused as "approval_identity_unavailable"
    And no approval exists
    Given a committed draft
    Then every approval that needs the Git identity is refused as "approval_identity_unavailable" with exit 2

  @APR-7
  Scenario: Pending questions block approval
    Given a committed draft
    And an unanswered shaping question
    Then every form of approval is refused as "questions_pending" with exit 5 and leaves the approval file as it was
    When approval runs without a hash
    Then approval exits 5
    And approval is refused as "questions_pending"
    When approval runs with the full hash
    Then approval exits 5
    And approval is refused as "questions_pending"
    And no approval exists
    Given two shaping questions with only one answered
    Then every form of approval is refused as "questions_pending" with exit 5 and leaves the approval file as it was
    When approval runs with the full hash
    Then approval exits 5
    And approval is refused as "questions_pending"
    And no approval exists
    Given three shaping questions with only two answered
    Then every form of approval is refused as "questions_pending" with exit 5 and leaves the approval file as it was
    When approval runs with the full hash
    Then approval exits 5
    And approval is refused as "questions_pending"
    And no approval exists
    Given a second shaping round with an unanswered question
    Then every form of approval is refused as "questions_pending" with exit 5 and leaves the approval file as it was
    When approval runs with the full hash
    Then approval exits 5
    And approval is refused as "questions_pending"
    And no approval exists
    Given a ready draft
    And approval runs with the full hash
    And an unanswered shaping question
    Then every form of approval is refused as "questions_pending" with exit 5 and leaves the approval file as it was
    Given a second shaping round with an unanswered question
    Then every form of approval is refused as "questions_pending" with exit 5 and leaves the approval file as it was
    Given a committed draft
    And an unreadable shaping state file
    When approval runs with the full hash
    Then approval exits 1
    And no approval exists
    Given a shaping state file with no rounds
    When approval runs with the full hash
    Then approval exits 1
    And no approval exists
    Given all shaping questions are answered
    When approval runs with the full hash
    Then approval exits 0
    Given a second shaping round with an unanswered question
    Then every form of approval is refused as "questions_pending" with exit 5 and leaves the approval file as it was

  @APR-8
  Scenario: Approval needs a Git repository
    When approval runs outside a Git repository
    Then approval exits 3
    And approval is refused in class "environment" as "not_a_git_repo"
    When approval runs outside a Git repository with a hash
    Then approval exits 3
    And approval is refused in class "environment" as "not_a_git_repo"
    When approval runs from a working directory outside a Git repository
    Then approval exits 3
    And approval is refused in class "environment" as "not_a_git_repo"

  @APR-9
  Scenario: The card says when an approval is stale
    Given a ready draft
    And approval runs with the full hash
    And the package changes
    When the card is requested
    Then approval exits 5
    And the user is told "Stale approval:"
    And the card names both the old and current package hashes
    And the approval file is as it was before the card
    When approval runs with the current package hash
    Then approval exits 0
    And the earlier approval was archived in history
    Given another commit lands
    When the card is requested
    Then approval exits 5
    And the card names both the approved and current base commits
    And the approval file is as it was before the card
    When approval runs with the current package hash
    Then approval exits 0
    And approval records exactly the slug, hash, approver and base commit
    And two earlier approvals were archived in history
    Given a draft with a source receipt
    And approval runs with the current package hash
    And the package changes
    When approval runs without a hash
    Then approval exits 5
    And the user is told "Stale approval:"
    And the card names both the old and current package hashes
    Given another commit lands
    Then every form of approval is refused as "changed_since_approval" with exit 1 and leaves the approval file as it was

  @PRE-1
  Scenario: An approved clean checkout is ready
    Given a ready draft
    And approval runs with the full hash
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker
    When preflight runs in human mode
    Then preflight exits 0
    And the user is told "ready (observations only)"
    Given an uncommitted file under the runs folder
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker
    Given a shaped draft with a source receipt
    And approval runs with the current package hash
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker
    Given a ready draft
    And approval runs with the full hash
    Then preflight is ready with each uncommitted file that belongs to a run or the package

  @PRE-2
  Scenario: An unapproved package is blocked
    Given a committed draft
    When preflight runs
    Then preflight exits 1
    And preflight is blocked by "approval_changed"
    When preflight runs in human mode
    Then preflight exits 1
    And the user is told "approval_changed"
    Given a corrupt approval file
    When preflight runs
    Then preflight exits 1
    And preflight is blocked by "approval_changed"
    Given an empty object approval file
    When preflight runs
    Then preflight exits 1
    And preflight is blocked by "approval_changed"
    Given a signed-in project
    When preflight runs
    Then preflight exits 1
    And preflight is blocked by "invalid_package" and "approval_changed"
    Given a committed draft
    Then preflight blocks each approval that is not a record of this package

  @PRE-3
  Scenario: A package changed after approval is blocked
    Given a ready draft
    And approval runs with the full hash
    And the package changes
    When preflight runs
    Then preflight is blocked by "approval_changed"
    Given the package is restored and the feature file changes
    When preflight runs
    Then preflight is blocked by "approval_changed"
    Given the package is restored and the step file changes
    When preflight runs
    Then preflight is blocked by "approval_changed"
    Given the step file is restored and the approval holds only a 6 character hash prefix
    When preflight runs
    Then preflight is blocked by "approval_changed"

  @PRE-4
  Scenario: A new commit after approval is blocked
    Given a ready draft
    And approval runs with the full hash
    And another commit lands
    When preflight runs
    Then preflight is blocked by "approval_changed"
    Given an approval with no base commit
    When preflight runs
    Then preflight is blocked by "approval_changed"
    Given an approval with only a 6 character base prefix
    When preflight runs
    Then preflight is blocked by "approval_changed"

  @PRE-5
  Scenario: An uncommitted file outside the runs folder and the package is blocked
    Given a ready draft
    And approval runs with the full hash
    And an unrelated file is uncommitted
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming "calc.js"
    Given the unrelated file is restored and an untracked file exists
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming "stray.txt"
    Given the untracked file is removed and a staged file exists
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming "staged.txt"
    Given the staged file is removed and a non-Intent file under .kogen exists
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming ".kogen/stray.txt"
    Given the non-Intent file is removed and a file under a sibling intents prefix exists
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming ".kogen/intents-other/x.txt"
    Given the sibling intents file is removed and a file in another Intent folder is uncommitted
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming ".kogen/intents/other-intent/note.txt"
    Given the other Intent file is removed and another Intent step file is uncommitted
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming "features/steps/other__steps.js"
    Given a ready draft
    And approval runs with the full hash
    Then preflight names each kind of uncommitted change outside the runs folder and the package
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker

  @PRE-6
  Scenario: A checkout held by a Build is blocked
    Given a ready draft
    And approval runs with the full hash
    And a Build holds the checkout
    When preflight runs
    Then preflight is blocked in class "environment" by "build_running"
    Given an unrelated file is uncommitted
    When preflight runs
    Then preflight is blocked by "dirty_tree" and "build_running"
    Given the unrelated file is restored and the Build releases the checkout and a Git merge is in progress
    When preflight runs
    Then preflight is blocked in class "environment" by "git_operation_in_progress"
    Given the Git merge state is cleared
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker

  @PRE-7
  Scenario: A project without configuration is reported
    When preflight runs in a project without configuration
    Then preflight exits 3
    And preflight reports an error and no data
    When preflight runs in human mode without configuration
    Then preflight exits 3
    And the user is told "preflight:"
    When preflight runs in a project with invalid configuration
    Then preflight exits 3
    And preflight reports an error and no data
    When preflight runs outside a Git repository without configuration
    Then preflight exits 3
    And preflight reports an error and no data

  @PRE-8
  Scenario: Preflight only observes
    Given a ready draft
    And approval runs with the full hash
    When preflight runs
    Then preflight changed no file
    When preflight runs in human mode with snapshot
    Then preflight changed no file
    Given an unrelated file is uncommitted
    When preflight runs
    Then preflight changed no file
    Given a committed draft
    When preflight runs
    Then preflight changed no file
    When preflight runs in a project without configuration with snapshot
    Then preflight changed no file
    Given a ready draft
    And approval runs with the full hash
    Then preflight in each state leaves every file as it was

  @PRE-9
  Scenario: Preflight honors provided files listed in the Git directory
    Given a ready draft
    And approval runs with the full hash
    And valid provided files are modified and untracked
    When preflight runs
    Then preflight exits 0
    And preflight reports ready with no blocker
    And preflight changed no file
    When preflight runs in human mode
    Then preflight exits 0
    And the user is told "cleanliness: passed"
    Given an unrelated file is uncommitted
    When preflight runs
    Then preflight is blocked in class "environment" by "dirty_tree" naming "calc.js"
    Given a ready draft
    And approval runs with the full hash
    And an invalid provided files list is written
    When preflight runs
    Then preflight is blocked in class "environment" by "provided_files"
    Given a null provided files list is written
    When preflight runs
    Then preflight is blocked in class "environment" by "provided_files"
    Given a provided files list with an unsafe path is written
    When preflight runs
    Then preflight is blocked in class "environment" by "provided_files"
    Given a provided files list with a missing file is written
    When preflight runs
    Then preflight is blocked in class "environment" by "provided_files"
    Given a provided files list with a mismatched digest is written
    When preflight runs
    Then preflight is blocked in class "environment" by "provided_files"
    Given a provided files list with a symlinked file is written
    When preflight runs
    Then preflight is blocked in class "environment" by "provided_files"
