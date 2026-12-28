# Shape decides from the request

Slug: shape-decides-from-the-request
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-decides-from-the-request

### Problem

Shape has two modes behind the environment variable `KOGEN_SHAPE_REQUEST_INTENT`. With it set to 1 a request becomes the Intent with no model, even a one-line request that nobody shaped. Without it a request that is already shaped is sent to the model again. The owner ordered one path and no switch (28 December).

### Need

Fetch branch `lab/one-path` (one commit on `70013891a3467c18b9d9d5ad1585615d4ecb5f70`, root tree `bdfb26381a8ada998003a5dd8cbf2aa9bcecd0e9`) and apply its changes to the working tree, uncommitted, with `git diff --binary 70013891a3467c18b9d9d5ad1585615d4ecb5f70 FETCH_HEAD | git apply`; write nothing else. The commit:

- removes the variable: nothing reads, sets or strips it. A caller that still sets it, to any value, is not refused and gets the same behaviour as one that does not;
- makes Shape decide from the request text. A request is shaped when it has Problem, Need and Acceptance sections outside code fences, each opened by a level-1 or level-2 heading or by a line holding only that name, each with content (subheadings and dividers are not content), and Acceptance holds a non-empty fenced code block, a list item of 5 or more words, or a paragraph of 5 or more words with a code span;
- writes a shaped request as the Intent with no model; every other request is shaped by the model in the same run and Shape says so;
- keeps the existing reasons to use the model for a shaped request (a protected or earlier-Intent path, an executable `scripts/screen`, a pending question) and keeps the refusal of an answers file with no pending question;
- moves the tests to the one path and adds a classification test with made-up requests.

It changes these 12 files:

- `README.md`, `spec/README.md`, `cmd/kogen-shape/main.go`
- `shape/shape.go`, `shape/approve.go`, `shape/request_intent.go`
- tests: `cmd/kogen-shape/main_test.go`, `contract/fixture_test.go`, `shape/approve_test.go`, `shape/helper_test.go`, `shape/request_intent_test.go`, `shape/silencing_test.go`

For Shape: do not write files in the checkout and do not submit a blocked report. The diff is 39,949 bytes over 12 files, above the 8-file limit. Defer the controls: in controls.json give a "deferred" reason naming that size and `lab/one-path`, omit "correct", and list every scenario of acceptance.feature under "unproven" with needs `shape/controls.go`.

Unchanged: the form of a request Intent, revision, approval, the JSON of `kogen-shape` and its exit codes, `go.mod` and every prompt. Earlier Intents are history; the unit tests stay green.

Evidence: Lab experiment shape-one-path-20261228 (product kogen). All 12 landed requests that used the request path are classed shaped, as are 269 of 272 landed requests of 24-28 December (the other 3 have no such sections); 40 made-up unshaped requests are all classed unshaped.

### Acceptance

Each fails on main and passes after, run from the repository root. `make check` stays green.

1. A shaped request becomes the Intent with no model and no variable set. On main it exits 4 because it asks for a model login.

```sh
d=$(mktemp -d) s=kogen f=project
trap 'rm -rf "$d"' EXIT
go build -o "$d/ks" ./cmd/kogen-shape && git init -q "$d/p" && mkdir "$d/p/.$s" "$d/h" &&
printf 'version: 1\ncommands:\n  checks: [{name: unit, run: "true"}]\n  acceptance: {run: "true", steps_dir: features/steps}\n' > "$d/p/.$s/$f.yaml" &&
git -C "$d/p" add -A && git -C "$d/p" -c user.name=a -c user.email=a@example.invalid -c commit.gpgsign=false commit -qm start &&
printf '## Problem\n\nNo helper.\n\n## Need\n\nAdd it.\n\n## Acceptance\n\n- The command `true` passes here.\n' |
env -i PATH="$PATH" HOME="$d/h" "$d/ks" --project "$d/p" --slug demo --request - > "$d/out" && grep -qF '### Problem' "$d/out"
```

2. An unshaped request goes to the model even when an old caller sets the variable. With no login that is exit 4. On main Shape exits 0 and writes the line as the Intent, so the command fails.

```sh
d=$(mktemp -d) s=kogen f=project
trap 'rm -rf "$d"' EXIT
go build -o "$d/ks" ./cmd/kogen-shape && git init -q "$d/p" && mkdir "$d/p/.$s" "$d/h" &&
printf 'version: 1\ncommands:\n  checks: [{name: unit, run: "true"}]\n  acceptance: {run: "true", steps_dir: features/steps}\n' > "$d/p/.$s/$f.yaml" &&
git -C "$d/p" add -A && git -C "$d/p" -c user.name=a -c user.email=a@example.invalid -c commit.gpgsign=false commit -qm start &&
printf 'fix the login bug\n' |
env -i PATH="$PATH" HOME="$d/h" KOGEN_SHAPE_REQUEST_INTENT=1 "$d/ks" --project "$d/p" --slug demo --request - > "$d/out" 2> "$d/err"
test $? -eq 4 && grep -qF 'shaping with model' "$d/err"
```

3. The variable is gone outside tests: `! grep -rn 'KOGEN_SHAPE_REQUEST_INTENT' README.md cmd shape spec --include='*.go' --include='*.md' --exclude='*_test.go'`
