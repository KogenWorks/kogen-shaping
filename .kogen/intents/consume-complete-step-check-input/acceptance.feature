Feature: Consume the complete step check input
  This feature checks that kogen-shaping resolves the verification module that reads the whole
  step check input, that both consumer tests state what Shaping relies on from it, and that the
  resolved reader loads a packet a nonblocking pipe delivers in pieces. It runs offline.

  Scenario: Shaping resolves the requested module versions
    Then consume-complete-step-check-input: go.mod requires exactly these modules and no replace
      | module                                | version                                |
      | github.com/KogenAI/kogen-build        | v0.0.0-20261130213054-f1eed99b19bf     |
      | github.com/KogenAI/kogen-coordinator  | v0.0.0-20261205094133-18e97635fac2     |
      | github.com/KogenAI/kogen-executor     | v0.0.0-20261111115604-e41db3d2d2e4     |
      | github.com/KogenAI/kogen-loop         | v0.0.0-20261111104243-16bc90355dfb     |
      | github.com/KogenAI/kogen-verification | v0.0.0-20261213204150-199a422d1256     |
      | github.com/KogenAI/kogen-review       | v0.0.0-20261113154643-47c694035e56     |
      | golang.org/x/text                     | v0.43.0                                |
    And consume-complete-step-check-input: go.sum holds the checksums of "github.com/KogenAI/kogen-verification" at "v0.0.0-20261213204150-199a422d1256"
    And consume-complete-step-check-input: go.sum holds the checksums of "github.com/KogenAI/kogen-coordinator" at "v0.0.0-20261205094133-18e97635fac2"

  Scenario: Read a whole packet
    Given consume-complete-step-check-input: a step file with source
      """javascript
      const { Given } = require('@cucumber/cucumber');
      Given('résumé ✓ step', function () {});
      """
    And consume-complete-step-check-input: the step texts
      """json
      ["résumé ✓ step", "unmatched ✓ phrase"]
      """
    And consume-complete-step-check-input: the packet is delivered whole
    Then consume-complete-step-check-input: RunStepScript from the resolved module returns loaded true and one result
      """json
      {"loads":[{"file":"candidate.js","error":""}],"defs":[{"file":"candidate.js","pattern":"résumé ✓ step","used":true}],"steps":[{"text":"résumé ✓ step","count":1},{"text":"unmatched ✓ phrase","count":0}]}
      """

  Scenario: Read a packet split inside a multibyte character
    Given consume-complete-step-check-input: a step file with source
      """javascript
      const { Given } = require('@cucumber/cucumber');
      Given('résumé ✓ step', function () {});
      """
    And consume-complete-step-check-input: the step texts
      """json
      ["résumé ✓ step", "unmatched ✓ phrase"]
      """
    And consume-complete-step-check-input: the packet is delivered split
    Then consume-complete-step-check-input: RunStepScript from the resolved module returns loaded true and one result
      """json
      {"loads":[{"file":"candidate.js","error":""}],"defs":[{"file":"candidate.js","pattern":"résumé ✓ step","used":true}],"steps":[{"text":"résumé ✓ step","count":1},{"text":"unmatched ✓ phrase","count":0}]}
      """

  Scenario: Both consumer tests pass with the resolved module
    Then consume-complete-step-check-input: the consumer tests "TestRunStepScript" and "TestReadinessFeasibilityObligations" pass with "github.com/KogenAI/kogen-verification" resolved at "v0.0.0-20261213204150-199a422d1256"

  Scenario: TestRunStepScript states what Shaping relies on from the step check
    Then consume-complete-step-check-input: the consumer test "TestRunStepScript" fails for each changed verification module
      | change                                               |
      | the invocation marker is empty                       |
      | the texts are missing from the input                 |
      | a result line with the fixed old prefix is accepted  |
      | the noise before the result line is not skipped      |
      | the loads of the result are dropped                  |
      | the step matches of the result are dropped           |
      | a missing executable gives no load error             |
      | the cancellation of the caller is not returned       |

  Scenario: TestReadinessFeasibilityObligations states the mismatch line and its classification
    Then consume-complete-step-check-input: the consumer test "TestReadinessFeasibilityObligations" fails for each changed verification module
      | change                                                   |
      | the mismatch line does not lead with the actual outcome  |
      | the mismatch line leaves out the actual output           |
      | the mismatch is refused in another class                 |
