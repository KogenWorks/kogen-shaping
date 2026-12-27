# The kogen-shape command

`cmd/kogen-shape` runs one shaping and prints one JSON line on stdout, with `exit_code`, `intent` and `error`.

A promise in this folder covers the cases its line names, each on its own, and nothing else. It starts from a small Git checkout: one commit, one passing check, an acceptance command, a native shape model and, where a package is needed, one Intent `is-even` made of `intent.md`, `acceptance.feature` and one step file. Exit statuses, refusal reasons in `code` and hashes are promised. The wording of messages is not.

- @CMD-1 `--help` or `-h` as the only argument exits 0, prints the usage on stderr and a result with no intent and no error. With one more argument it exits 2.
- @CMD-2 A missing or empty `--project`, `--slug` or `--request`, an extra argument and an unknown flag exit 2 with an error. A slug is 3 to 48 characters, each a lowercase letter `a` to `z`, a digit or a dash; any other slug exits 2.
- @CMD-3 From a file and from stdin alike, a request that is not UTF-8 or holds only white space exits 2. So does a request file that is missing or is a directory. White space around a request is accepted.
- @CMD-4 `--revise` takes exactly 64 characters, each `0` to `9` or `a` to `f`. Anything else, an empty value included, exits 2.
- @CMD-5 `--evidence-manifest` without `--evidence-manifest-sha256`, or the digest without the manifest, exits 2. The digest has the form of @CMD-4; any other value exits 2.
- @CMD-6 A refused shaping prints Shape's exit status as `exit_code`, exits with it, and gives no intent and an error text. Cases: outside Git 3, not signed in 4, a request that needs rewriting 1, a question left unanswered 5, an Intent that is already shaped 5, a revision under another hash 1, a revision while a question is pending 5.
