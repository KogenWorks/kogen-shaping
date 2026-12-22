# Open the design picture in the contract check

Slug: contract-check-opens-the-design-picture
Model: not applicable — one review and one confirmation per package, with a single repeated question and no kept state
Acceptance:
- .kogen/intents/contract-check-opens-the-design-picture/acceptance.feature
- features/steps/contract-check-opens-the-design-picture__steps.js
- features/steps/contract-check-opens-the-design-picture__driver/observe_test.go.txt

The contract check decides whether an Intent may go on to approval, but it never sees the approved picture the Intent cites. It compares the Intent only with the words of the request, so a part the Intent leaves out, or a part the picture does not have, passes.

After this change the review and the confirmation of an Intent with a design-reference entry for a cited image are told which pictures there are and open them. The review reports conflicts in `picture_conflicts`. Kogen keeps only conflicts about a picture the review really opened, and a confirmed one refuses the package in the gate `contract_review`. The acceptance holds the exact texts of the section `Design references`, for the review, for the confirmation and for a session that cannot open images, and the sentence that the review instructions of every package gain.

The same holds when a published Intent is revised. A revision is checked in a scratch copy of the checkout that has no `.kogen/local`, so that copy gets the cited images.

A picture nobody could open costs only its own conflicts: every other finding of the same answer still counts.

Unchanged: the input, tools and number of sessions of a package without a cited image; the decision, literal and example checks; the tools of the request check in `shape/request_text.go`; the rules for all other findings.

Open limit: whether an external review opens pictures follows what its executor declares for the shape role. An executor that declares no images gets the text for such a session and is not asked to open anything.

## Decisions
- The input of the review and of the confirmation has a section Design references that gives, for each design-reference entry of a cited image, the repository path of the image and its shows, removes and accepted_differences, followed by the text the request gives for that call (decision: D1, round 1) (constraint: A list that the entry does not have is shown as an empty list) (constraint: A package without such an entry gets no section) (evidence: shape/contract.go; shape/designref.go) (source: request)
- With such an entry both instructions say "use only read_file, list_files, search_text and view_image", and a native checker is offered view_image in the review and in the confirmation (decision: D2, round 1) (constraint: contractReadOnly keeps its three tools because the request check uses it too) (constraint: A package without a cited image keeps the present words and tools, which an existing test compares with the variables contractReviewInstructions and contractConfirmationInstructions) (evidence: shape/contract.go; shape/request_text.go; shape/contract_check_test.go) (source: request)
- The review schema of every package has the required array picture_conflicts of objects with exactly the strings file, picture, path, quote and why, the parser accepts an answer without it, and the review instructions of every package contain the requested sentence about answering an empty list (decision: D3, round 1) (evidence: shape/contract.go) (source: request)
- A conflict goes to the confirmation only when file is a cited image that the review opened, picture and why are not blank, and path and quote are both empty or the quote occurs in the named candidate file (decision: D4, round 1) (constraint: White space runs count as one space) (constraint: The candidate files are intent.md, acceptance.feature and the step files under Acceptance, as for outside-checkout findings) (constraint: It is a numbered finding after the outside-checkout findings and before the property problems, and the answer stays verdicts by number) (evidence: shape/contract.go) (assumption: The review may name the image by the repository path of the section or by the file name of its entry, because both name the same cited image) (source: request)
- A confirmed conflict refuses the package in the gate contract_review with one line that has the file, the picture, the quote if any and the reason, and a refuted one does not refuse it (decision: D5, round 1) (constraint: A headline precedes these lines in the feedback, as for every other kind of finding) (evidence: shape/contract.go; shape/checkorder.go) (source: request)
- An external review opened a picture when externalReadPath returns its path for an event, a native one when view_image returned an image, and a review that answers without trying a picture is asked once more, with its path (decision: D6, round 1) (constraint: The question to open a picture is not a refusal of the answer: the same answer given again is valid, and when the session gives no further answer the first valid one counts) (constraint: A picture the review tried and could not open is not asked about again) (constraint: The later answer replaces the earlier one as a whole) (evidence: shape/external.go; shape/goal.go; shape/contract.go) (source: request)
- A picture that is still not opened, or that view_image refuses, never makes the check incomplete: its conflicts are dropped, all other findings count as today, and Shape prints "kogen: contract check: picture not opened:" and the path (decision: D7, round 1) (evidence: shape/contract.go) (source: request)
- If the external executor declares no images for the shape role, the review section ends with the requested text for a session that cannot open images, the confirmation input has no section Design references, the instructions keep their present tool words, no second question is asked, no picture line is printed and reported picture conflicts do not count (decision: D8, round 1) (constraint: The declaration is the field Images of the capabilities that Describe gives for the shape role) (evidence: shape/external.go; shape/lineup_shape_test.go) (assumption: The Claude Code executor pinned in go.mod declares no images for the shape role, so its reviews take this path until kogen-executor declares them, which is outside this change) (source: request)
- The new use of the executor capability Images is pinned in the consumes suite of kogen-executor and listed in its inventory, like every other use of that module (decision: D10, round 1) (constraint: The same holds for a member of kogen-loop that shape uses for the first time) (evidence: consumes/kogen-executor/README.md) (source: request)
- The change applies to a revision of a published Intent too: the scratch copy in which a revision is checked gets the cited images of the checkout, so its review and its confirmation get the section Design references and open the pictures (decision: D11, round 1) (constraint: Only the cited images are added, and the rest of .kogen/local stays out of the scratch copy) (evidence: shape/refine.go; shape/designref.go) (revises: D9 because the request applies to every Intent that has a design-reference entry for a cited image, and a revised Intent is one) (source: request)

