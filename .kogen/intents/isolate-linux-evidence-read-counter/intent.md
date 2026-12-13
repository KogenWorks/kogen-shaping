# Isolate Linux evidence read counter

Slug: isolate-linux-evidence-read-counter
Model: not applicable — this corrects a test measurement; the change has no meaningful application state
Acceptance:
- .kogen/intents/isolate-linux-evidence-read-counter/acceptance.feature
- features/steps/isolate-linux-evidence-read-counter__steps.js
- features/steps/isolate-linux-evidence-read-counter__driver/driver_test.go

TestVerifyEvidenceManifestLeavesExcessUnread in the Linux-only test file measures the reads of the synchronous verification with the process-wide `/proc/self/io`, so a read by any other thread inflates the measurement and fails the test falsely. Correct the test only: it measures on its own OS thread, so reads by other threads cannot change either measurement, while an extra read on the measured thread is still detected. Production verification, its limits and the approved drivers are not changed. Nothing is retired: the process-wide counter read in this test is replaced by the per-thread one.

## Decisions
- The measurement test locks its goroutine to its OS thread before the first snapshot, keeps the lock across both snapshots and the verification, reads `/proc/thread-self/io` for both snapshots, and unlocks the thread with a deferred `runtime.UnlockOSThread()` placed right after each lock, so it is unlocked on success and on `t.Fatal`. (evidence: shape/evidence_manifest_reads_linux_test.go) (source: request)
- The test keeps its sparse inputs (manifest truncated to 8 times its limit, listed file truncated to 8 times its limit), both refusal reasons `evidence_oversized_manifest` and `evidence_oversized_file`, its snapshot and manifest byte accounting and its exact limit+1 check. (evidence: shape/evidence_manifest_reads_linux_test.go; shape/evidence_manifest.go) (source: request)
- A competing eight-byte read on another OS thread between the snapshots never inflates either measurement, and an extra read on the measured thread is still detected. Acceptance proves both with the actual test compiled in a private Go overlay (a competing reader thread, and a wrapper that adds an extra read on the calling thread), never by editing the checkout's production file. (evidence: shape/evidence_manifest_reads_linux_test.go; shape/evidence_manifest_test.go; features/steps/bound-evidence-reads-before-allocation__steps.js) (source: request)
- The measurement stays in `shape/evidence_manifest_reads_linux_test.go`, whose `_linux_test.go` suffix keeps it Linux-only, so procfs is not required on macOS; no other Shape test file reads procfs. (decision: D4, round 1) (evidence: shape/evidence_manifest_reads_linux_test.go) (source: request)
- Production verification, its limits and the approved drivers stay unchanged: `shape/evidence_manifest.go` and the bound-evidence-reads-before-allocation steps and driver keep their bytes. The test gains no comment, fallback or option. (decision: D5, round 1) (evidence: shape/evidence_manifest.go; features/steps/bound-evidence-reads-before-allocation__steps.js) (source: request)
- No hard limits: every new asynchronous acceptance step and hook disables the inherited Cucumber deadline with `{timeout: -1}`, and the child processes they start carry no deadline. (decision: D6, round 1) (evidence: features/steps/control-loads-step-module-paths__steps.js) (source: request)
- The Linux measurement test locks its goroutine to its OS thread across both snapshots and the verification, reads /proc/thread-self/io, and unlocks by defer. (decision: D1, round 1) (evidence: shape/evidence_manifest_reads_linux_test.go) (assumption: A scratch run showed the isolated test passing with a competing eight-byte reader thread; goroutine migration without the lock is probabilistic, so the lock is checked statically.) (source: request)
- Acceptance proves isolation with the actual test in a private Go overlay (competing reader thread; extra read wrapper); production files stay untouched. (decision: D2, round 1) (evidence: shape/evidence_manifest_reads_linux_test.go; shape/evidence_manifest_test.go; features/steps/bound-evidence-reads-before-allocation__steps.js) (assumption: Overlay compile time depends on the Go build cache of the acceptance host.) (source: request)
- New asynchronous steps and hooks use {timeout: -1}; child processes carry no deadline. (decision: D3, round 1) (evidence: features/steps/control-loads-step-module-paths__steps.js) (assumption: none) (source: request)

## Source comparison
- Addressed: Problem — the false failures of the process-wide read counter are removed by D1 and proven by the Competing read on another OS thread scenario, which fails on the unchanged process-wide test.
- Addressed: Wanted 1 — per-thread isolation with a locked and reliably unlocked OS thread, kept sparse inputs, both error reasons, accounting and exact limit+1 checks (D1, D2; scenarios Thread lock in the measurement test and Existing inputs and refusal reasons).
- Addressed: Wanted 2 — the competing eight-byte read and the extra measured-thread read, Linux-only file name kept (D3, D4; scenarios Competing read on another OS thread and Extra read on the measured thread). Negative controls use the actual test file with a private Go overlay.
- Addressed: Wanted 3 — every new helper is declared under Acceptance, new asynchronous steps and the teardown hook disable inherited deadlines and no child deadline is set (D6).
- Addressed: Not wanted — no comments, fallbacks or options are added (D5; scenario No comments added).
- Addressed: Room decisions in the request — no hard limits applies through D6; the modules-before-library and no AGENTS.md or GEMINI.md decisions need no change because no library and no such file is added.
- Omitted: no requested behavior. Conflicting: none. Superseded: only the process-wide `/proc/self/io` read in this test.

## Tests
- Competing read on another OS thread cannot inflate either measurement: the Competing read on another OS thread scenario runs the actual test with a reader thread reading eight bytes in a loop (regression)
- An extra read on the measured thread is still detected: the Extra read on the measured thread scenario runs the actual test with an extra eight-byte read added to the verification call (regression)
- Sparse inputs, both refusal reasons, accounting and exact limit+1 are kept: the Existing inputs and refusal reasons scenario (regression)
- The OS thread is locked across both snapshots and unlocked by defer: the Thread lock in the measurement test scenario (regression)
- Production, limits, approved drivers and Linux-only placement are unchanged and no comment is added: the Test-only change and No comments added scenarios (regression)

## Feasibility
- The Linux environment of this shaping provides `/proc/thread-self/io` with `rchar`; scratch runs of the final observer bytes accepted the isolated test (good) and rejected the process-wide and the eight-byte-tolerant tests (bad), six times in a row without flakiness.
- evidence: {"id":"thread-read-observer","kind":"observer","inputs":["features/steps/isolate-linux-evidence-read-counter__steps.js","features/steps/isolate-linux-evidence-read-counter__driver/driver_test.go",".kogen/intents/isolate-linux-evidence-read-counter/fixtures/good_test.go.txt",".kogen/intents/isolate-linux-evidence-read-counter/fixtures/process_wide_test.go.txt",".kogen/intents/isolate-linux-evidence-read-counter/fixtures/loose_test.go.txt"],"observers":["features/steps/isolate-linux-evidence-read-counter__steps.js","features/steps/isolate-linux-evidence-read-counter__driver/driver_test.go"],"checks":[{"name":"good","command":"node features/steps/isolate-linux-evidence-read-counter__steps.js good","exit":0,"output":"observer accepted isolated measurement\n"},{"name":"bad","command":"node features/steps/isolate-linux-evidence-read-counter__steps.js bad","exit":1,"output":"observer rejected process-wide and loose measurements\n"}]}
