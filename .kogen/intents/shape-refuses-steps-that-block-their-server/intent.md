# Shape refuses steps that block their server

Slug: shape-refuses-steps-that-block-their-server
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-refuses-steps-that-block-their-server

### Problem

An acceptance step file can start an in-process HTTP server (`createServer`) and then invoke the program under test against that server with a synchronous child-process call (`spawnSync`, `execFileSync`, or `execSync`). Because the synchronous call blocks the Node event loop, the in-process server cannot answer any request until the child exits, so both deadlock until the step times out. Because step files are written by Shape and protected in Build, the Build cannot repair them.

`shape/stepcheck.go` currently checks undefined and ambiguous steps, step ownership, and time limits, but does not detect an in-process server blocked by a synchronous child-process call in the same step file.

### Need

Extend Shape's step self-check (`shape/stepcheck.go`) to refuse a step file belonging to the Intent being shaped when, inside one function body (including nested functions):

1. A server is opened in the test process: `createServer` is called with a request handler, directly or through a helper function declared in the same file; and
2. Later in the same body, before that server is closed, a blocking child-process call (`spawnSync`, `execFileSync`, or `execSync`) runs, directly or through a helper function declared in the same file; and
3. A value derived from that server reaches the arguments of the blocking call (the server variable itself or a value computed from it such as its address, port, or URL; when the blocking call is in a same-file helper, the value is passed into that helper and reaches the blocking call).

Helper resolution follows calls by bare name, `this`, or `module.exports` to functions declared in the same file only; methods on other objects are not followed.

- Refusal format: one line in the existing step self-check feedback naming the step file, the line of the blocking call, and the line where the server was opened, saying: `the server cannot answer while this call blocks; use spawn or execFile and wait for the child to end`.
- Record the refused item with its file and detail in the existing `step_selfcheck` event.
- Check only step files of the Intent being shaped; never refuse step files of earlier Intents.
- Leave unparseable files to the existing load check.
- Add no repository dependency and no model call (use the Node runtime the step self-check already uses).

Unchanged: existing step self-check rules for undefined steps, ambiguous steps, ownership, and time limits; step files that run blocking child-process calls without an in-process server or pass no server-derived value to them. Earlier Intents are history; existing unit tests stay green.

### Acceptance

Each command runs from the repository root with fixture repositories and test-written step files (no model or network calls), fails on main today, and passes after the change:

1. Direct server + port + `spawnSync` in one step is refused with the file name, both line numbers, the required message, and a `step_selfcheck` event holding the file and detail; same pattern through same-file server and blocking helpers is also refused:
   `test "$(go test ./shape -run '^TestStepSelfCheckRefusesBlockingCallOnInProcessServer$' -count=1 -v | grep -c '^--- PASS: TestStepSelfCheckRefusesBlockingCallOnInProcessServer ')" -eq 1`
2. Non-blocking `spawn` with awaited exit, unrelated `spawnSync` (such as running git), a blocking call after closing the server, a method call on another object whose name matches a file helper, and a file helper that receives the URL for a browser while running an unrelated `spawnSync` all pass:
   `test "$(go test ./shape -run '^TestStepSelfCheckAllowsNonBlockingOrUnrelatedServerSteps$' -count=1 -v | grep -c '^--- PASS: TestStepSelfCheckAllowsNonBlockingOrUnrelatedServerSteps ')" -eq 1`
3. An earlier Intent's step file containing the blocking pattern does not refuse the new package:
   `test "$(go test ./shape -run '^TestStepSelfCheckIgnoresEarlierIntentServerBlocking$' -count=1 -v | grep -c '^--- PASS: TestStepSelfCheckIgnoresEarlierIntentServerBlocking ')" -eq 1`
