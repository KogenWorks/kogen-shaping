Feature: Shape Quint models into spec/quint/
  # model: none — the change concerns which paths are written and checked, with no new state, ordering or concurrency
  # "Existing `.kogen/intents/<slug>/acceptance.feature` commit behavior remains unchanged (owned by `kogen-coordinator`)."

  Scenario: Shaping writes the canonical model and feature spec in place
    Given shaping-quint-into-spec-quint-v2: a project with the model "spec/quint/counter.qnt"
    When shaping-quint-into-spec-quint-v2: a stateful change is shaped that rewrites "spec/quint/counter.qnt" and adds "spec/features/counter.feature"
    Then shaping-quint-into-spec-quint-v2: shaping exits 0 and both files hold the submitted text
    And shaping-quint-into-spec-quint-v2: a submission with an ill-typed "spec/quint/counter.qnt" is refused naming that file
    And shaping-quint-into-spec-quint-v2: a submission with an unparseable "spec/features/counter.feature" is refused naming that file

  Scenario: Refinement updates the canonical model and feature spec in place
    Given shaping-quint-into-spec-quint-v2: a ready Intent in a project with "spec/quint/counter.qnt" and "spec/features/counter.feature"
    When shaping-quint-into-spec-quint-v2: a refinement rewrites both spec files
    Then shaping-quint-into-spec-quint-v2: the refinement exits 0 and both files hold the refined text

  Scenario: Intent scoring typechecks the canonical models
    Given shaping-quint-into-spec-quint-v2: an Intent with the ill-typed "spec/quint/broken.qnt", the well-typed "spec/quint/good.qnt" and an ill-typed model.qnt in its own folder
    When shaping-quint-into-spec-quint-v2: the Intent is scored
    Then shaping-quint-into-spec-quint-v2: the only "model-typecheck" miss names "spec/quint/broken.qnt"

  Scenario: The shaper and the refiner are told to write the canonical paths
    Given shaping-quint-into-spec-quint-v2: the requests sent to the model by shaping and by refinement are recorded
    Then shaping-quint-into-spec-quint-v2: both name "spec/quint/*.qnt" and "spec/features/*.feature"
    And shaping-quint-into-spec-quint-v2: neither names "model.qnt"

  Scenario: The acceptance feature is still published uncommitted
    Given shaping-quint-into-spec-quint-v2: a project with the model "spec/quint/counter.qnt"
    When shaping-quint-into-spec-quint-v2: a stateful change is shaped that rewrites "spec/quint/counter.qnt" and adds "spec/features/counter.feature"
    Then shaping-quint-into-spec-quint-v2: the Intent's acceptance.feature is written, not staged, and HEAD has not moved
