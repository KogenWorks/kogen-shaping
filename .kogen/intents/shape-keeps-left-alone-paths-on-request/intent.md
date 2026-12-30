# Shape keeps left alone paths on request

Slug: shape-keeps-left-alone-paths-on-request
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### shape-keeps-left-alone-paths-on-request

### Problem

Shape sends a shaped request to the model whenever it names a protected or earlier-Intent path, even when the request only cites the file or says to leave it alone. In a comparison on 7 landed requests, 2 went to the model for this reason, one citing two earlier scenario files as evidence and one listing files after "do not touch". Those 2 runs made 81% of the total cost.

### Need

Fetch branch `lab/shape-keeps-left-alone-paths` (commit `24b0c271690fe76ab8ea61d9ac198abb5d8b0675`, one commit on a80cb214dd752f993b40149e9b758cac450677b5, root tree `df25ef537653a946467bd5b177d608028ce03936`) and apply its changes to the working tree, uncommitted, with `git diff --binary a80cb214dd752f993b40149e9b758cac450677b5 FETCH_HEAD | git apply`; write nothing else.

When Shape decides whether a shaped request names a protected or earlier-Intent path, and when a request Intent is checked again for that, only these mentions do not count, all outside code blocks except the first:

- a path inside a single-line (evidence: ...) marker;
- a path in a whole sentence that is only: Do not, Don't, Must not or Never (capitalised), then touch, change, edit or modify, then a list of paths joined by commas, and, or, nor, then a period right after the last path. The sentence starts after . ! or ? on the same line, or starts a line or list item whose preceding line is blank, a heading, a divider or a code fence, or ends a sentence;
- a path in a line starting with `Unchanged:` whose clause is nothing but such a path list ending in a period or semicolon; the rest of the line counts.

A path in that list holds a slash or a dot, and may be in backticks. Every other mention counts as today, so anything unclear still goes to the model: no "without", no -ing forms, no words in the list, no sentence that goes on to another line. The README says the same.

It changes these 3 files:

- `README.md`
- `shape/request_intent.go`
- `shape/request_intent_test.go`

Unchanged: the form of a request Intent, model-Intent revision, approval, exit codes and every prompt. Earlier Intents are history; the unit tests stay green.

Evidence: Lab experiment kogen-two-shaping-ways-20261228 (product kogen).

### Acceptance

Fails on main and passes after, run from the repository root.

1. A shaped request that cites a protected file only to leave it alone becomes the Intent with no model. On main it exits 4 because it asks for a model login.

```sh
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
d=$(mktemp -d) s=kogen f=project
trap 'rm -rf "$d"' EXIT
go build -o "$d/ks" ./cmd/kogen-shape && git init -q "$d/p" && mkdir "$d/p/.$s" "$d/h" &&
printf 'version: 1\ncommands:\n  checks: [{name: unit, run: "true"}]\n  acceptance: {run: "true", steps_dir: features/steps}\nprotect: [calc.js]\n' > "$d/p/.$s/$f.yaml" &&
git -C "$d/p" add -A && git -C "$d/p" -c user.name=a -c user.email=a@example.invalid -c commit.gpgsign=false commit -qm start &&
printf '## Problem\n\nNo helper.\n\n## Need\n\nAdd it. Do not touch calc.js.\n\n## Acceptance\n\n- The command `true` passes here.\n' |
env -i PATH="$PATH" HOME="$d/h" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 "$d/ks" --project "$d/p" --slug demo --request - > "$d/out" && grep -qF '### Problem' "$d/out"
```
