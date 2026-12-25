Feature: Shape checks silencing on controls.json correct implementation
  This feature runs real shapings and check_package calls in package shape with a fixture Git
  repository containing .credo.exs and lib/a.ex and a scripted shaper.

  Background:
    Given shape-silencing-on-correct-control: the shape package is compiled with its scripted shaper

  Scenario: Unpermitted lint-configuration patch in controls.correct stops Shape
    When shape-silencing-on-correct-control: the "unpermitted-lint-config" journey runs
    Then shape-silencing-on-correct-control: shaping ends blocked with exit 1 and nothing published
    And shape-silencing-on-correct-control: stdout contains "shape/silencing_permission_required"
    And shape-silencing-on-correct-control: stdout contains ".credo.exs"
    And shape-silencing-on-correct-control: stdout contains "This change edits the lint configuration .credo.exs:"

  Scenario: Permitted lint-configuration edit in controls.correct publishes
    When shape-silencing-on-correct-control: the "permitted-lint-config" journey runs
    Then shape-silencing-on-correct-control: the shaping publishes with exit 0

  Scenario: Stray silencing comment in controls.correct refuses round 1 and publishes round 2
    When shape-silencing-on-correct-control: the "stray-comment" journey runs
    Then shape-silencing-on-correct-control: round 1 is refused at gate "silencing" with "controls.json correct implementation:" and "lib/a.ex"
    And shape-silencing-on-correct-control: the shaping publishes with exit 0

  Scenario: Request-permitted lint-configuration edit missing from intent.md refuses without aborting
    When shape-silencing-on-correct-control: the "missing-in-intent" journey runs
    Then shape-silencing-on-correct-control: round 1 is refused at gate "silencing" with "This change edits the lint configuration .credo.exs: enable strict check."
    And shape-silencing-on-correct-control: the shaping publishes with exit 0

  Scenario: Silences in controls.json wrong implementations are not compared
    When shape-silencing-on-correct-control: the "wrong-ignored" journey runs
    Then shape-silencing-on-correct-control: the shaping publishes with exit 0

  Scenario: check_package reports silencing comments and unpermitted lint-configuration edits in controls.correct
    When shape-silencing-on-correct-control: the "check-package" journey runs
    Then shape-silencing-on-correct-control: check_package reports "[silencing]" with "controls.json correct implementation:", "lib/a.ex", and ".credo.exs"
