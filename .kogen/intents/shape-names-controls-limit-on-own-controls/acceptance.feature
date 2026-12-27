Feature: Shape names the controls limit for its own controls file
  This feature runs this module's real Shape command with a scripted shaper on a made-up
  Intent add-garden-map, a map page plus ten plant pictures. An earlier submission with a
  valid intent.md, acceptance.feature and step file and an empty-object controls.json is
  refused only later and stays on disk. A blocked report then exits 1 without an error.

  Scenario: A report on the own controls file names the controls limit once the file is on disk
    Given shape-names-controls-limit-on-own-controls: the shaper first reports ".kogen/intents/add-garden-map/controls.json" blocked before any file is submitted
    And shape-names-controls-limit-on-own-controls: an earlier submission of the run writes the add-garden-map draft to disk
    When shape-names-controls-limit-on-own-controls: the shaper reports ".kogen/intents/add-garden-map/controls.json" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: the report made before any file was submitted was refused as not protected
    And shape-names-controls-limit-on-own-controls: Shape exits 1 with the controls limit answer for the reason "the pictures cannot be written as text"

  Scenario: Other own draft files listed beside the controls file keep the controls limit answer
    Given shape-names-controls-limit-on-own-controls: an earlier submission of the run writes the add-garden-map draft to disk
    When shape-names-controls-limit-on-own-controls: the shaper reports ".kogen/intents/add-garden-map/intent.md, features/steps/add-garden-map__steps.js, .kogen/intents/add-garden-map/controls.json" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with the controls limit answer for the reason "the pictures cannot be written as text"
    When shape-names-controls-limit-on-own-controls: the shaper reports ".kogen/intents/add-garden-map/intent.md" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with a protected conflict naming only ".kogen/intents/add-garden-map/intent.md" for the reason "the pictures cannot be written as text"

  Scenario: A project-protected file beside the own controls file is named alone
    Given shape-names-controls-limit-on-own-controls: the project protects "settings/*.cfg"
    And shape-names-controls-limit-on-own-controls: an earlier submission of the run writes the add-garden-map draft to disk
    When shape-names-controls-limit-on-own-controls: the shaper reports ".kogen/intents/add-garden-map/controls.json, settings/check.cfg" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with a protected conflict naming only "settings/check.cfg" for the reason "the pictures cannot be written as text"
    When shape-names-controls-limit-on-own-controls: the shaper reports "settings/check.cfg" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with a protected conflict naming only "settings/check.cfg" for the reason "the pictures cannot be written as text"
    When shape-names-controls-limit-on-own-controls: the shaper reports ".kogen/project.yaml, .kogen/intents/add-garden-map/controls.json" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with a protected conflict naming only ".kogen/project.yaml" for the reason "the pictures cannot be written as text"

  Scenario: A configured protect pattern keeps the controls file protected
    Given shape-names-controls-limit-on-own-controls: the project protects ".kogen/intents/add-garden-map/controls.json"
    And shape-names-controls-limit-on-own-controls: an earlier submission of the run writes the add-garden-map draft to disk
    When shape-names-controls-limit-on-own-controls: the shaper reports ".kogen/intents/add-garden-map/intent.md, .kogen/intents/add-garden-map/controls.json" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with a protected conflict naming only ".kogen/intents/add-garden-map/controls.json" for the reason "the pictures cannot be written as text"
    When shape-names-controls-limit-on-own-controls: the shaper reports ".kogen/intents/add-garden-map/controls.json" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with a protected conflict naming only ".kogen/intents/add-garden-map/controls.json" for the reason "the pictures cannot be written as text"

  Scenario: A file outside the checkout beside the own controls file gives both answers
    Given shape-names-controls-limit-on-own-controls: an earlier submission of the run writes the add-garden-map draft to disk
    When shape-names-controls-limit-on-own-controls: the shaper reports "/home/gardener/map.png, .kogen/intents/add-garden-map/controls.json" blocked because "the pictures cannot be written as text"
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with the outside checkout answer for "/home/gardener/map.png" and then the controls limit answer for the reason "the pictures cannot be written as text"

  Scenario: A silencing permission beside the own controls file gives both answers
    Given shape-names-controls-limit-on-own-controls: an earlier submission of the run writes the add-garden-map draft to disk
    When shape-names-controls-limit-on-own-controls: the shaper reports ".credo.exs, .kogen/intents/add-garden-map/controls.json" blocked because "This change edits the lint configuration .credo.exs: allow long map data."
    Then shape-names-controls-limit-on-own-controls: Shape exits 1 with the silencing permission answer for ".credo.exs" and then the controls limit answer for the reason "This change edits the lint configuration .credo.exs: allow long map data."
