# Accept a request that adds a check and keeps rest

Slug: shape-reads-kept-checks-as-no-ban
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Accept a request that adds a check and keeps rest

Slug: shape-reads-kept-checks-as-no-ban

### Problem

Below, SETTINGS stands for the path of the repository's Kogen settings file (the project file in its .kogen folder).

A request that asks for a new check and declares the settings edit on its own line is refused when another sentence says the existing checks stay as they are. On 30 December 2026 a request held this declaration:

    This change edits protected file SETTINGS: add a check named spec that runs sh spec/check.sh after go-test.

and this acceptance line: "SETTINGS gains a check named `spec` running `sh spec/check.sh`, and every existing check line is unchanged."

Shape stopped with shape/protected_conflict: the settings file "cannot be allowed because the request or answers forbid changing it", quoting the acceptance line. The sentence asks for the change and protects the other lines; it forbids nothing about the change asked for. The item is held and the work is not built.

### Need

A sentence that asks for a change to a Kogen settings file and says the other lines, checks or settings stay unchanged is not read as a ban on changing that file. A sentence that really forbids changing the file (for example "Do not edit SETTINGS" or "SETTINGS stays unchanged") still refuses the declaration with the same message. Which checks a Build may add, change or remove, and the approval a person gives, stay as they are.

### Acceptance

1. A request with the declaration line and the acceptance sentence quoted above shapes to a ready Intent that shows the allowed protected edit.
2. The same holds for "Add a check to SETTINGS and keep every existing line unchanged."
3. A request whose only words about that file are "Do not edit SETTINGS" or "SETTINGS stays unchanged" is still refused as forbidding the change.
4. A request that asks for the new check in one sentence and says "Do not edit SETTINGS" in another is still refused.

Depends-on: repair-imperative-title-check-tests
