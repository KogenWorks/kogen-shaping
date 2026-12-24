Feature: A starved control run is repeated alone
  This feature checks the parcel-label fixture, whose steps take one lock kept outside the run's
  copy. In a batch drops-postcode holds the lock longer than the other runs wait for it.

  Background:
    Given starved-control-run-is-repeated-alone: the parcel-label harness is built

  Scenario: Only the solo result of a starved run counts
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name" on 8 processors
    Then starved-control-run-is-repeated-alone: the check is clean
    And starved-control-run-is-repeated-alone: the control evidence of "drops-postcode" has the failed step "Then parcel-label: the label shows the postcode 10115"
    And starved-control-run-is-repeated-alone: the control evidence of "swaps-name" has the failed step "Then parcel-label: the label names Ada Lovelace"

  Scenario: The starved run is repeated after both batch runs have ended
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name" on 8 processors
    Then starved-control-run-is-repeated-alone: "drops-postcode" ran 1 time
    And starved-control-run-is-repeated-alone: "swaps-name" ran 2 times
    And starved-control-run-is-repeated-alone: the first runs of "drops-postcode" and "swaps-name" overlapped
    And starved-control-run-is-repeated-alone: the second run of "swaps-name" started after the run of "drops-postcode" had ended

  Scenario: The event keeps the batch result and the solo result
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name" on 8 processors
    Then starved-control-run-is-repeated-alone: the control evidence of "swaps-name" has the failed step "Then parcel-label: the label names Ada Lovelace"
    And starved-control-run-is-repeated-alone: the event also records that "swaps-name" failed at "Given parcel-label: the label printer is free"

  Scenario: A run that fails a Before hook is repeated only when it had company
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name,never-boots" on 8 processors
    Then starved-control-run-is-repeated-alone: "never-boots" ran 2 times
    And starved-control-run-is-repeated-alone: the event records "never-boots" failing at "a hook" in both of its runs
    And starved-control-run-is-repeated-alone: the draft is refused with exactly these lines:
      """
      - town stays on the label (kept) | request: town | problem: wrong implementation "never-boots" fails scenario "Label shows the town" at "a hook", not at "Then parcel-label: the label shows the town Berlin"
      """
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name,never-boots" on 1 processor
    Then starved-control-run-is-repeated-alone: "never-boots" ran 1 time
    And starved-control-run-is-repeated-alone: the draft is refused with exactly these lines:
      """
      - town stays on the label (kept) | request: town | problem: wrong implementation "never-boots" fails scenario "Label shows the town" at "a hook", not at "Then parcel-label: the label shows the town Berlin"
      """

  Scenario: A starved run that passes alone is refused as passing and solo runs do not overlap
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,late-label,never-boots" on 8 processors
    Then starved-control-run-is-repeated-alone: the draft is refused with exactly these lines:
      """
      - name stays on the label (kept) | request: recipient name | problem: wrong implementation "late-label" passes scenario "Label shows the recipient name"
      - town stays on the label (kept) | request: town | problem: wrong implementation "never-boots" fails scenario "Label shows the town" at "a hook", not at "Then parcel-label: the label shows the town Berlin"
      """
    And starved-control-run-is-repeated-alone: "late-label" ran 2 times
    And starved-control-run-is-repeated-alone: "never-boots" ran 2 times
    And starved-control-run-is-repeated-alone: the second runs of "late-label" and "never-boots" did not overlap

  Scenario: A starved run whose property is already covered is not repeated
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name,drops-country" on 8 processors
    Then starved-control-run-is-repeated-alone: the check is clean
    And starved-control-run-is-repeated-alone: "swaps-name" ran 2 times
    And starved-control-run-is-repeated-alone: "drops-country" ran 1 time

  Scenario: Repeats wait for every batch and a batch of one is not repeated
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name,never-boots" on 2 processors
    Then starved-control-run-is-repeated-alone: "never-boots" ran 1 time
    And starved-control-run-is-repeated-alone: "swaps-name" ran 2 times
    And starved-control-run-is-repeated-alone: the second run of "swaps-name" started after the run of "never-boots" had ended

  Scenario: A batch near the time cap does not cut the repeat off
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name" on 8 processors with a batch of 200 seconds and a repeat of 100 seconds
    Then starved-control-run-is-repeated-alone: the check is clean
    And starved-control-run-is-repeated-alone: "swaps-name" ran 2 times
    When starved-control-run-is-repeated-alone: Shape checks the parcel-label controls "drops-postcode,swaps-name" on 8 processors with a batch of 200 seconds and a repeat of 1000 seconds
    Then starved-control-run-is-repeated-alone: "swaps-name" ran 2 times
    And starved-control-run-is-repeated-alone: the draft is refused by the time cap and no line names the step "Given parcel-label: the label printer is free"
