# Let Shape go on when setup is repaired

Slug: a-setup-repair-line-lets-shape-go-on
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Let Shape go on when setup is repaired

Slug: a-setup-repair-line-lets-shape-go-on

### Problem

A request that a model shapes cannot repair a failing setup. Shape runs commands.setup before its first model request and stops as environment/setup_failed. A request is shaped by a model when it lacks a filled Problem, Need and Acceptance, names a protected file (so every change of commands.setup itself), or the repository has scripts/screen. Build already accepts a standalone line starting with `This change repairs setup:` and ending with a period in the Intent.

### Need

Fetch branch `lab/shape-goes-on-when-setup-repairs` (commit `f95eca96609267dd1831a0f837a5b4111840ec88`, one commit on `b64960e1f6e7d273948afc7f4e08da70aa8b0458`, root tree `932d4638a6bb15a0cf8d5e8468681102e2f318f6`) and apply its changes to the working tree, uncommitted, with `git diff --binary b64960e1f6e7d273948afc7f4e08da70aa8b0458 FETCH_HEAD | git apply`; write nothing else.

The commit, when the setup fails and the request holds that line on its own, outside code blocks and HTML comments, read as Build reads it:

- lets Shape, approve and --revise go on, and tells the shaper the failing command and its output;
- skips the runner check, readiness run, static checks, control runs, contract review, observer commands and step-load errors for a missing module or package, and approve and --revise of a package checked again match no steps;
- shows No scenario ran before Build. and the line on the card;
- holds intent.md to exactly the request's lines, also when there is no acceptance.feature, so a model can neither invent nor drop one.

A request without the line stops as today. A project with an executable scripts/screen and a cited picture also stops as today, with or without the line. A request whose setup passes runs every check as today. A request written as a request Intent is shaped as before.

It changes these 11 files:

- `README.md`
- `shape/approve.go`
- `shape/checkorder.go`
- `shape/checkpackage.go`
- `shape/picture_package.go`
- `shape/refine.go`
- `shape/request_check.go`
- `shape/setup_repair.go`
- `shape/setup_repair_test.go`
- `shape/shape.go`
- `shape/stepcheck.go`

For Shape: do not write files in the checkout and do not submit a blocked report. The diff is above the 8-file limit. Defer the controls: in controls.json give a "deferred" reason naming that size and `lab/shape-goes-on-when-setup-repairs`, omit "correct", and list every scenario of acceptance.feature under "unproven".

Unchanged: every prompt and policy golden. Earlier Intents are history; the unit tests stay green.

### Acceptance

Fails on main and passes after, run from the repository root. On main it stops with environment/setup_failed.

```sh
( export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
f=shape/zz_acceptance_test.go; trap 'rm -f "$f"' EXIT; cat > "$f" <<'GO'
package shape

import (
	"context"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestAcceptanceSetupRepairShape(t *testing.T) {
	const line = "This change repairs setup: a download fails."
	files := shpFiles()
	m := files["files"].([]any)[0].(map[string]any)
	m["content"] = strings.Replace(m["content"].(string), "\n## Decisions", "\n"+line+"\n\n## Decisions", 1)
	f := newShpFx(t, shpSubmit("c1", files), shpAck("c2"))
	f.write(project.ConfigPath, "version: 1\ncommands:\n  setup: ['echo broken; exit 9']\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n")
	f.git("add", "-A")
	f.git("commit", "-qm", "setup")
	if exit, err := f.shape("Add is_even.\n\n" + line + "\n"); exit != 0 || err != nil {
		t.Fatalf("shape: %d %v", exit, err)
	}
	if body := shpBody(f.Prov.requests()[0]); !strings.Contains(body, "echo broken; exit 9") {
		t.Fatal("the shaper was not told the failing command")
	}
	if !strings.Contains(f.read(project.IntentMDPath(shpSlug)), line) {
		t.Fatal("missing repair line")
	}
	cfg, err := project.LoadConfig(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	base, err := project.Baseline(f.Root, shpSlug, cfg)
	if err != nil {
		t.Fatal(err)
	}
	f.newSession()
	exit, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Hash: project.Hash(f.Root, base), By: "Fixture <fixture@example.invalid>", Tools: fixtureTools(f.S)})
	if exit != 0 || err != nil {
		t.Fatalf("approve: %d %v", exit, err)
	}
}
GO
go test ./shape -run '^TestAcceptanceSetupRepairShape$' -count=1 )
```
