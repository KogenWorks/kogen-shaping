# Retire studio rules yaml

Slug: retire-studio-rules-yaml
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### retire-studio-rules-yaml

### Problem

Shape still loads `.kogen/studio-rules.yaml` live via `rules.Load` on initial Shape and pending answers (`shape/shape.go`, `shape/studio_rules.go`), drops those rules on Refine and prose request-as-Intent Shape, and refuses `--revise` on a prose request-as-Intent under a pinned knowledge job because `writeRequestIntent` in `shape/request_intent.go` rejects `in.DispatchRequest != in.Request` even when `in.Revise` is set. No repository configures `.kogen/studio-rules.yaml`, and `.kogen/local/knowledge/shape.md` is already the pinned knowledge path for Shape and Refine.

### Need

Retire `.kogen/studio-rules.yaml` reading, remove all use of `github.com/KogenAI/kogen-coordinator/rules`, and fix prose request-as-Intent `--revise` under a pinned knowledge job:

- Delete `shape/studio_rules.go` and `shape/studio_rules_test.go`.
- In `shape/shape.go`, remove the `rules` import, `loadStudioRules`, `shaping.rules`, `sh.withRules` calls, and the `sh.rules.inputs` advisory branch.
- Remove `sh.withRules` calls in `shape/literal.go`, `shape/decision.go`, `shape/contract.go`, and `shape/picture_check.go`.
- In `shape/context_inputs.go`, remove the now-unused `scalarRevision` helper (and its now-unused `bytes` and `encoding/json` imports) and the unused `advisory` parameter on `contextManifest` (updating its callers in `shape/shape.go` and `shape/refine.go`).
- Remove the `## Studio rules` section from `README.md`, and remove the obsolete sentence `"Advisory rule IDs and scalar revisions are retained; rule digests cover rendered JSON lines without the delimiter."` from `contract/README.md`.
- Remove `@SHP-14` from `spec/prose/02-shaping.md`, its scenario from `spec/features/02-shaping.feature`, and its unused step bindings and helper cases from `spec/steps_test.go` (including the `shaping is refused in class` binding used only by `@SHP-14`) and `spec/cases_test.go`.
- In `shape/request_intent.go` (`writeRequestIntent`), check `in.DispatchRequest != "" && in.DispatchRequest != in.Request` only when `in.Revise == ""`, matching model Shape where `--revise` carries correction text and is gated by the package hash.
- Add tests in `shape/knowledge_test.go` and `shape/revise_test.go` proving:
  1. When a checkout contains `.kogen/studio-rules.yaml` pointing at a loopback HTTP server returning HTTP 403, initial Shape, pending answers, Refine (`--revise`), and prose request-as-Intent Shape succeed with zero HTTP requests to the loopback server and write no `.kogen/local/studio-rules` cache.
  2. Rules written in `.kogen/local/knowledge/shape.md` reach initial Shape, pending answers, and Refine (`--revise`).
  3. Calling `Shape` with `Revise` set to the current hash and `DispatchRequest` set to the original request succeeds on a prose request-as-Intent when `Request` holds the correction text, while a non-revise call with a mismatched `DispatchRequest` still fails with `knowledge/request_changed`.

Unchanged: reading `.kogen/local/knowledge/shape.md` in `contextBlocks` and `refine.context`, external Shape guidance digest binding of `shape.md`, design-reference omissions reading from `shape.md`, and all other Shape, Refine, and Approve behavior. Earlier Intents are history; `go build ./...`, `go vet ./...`, `go test ./...`, and `sh spec/check.sh` stay green.

### Acceptance

Each fails on main and passes after, run from the repository root.

1. One-time removal proof: `test ! -e shape/studio_rules.go && test ! -e shape/studio_rules_test.go && ! grep -rn 'kogen-coordinator/rules' shape/ spec/ cmd/ contract/`
2. Documentation and living spec no longer include the retired rule path: `! grep -q '## Studio rules' README.md && ! grep -q 'Advisory rule IDs and scalar revisions' contract/README.md && ! grep -q 'SHP-14' spec/prose/02-shaping.md spec/features/02-shaping.feature`
3. When a checkout contains `.kogen/studio-rules.yaml` pointing at a loopback HTTP server returning HTTP 403 and `.kogen/local/knowledge/shape.md` holds `r1`, initial Shape, pending answers, Refine (`--revise`), and prose request-as-Intent Shape succeed with zero HTTP requests to the loopback server, write no `.kogen/local/studio-rules` cache, and deliver `r1` from `shape.md` to initial Shape, pending answers, and Refine.
4. Calling `Shape` on a prose request-as-Intent with `Revise` set to the current package hash, `DispatchRequest` set to the original request, and `Request` set to correction prose succeeds and updates the Intent, while a non-revise call with a mismatched `DispatchRequest` still fails with `knowledge/request_changed`.
