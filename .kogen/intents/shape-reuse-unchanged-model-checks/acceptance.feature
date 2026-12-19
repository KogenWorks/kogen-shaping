Feature: Reuse unchanged Shape model checks
  This feature verifies that Shape skips the literal check model call when every code literal
  of the request is present in the package, reuses a clean contract review when only
  controls.json changes while still running the wrong-implementation check, reruns contract
  review on any edit to intent.md, acceptance.feature or step code, never reuses a
  contradicting review, and states each skipped or reused model check and why in one line.

  Scenario: Literal check skips model call when all request code literals are present
    When shape-reuse-unchanged-model-checks: the "literal-present" case is shaped externally
    Then shape-reuse-unchanged-model-checks: the literal check makes 0 model calls and the Intent publishes
    Then shape-reuse-unchanged-model-checks: the Shape output states in one line that the literal check was not run and why

  Scenario: Literal check calls model and refuses when a request code literal is missing
    When shape-reuse-unchanged-model-checks: the "literal-missing" case is shaped externally
    Then shape-reuse-unchanged-model-checks: round 1 calls the literal check model once and refuses naming the missing literal
    Then shape-reuse-unchanged-model-checks: the Shape output states in one line that the literal check was not run and why

  Scenario: Clean contract review is reused when only controls.json changes
    When shape-reuse-unchanged-model-checks: the "contract-reuse-controls" case is shaped externally
    Then shape-reuse-unchanged-model-checks: the contract review makes 1 model call while the wrong-implementation check runs twice
    Then shape-reuse-unchanged-model-checks: the Shape output states in one line that the contract review was not run and why

  Scenario: Contract review reruns when intent.md, acceptance.feature or step code changes
    When shape-reuse-unchanged-model-checks: the contract rerun cases are shaped externally
    Then shape-reuse-unchanged-model-checks: editing intent.md, acceptance.feature or step code each causes a second contract review model call

  Scenario: Contract review with a contradiction is never reused
    When shape-reuse-unchanged-model-checks: the "contract-contradiction" case is shaped externally
    Then shape-reuse-unchanged-model-checks: the contradicting review is not reused and the next submission is reviewed again