## Proof size
A Go test-overlay driver is required because the scripted shaper, the scripted provider and the scripted external executor exist only in the tests of the shape package, and no existing step can script a review that opens a picture, or an executor that declares images. It is compiled once and makes one short run per scenario.

## Source comparison
- Need 1: D1; the first scenario holds both texts.
- Need 2: D2; the first scenario for the words and the native scenario for the tool.
- Need 3: D3; the scenario of the package without a picture holds the sentence and the schema.
- Need 4: D4; the scenarios of the unknown quote and of the quote with other white space.
- Need 5: D5; the scenarios of the confirmed and of the refuted conflict.
- Need 6: D6; the scenario of the review that is asked once more and the native scenario.
- Need 7: D7; the scenarios of the picture that stays closed and of the picture that view_image refuses.
- Need 8: D8; the last scenario.
- The condition "when the Intent has a design-reference entry for a cited image": D11; the scenario of the revision shows that it holds for a revised Intent too.
- Acceptance items 1 to 8 of the request: all covered by the scenarios above; item 2 has one scenario for each verdict and item 6 has one for an opened and one for a refused picture.
- Omitted: a change of the executors that declare no images, which the request does not ask for.

## Tests
- The section Design references and its text for the review, the confirmation and a session without images: add a scripted external test with one cited picture to shape/contract_check_test.go (integration)
- A conflict counts only for an opened cited image, with picture and why not blank and with no quote or a quote of the named candidate file: add a table test of the evidence rule beside TestContractEvidenceRule in shape/contract_check_test.go (unit)
- A picture finding is numbered after the outside-checkout findings and before the property problems, and gets the verdict of its own number: add a test with one finding of each kind to shape/contract_check_test.go (integration)
- A confirmed conflict refuses in contract_review with its line and a refuted one does not: cases of the same scripted external test (integration)
- A review that did not try the picture is asked once more with its path, the same answer again is valid, and the first valid answer counts when the session gives no other: add cases to the scripted external test (integration)
- A picture that stays closed or is refused by view_image drops only its conflicts and prints its line: a case of the external test and a native test with a picture of more than 131072 bytes in shape/contract_check_test.go (integration)
- An executor that declares no images gets the text for such a session and no second question: a case of the scripted external test, whose scripted executor gets a choice of declared images in shape/lineup_shape_test.go (integration)
- The contract review of a revision gets the section Design references, opens the cited image in the scratch copy, and a confirmed conflict refuses the revision: add an external revision test to shape/refine_gates_test.go (integration)
- The review schema requires picture_conflicts and the parser accepts an answer without it and refuses a malformed item: add a case to the payload tests in shape/contract_check_test.go (unit)
- The capability Images reaches the consumer through Descriptor.For: extend TestExecutorDescriptor in consumes/kogen-executor/executor_test.go and the inventory of its README (unit)
- A scripted shaping with a cited picture is refused or goes on by these rules: the scenarios of acceptance.feature (scenario)
- A package without a cited image keeps its tools, instructions and input: TestContractCheckRefusesAConfirmedContradictionAndPublishesItsCorrection in shape/contract_check_test.go (existing)

## Feasibility
- none
