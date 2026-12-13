Feature: Isolate the Linux evidence read counter
  This feature measures the synchronous evidence verification on its own OS thread, so reads
  by other threads cannot change the measurement while reads by the measured thread still do.

  Scenario: Competing read on another OS thread
    Given isolate-linux-evidence-read-counter: Linux per-thread read counters are available
    Then isolate-linux-evidence-read-counter: the measurement test passes while another OS thread keeps reading eight bytes

  Scenario: Extra read on the measured thread
    Given isolate-linux-evidence-read-counter: Linux per-thread read counters are available
    Then isolate-linux-evidence-read-counter: the measurement test rejects an extra eight-byte read on its own thread

  Scenario: Existing inputs and refusal reasons
    Given isolate-linux-evidence-read-counter: Linux per-thread read counters are available
    Then isolate-linux-evidence-read-counter: the measurement test keeps its sparse inputs of 524288 and 8388608 bytes and its refusal reasons

  Scenario: Thread lock in the measurement test
    Then isolate-linux-evidence-read-counter: the measurement test locks its OS thread across both snapshots and unlocks it by defer

  Scenario: Test-only change
    Then isolate-linux-evidence-read-counter: production verification, limits and approved drivers are unchanged
      """
      {"shape/evidence_manifest.go":"642e9d8c803a7954d1bd45800230df70a1f80df86bfc43bebde7d357705198c0","features/steps/bound-evidence-reads-before-allocation__steps.js":"df0c316c37c151314a9c4076bff7f2ac9642c2b9f5c83e8244124140cc8dfb0c","features/steps/bound-evidence-reads-before-allocation__driver/probe_test.go":"c38815dbcf536d615c85672760ddbbc9704122c65a849eb1bf03d59085c6a62a"}
      """

  Scenario: No comments added
    Then isolate-linux-evidence-read-counter: the measurement test adds no comment
