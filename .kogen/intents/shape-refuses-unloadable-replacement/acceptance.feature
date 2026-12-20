Feature: Refuse unloadable step file replacements during Shape
  This feature verifies that Shape loads each replaced step file from the replacement bytes in a scratch copy with every replacement applied, refuses unloadable replacements before approval with actionable feedback, and leaves non-step replacements and unavailable-tool environments unaffected.

  Scenario: Syntax error in replaced step file is refused and a loadable resubmission ends ready
    Given shape-refuses-unloadable-replacement: the supplied scripted Shape observer is available
    When shape-refuses-unloadable-replacement: the scripted shapings run with real Node and Cucumber
    Then shape-refuses-unloadable-replacement: the "syntax-and-fix" refusal starts with "replacement does not load:", says nothing was published, and names "features/steps/old-calc__steps.js", line 3, and "SyntaxError: await is only valid in async functions"
    And shape-refuses-unloadable-replacement: the "syntax-and-fix" case reaches the shaper and accepts a loadable resubmission with exit 0 and no "replacement does not load:" text

  Scenario: Replaced step file that throws on load is refused
    Given shape-refuses-unloadable-replacement: the supplied scripted Shape observer is available
    When shape-refuses-unloadable-replacement: the scripted shapings run with real Node and Cucumber
    Then shape-refuses-unloadable-replacement: the "throws-on-load" refusal starts with "replacement does not load:", says nothing was published, and names "features/steps/old-calc__steps.js", line 2, and "Cannot find module './missing-helper'"
    And shape-refuses-unloadable-replacement: the "throws-on-load" case does not publish the package

  Scenario: Coupled helper replacements, non-step replacements, and unavailable tools behave as specified
    Given shape-refuses-unloadable-replacement: the supplied scripted Shape observer is available
    When shape-refuses-unloadable-replacement: the scripted shapings run with real Node and Cucumber
    Then shape-refuses-unloadable-replacement: the "coupled-helper" case ends ready with exit 0 and no "replacement does not load:" text
    And shape-refuses-unloadable-replacement: the "non-step-replacement" case ends ready with exit 0 and no "replacement does not load:" text
    And shape-refuses-unloadable-replacement: the "unavailable-tools" case ends ready with exit 0 and no "replacement does not load:" text
