Feature: Wrong-implementation time allowance follows the measured correct run
  This feature checks that the wrong-implementation check scales its remaining time allowance from
  the measured duration of the correct implementation's run, still ends a hung wrong implementation
  while keeping finished verdicts, keeps fast projects unchanged, and states the measured run time
  and resulting allowance in its time-cap message.

  Background:
    Given wrong-implementation-time-follows-measured-run: the measured time allowance harness has run

  Scenario: A project with slow runs completes every planned run
    Then wrong-implementation-time-follows-measured-run: all five planned runs complete cleanly with each wrong implementation rejected and no time-cap problem

  Scenario: A run that hangs is still ended
    Then wrong-implementation-time-follows-measured-run: the check ends on time, names the hung wrong implementation as having no completed result, and keeps the verdicts of the finished runs

  Scenario: A project with fast runs is unchanged
    Then wrong-implementation-time-follows-measured-run: the hung wrong implementation is ended within today's 300 second cap and named as having no completed result

  Scenario: The time message states what was measured
    Then wrong-implementation-time-follows-measured-run: the time cap message states the measured time of the correct run and the allowance that followed from it
