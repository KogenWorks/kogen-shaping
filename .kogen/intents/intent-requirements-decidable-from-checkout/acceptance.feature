Feature: Intent requirements are decidable from the checkout and the Intent
  This feature exercises Shape's outside-checkout contract review and confirmation, required-literals handling, blocked exit for outside-only requests, and shaper and contract reviewer instructions through the shape package harness.

  Background:
    Given intent-requirements-decidable-from-checkout: the checkout-decidability harness has run

  Scenario: Confirmed outside-checkout requirement refuses publication
    Then intent-requirements-decidable-from-checkout: the confirmed outside-checkout run publishes nothing and refuses quoting the Intent text, naming the outside file and saying how to correct it

  Scenario: Refuted outside-checkout requirement publishes the package
    Then intent-requirements-decidable-from-checkout: the refuted outside-checkout run confirms the finding once and publishes the package

  Scenario: Request naming an outside file in a code span is not refused by required literals
    Then intent-requirements-decidable-from-checkout: the outside-file code-span run publishes without a literal_check refusal while a missing product literal is still refused

  Scenario: Shaper and contract reviewer instructions state checkout-only decidability
    Then intent-requirements-decidable-from-checkout: the shaper and contract reviewer instructions both state that requirements must be decidable from the checkout and the Intent and that the Review reads only the checkout

  Scenario: Request with only an outside file ends without a package
    Then intent-requirements-decidable-from-checkout: the outside-only blocked run ends without publishing a package and names the outside file and says the request must carry the content itself
