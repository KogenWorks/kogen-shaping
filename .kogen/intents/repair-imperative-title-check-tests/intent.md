# Make the title check pass the shaping tests

Slug: repair-imperative-title-check-tests
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Make the title check pass the shaping tests

Slug: repair-imperative-title-check-tests

### Problem
The pushed commit of require-imperative-commit-titles (7782fd09) is on main and fails the repository's own tests; its parent b64960e passes the same tests. Every later change in this repository is therefore built on a broken main. Failing on 7782fd09 with go test ./shape, among them: TestContractReviewRerunsOnIntentEdit (one more shaper and review request than expected), TestSavedExternalQuestion, complete and followup (the run ends with "shape/title_check_invalid: invalid title check imperative field"), and TestPicturePackageSingleTurnPictureCheck (exit 70, "no further round").

### Need
The repository's checks pass on main again, and the title rule of require-imperative-commit-titles stays: a title that is not imperative is still refused. A Shape run that worked before that commit, including a saved question that is answered later and a run with a picture package, works again with the same outcome. Where the title check itself needs an answer that a test's stand-in model never gives, the behaviour a person sees decides whether the check or the stand-in is corrected; no test is removed, skipped or loosened to hide a failure.

### Acceptance
1. go test ./... with the repository's 40 minute timeout passes on the new commit.
2. A request whose title is not imperative is still refused as require-imperative-commit-titles describes.
3. A saved external question answered in a second run completes without a title check refusal.
