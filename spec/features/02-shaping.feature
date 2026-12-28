Feature: Shaping a request

  @SHP-1
  Scenario: A valid submission is published as submitted
    Given a signed-in project
    And the shaper proposes files before submitting the package
    When the request is shaped from the working directory
    Then shaping exits 0
    And the package files hold exactly the submitted text
    And no other file of the checkout changed
    Given a signed-in project
    And the shaper submits the package
    When the request is shaped from a relative project path
    Then shaping exits 0
    And the user is told "Scenarios: 2 (2 fail now, 0 pass now)"
    And the package files hold exactly the submitted text
    And no other file of the checkout changed
    Given a signed-in project
    And the shaper submits a package with unusual bytes
    And the request is given as a file
    When the request is shaped
    Then shaping exits 0
    And the package files hold exactly the submitted text
    And no other file of the checkout changed

  @SHP-2
  Scenario: Publishing does not approve
    Given a signed-in project
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 0
    And the package files hold exactly the submitted text
    And no approval exists
    When preflight runs
    Then preflight is blocked by "approval_changed"
    Given a refused draft with a stale approval
    And the stale approval names an earlier commit
    And the earlier approval is noted
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 0
    And no approval exists
    And the archived approval is the earlier one byte for byte
    Given a refused draft with a stale approval
    And the earlier approval is noted
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped
    Then shaping exits 5
    When the answer "1: a" is shaped
    Then shaping exits 0
    And no approval exists
    And the archived approval is the earlier one byte for byte
    Given a refused draft with a stale approval
    And the earlier approval is noted
    And the shaper reads once, asks in two rounds and then submits unread
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 5
    When the answer "1: b" is shaped
    Then shaping exits 0
    And no approval exists
    And the archived approval is the earlier one byte for byte
    And all 3 context receipts of kind "shape" carry the digest of the original request
    Given a signed-in project
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 0
    And no approval exists
    When preflight runs
    Then preflight is blocked by "approval_changed"

  @SHP-3
  Scenario: A shaper that inspected nothing publishes nothing
    Given a signed-in project
    And the shaper uses every tool but the reading ones and then submits
    When the request is shaped
    Then shaping exits 1
    And every submission was answered with "shape/uninspected"
    And no intent is published
    Given a signed-in project
    And the shaper proposes the package unread, asks a question and then submits unread
    When the request is shaped
    Then shaping exits 5
    When the answer "1: a" is shaped
    Then shaping exits 1
    And every submission was answered with "shape/uninspected"
    And no intent is published
    Given a signed-in project
    And the shaper calls only "read_file" before it asks a question
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 0
    Given a signed-in project
    And the shaper calls only "list_files" before it asks a question
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 0
    Given a signed-in project
    And the shaper calls only "search_text" before it asks a question
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 0
    Given a signed-in project
    And the shaper reads once, asks in two rounds and then submits unread
    When the request is shaped
    And the answer "1: a" is shaped
    And the answer "1: b" is shaped
    Then shaping exits 0
    Given a signed-in project
    And the shaper asks in two rounds and then submits unread
    When the request is shaped
    And the answer "1: a" is shaped
    And the answer "1: b" is shaped
    Then shaping exits 1
    And every submission was answered with "shape/uninspected"
    And no intent is published
    Given a signed-in project
    And the shaper calls only "list_files" before it submits
    When the request is shaped
    Then shaping exits 0
    Given a signed-in project
    And the shaper calls only "search_text" before it submits
    When the request is shaped
    Then shaping exits 0

  @SHP-4
  Scenario: A provider failure publishes nothing
    Then every provider failure of the first model request exits 4 as "provider_failed" and publishes nothing
    And every provider failure after the shaper proposed files exits 4 as "provider_failed" and publishes nothing
    And every provider failure after an answered question exits 4 as "provider_failed" and publishes nothing
    And every provider failure of the "submit_question_check" check exits 4 as "provider_failed" with no ready pass or approval
    And every provider failure of the "submit_decision_check" check exits 4 as "provider_failed" with no ready pass or approval
    And every provider failure of the "submit_literal_check" check exits 4 as "provider_failed" with no ready pass or approval
    And every provider failure of the "submit_contract_review" check exits 4 as "provider_failed" with no ready pass or approval
    And every provider failure of the "submit_example_check" check exits 4 as "provider_failed" with no ready pass or approval

  @SHP-5
  Scenario: A stalled model wait expires after thirty minutes
    Given a signed-in project
    And the provider stalls
    When the request is shaped
    Then shaping exits 4
    And shaping is refused as "provider_failed"
    And no intent is published
    And the user is told the wait exceeded 30 minutes
    And one response budget of "30 minutes" is recorded
    Given a signed-in project
    And the provider drops after 20 minutes before submitting the package
    When the request is shaped
    Then shaping exits 0
    And one response budget of "30 minutes" is recorded
    Given a signed-in project
    And the provider drops after 29 minutes and 59 seconds before submitting the package
    When the request is shaped
    Then shaping exits 0
    And one response budget of "30 minutes" is recorded
    Given a signed-in project
    And the provider stalls after the shaper proposed files
    When the request is shaped
    Then shaping exits 4
    And shaping is refused as "provider_failed"
    And no intent is published
    And the user is told the wait exceeded 30 minutes
    And one response budget of "30 minutes" is recorded
    Given a signed-in project
    And the provider stalls after an answered question
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 4
    And shaping is refused as "provider_failed"
    And no intent is published
    And the user is told the wait exceeded 30 minutes
    And each of the two runs recorded one response budget of "30 minutes"

  @SHP-6
  Scenario: The published result counts what fails now
    Given a signed-in project whose acceptance already passes
    And the shaper submits the package
    When the request is shaped
    Then the user is told "Scenarios: 2 (0 fail now, 2 pass now)"
    Given a signed-in project whose acceptance has one failing and one passing scenario
    And the shaper submits the package
    When the request is shaped
    Then the user is told "Scenarios: 2 (1 fail now, 1 pass now)"
    Given a signed-in project whose three scenarios have two failing and one passing
    And the shaper submits the three-scenario package
    When the request is shaped
    Then the user is told "Scenarios: 3 (2 fail now, 1 pass now)"

  @SHP-7
  Scenario: Shaping needs an acceptance runner before any model call
    Given a signed-in project without an acceptance command
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 3
    And shaping is refused in class "environment" as "acceptance_unconfigured"
    And the model was never asked
    Given a signed-in project with an empty acceptance command
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 3
    And shaping is refused in class "environment" as "acceptance_unconfigured"
    And the model was never asked
    Given a signed-in project with a blank acceptance command
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 3
    And shaping is refused in class "environment" as "acceptance_unavailable"
    And the model was never asked
    Given a ready draft without an acceptance command
    When the package is revised under its current hash
    Then shaping exits 3
    And shaping is refused in class "environment" as "acceptance_unconfigured"
    And the model was never asked
    Given a ready draft with an empty acceptance command
    When the package is revised under its current hash
    Then shaping exits 3
    And shaping is refused in class "environment" as "acceptance_unconfigured"
    And the model was never asked

  @SHP-8
  Scenario: Shaping needs a sign-in before any model call
    Given a project that is not signed in
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 4
    And shaping is refused in class "provider" as "login"
    And the model was never asked
    Given a project with corrupt credentials
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 4
    And shaping is refused in class "provider" as "login"
    And the model was never asked
    Given a project that is not signed in
    When a two line request is checked
    Then the check fails with exit 4 in class "provider" as "login"
    And the model was never asked
    Given a committed draft that is not signed in
    When the package is revised under its current hash
    Then shaping exits 4
    And shaping is refused in class "provider" as "login"
    And the model was never asked
    Given a project with corrupt credentials
    When a two line request is checked
    Then the check fails with exit 4 in class "provider" as "login"
    And the model was never asked
    Given a committed draft
    And the credentials are corrupted
    When the package is revised under its current hash
    Then shaping exits 4
    And shaping is refused in class "provider" as "login"
    And the model was never asked
    Given a signed-in project
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped
    Then shaping exits 5
    Given the checkout is signed out
    When the answer "1: a" is shaped
    Then shaping exits 4
    And shaping is refused in class "provider" as "login"
    And the second run asked the model nothing

  @SHP-9
  Scenario: A shaped Intent is not shaped again
    Given a signed-in project
    And the shaper submits the package
    When the request is shaped
    And the request is shaped
    Then shaping exits 5
    And shaping is refused in class "intent" as "exists"
    And the second run asked the model nothing
    And the package files hold exactly the submitted text
    When a different request is shaped
    Then shaping exits 5
    And shaping is refused in class "intent" as "exists"
    And the second run asked the model nothing
    And the package files hold exactly the submitted text
    When approval runs with the current package hash
    And a different request is shaped
    Then shaping exits 5
    And shaping is refused in class "intent" as "exists"
    And the existing approval still exists
    And the second run asked the model nothing
    And the package files hold exactly the submitted text
    Given a signed-in project with an empty Intent folder
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 0
    And the package files hold exactly the submitted text
    Given a refused draft
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 0
    And the package files hold exactly the submitted text
    Given a committed draft
    Then every request for the committed draft is refused as "exists" with exit 5 and no model call, approved or not
    And no shaping record directory remains

  @SHP-10
  Scenario: A question waits for its answer
    Given a signed-in project
    And the shaper inspects and proposes files before asking two questions
    When the request is shaped
    Then shaping exits 5
    And the pending question is "Should odd numbers raise?"
    And the pending question is "Should zero be even?"
    And no intent is published
    When the answer "not a valid answer" is shaped
    Then shaping exits 2
    And shaping is refused in class "intent" as "answers_invalid"
    And the second run asked the model nothing
    When the answer "1: z" is shaped
    Then shaping exits 2
    And shaping is refused in class "intent" as "answer_option_invalid"
    And the second run asked the model nothing
    When the answer "all: recommended" is shaped
    Then shaping exits 2
    And shaping is refused in class "intent" as "answers_invalid"
    And the second run asked the model nothing
    When the answer "1: a" is shaped
    Then shaping exits 5
    And the pending question does not include "Should odd numbers raise?"
    And the pending question is "Should zero be even?"
    And the second run asked the model nothing
    When the answer "2: return false" is shaped
    Then shaping exits 0
    And the resumed model request carries the saved conversation and completed answers
    And the package files hold exactly the submitted text
    And no pending question state remains
    Given a signed-in project
    And the shaper asks "Should odd numbers raise?" before a provider failure and then submits
    When the request is shaped
    Then shaping exits 5
    When the answer "1: a" is shaped
    Then shaping exits 4
    When the answer "1: b" is shaped
    Then shaping exits 1
    And shaping is refused in class "shape" as "question_answer_changed"
    And the second run asked the model nothing
    When the answer "1: a" is shaped
    Then shaping exits 0
    And the package files hold exactly the submitted text
    Given a signed-in project
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped
    Then shaping exits 5
    And a changed checkout or checkpoint refuses the answer "1: a" with exit 1 and no model call
    When the answer "1: a" is shaped
    Then shaping exits 0
    Given a signed-in project
    And the shaper asks one question and then two before it submits
    When the request is shaped
    Then shaping exits 5
    And the pending question is "Should odd numbers raise?"
    When the answer "1: a" is shaped
    Then shaping exits 5
    And the pending question is "Should zero be even?"
    And the pending question does not include "Should odd numbers raise?"
    And no intent is published
    When the answer "1: c" is shaped
    Then shaping exits 2
    And the second run asked the model nothing
    When the answer "1: b" is shaped
    Then shaping exits 5
    And the pending question is "Should text raise?"
    And the pending question does not include "Should zero be even?"
    And the second run asked the model nothing
    When the answer "2: a" is shaped
    Then shaping exits 0
    And the resumed model request carries both rounds
    And the source receipt records the answers [{"1":"yes"},{"1":"no","2":"yes"}]
    And the package files hold exactly the submitted text
    And no pending question state remains
    Given a signed-in project
    And the shaper asks two questions before it submits
    When the request is shaped
    Then shaping exits 5
    When the answers "2: b" and "1: a few words" are shaped together
    Then shaping exits 0
    And the source receipt records the answers [{"1":"a few words","2":"no"}]
    Given a signed-in project
    And the shaper asks for two recommended choices before it submits
    When the request is shaped
    Then shaping exits 5
    When the answer "all: recommended" is shaped
    Then shaping exits 0
    And the source receipt records the answers [{"1":"yes","2":"drop"}]
    Given a signed-in project
    And the shaper asks in two rounds before a provider failure and then submits
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 5
    And a changed checkout or checkpoint refuses the answer "1: b" with exit 1 and no model call
    When the answer "1: b" is shaped
    Then shaping exits 4
    When the answer "1: a" is shaped
    Then shaping exits 1
    And shaping is refused in class "shape" as "question_answer_changed"
    And the second run asked the model nothing
    When the answer "1: in my words" is shaped
    Then shaping exits 1
    And shaping is refused in class "shape" as "question_answer_changed"
    And the second run asked the model nothing
    When the answer "1: b" is shaped
    Then shaping exits 0
    And the source receipt records the answers [{"1":"yes"},{"1":"no"}]

  @SHP-11
  Scenario: The request sent to the model is receipted once
    Given a signed-in project
    And the shaper submits the package
    When the request is shaped
    Then one context receipt of kind "shape" carries the digest of the request
    Given a signed-in project with an expired sign-in that refreshes
    And the provider fails transiently once before the shaper submits the package
    When the request is shaped
    Then shaping exits 0
    And one context receipt of kind "shape" carries the digest of the request
    Given a signed-in project protecting "settings/*.cfg"
    And the shaper submits the package
    When a request that demands an edit of the protected file is shaped
    Then one context receipt of kind "shape" carries the digest of the repaired request
    Given a signed-in project
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped
    And the answer "1: a" is shaped
    Then shaping exits 0
    And all 2 context receipts of kind "shape" carry the digest of the original request

  @SHP-12
  Scenario: A request with a defect is refused before any model call
    Given a signed-in project with a landed prerequisite and origin "calc"
    When a valid boundary request with a 200-rune name and landed prerequisite is shaped
    Then the model was asked
    Given a signed-in project with a landed prerequisite and origin "calc"
    And an Intent landed only on another branch
    Then every defective request, as text and from a file, needs rewriting naming only its defect
    And a request with every defect needs rewriting naming all of them
    And the model was never asked

  @SHP-13
  Scenario: A demand to edit a protected file is removed
    Given a signed-in project protecting "settings/*.cfg" and "guard.txt"
    And the shaper submits the package
    When a request with active, passive, dot-slash, root-file, negated and unprotected file statements is shaped
    Then the model was told the protected files must not be touched once
    And the model was never told to edit the protected files
    And the model kept the negated protected statement and unprotected edit
    Given a signed-in project with one protected file for each edit verb
    And the shaper submits the package
    When a request that demands each edit is shaped
    Then every demand was replaced by the statement that its file must not be touched

  @SHP-14
  Scenario: Unreachable Studio rules stop shaping before any model call
    Given a signed-in project with Studio rules that cannot be read
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 3
    And shaping is refused in class "rules"
    And a studio_rules_refused event is recorded
    And no intent is published
    And the model was never asked
    And every malformed Studio rules file refuses the request with exit 3 and no model call
    Given a signed-in project with Studio rules whose token is missing
    And the shaper submits the package
    When the request is shaped
    Then shaping exits 3
    And shaping is refused in class "rules"
    And a studio_rules_refused event is recorded
    And no intent is published
    And the model was never asked
    Given a signed-in project with Studio rules cached for a question round
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped
    Then shaping exits 5
    When the Studio rules cache is removed and the answer "1: a" is shaped
    Then shaping exits 3
    And shaping is refused in class "rules"
    And a studio_rules_refused event is recorded
    And no intent is published
    And the second run asked the model nothing

  @SHP-15
  Scenario: A comment permission is accepted for one exact file
    Given a signed-in project
    And the shaper submits a package that permits comments in "calc.js"
    When the request is shaped
    Then shaping exits 0
    When approval runs without a hash
    Then approval exits 5
    And the card permits comments in "calc.js"
    Given a signed-in project
    When a request permitting comments in "*.js" is shaped
    Then shaping exits 1
    And shaping is refused as "needs_rewrite"
    And the model was never asked

  @SHP-16
  Scenario: A request naming a proven commit is the Intent with no model
    Given a signed-in project
    When a request naming a proven commit is shaped
    Then shaping exits 0
    And the model was never asked
