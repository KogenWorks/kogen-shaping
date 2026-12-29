# Shape confirms a check failure

Slug: shape-confirms-a-check-failure
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-confirms-a-check-failure

### Problem

In `shape/static.go` (`evaluateResult`), Shape blames a shaped package for a configured check's failure after one run with the package and one run without it. A flaky pre-existing test can fail the first run and pass the base run by chance; Shape then records the check as `attributable` at once and refuses a valid package, even when the check output names no shaped file.

In recorded Shapes where static refusal was attributed to the package, 8 named a shaped file and a line in it while 5 named none (including the false flaky-test refusal). Repeating only when no shaped file is named catches the flaky refusal and adds zero runs to located failures.

### Need

When a configured check's output names no shaped file, blame the package only if it fails with the package twice. When such a check exits non-zero with the package and 0 without it (whether the base run ran now or was reused from storage), Shape runs it once more on the submitted bytes before judging:

- The second run sees the submitted bytes again: the same files, bytes, and modes outside ignored paths as the first run had. Whatever the first run or base run rewrote or added there is restored or removed first.
- If the second run exits 0: record the check as passed, reuse it like any pass, do not refuse the submission, record that it failed once and passed on a second run, and print `kogen: static check NAME failed once (exit N) and passed on a second run of the same files: not refused`.
- If the second run exits non-zero (failure, timeout, or unavailable): record the check as attributable as today, with the second run's output in the feedback.
- A check whose output names a shaped file (as the record's paths already tell) is refused on the first failure with no further run.
- The retry decision depends only on exit statuses and whether a shaped file is named, and the second run is judged by exit status alone (never by words or test names in output).
- At most one extra run per check and submission.
- A check whose first run timed out keeps today's timeout handling (its repeat alone decides, with no further run).
- A check that also fails without the package is judged as today with no extra run.
- Update the run count expectation in the static-refusal case of `TestStaticChecksOverlapModelChecks` to reflect the confirming second run when no shaped file is named.

Unchanged: base run and stored base result reuse, attribution when the base run fails too, timeout handling, pass reuse for the same candidate tree, and approval's use of the same static gate. Earlier Intents are history; existing unit tests stay green.

### Acceptance

Each command runs from the repository root through the real Shape entry point with a scripted shaper and a configured check that counts its runs (no model or network calls), fails on main today, and passes after the change:

1. Check names no shaped file, fails on run 1 with the package, passes without it, and passes on run 2 with it: package is published without static refusal, the not-refused line appears, and the check ran twice with the package and once without:
   `test "$(go test ./shape -run '^TestStaticCheckConfirmsUnlocatedFailureAndPassesOnSecondRun$' -count=1 -v | grep -c '^--- PASS: TestStaticCheckConfirmsUnlocatedFailureAndPassesOnSecondRun ')" -eq 1`
2. Check names no shaped file, fails on both runs with the package, and passes without it: submission is refused with the check's name and second-run output, and nothing is published:
   `test "$(go test ./shape -run '^TestStaticCheckRefusesWhenSecondRunAlsoFails$' -count=1 -v | grep -c '^--- PASS: TestStaticCheckRefusesWhenSecondRunAlsoFails ')" -eq 1`
3. A check that passes on run 1 runs once; a check that fails both with and without the package gets no extra run; a check whose output names a shaped file runs once with the package and is refused at once:
   `test "$(go test ./shape -run '^TestStaticCheckNoExtraRunForPassBaseFailOrLocated$' -count=1 -v | grep -c '^--- PASS: TestStaticCheckNoExtraRunForPassBaseFailOrLocated ')" -eq 1`
4. A check that rewrites a shaped step file to remove a bad token, prints no path, exits 1, and passes without the package: the second run sees the original submitted bytes again, fails again, and refuses the submission:
   `test "$(go test ./shape -run '^TestStaticCheckSecondRunRestoresSubmittedBytes$' -count=1 -v | grep -c '^--- PASS: TestStaticCheckSecondRunRestoresSubmittedBytes ')" -eq 1`
