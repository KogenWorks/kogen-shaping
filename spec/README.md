# Living specification

`sh spec/check.sh` builds `cmd/kogen-shape` and runs every scenario against this checkout, offline, with an in-process model provider. It writes only under its own temporary folder (reusing `GOCACHE` when set). It needs Go, Git, Node and the Cucumber of `commands.setup` (`npm ci --prefix testdata/tools/cucumber`); `KOGEN_NODE` and `KOGEN_CUCUMBER` override them.

- `prose/` states the promises, each with an ID.
- `features/` holds one scenario per ID, in plain Gherkin. A step that sets up a new project starts a part of its scenario; the parts have their own checkouts and run in parallel.
- `model/` holds the Quint model of approval and its recorded traces, which `@MOD-1` replays.
- `*_test.go`, tagged `spec`, binds the steps. A step without a binding, a binding without a step, a scenario without `Then` and a promise without a scenario fail the run.

Not covered: the successful JSON result of `kogen-shape` (it needs a model provider over the network), external executors, revisions that change more than `intent.md`, requests that are already shaped, and the contents of prompts. The unit and contract tests own those.

Messages are matched only where a scenario quotes them.
