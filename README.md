# kogen-shaping

Kogen uses Shape to prepare an Intent, answer pending questions and revise an exact ready package. A request is already shaped when it has Problem, Need and Acceptance sections (a heading, or a line holding only the name, plain or bold), none of them empty (a subheading or divider alone is empty), and the Acceptance section holds a non-empty fenced code block, a list item of five or more words, or a paragraph of five or more words that names something in backticks. In a project without an executable `scripts/screen` and with no pending questions, Shape writes a shaped request that names no protected or earlier-Intent path to change directly as the Intent, without a model. Outside code, a path does not count inside a one-line `(evidence: ...)` marker, in a line starting `Unchanged:` followed by nothing but a path list ending in `.` or `;`, or in a whole sentence that is only `Do not`, `Don't`, `Must not` or `Never`, then `touch`, `change`, `edit` or `modify`, a path list and `.`. Every other request is shaped by the model in the same run. Approval remains a separate action.

It is a component of [Kogen](https://github.com/KogenWorks/kogen), which pins an exact version of it and assembles the `kogen` program.

## Getting started

Install Go 1.27.2 or later, Git, Node.js and npm. From a public clone:

```sh
git clone https://github.com/KogenWorks/kogen-shaping.git
cd kogen-shaping
go build ./...
```

For `go test ./...`, first install the integration-test tools as described below.

Shaping helps a human turn a request into an Intent; refinement revises that Intent,
and approval is the human decision to authorize it. Kogen uses this component for
that workflow before building the approved work.

## Packages

- `shape`: shaping, refinement, approval cards, context windows and Intent contracts, and the Shaper's and Refine's model-facing policy: their prompts (`shape/prompts`) and tool definitions.
- `consumes`: one test suite per Kogen dependency (`consumes/<producer>/`) stating exactly what this repository relies on from it, each with a README inventory.
- `contract`: a test suite pinning exactly what Kogen, this component's consumer, uses of it: the exported API it calls, the behaviours it relies on and the formats it reads (see `contract/README.md`).

## Standalone Shape (developer entry point)

Build this repository's module without assembling Kogen:

```sh
go build -o kogen-shape ./cmd/kogen-shape
./kogen-shape --project /example/checkout --slug my-intent --request /example/request.txt
# Or: printf 'Request text' | ./kogen-shape --project /example/checkout --slug my-intent --request -
```

The checkout needs Shape's existing project configuration, readiness tools and provider
credentials; this command does not adopt or configure it, download tools, authenticate, approve,
or bypass readiness. Set `KOGEN_NODE`, `KOGEN_QUINT`, and `KOGEN_CUCUMBER` to the existing
Node executable, Quint installation and Cucumber installation respectively, as required by the
checkout's configuration. The caller's environment and working directory are used. The slug
must contain 3–48 lowercase letters, digits or dashes, and the UTF-8 request must not be empty.

Stdout contains exactly one JSON object and a newline; Shape's progress and questions go to
stderr. The process status matches `exit_code`. On publication, `intent` contains the absolute
`path` and exact `content` of the written `intent.md`, and `error` is null:

```json
{"exit_code":0,"intent":{"path":"/example/checkout/.kogen/intents/my-intent/intent.md","content":"..."},"error":null}
```

For a nonzero exit, `intent` is null and `error` is a diagnostic string. Usage or input errors
exit 2; Shape's own exit codes are preserved. In particular, exit 5 can mean pending questions
or an existing Intent. For pending questions, rerun the same command with the answers in the
request file or on stdin (for example `printf '1: a\n' | ./kogen-shape --project /example/checkout --slug my-intent --request -`).
Shape keeps pending answers under the same Intent slug.

To revise an existing ready package in place, pass `--revise <full-current-sha256>` with
the correction request. Use the full `SHA-256` from the approval card. Shape checks the
resulting package in scratch and requires fresh approval after a successful change.
The standalone route exercises component revision. The coordinated Kogen release qualifies the assembled CLI and migrated recovery command.

To bind a staged evidence manifest, pass `--evidence-manifest <path>` together with
`--evidence-manifest-sha256 <digest>`. The manifest path (absolute or relative to the selected
checkout) must resolve inside the checkout's ignored `.kogen/local/` directory, and the digest
is the full 64-character lowercase SHA-256 of the exact manifest bytes, trusted from the caller
that staged the bundle. The manifest is a JSON object `{"row": <string>, "files": {<relative
path>: <lowercase SHA-256 of that file's bytes>}}`; entries are relative to the manifest's own
directory, the bundle root. Shape verifies the bundle before provider authentication or any
model call, names the manifest and its listed files (labelled non-authoritative) in the first
model context without sending file bodies, and serves only listed files through `read_file`,
re-verified against the listed digest at read time; the bundle directory is never listed or
searched. A listed file changed, replaced or linked after verification is refused with an
`evidence_` reason and never served. A saved question continuation must supply the same
manifest path and digest, verified again. One flag without the other, or a digest that is not
64 lowercase hex characters, is a usage error (exit 2) naming both flags; a bad bundle is a
typed `shape/evidence_*` refusal (exit 1). Without the two flags nothing changes.

## Repository prelude

Before the first model turn of a shaping, Shape adds a prelude to the model's input: the tracked root files
and the tracked directories to depth 2 with their file counts. Progress prints
`kogen: prelude listed <n> tracked files` and `events.ndjson` records a `prelude` event.

## Checking a request on its own

`shape.CheckRequestText` takes a project folder and a request text, for a caller such as a
command line, as advice before submitting. It runs the model-free request check first and
returns its findings without asking a model. Otherwise the project's shape role reads the files
read-only and reports pairs of request lines that contradict each other, with their line
numbers and the reason. A model failure or an invalid answer is an error, not an empty result.
Evidence stays in `.kogen/local/request-checks/`. `kogen intent shape` does not call it.

## Pictured screens

A picture package is a package for which all three hold: a cited picture exists under
`.kogen/local/knowledge/cited/`, the checkout holds an executable file `scripts/screen`, and the
package writes, changes or removes no file under the steps folder (its proposals and its
`Acceptance:` list hold none, its protected replacements replace none and it retires none). Its
screen is judged in Build, so Shape submission, `--revise` (the check of the original package
included) and approval skip:

- `controls.json`, and with it every reference and wrong-implementation run;
- the readiness run, so no scenario runs and no declared Feasibility evidence can be proven
  (write `- none`);
- the configured checks (`commands.checks`);
- the contract review.

In their place every step of `acceptance.feature` must match exactly one definition among the
`.js` files directly in the steps folder, and submission and `--revise` run a single read-only
image-capable `picture_check` that opens each cited picture against `intent.md` and
`acceptance.feature` (skipped when the executor declares no images; no confirmation round or full
contract review). The step files are loaded with Cucumber and matched; no scenario, hook or step
body runs. A declared `model.qnt` is checked on its own, outside the checkout. Intent lint, the
design reference block, the decision, literal and example checks and questions stay, as do the
setup, the runner check and the fixers. The recorded readiness holds no scenario result and
the approval card says `No scenario ran before Build.` Nothing shows before Build that a scenario
fails on the unchanged tree or rejects wrong code; correct a wrong scenario by revising the Intent.

In a project with `scripts/screen` and a cited picture, the shaper's task text lists the project's
step sentences that carry no Intent name. A package that needs a step file of its own is checked as
every other package is.

## Repairing a failing setup

A request repairs a failing `commands.setup` with the standalone line `This change repairs setup:
<reason>.`, read as Build reads it (not in a code block or an HTML comment). When setup fails in
Shape, `--revise` or approval and the request holds that line, the shaper is told the failing
command and its output, and the runner check, readiness run, static checks, control runs, contract
review, observer commands and missing-module step-load errors are skipped; approval and `--revise`
of a package that is checked again match no steps. Intent lint, Feasibility (`- none`), the model
check and the decision, literal and example checks stay, and the card says `No scenario ran before
Build.` and shows the line. `intent.md` must hold exactly the request's setup-repair lines. A request
without the line stops with `environment/setup_failed`. A project with an executable
`scripts/screen` and a cited picture is treated as if the line were absent. A setup that passes is
shaped as usual.

## Reading Shape controls

The summary line `Wrong-implementation control` reports the optional stand-in
step check. If Cucumber's `BeforeAll` fails before any scenario starts, Shape
reports the hook location when available. A skipped check judged no steps.

Authored `controls.json` runs have a separate result. In
`.kogen/local/shaping/<slug>/events.ndjson`, look for `wrong_implementation_check`
with `package` equal to `passed.json`'s `package_sha256` in the same directory.
Check its result, run count and individual controls. An earlier candidate's
result says nothing about the published package.

The `correct` implementation of `controls.json` runs the whole acceptance and
must pass every scenario, also when the contract review found no checked
property; with no checked property no wrong implementation is read or run.

A deferred `controls.json` has the form
`{"deferred":"<reason>","correct":{"files":{...}},"unproven":[{"scenario":"<exact title>","needs":"<path>"}]}`.
Deferral skips wrong-implementation runs, but when `correct` is present it
still runs the whole acceptance once (`runs: 1`, `result: deferred`): every
scenario not listed in `unproven` must pass, every scenario listed in
`unproven` must fail and cite a `needs` path that is a tracked file larger than
65,536 bytes or listed in `protected-changes.json`, and the offered notice
reports how many scenarios passed along with each unproven scenario's first
failure line. `correct` may be omitted only when every scenario of
`acceptance.feature` is listed in `unproven` (or there are no scenarios), which
records `result: deferred` with `runs: 0`.

## Reading Shape usage

In `events.ndjson`, `usage_totals.known` sums the reported counters for native
calls and external rounds, including helper sessions and failed rounds.
Check `unknown_calls` before comparing totals. Missing counters can leave a
partial sum. The counters overlap and do not establish a charge.

`session_end` counts native `provider_calls` and external `executor_rounds`
separately. One round may involve several model requests. For a breakdown,
read `provider_call` and `executor_round` events once. The main session's
`executor_summary` overlaps those events and excludes helpers.

## Testing

Run `make check` before finishing a change.

The Go commands build and test the packages. Some integration tests run real
Cucumber and Quint and require Node.js and npm. Install their dependencies first:

```sh
npm ci --prefix testdata/tools/cucumber
npm ci --prefix testdata/tools/quint
```

Then run:

```sh
go build ./... && go vet ./... && go test -race -count=1 ./...
```

After deliberate behavior changes or to resolve golden conflicts on the combined tree, regenerate
synthetic fixtures only (never live user data or providers):

```sh
go test ./... -update
```

Inspect the diff, then run `go test ./...` and the normal full checks above. Never hand-merge
hashes. The force golden is a deliberate compatibility baseline, not a routine snapshot. So are the
policy goldens (`shape/testdata/shaper_policy_golden.json`, `prompts_golden.json` and
`defs_golden.json`): they record the prompt and tool bytes the models have always received, and
change only with a deliberate, reviewed policy change.

For inquiries, contact contact@kogen.dev.

## License

Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

### Continuing external Shape questions

Run the same Shape command with the same checkout and slug, supplying the
numbered answers as its input. Partial answers stay local. When the executor
supports saved questions, Kogen asks it to reopen the original conversation
and sends the completed answer once. The private checkpoint under
`.kogen/local/shaping/<slug>/` binds the question, route, checkout, evidence,
instructions and Shape knowledge. Keep this directory out of Git.

An unavailable conversation, changed guidance or incompatible executor stops
the continuation. There is one exception for an executor that cannot reopen a
saved conversation: when every pending question is about two request lines that
contradict each other and was asked before any file was proposed, the answer
starts a new conversation with the request, the question and the answer. If an
interruption leaves delivery of the answer uncertain, inspect the retained state
before starting a separate Intent. Kogen cannot safely send the same answer
again. This capability is specific to the question boundary and does not enable
general Build checkpoint resumption.
