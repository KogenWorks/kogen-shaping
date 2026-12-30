# Kogen shaping resume round

Slug: kogen-shaping-resume-round
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-shaping-resume-round

### Problem
When `kogen intent shape` is stopped by the host (killed, power cut, limit) after several rounds, starting it again begins from round 1 and loses all of them. On 30 Dec 2026 one Studio item lost ten rounds and then nine rounds this way, two hours each time. Each round's files are already saved, but a new start does not use them.

Between the stop and the new start the main branch has usually moved: that item was started on three different base commits in three attempts. So a new base commit must not throw the rounds away.

### Need
- When `kogen intent shape` starts in the same project for the same request text as a run that was stopped, it goes on from the last finished round: with that round's draft files, its feedback and the recorded answers. It prints which round it goes on from.
- When the base commit has moved since, it still goes on from that round, says that the base moved, and runs every check again on the new base. No result of a check from the old base counts for the new one, and nothing is published that has not passed all checks on the new base.
- When the request text differs, or the saved files of the round are missing or damaged, it starts from round 1 and says why.
- A run that finished, was refused for good or ended with a question for a person is not such a stopped run; those behave as today. The same holds for a run that used up its rounds and left its draft behind.

### Acceptance
1. A run stopped by a kill signal after round 3, started again with the same request and base, begins with round 4 and carries round 3's feedback and the recorded answers.
2. The same with a base commit that moved: it begins with round 4, says that the base moved, and all checks run on the new base before anything is published.
3. With another request text it begins with round 1 and names that as the reason.
4. With a damaged saved round it begins with round 1 and names that as the reason.
5. Fresh runs and runs that wait for an answer behave as before, and all existing tests pass without being changed.
6. A run that used up its rounds and left its draft behind, started again with the same request, continues from that left draft exactly as it does today. It is not such a stopped run.
