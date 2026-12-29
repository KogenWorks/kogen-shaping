//go:build spec

package spec

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-shaping/shape"
)

const (
	request            = "Add calc.is_even(n)."
	sameOutcome        = "## Acceptance\n1. Even numbers. Outcome: is_even returns true.\n2. Four. Outcome: true is returned by is_even.\n"
	threeSameOutcome   = "## Acceptance\n1. Even numbers. Outcome: is_even returns true.\n2. Odd numbers. Outcome: is_even returns false.\n3. Four. Outcome: true is returned by is_even.\n"
	longNameReq        = "## Acceptance\n1. " + "even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even even " + ". Outcome: is_even returns true.\n"
	badSilence         = "Add is_even.\nThis change silences * in calc.js: reason.\n"
	badSilenceNoPeriod = "Add is_even.\nThis change silences no-unused in calc.js: reason\n"
	listedBody         = "LISTED-BODY-7f3a"
	listedLine2        = "LISTED-LINE2-4e9b"
	listedContent      = listedBody + "\n" + listedLine2 + "\n"
	extraListedBody    = "EXTRA-LISTED-6b12"
	renamedBody        = "RENAMED-BODY-3c8e"
	linkedBody         = "LINKED-BODY-8a1f"
	removedBody        = "REMOVED-BODY-2a4d"
	parentLinkedBody   = "PARENT-LINKED-9e0c"
	unlistedBody       = "UNLISTED-BODY-91cc"
	nestedUnlistedBody = "NESTED-UNLISTED-44fa"
	changedBody        = "CHANGED-BODY-5d20"
	bundle             = ".kogen/local/bundle/"
	correction         = "Say what odd numbers return."
)

var ready = setup{config: baseConfig, signedIn: true}

func commentPermission(path string) string {
	return "This change adds comments in " + path + ": the request asks for a doc comment."
}

func packageTurns() []turn { return []turn{submit("c1", filesSubmission()), ack("c2")} }

func (w *world) shape(text string) {
	w.shapeIn(w.f.Root, text)
}

func (w *world) shapeIn(projectDir, text string) {
	w.f.newSession()
	w.request = text
	if w.origRequest == "" {
		w.origRequest = text
	}
	w.asked = len(w.f.Prov.requests())
	w.exit, w.err = shape.Shape(background, w.f.S, shape.ShapeInput{Project: projectDir, Slug: slug, Request: text, RequestPath: w.requestPath, Client: w.f.Client, Tools: w.f.tools(),
		EvidenceManifest: w.manifest, EvidenceManifestSHA256: w.digest})
}

func (w *world) approve(hash, by string) {
	w.approveIn(w.f.Root, hash, by)
}

func (w *world) approveIn(projectDir, hash, by string) {
	w.f.newSession()
	w.exit, w.err = shape.Approve(background, w.f.S, shape.ApproveInput{Project: projectDir, Slug: slug, Hash: hash, By: by, Tools: w.f.tools()})
}

func (w *world) preflight(project string) {
	w.f.newSession()
	w.exit, w.err = shape.Preflight(background, w.f.S, shape.PreflightInput{Project: project, Slug: slug, JSON: true, Checkout: map[string]any{"id": "spec"}})
	if w.err != nil {
		w.t.Fatal(w.err)
	}
	out := w.f.Stdout.String()
	if err := json.Unmarshal([]byte(out), &w.data); err != nil || strings.Count(out, "\n") != 1 {
		w.t.Fatalf("preflight did not print one JSON line: %q", out)
	}
}

func (w *world) preflightHuman(project string) {
	w.f.newSession()
	w.exit, w.err = shape.Preflight(background, w.f.S, shape.PreflightInput{Project: project, Slug: slug, JSON: false})
	if w.err != nil {
		w.t.Fatal(w.err)
	}
}

func (w *world) readyDraft() {
	w.readyDraftWith(setup{config: baseConfig, signedIn: true, draft: true}, true)
}

func (w *world) readyDraftWith(s setup, runReadiness bool) {
	s.draft = true
	w.project(s)
	if runReadiness {
		w.f.draft()
	}
	w.hash = w.f.hash()
	w.oldHash = w.hash
	w.oldHead = w.f.head()
}

func (w *world) stage(manifest map[string]any) {
	b, err := json.Marshal(manifest)
	if err != nil {
		w.t.Fatal(err)
	}
	w.f.write(bundle+"manifest.json", string(b))
	w.manifest, w.digest = bundle+"manifest.json", shape.ContentHash(b)
}

func manifest() map[string]any {
	return map[string]any{"row": "spec", "files": map[string]any{"note.txt": shape.ContentHash([]byte(listedContent))}}
}

func (w *world) revise(hash string) {
	w.reviseWith(hash, correction)
}

func (w *world) reviseWith(hash, req string) {
	os.Remove(filepath.Join(w.f.Root, ".kogen/local/readiness/is-even.json"))
	w.f.newSession()
	w.asked = len(w.f.Prov.requests())
	w.exit, w.err = shape.Shape(background, w.f.S, shape.ShapeInput{Project: w.f.Root, Slug: slug, Revise: hash, Request: req, RequestPath: w.requestPath, Client: w.f.Client, Tools: w.f.tools()})
}

const revisedText = "returns True for even integers and False for odd ones."

var contradicting = []string{"Keep calc.add returning a number.", "Make calc.add return a string."}

var sixLineRequest = []string{
	"Improve calc.",
	"Keep calc.add returning a number.",
	"Add calc.is_even(n).",
	"Make calc.add return a string.",
	"Keep calc.add returning a number.",
	"Keep existing exports.",
}

func flipLastHex(h string) string {
	last := h[len(h)-1]
	next := byte('0')
	if last == '0' {
		next = '1'
	}
	return h[:len(h)-1] + string(next)
}

func middleSubstring6(h string) string {
	prefix := h[:6]
	for i := 1; i+6 <= len(h); i++ {
		if sub := h[i : i+6]; sub != prefix {
			return sub
		}
	}
	return h[1:7]
}

func suffix6(h string) string {
	prefix := h[:6]
	if suf := h[len(h)-6:]; suf != prefix {
		return suf
	}
	return h[len(h)-7 : len(h)-1]
}

func (w *world) checkText(text string) {
	w.f.newSession()
	result, err := shape.CheckRequestText(background, w.f.S, shape.RequestTextInput{Project: w.f.Root, Request: text, Client: w.f.Client})
	w.err = err
	w.findings = result.Findings
	w.stdout = strings.Join(result.Findings, "\n")
	w.contradicted = result.Contradictions
}

func (w *world) approval() map[string]any {
	var doc map[string]any
	if err := json.Unmarshal([]byte(w.f.read(".kogen/local/approvals/is-even.json")), &doc); err != nil {
		w.t.Fatal(err)
	}
	return doc
}

func (w *world) toolOutputFor(callID string) string {
	for _, raw := range w.f.Prov.requests() {
		var req map[string]any
		if json.Unmarshal([]byte(raw), &req) != nil {
			continue
		}
		input, _ := req["input"].([]any)
		for _, item := range input {
			m, _ := item.(map[string]any)
			if m["type"] == "function_call_output" && m["call_id"] == callID {
				out, _ := m["output"].(string)
				return out
			}
		}
	}
	return ""
}

func (w *world) checkBundleOutputs() {
	for _, id := range []string{"r-unlisted", "r-manifest", "r-nested", "r-traversal", "r-dir", "r-escape", "r-escape-listed", "l-bundle", "l-sub", "s-bundle", "s-sub"} {
		out := w.toolOutputFor(id)
		w.contains("tool output "+id, out, "evidence_unlisted")
	}
}

func (w *world) checkResumedTranscript(wantCallIDs []string, wantAnswers []string) {
	raw := w.firstResumedRequest()
	if raw == "" {
		w.t.Fatalf("no resumed model request recorded")
	}
	var req map[string]any
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		w.t.Fatalf("decode resumed request: %v", err)
	}
	input, _ := req["input"].([]any)
	calls := map[string]bool{}
	outputs := map[string]bool{}
	for _, item := range input {
		m, _ := item.(map[string]any)
		id, _ := m["call_id"].(string)
		switch m["type"] {
		case "function_call":
			calls[id] = true
		case "function_call_output":
			outputs[id] = true
		}
	}
	for _, id := range wantCallIDs {
		w.equal("resumed transcript function_call "+id, calls[id], true)
		w.equal("resumed transcript function_call_output "+id, outputs[id], true)
	}
	for _, ans := range wantAnswers {
		w.contains("resumed request", raw, ans)
	}
}

func bindings() []binding {
	quoted := `"([^"]*)"`
	runCLI := func(w *world, stdin string, args ...string) {
		dir := w.t.TempDir()
		if w.f != nil {
			dir = w.f.Root
		}
		w.command(dir, stdin, args)
	}
	valid := func(extra ...string) []string {
		return append([]string{"--project", ".", "--slug", "is-even", "--request", "-"}, extra...)
	}
	return append(caseBindings(), []binding{
		bind(`kogen-shape runs with `+quoted, func(w *world, a []string) {
			if a[0] == "--help" || a[0] == "-h" {
				runCLI(w, "", a[0])
				return
			}
			runCLI(w, request, valid(a[0])...)
		}),
		bind(`kogen-shape runs with `+quoted+` and an extra argument`, func(w *world, a []string) {
			runCLI(w, "", a[0], "--project", ".")
		}),
		bind(`kogen-shape runs with no arguments`, func(w *world, _ []string) { runCLI(w, "") }),
		bind(`kogen-shape runs without a project`, func(w *world, _ []string) {
			runCLI(w, request, "--slug", "is-even", "--request", "-")
		}),
		bind(`kogen-shape runs without a slug`, func(w *world, _ []string) {
			runCLI(w, request, "--project", ".", "--request", "-")
		}),
		bind(`kogen-shape runs without a request`, func(w *world, _ []string) { runCLI(w, "", "--project", ".", "--slug", "is-even") }),
		bind(`kogen-shape runs with an extra argument`, func(w *world, _ []string) { runCLI(w, request, valid("extra")...) }),
		bind(`kogen-shape reads a request file that does not exist`, func(w *world, _ []string) {
			runCLI(w, "", "--project", ".", "--slug", "is-even", "--request", "absent.txt")
		}),
		bind(`kogen-shape reads a directory as the request file`, func(w *world, _ []string) {
			runCLI(w, "", "--project", ".", "--slug", "is-even", "--request", w.t.TempDir())
		}),
		bind(`kogen-shape runs with an evidence manifest and no digest`, func(w *world, _ []string) { runCLI(w, request, valid("--evidence-manifest", "m.json")...) }),
		bind(`kogen-shape runs with an evidence digest and no manifest`, func(w *world, _ []string) {
			runCLI(w, request, valid("--evidence-manifest-sha256", strings.Repeat("a", 64))...)
		}),
		bind(`kogen-shape runs with an empty evidence manifest and a valid digest`, func(w *world, _ []string) {
			runCLI(w, request, valid("--evidence-manifest", "", "--evidence-manifest-sha256", strings.Repeat("a", 64))...)
		}),
		bind(`kogen-shape shapes a folder that is not a Git repository`, func(w *world, _ []string) { runCLI(w, request, valid()...) }),
		bind(`kogen-shape shapes the current project`, func(w *world, _ []string) { runCLI(w, request, valid()...) }),
		bind(`kogen-shape shapes a request file whose two scenarios share one outcome`, func(w *world, _ []string) {
			path := filepath.Join(w.t.TempDir(), "req.md")
			if err := os.WriteFile(path, []byte(sameOutcome), 0o600); err != nil {
				w.t.Fatal(err)
			}
			runCLI(w, "", "--project", ".", "--slug", "is-even", "--request", path)
		}),
		bind(`kogen-shape answers one of two pending questions`, func(w *world, _ []string) {
			runCLI(w, "1: a\n", valid()...)
		}),
		bind(`kogen-shape shapes a new request on the existing draft`, func(w *world, _ []string) {
			runCLI(w, request, valid()...)
		}),
		bind(`kogen-shape revises the draft under another hash`, func(w *world, _ []string) {
			runCLI(w, correction, valid("--revise", shape.ContentHash([]byte("another")))...)
		}),
		bind(`the command exits (\d+)`, func(w *world, a []string) { w.equal("exit status", strconv.Itoa(w.exit), a[0]) }),
		bind(`stdout is one JSON result with no intent and no error`, func(w *world, _ []string) {
			w.equal("result", w.result(), map[string]any{"exit_code": 0.0, "intent": nil, "error": nil})
		}),
		bind(`stderr shows the usage line`, func(w *world, _ []string) { w.contains("stderr", w.stderr, "usage: kogen-shape --project") }),
		bind(`the command is refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			doc := w.result()
			w.equal("exit status", strconv.Itoa(w.exit), a[0])
			w.equal("exit_code", fmt.Sprint(doc["exit_code"]), a[0])
			w.equal("intent", doc["intent"], nil)
			message, _ := doc["error"].(string)
			w.contains("error", message, a[1])
		}),
		bind(`the command is refused with exit (\d+) and an error`, func(w *world, a []string) {
			doc := w.result()
			w.equal("exit status", strconv.Itoa(w.exit), a[0])
			w.equal("exit_code", fmt.Sprint(doc["exit_code"]), a[0])
			w.equal("intent", doc["intent"], nil)
			message, _ := doc["error"].(string)
			if strings.TrimSpace(message) == "" {
				w.t.Errorf("error is empty: %v", doc)
			}
		}),

		start(`a signed-in project`, func(w *world, _ []string) { w.project(ready) }),
		start(`a signed-in project with an expired sign-in that refreshes`, func(w *world, _ []string) {
			w.project(setup{config: baseConfig})
			w.f.signInExpired()
			w.f.Prov.mu.Lock()
			w.f.Prov.refreshOK = true
			w.f.Prov.mu.Unlock()
		}),
		start(`a signed-in project with an empty Intent folder`, func(w *world, _ []string) {
			w.project(ready)
			if err := os.MkdirAll(filepath.Join(w.f.Root, ".kogen/intents/is-even"), 0o755); err != nil {
				w.t.Fatal(err)
			}
		}),
		start(`a refused draft`, func(w *world, _ []string) {
			w.readyDraftWith(setup{config: baseConfig, signedIn: true}, false)
			w.f.write(".kogen/local/shaping/is-even/not-ready.json", `{"gate":"readiness","problems":["failed"]}`)
		}),
		start(`a refused draft with a stale approval`, func(w *world, _ []string) {
			w.readyDraftWith(setup{config: baseConfig, signedIn: true}, false)
			w.f.write(".kogen/local/shaping/is-even/not-ready.json", `{"gate":"readiness","problems":["failed"]}`)
			oldApproval, _ := json.Marshal(map[string]any{
				"slug": slug, "sha256": shape.ContentHash([]byte("earlier-package")),
				"base": w.f.head(), "approver": "Spec Approver <approver@example.invalid>",
				"approved_at": "2026-12-27T00:00:00Z",
			})
			w.f.write(".kogen/local/approvals/is-even.json", string(oldApproval))
		}),
		start(`a shaped draft with a source receipt`, func(w *world, _ []string) {
			w.project(ready)
			w.script(packageTurns()...)
			w.shape(request)
			w.equal("initial shape exit", w.exit, 0)
			w.hash = w.f.hash()
			w.oldHash = w.hash
			w.oldHead = w.f.head()
		}),
		start(`a draft with a source receipt`, func(w *world, _ []string) {
			w.project(ready)
			w.script(packageTurns()...)
			w.shape(request)
			w.equal("initial shape exit", w.exit, 0)
			os.RemoveAll(filepath.Join(w.f.Root, ".kogen/local/shaping/is-even"))
			w.hash = w.f.hash()
			w.oldHash = w.hash
			w.oldHead = w.f.head()
		}),
		start(`a signed-in project whose acceptance already passes`, func(w *world, _ []string) { w.project(setup{config: baseConfig, report: "PASSED", signedIn: true}) }),
		start(`a signed-in project whose acceptance has one failing and one passing scenario`, func(w *world, _ []string) { w.project(setup{config: baseConfig, report: "MIXED", signedIn: true}) }),
		start(`a signed-in project whose three scenarios have two failing and one passing`, func(w *world, _ []string) { w.project(setup{config: baseConfig, report: "MIXED3", signedIn: true}) }),
		start(`a signed-in project without an acceptance command`, func(w *world, _ []string) { w.project(setup{config: noAcceptance, signedIn: true}) }),
		start(`a signed-in project with an empty acceptance command`, func(w *world, _ []string) { w.project(setup{config: emptyAccept, signedIn: true}) }),
		start(`a signed-in project with a blank acceptance command`, func(w *world, _ []string) { w.project(setup{config: blankAccept, signedIn: true}) }),
		start(`a project that is not signed in`, func(w *world, _ []string) { w.project(setup{config: baseConfig}) }),
		start(`a project with corrupt credentials`, func(w *world, _ []string) {
			w.project(setup{config: baseConfig})
			w.f.signInCorrupt()
		}),
		start(`a signed-in project protecting `+quoted, func(w *world, a []string) {
			w.project(setup{config: fmt.Sprintf(protectConfig, a[0]), signedIn: true})
			w.f.write("settings/app.cfg", "enabled = false\n")
			w.f.git("add", "-A")
			w.f.git("commit", "-qm", "settings")
		}),
		start(`a signed-in project protecting `+quoted+` and `+quoted, func(w *world, a []string) {
			w.project(setup{config: fmt.Sprintf(protectTwoCfg, a[0], a[1]), signedIn: true})
			w.f.write("settings/app.cfg", "enabled = false\n")
			w.f.write("guard.txt", "protected\n")
			w.f.git("add", "-A")
			w.f.git("commit", "-qm", "settings and guard")
		}),
		start(`a signed-in project with a landed prerequisite and origin `+quoted, func(w *world, a []string) {
			w.project(ready)
			w.f.git("remote", "add", "origin", "https://example.invalid/org/"+a[0]+".git")
			w.f.git("commit", "-q", "--allow-empty", "-m", "Land prerequisite\n\nKogen-Intent: landed-intent")
		}),
		start(`a signed-in project with Studio rules that cannot be read`, func(w *world, _ []string) {
			w.project(ready)
			w.f.write(".kogen/studio-rules.yaml", "version: 1\nurl: http://127.0.0.1:1\nworkspace_id: w\nproduct_id: p\nrepo: r\ntoken_env: SPEC_STUDIO_TOKEN\non_unavailable: unavailable\n")
			w.f.git("add", "-A")
			w.f.git("commit", "-qm", "rules")
		}),
		start(`a signed-in project with Studio rules whose token is missing`, func(w *world, _ []string) {
			w.project(ready)
			w.f.write(".kogen/studio-rules.yaml", "version: 1\nurl: https://studio.example.invalid\nworkspace_id: w\nproduct_id: p\nrepo: r\ntoken_env: SPEC_ABSENT_STUDIO_TOKEN\non_unavailable: unavailable\n")
			w.f.git("add", "-A")
			w.f.git("commit", "-qm", "rules no token")
		}),
		start(`a signed-in project with Studio rules cached for a question round`, func(w *world, _ []string) {
			w.project(ready)
			w.f.Env = append(w.f.Env, "SPEC_STUDIO_TOKEN=spec-token")
			w.f.write(".kogen/studio-rules.yaml", "version: 1\nurl: http://127.0.0.1:1\nworkspace_id: w\nproduct_id: p\nrepo: r\ntoken_env: SPEC_STUDIO_TOKEN\non_unavailable: unavailable\n")
			w.f.git("add", "-A")
			w.f.git("commit", "-qm", "rules cached")
			scopeHash := shape.ContentHash([]byte("w\x00p\x00r"))
			emptyHash := shape.ContentHash([]byte("[]"))
			snap := fmt.Sprintf(`{"authority":"advisory","scope":{"workspace_id":"w","product_id":"p","repo":"r"},"rules":[],"content_hash":"sha256:%s","retrieved_at":"2026-12-27T00:00:00Z"}`, emptyHash)
			w.f.write(".kogen/local/studio-rules/"+scopeHash+".json", snap)
		}),
		bind(`the Studio rules cache is removed and the answer `+quoted+` is shaped`, func(w *world, a []string) {
			os.RemoveAll(filepath.Join(w.f.Root, ".kogen/local/studio-rules"))
			w.shape(a[0] + "\n")
		}),
		bind(`the shaper submits the package`, func(w *world, _ []string) { w.script(packageTurns()...) }),
		bind(`the shaper submits a package that permits comments in `+quoted, func(w *world, a []string) {
			sub := filesSubmission()
			sub["files"].([]any)[0].(map[string]any)["content"] = intentMD + "\n" + commentPermission(a[0]) + "\n"
			w.script(submit("c1", sub), ack("c2"))
		}),
		bind(`a request permitting comments in `+quoted+` is shaped`, func(w *world, a []string) {
			w.shape(request + "\n" + commentPermission(a[0]) + "\n")
		}),
		bind(`a request naming a proven commit is shaped`, func(w *world, _ []string) {
			w.shape("Apply the change to `.kogen/project.yaml`.\n\n```kogen-commit\nlab/change " + strings.Repeat("a", 40) + "\n```\n")
		}),
		bind(`the card permits comments in `+quoted, func(w *world, a []string) {
			w.contains("card", w.f.Stdout.String(), "Permitted comments\n  - "+commentPermission(a[0])+"\n")
		}),
		bind(`the shaper submits the three-scenario package`, func(w *world, _ []string) {
			w.script(submit("c1", threeScenarioSubmission()), ackFor("c2", threeScenarioFeature))
		}),
		bind(`the shaper proposes files before submitting the package`, func(w *world, _ []string) {
			w.script(
				answer(call("i1", "read_file", map[string]any{"path": "README.md"}), call("p1", "propose_files", map[string]any{"files": []any{
					map[string]any{"path": intentPath, "content": intentMD},
					map[string]any{"path": featurePath, "content": feature},
				}})),
				answer(call("c1", "submit", map[string]any{"files": []any{
					map[string]any{"path": stepFilePath, "content": steps},
				}})),
				ack("c2"),
			)
		}),
		bind(`the provider fails transiently once before the shaper submits the package`, func(w *world, _ []string) {
			w.script(failTransient())
			w.script(packageTurns()...)
		}),
		bind(`the shaper asks `+quoted+` before it submits`, func(w *world, a []string) {
			w.script(answer(call("q1", "submit", map[string]any{"questions": []any{map[string]any{"question": a[0], "options": []any{
				map[string]any{"label": "yes"}, map[string]any{"label": "no"}}}}})))
			w.script(packageTurns()...)
		}),
		bind(`the shaper asks `+quoted+` before a provider failure and then submits`, func(w *world, a []string) {
			w.script(
				answer(call("q1", "submit", map[string]any{"questions": []any{map[string]any{"question": a[0], "options": []any{
					map[string]any{"label": "yes"}, map[string]any{"label": "no"}}}}})),
				failTurn(),
			)
			w.script(packageTurns()...)
		}),
		bind(`the shaper asks two questions before it submits`, func(w *world, _ []string) {
			w.f.Prov.mu.Lock()
			w.f.Prov.qClasses = []string{"ui_ux", "ui_ux"}
			w.f.Prov.mu.Unlock()
			w.script(answer(call("q1", "submit", map[string]any{"questions": []any{
				map[string]any{"question": "Should odd numbers raise?", "options": []any{map[string]any{"label": "yes"}, map[string]any{"label": "no"}}},
				map[string]any{"question": "Should zero be even?", "options": []any{map[string]any{"label": "yes"}, map[string]any{"label": "no"}}},
			}})))
			w.script(packageTurns()...)
		}),
		bind(`the shaper inspects and proposes files before asking two questions`, func(w *world, _ []string) {
			w.f.Prov.mu.Lock()
			w.f.Prov.qClasses = []string{"ui_ux", "ui_ux"}
			w.f.Prov.mu.Unlock()
			w.script(
				answer(
					call("i1", "read_file", map[string]any{"path": "README.md"}),
					call("p1", "propose_files", map[string]any{"files": []any{
						map[string]any{"path": intentPath, "content": intentMD},
						map[string]any{"path": featurePath, "content": feature},
					}}),
				),
				answer(call("q1", "submit", map[string]any{"questions": []any{
					map[string]any{"question": "Should odd numbers raise?", "options": []any{map[string]any{"label": "yes"}, map[string]any{"label": "no"}}},
					map[string]any{"question": "Should zero be even?", "options": []any{map[string]any{"label": "yes"}, map[string]any{"label": "no"}}},
				}})),
				answer(call("c1", "submit", map[string]any{"files": []any{
					map[string]any{"path": stepFilePath, "content": steps},
				}})),
				answer(call("c2", "submit", map[string]any{"files": []any{
					map[string]any{"path": featurePath, "content": feature},
				}})),
			)
		}),
		bind(`the provider stalls`, func(w *world, _ []string) { w.script(stalled()) }),
		bind(`the provider drops after 20 minutes before submitting the package`, func(w *world, _ []string) {
			w.script(stalledFor(20 * time.Minute))
			w.script(packageTurns()...)
		}),
		bind(`the request is shaped`, func(w *world, _ []string) { w.shape(request) }),
		bind(`the request is shaped from the working directory`, func(w *world, _ []string) { w.shapeIn("", request) }),
		bind(`the request is shaped from a relative project path`, func(w *world, _ []string) { w.shapeIn(".", request) }),
		bind(`the answer `+quoted+` is shaped`, func(w *world, a []string) { w.shape(a[0] + "\n") }),
		bind(`a valid boundary request with a 200-rune name and landed prerequisite is shaped`, func(w *world, _ []string) {
			name200 := strings.Repeat("é", 200)
			note := strings.Repeat("note ", 50)
			req := "## Acceptance\n1. " + name200 + ". Outcome: is_even returns true.\n2. Odd numbers. Outcome: is_even returns false.\n\n" + note + "\nDepends-on: landed-intent\nDepends-on: other-repo/unlanded\n"
			w.shape(req)
		}),
		bind(`a request that demands an edit of the protected file is shaped`, func(w *world, _ []string) {
			w.shape("Add calc.is_even(n). Edit `settings/app.cfg` to enable it.")
		}),
		bind(`a request with active, passive, dot-slash, root-file, negated and unprotected file statements is shaped`, func(w *world, _ []string) {
			w.shape("Add calc.is_even(n). Edit `settings/app.cfg` to enable it. `settings/app.cfg` must be updated for defaults. Do not edit `settings/app.cfg`.\nModify `./settings/app.cfg` now. Update `guard.txt` with notes. Edit `calc.js` to add is_even.")
		}),
		bind(`shaping exits (\d+)`, func(w *world, a []string) {
			w.equal("exit status of "+w.told(), strconv.Itoa(w.exit), a[0])
		}),
		bind(`shaping is refused as `+quoted, func(w *world, a []string) { w.refusal("", a[0]) }),
		bind(`shaping is refused in class `+quoted, func(w *world, a []string) { w.refusal(a[0], "") }),
		bind(`shaping is refused in class `+quoted+` as `+quoted, func(w *world, a []string) { w.refusal(a[0], a[1]) }),
		bind(`the user is told `+quoted, func(w *world, a []string) { w.contains("output", w.told(), a[0]) }),
		bind(`the user is told the wait exceeded 30 minutes`, func(w *world, _ []string) {
			w.contains("output", w.told(), "ChatGPT response wait exceeded 30 minutes")
		}),
		bind(`one response budget of `+quoted+` is recorded`, func(w *world, a []string) {
			var budgets []any
			for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
				if e["event"] == "response_budget" {
					budgets = append(budgets, e["budget"])
				}
			}
			w.equal("response budgets", budgets, []any{a[0]})
		}),
		bind(`one refine response budget of `+quoted+` is recorded`, func(w *world, a []string) {
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/refinements/*/events.ndjson"))
			if err != nil || len(matches) != 1 {
				w.t.Fatalf("refinement events files = %v (%v)", matches, err)
			}
			rel, _ := filepath.Rel(w.f.Root, matches[0])
			var budgets []any
			for _, e := range w.f.events(rel) {
				if e["event"] == "response_budget" {
					budgets = append(budgets, e["budget"])
				}
			}
			w.equal("refine response budgets", budgets, []any{a[0]})
		}),
		bind(`a studio_rules_refused event is recorded`, func(w *world, _ []string) {
			found := 0
			for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
				if e["event"] == "studio_rules_refused" {
					found++
				}
			}
			w.equal("studio_rules_refused count", found, 1)
		}),
		bind(`the package files hold exactly the submitted text`, func(w *world, _ []string) {
			want := w.want
			if want == nil {
				want = map[string]string{intentPath: intentMD, featurePath: feature, stepFilePath: steps}
			}
			for path, text := range want {
				w.equal(path, w.f.read(path), text)
			}
		}),
		bind(`no approval exists`, func(w *world, _ []string) {
			w.equal("approval file exists", w.exists(".kogen/local/approvals/is-even.json"), false)
		}),
		bind(`the existing approval still exists`, func(w *world, _ []string) {
			w.equal("approval file exists", w.exists(".kogen/local/approvals/is-even.json"), true)
		}),
		bind(`no intent is published`, func(w *world, _ []string) { w.equal("intent.md exists", w.exists(intentPath), false) }),
		bind(`no shaping record directory remains`, func(w *world, _ []string) {
			w.equal("shaping record dir exists", w.exists(".kogen/local/shaping/is-even"), false)
		}),
		bind(`no pending question state remains`, func(w *world, _ []string) {
			w.equal("state.json exists", w.exists(".kogen/local/shaping/is-even/state.json"), false)
			w.equal("questions.json exists", w.exists(".kogen/local/shaping/is-even/questions.json"), false)
		}),
		bind(`the model was never asked`, func(w *world, _ []string) { w.equal("model requests", len(w.f.Prov.requests()), 0) }),
		bind(`the model was asked`, func(w *world, _ []string) {
			if len(w.f.Prov.requests()) == 0 {
				w.t.Errorf("model was never asked: %s", w.told())
			}
		}),
		bind(`the second run asked the model nothing`, func(w *world, _ []string) {
			w.equal("model requests of the second run", len(w.f.Prov.requests()), w.asked)
		}),
		bind(`the pending question is `+quoted, func(w *world, a []string) {
			w.contains("questions.json", w.f.read(".kogen/local/shaping/is-even/questions.json"), a[0])
		}),
		bind(`the pending question does not include `+quoted, func(w *world, a []string) {
			w.missing("questions.json", w.f.read(".kogen/local/shaping/is-even/questions.json"), a[0])
		}),
		bind(`the resumed model request carries the saved conversation and completed answers`, func(w *world, _ []string) {
			w.checkResumedTranscript([]string{"i1", "p1", "q1"}, []string{"1: yes (answer: 1: a)", "answer: 2: return false"})
		}),
		bind(`one context receipt of kind `+quoted+` carries the digest of the request`, func(w *world, a []string) {
			var digests []any
			for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
				if e["event"] == "context_inputs" {
					m, _ := e["input_manifest"].(map[string]any)
					r, _ := m["request"].(map[string]any)
					digests = append(digests, e["kind"], r["sha256"])
				}
			}
			w.equal("context receipts", digests, []any{a[0], shape.ContentHash([]byte(w.request))})
		}),
		bind(`all (\d) context receipts of kind `+quoted+` carry the digest of the original request`, func(w *world, a []string) {
			want := shape.ContentHash([]byte(w.origRequest))
			var digests []any
			for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
				if e["event"] == "context_inputs" {
					m, _ := e["input_manifest"].(map[string]any)
					r, _ := m["request"].(map[string]any)
					digests = append(digests, e["kind"], r["sha256"])
				}
			}
			n, _ := strconv.Atoi(a[0])
			all := slices.Repeat([]any{a[1], want}, n)
			w.equal("resumed context receipts", digests, all)
		}),
		bind(`one context receipt of kind `+quoted+` carries the digest of the repaired request`, func(w *world, a []string) {
			repaired := "Add calc.is_even(n).\n`settings/app.cfg` is protected: the change must not touch it."
			var digests []any
			for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
				if e["event"] == "context_inputs" {
					m, _ := e["input_manifest"].(map[string]any)
					r, _ := m["request"].(map[string]any)
					digests = append(digests, e["kind"], r["sha256"])
				}
			}
			w.equal("context receipts", digests, []any{a[0], shape.ContentHash([]byte(repaired))})
		}),
		bind(`one refine context receipt carries the digest of the correction`, func(w *world, _ []string) {
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/refinements/*/events.ndjson"))
			if err != nil || len(matches) != 1 {
				w.t.Fatalf("refinement events files = %v (%v)", matches, err)
			}
			rel, _ := filepath.Rel(w.f.Root, matches[0])
			var digests []any
			for _, e := range w.f.events(rel) {
				if e["event"] == "context_inputs" {
					m, _ := e["input_manifest"].(map[string]any)
					r, _ := m["request"].(map[string]any)
					digests = append(digests, e["kind"], r["sha256"])
				}
			}
			w.equal("refine context receipts", digests, []any{"refine", shape.ContentHash([]byte(correction))})
		}),
		bind(`the model was told the protected files must not be touched once`, func(w *world, _ []string) {
			first := w.f.Prov.requests()[0]
			for _, notice := range []string{
				"`settings/app.cfg` is protected: the change must not touch it.",
				"`./settings/app.cfg` is protected: the change must not touch it.",
				"`guard.txt` is protected: the change must not touch it.",
			} {
				w.contains("first request", first, notice)
				w.equal("notice count for "+notice, strings.Count(first, notice), 1)
			}
		}),
		bind(`the model was never told to edit the protected files`, func(w *world, _ []string) {
			sent := w.sent()
			w.missing("model requests", sent, "Edit `settings/app.cfg`")
			w.missing("model requests", sent, "`settings/app.cfg` must be updated")
			w.missing("model requests", sent, "Modify `./settings/app.cfg`")
			w.missing("model requests", sent, "Update `guard.txt`")
		}),
		bind(`the model kept the negated protected statement and unprotected edit`, func(w *world, _ []string) {
			first := w.f.Prov.requests()[0]
			w.contains("first request", first, "Do not edit `settings/app.cfg`.")
			w.contains("first request", first, "Edit `calc.js` to add is_even.")
		}),

		start(`a signed-in project with a staged evidence bundle`, func(w *world, _ []string) {
			w.project(ready)
			w.f.write(bundle+"note.txt", listedContent)
			w.f.write(bundle+"other.txt", unlistedBody)
			w.f.write(bundle+"sub/secret.txt", nestedUnlistedBody)
			w.stage(manifest())
		}),
		start(`a signed-in project with a two-file staged evidence bundle`, func(w *world, _ []string) {
			w.project(ready)
			w.f.write(bundle+"note.txt", listedContent)
			w.f.write(bundle+"extra.txt", extraListedBody)
			w.f.write(bundle+"other.txt", unlistedBody)
			w.stage(map[string]any{"row": "spec", "files": map[string]any{
				"note.txt":  shape.ContentHash([]byte(listedContent)),
				"extra.txt": shape.ContentHash([]byte(extraListedBody)),
			}})
		}),
		start(`a signed-in project with an oversized staged evidence manifest`, func(w *world, _ []string) {
			w.project(ready)
			w.stage(map[string]any{"row": strings.Repeat("a", 66000), "files": map[string]any{}})
		}),
		start(`a signed-in project with a five-file staged evidence bundle`, func(w *world, _ []string) {
			w.project(ready)
			w.f.write(bundle+"note.txt", listedBody)
			w.f.write(bundle+"renamed.txt", renamedBody)
			w.f.write(bundle+"linked.txt", linkedBody)
			w.f.write(bundle+"removed.txt", removedBody)
			w.f.write(bundle+"sub/nested.txt", parentLinkedBody)
			w.stage(map[string]any{"row": "spec", "files": map[string]any{
				"note.txt":       shape.ContentHash([]byte(listedBody)),
				"renamed.txt":    shape.ContentHash([]byte(renamedBody)),
				"linked.txt":     shape.ContentHash([]byte(linkedBody)),
				"removed.txt":    shape.ContentHash([]byte(removedBody)),
				"sub/nested.txt": shape.ContentHash([]byte(parentLinkedBody)),
			}})
		}),
		bind(`symlinks outside the bundle point to the unlisted and listed bundle files`, func(w *world, _ []string) {
			if err := os.Symlink(filepath.Join(w.f.Root, bundle+"other.txt"), filepath.Join(w.f.Root, "escape.txt")); err != nil {
				w.t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(w.f.Root, bundle+"note.txt"), filepath.Join(w.f.Root, "escape-listed.txt")); err != nil {
				w.t.Fatal(err)
			}
		}),
		bind(`the shaper exercises every read, list and search route on the bundle before submitting`, func(w *world, _ []string) {
			w.script(answer(
				call("r-listed", "read_file", map[string]any{"path": bundle + "note.txt"}),
				call("r-range", "read_file", map[string]any{"path": bundle + "note.txt", "start_line": 2, "end_line": 2}),
				call("r-unlisted", "read_file", map[string]any{"path": bundle + "other.txt"}),
				call("r-manifest", "read_file", map[string]any{"path": bundle + "manifest.json"}),
				call("r-nested", "read_file", map[string]any{"path": bundle + "sub/secret.txt"}),
				call("r-traversal", "read_file", map[string]any{"path": "README.md/../" + bundle + "other.txt"}),
				call("r-dir", "read_file", map[string]any{"path": strings.TrimSuffix(bundle, "/")}),
				call("r-escape", "read_file", map[string]any{"path": "escape.txt"}),
				call("r-escape-listed", "read_file", map[string]any{"path": "escape-listed.txt"}),
				call("l-bundle", "list_files", map[string]any{"path": strings.TrimSuffix(bundle, "/")}),
				call("l-sub", "list_files", map[string]any{"path": bundle + "sub"}),
				call("s-bundle", "search_text", map[string]any{"path": strings.TrimSuffix(bundle, "/"), "query": "BODY"}),
				call("s-sub", "search_text", map[string]any{"path": bundle + "sub", "query": "NESTED"}),
				call("l-local", "list_files", map[string]any{"path": ".kogen/local"}),
				call("s-local", "search_text", map[string]any{"path": ".kogen/local", "query": "UNLISTED"}),
				call("l-kogen", "list_files", map[string]any{"path": ".kogen"}),
				call("s-kogen", "search_text", map[string]any{"path": ".kogen", "query": "BODY"}),
				call("l-root", "list_files", map[string]any{}),
				call("s-root", "search_text", map[string]any{"query": "UNLISTED"}),
			))
			w.script(packageTurns()...)
		}),
		bind(`the five listed files are modified, renamed, symlinked, removed and parent-symlinked before the shaper reads them( again)?`, func(w *world, a []string) {
			if a[0] != "" {
				w.script(answer(
					call("e-mod", "read_file", map[string]any{"path": bundle + "note.txt"}),
					call("e-ren", "read_file", map[string]any{"path": bundle + "renamed.txt"}),
					call("e-lnk", "read_file", map[string]any{"path": bundle + "linked.txt"}),
					call("e-rem", "read_file", map[string]any{"path": bundle + "removed.txt"}),
					call("e-plnk", "read_file", map[string]any{"path": bundle + "sub/nested.txt"}),
				))
			}
			read := answer(
				call("r-mod", "read_file", map[string]any{"path": bundle + "note.txt"}),
				call("r-ren", "read_file", map[string]any{"path": bundle + "renamed.txt"}),
				call("r-lnk", "read_file", map[string]any{"path": bundle + "linked.txt"}),
				call("r-rem", "read_file", map[string]any{"path": bundle + "removed.txt"}),
				call("r-plnk", "read_file", map[string]any{"path": bundle + "sub/nested.txt"}),
			)
			notePath := filepath.Join(w.f.Root, bundle+"note.txt")
			renPath := filepath.Join(w.f.Root, bundle+"renamed.txt")
			renTmp := filepath.Join(w.f.Root, bundle+"renamed.txt.new")
			lnkPath := filepath.Join(w.f.Root, bundle+"linked.txt")
			lnkReal := filepath.Join(w.f.Root, bundle+"linked-real.txt")
			remPath := filepath.Join(w.f.Root, bundle+"removed.txt")
			subDir := filepath.Join(w.f.Root, bundle+"sub")
			subReal := filepath.Join(w.f.Root, bundle+"sub-real")
			read.before = func() {
				w.f.writeAbs(notePath, changedBody)
				w.f.writeAbs(renTmp, renamedBody)
				if err := os.Rename(renTmp, renPath); err != nil {
					w.t.Fatal(err)
				}
				w.f.writeAbs(lnkReal, linkedBody)
				os.Remove(lnkPath)
				if err := os.Symlink("linked-real.txt", lnkPath); err != nil {
					w.t.Fatal(err)
				}
				os.Remove(remPath)
				if err := os.Rename(subDir, subReal); err != nil {
					w.t.Fatal(err)
				}
				if err := os.Symlink("sub-real", subDir); err != nil {
					w.t.Fatal(err)
				}
			}
			w.script(read)
			w.script(packageTurns()...)
		}),
		bind(`the modified file read failed with `+quoted+` without serving changed bytes`, func(w *world, a []string) {
			out := w.toolOutputFor("r-mod")
			w.contains("r-mod output", out, a[0])
			w.missing("model requests", w.sent(), changedBody)
		}),
		bind(`the renamed file read failed with `+quoted+` without serving the file`, func(w *world, a []string) {
			out := w.toolOutputFor("r-ren")
			w.contains("r-ren output", out, a[0])
			w.missing("model requests", w.sent(), renamedBody)
		}),
		bind(`the symlinked file read failed with `+quoted+` without serving the file`, func(w *world, a []string) {
			out := w.toolOutputFor("r-lnk")
			w.contains("r-lnk output", out, a[0])
			w.missing("model requests", w.sent(), linkedBody)
		}),
		bind(`the removed file read failed with `+quoted+` without serving the file`, func(w *world, a []string) {
			out := w.toolOutputFor("r-rem")
			w.contains("r-rem output", out, a[0])
			w.missing("model requests", w.sent(), removedBody)
		}),
		bind(`the parent-symlinked file read failed with `+quoted+` without serving the file`, func(w *world, a []string) {
			out := w.toolOutputFor("r-plnk")
			w.contains("r-plnk output", out, a[0])
			w.missing("model requests", w.sent(), parentLinkedBody)
		}),
		bind(`the manifest lists more than 256 files`, func(w *world, _ []string) {
			files := map[string]any{}
			h := shape.ContentHash([]byte("x"))
			for i := 0; i < 257; i++ {
				files[fmt.Sprintf("f%03d.txt", i)] = h
			}
			w.stage(map[string]any{"row": "spec", "files": files})
		}),
		bind(`the request is shaped with the bundle`, func(w *world, _ []string) { w.shape(request) }),
		bind(`the answer `+quoted+` is shaped without the bundle`, func(w *world, a []string) {
			w.manifest, w.digest = "", ""
			w.shape(a[0] + "\n")
		}),
		bind(`the answer `+quoted+` is shaped with a different staged bundle`, func(w *world, a []string) {
			w.f.write(".kogen/local/bundle2/note.txt", listedContent)
			b, _ := json.Marshal(map[string]any{"row": "spec2", "files": map[string]any{"note.txt": shape.ContentHash([]byte(listedContent))}})
			w.f.write(".kogen/local/bundle2/manifest.json", string(b))
			w.manifest, w.digest = ".kogen/local/bundle2/manifest.json", shape.ContentHash(b)
			w.shape(a[0] + "\n")
		}),
		bind(`a staged bundle is added and the answer `+quoted+` is shaped with it`, func(w *world, a []string) {
			w.f.write(bundle+"note.txt", listedContent)
			w.stage(manifest())
			w.shape(a[0] + "\n")
		}),
		bind(`the request is shaped with a wrong digest`, func(w *world, _ []string) {
			w.digest = strings.Repeat("0", 64)
			w.shape(request)
		}),
		bind(`the request is shaped with a malformed expected digest`, func(w *world, _ []string) {
			w.digest = strings.Repeat("a", 63)
			w.shape(request)
		}),
		bind(`the manifest file is removed and the request is shaped with the bundle`, func(w *world, _ []string) {
			w.digest = shape.ContentHash([]byte(w.f.read(w.manifest)))
			os.Remove(filepath.Join(w.f.Root, w.manifest))
			w.shape(request)
		}),
		bind(`the manifest path is a directory and the request is shaped with the bundle`, func(w *world, _ []string) {
			dir := filepath.Join(w.f.Root, bundle+"as-dir")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				w.t.Fatal(err)
			}
			w.manifest = bundle + "as-dir"
			w.digest = strings.Repeat("a", 64)
			w.shape(request)
		}),
		bind(`the request is shaped with the manifest outside the local folder`, func(w *world, _ []string) {
			w.f.write("manifest.json", w.f.read(bundle+"manifest.json"))
			w.f.write("note.txt", listedContent)
			w.manifest = "manifest.json"
			w.shape(request)
		}),
		bind(`the request is shaped with a manifest directly under \.kogen`, func(w *world, _ []string) {
			w.f.write(".kogen/manifest.json", w.f.read(bundle+"manifest.json"))
			w.f.write(".kogen/note.txt", listedContent)
			w.manifest = ".kogen/manifest.json"
			w.shape(request)
		}),
		bind(`the request is shaped with a manifest under a sibling local prefix`, func(w *world, _ []string) {
			w.f.write(".kogen/local-other/manifest.json", w.f.read(bundle+"manifest.json"))
			w.f.write(".kogen/local-other/note.txt", listedContent)
			w.manifest = ".kogen/local-other/manifest.json"
			w.shape(request)
		}),
		bind(`the request is shaped with a manifest whose interior path contains \.kogen/local`, func(w *world, _ []string) {
			w.f.write("sub/.kogen/local/manifest.json", w.f.read(bundle+"manifest.json"))
			w.f.write("sub/.kogen/local/note.txt", listedContent)
			w.manifest = "sub/.kogen/local/manifest.json"
			w.shape(request)
		}),
		bind(`the request is shaped with a traversal manifest path`, func(w *world, _ []string) {
			outside := filepath.Join(w.f.Aux, "outside-manifest.json")
			w.f.writeAbs(outside, w.f.read(bundle+"manifest.json"))
			w.manifest = ".kogen/local/../../../outside-manifest.json"
			w.shape(request)
		}),
		bind(`the request is shaped with an absolute manifest path outside the checkout`, func(w *world, _ []string) {
			outside := filepath.Join(w.f.Aux, "abs-manifest.json")
			w.f.writeAbs(outside, w.f.read(bundle+"manifest.json"))
			w.manifest = outside
			w.shape(request)
		}),
		bind(`the request is shaped with the absolute manifest path inside local`, func(w *world, _ []string) {
			w.manifest = filepath.Join(w.f.Root, bundle+"manifest.json")
			w.shape(request)
		}),
		bind(`the first model request names both listed files as non-authoritative`, func(w *world, _ []string) {
			first := ""
			if all := w.f.Prov.requests(); len(all) > 0 {
				first = all[0]
			}
			w.contains("first request", first, "Evidence manifest: ")
			w.contains("first request", first, "non-authoritative")
			w.contains("first request", first, "note.txt")
			w.contains("first request", first, shape.ContentHash([]byte(listedContent)))
			w.contains("first request", first, "extra.txt")
			w.contains("first request", first, shape.ContentHash([]byte(extraListedBody)))
		}),
		bind(`no model request holds any listed body`, func(w *world, _ []string) {
			w.missing("model requests", w.sent(), listedBody)
			w.missing("model requests", w.sent(), extraListedBody)
		}),
		bind(`no model request names or holds the unlisted file`, func(w *world, _ []string) {
			w.missing("model requests", w.sent(), "other.txt")
			w.missing("model requests", w.sent(), unlistedBody)
		}),
		bind(`the evidence attachment event carries no file body`, func(w *world, _ []string) {
			found := 0
			for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
				if e["event"] == "evidence_attachment" {
					found++
					b, _ := json.Marshal(e)
					text := string(b)
					w.contains("evidence_attachment", text, w.digest)
					w.contains("evidence_attachment", text, "note.txt")
					w.contains("evidence_attachment", text, "extra.txt")
					w.missing("evidence_attachment", text, "other.txt")
					w.missing("evidence_attachment", text, listedBody)
					w.missing("evidence_attachment", text, extraListedBody)
					w.missing("evidence_attachment", text, unlistedBody)
				}
			}
			w.equal("evidence_attachment count", found, 1)
		}),
		bind(`every unlisted bundle read, manifest read, nested read, traversal, symlink escape, list and search was refused as "evidence_unlisted"`, func(w *world, _ []string) {
			w.checkBundleOutputs()
		}),
		bind(`ancestor list and search hid the bundle entries`, func(w *world, _ []string) {
			for _, id := range []string{"l-local", "l-kogen", "l-root"} {
				w.missing(id+" output", w.toolOutputFor(id), "other.txt")
				w.missing(id+" output", w.toolOutputFor(id), "note.txt")
				w.missing(id+" output", w.toolOutputFor(id), "secret.txt")
			}
			for _, id := range []string{"s-local", "s-kogen", "s-root"} {
				w.missing(id+" output", w.toolOutputFor(id), unlistedBody)
				w.missing(id+" output", w.toolOutputFor(id), nestedUnlistedBody)
				w.missing(id+" output", w.toolOutputFor(id), listedBody)
			}
		}),
		bind(`the model never received the unlisted body`, func(w *world, _ []string) {
			w.missing("model requests", w.sent(), unlistedBody)
			w.missing("model requests", w.sent(), nestedUnlistedBody)
		}),
		bind(`the bundle is refused with exit (\d+) as `+quoted, func(w *world, a []string) {
			w.equal("exit status", strconv.Itoa(w.exit), a[0])
			w.refusal("shape", a[1])
			w.equal("model requests", len(w.f.Prov.requests()), w.asked)
		}),

		start(`a ready draft`, func(w *world, _ []string) { w.readyDraft() }),
		start(`a committed draft`, func(w *world, _ []string) {
			w.readyDraftWith(setup{config: baseConfig, signedIn: true}, false)
		}),
		start(`a ready draft without an acceptance command`, func(w *world, _ []string) {
			w.readyDraftWith(setup{config: noAcceptance, signedIn: true}, false)
		}),
		start(`a ready draft with an empty acceptance command`, func(w *world, _ []string) {
			w.readyDraftWith(setup{config: emptyAccept, signedIn: true}, false)
		}),
		start(`a committed draft that is not signed in`, func(w *world, _ []string) {
			w.readyDraftWith(setup{config: baseConfig, signedIn: false}, false)
		}),
		start(`a committed draft without a Git identity`, func(w *world, _ []string) {
			w.readyDraftWith(setup{config: baseConfig, signedIn: true}, false)
			w.f.git("config", "--unset", "user.name")
			w.f.git("config", "--unset", "user.email")
		}),
		bind(`only Git user name is set without email`, func(w *world, _ []string) {
			w.f.git("config", "user.name", "Fixture")
		}),
		bind(`only Git user email is set without name`, func(w *world, _ []string) {
			w.f.git("config", "user.email", "fixture@example.invalid")
		}),
		bind(`the package changes`, func(w *world, _ []string) {
			w.f.write(intentPath, strings.Replace(intentMD, "even integers.", "even whole numbers.", 1))
		}),
		bind(`the package is restored and the feature file changes`, func(w *world, _ []string) {
			w.f.write(intentPath, intentMD)
			w.f.write(featurePath, strings.Replace(feature, "the number 4", "the number 6", 1))
		}),
		bind(`the package is restored and the step file changes`, func(w *world, _ []string) {
			w.f.write(featurePath, feature)
			w.f.write(stepFilePath, steps+"\n")
		}),
		bind(`the step file is restored and the approval holds only a 6 character hash prefix`, func(w *world, _ []string) {
			w.f.write(stepFilePath, steps)
			b, _ := json.Marshal(map[string]any{"slug": slug, "sha256": w.hash[:6], "base": w.f.head(), "approver": "Spec"})
			w.f.write(".kogen/local/approvals/is-even.json", string(b))
		}),
		bind(`an unanswered shaping question`, func(w *world, _ []string) {
			w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Which way?"}],"answers":{}}]}`)
		}),
		bind(`two shaping questions with only one answered`, func(w *world, _ []string) {
			w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Q1?"},{"question":"Q2?"}],"answers":{"1":"a"}}]}`)
		}),
		bind(`three shaping questions with only two answered`, func(w *world, _ []string) {
			w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Q1?"},{"question":"Q2?"},{"question":"Q3?"}],"answers":{"1":"a","2":"b"}}]}`)
		}),
		bind(`a second shaping round with an unanswered question`, func(w *world, _ []string) {
			w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Q1?"}],"answers":{"1":"a"}},{"questions":[{"question":"Q2?"}],"answers":{}}]}`)
		}),
		bind(`an unreadable shaping state file`, func(w *world, _ []string) {
			w.f.write(".kogen/local/shaping/is-even/state.json", `{bad-json`)
		}),
		bind(`a shaping state file with no rounds`, func(w *world, _ []string) {
			w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[]}`)
		}),
		bind(`all shaping questions are answered`, func(w *world, _ []string) {
			w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Q1?"}],"answers":{"1":"a"}}]}`)
		}),
		bind(`pending shaping questions are cleared and a standalone questions file exists`, func(w *world, _ []string) {
			os.RemoveAll(filepath.Join(w.f.Root, ".kogen/local/shaping/is-even"))
			w.f.write(".kogen/local/shaping/is-even/questions.json", `{"schema_version":1,"kind":"questions"}`)
		}),
		bind(`approval runs without a hash`, func(w *world, _ []string) { w.approve("", "") }),
		bind(`approval runs without a hash from the working directory`, func(w *world, _ []string) { w.approveIn("", "", "") }),
		bind(`approval runs with the full hash`, func(w *world, _ []string) { w.approve(w.hash, "Spec Approver <approver@example.invalid>") }),
		bind(`approval runs with the current package hash`, func(w *world, _ []string) { w.approve(w.f.hash(), "Spec Approver <approver@example.invalid>") }),
		bind(`approval runs with the full hash and no approver`, func(w *world, _ []string) { w.approve(w.hash, "") }),
		bind(`approval runs with the first (\d+) characters of the hash`, func(w *world, a []string) {
			n, _ := strconv.Atoi(a[0])
			w.approve(w.hash[:n], "Spec Approver <approver@example.invalid>")
		}),
		bind(`approval runs with the first (\d+) characters of the hash and no approver`, func(w *world, a []string) {
			n, _ := strconv.Atoi(a[0])
			w.approve(w.hash[:n], "")
		}),
		bind(`approval runs with another hash`, func(w *world, _ []string) { w.approve(shape.ContentHash([]byte("another")), "") }),
		start(`approval runs outside a Git repository`, func(w *world, _ []string) {
			w.project(ready)
			w.exit, w.err = shape.Approve(background, w.f.S, shape.ApproveInput{Project: w.t.TempDir(), Slug: slug})
		}),
		start(`approval runs outside a Git repository with a hash`, func(w *world, _ []string) {
			w.project(ready)
			w.exit, w.err = shape.Approve(background, w.f.S, shape.ApproveInput{Project: w.t.TempDir(), Slug: slug, Hash: strings.Repeat("a", 64)})
		}),
		start(`approval runs from a working directory outside a Git repository`, func(w *world, _ []string) {
			w.project(ready)
			nonGit := w.t.TempDir()
			w.f.S.Cwd = nonGit
			w.f.S.Env = append(w.f.S.Env, "GIT_CEILING_DIRECTORIES="+filepath.Dir(nonGit))
			w.exit, w.err = shape.Approve(background, w.f.S, shape.ApproveInput{Project: "", Slug: slug})
		}),
		bind(`approval exits (\d+)`, func(w *world, a []string) { w.equal("exit status of "+w.told(), strconv.Itoa(w.exit), a[0]) }),
		bind(`approval is refused as `+quoted, func(w *world, a []string) { w.refusal("intent", a[0]) }),
		bind(`approval is refused in class `+quoted+` as `+quoted, func(w *world, a []string) { w.refusal(a[0], a[1]) }),
		bind(`the card shows the package hash, its files and the approving command`, func(w *world, _ []string) {
			card := w.f.Stdout.String()
			w.contains("card", card, "Intent: is-even")
			w.contains("card", card, "SHA-256: "+w.hash+"\n")
			w.contains("card", card, "Approver: Fixture <fixture@example.invalid>\n")
			w.contains("card", card, "Even numbers (fails now)")
			w.contains("card", card, "Odd numbers (fails now)")
			for _, path := range []string{intentPath, featurePath, stepFilePath} {
				w.contains("card", card, "  - "+path+"\n")
			}
			w.contains("card", card, "Approve with:\n  kogen intent approve is-even "+w.hash+"\n")
		}),
		bind(`the card names both the old and current package hashes`, func(w *world, _ []string) {
			card := w.f.Stdout.String()
			w.contains("card", card, w.oldHash)
			w.contains("card", card, w.f.hash())
		}),
		bind(`the card names both the approved and current base commits`, func(w *world, _ []string) {
			card := w.f.Stdout.String()
			w.contains("card", card, w.oldHead)
			w.contains("card", card, w.f.head())
		}),
		bind(`no earlier approval was archived in history`, func(w *world, _ []string) {
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/approvals/history/is-even/*.json"))
			if err != nil || len(matches) != 0 {
				w.t.Errorf("approval history = %v (%v)", matches, err)
			}
		}),
		bind(`the earlier approval was archived in history`, func(w *world, _ []string) {
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/approvals/history/is-even/*.json"))
			if err != nil || len(matches) != 1 {
				w.t.Errorf("approval history = %v (%v)", matches, err)
			}
		}),
		bind(`two earlier approvals were archived in history`, func(w *world, _ []string) {
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/approvals/history/is-even/*.json"))
			if err != nil || len(matches) != 2 {
				w.t.Errorf("approval history = %v (%v)", matches, err)
			}
		}),
		bind(`the approval names the slug, hash, approver and base commit`, func(w *world, _ []string) {
			doc := w.approval()
			w.equal("slug", doc["slug"], slug)
			w.equal("sha256", doc["sha256"], w.hash)
			w.equal("approver", doc["approver"], "Spec Approver <approver@example.invalid>")
			w.equal("base", doc["base"], w.f.head())
			ts, _ := doc["approved_at"].(string)
			if _, err := time.Parse(time.RFC3339, ts); err != nil {
				w.t.Errorf("approved_at %q: %v", ts, err)
			}
		}),
		bind(`the approval names the Git identity as approver`, func(w *world, _ []string) {
			doc := w.approval()
			w.equal("approver", doc["approver"], "Fixture <fixture@example.invalid>")
			w.equal("sha256", doc["sha256"], w.hash)
		}),

		bind(`preflight runs`, func(w *world, _ []string) {
			w.before = w.snapshot()
			w.preflight(w.f.Root)
		}),
		bind(`preflight runs in human mode`, func(w *world, _ []string) {
			w.preflightHuman(w.f.Root)
		}),
		bind(`preflight runs in human mode with snapshot`, func(w *world, _ []string) {
			w.before = w.snapshot()
			w.preflightHuman(w.f.Root)
		}),
		start(`preflight runs in a project without configuration`, func(w *world, _ []string) {
			w.project(ready)
			w.f.git("rm", "-q", ".kogen/project.yaml")
			w.preflight(w.f.Root)
		}),
		start(`preflight runs in a project without configuration with snapshot`, func(w *world, _ []string) {
			w.project(ready)
			w.f.git("rm", "-q", ".kogen/project.yaml")
			w.before = w.snapshot()
			w.preflight(w.f.Root)
		}),
		start(`preflight runs in human mode without configuration`, func(w *world, _ []string) {
			w.project(ready)
			w.f.git("rm", "-q", ".kogen/project.yaml")
			w.preflightHuman(w.f.Root)
		}),
		start(`preflight runs in a project with invalid configuration`, func(w *world, _ []string) {
			w.project(ready)
			w.f.write(".kogen/project.yaml", "version: [invalid\n")
			w.preflight(w.f.Root)
		}),
		start(`preflight runs outside a Git repository without configuration`, func(w *world, _ []string) {
			w.project(ready)
			w.preflight(w.t.TempDir())
		}),
		bind(`another commit lands`, func(w *world, _ []string) { w.f.git("commit", "-q", "--allow-empty", "-m", "other work") }),
		bind(`an unrelated file is uncommitted`, func(w *world, _ []string) { w.f.write("calc.js", "function add(a, b) { return b + a }\n") }),
		bind(`the unrelated file is restored and an untracked file exists`, func(w *world, _ []string) {
			w.f.write("calc.js", "function add(a, b) { return a + b }\n")
			w.f.write("stray.txt", "untracked\n")
		}),
		bind(`the untracked file is removed and a staged file exists`, func(w *world, _ []string) {
			os.Remove(filepath.Join(w.f.Root, "stray.txt"))
			w.f.write("staged.txt", "staged\n")
			w.f.git("add", "staged.txt")
		}),
		bind(`the staged file is removed and a non-Intent file under \.kogen exists`, func(w *world, _ []string) {
			w.f.git("rm", "-qf", "staged.txt")
			w.f.write(".kogen/stray.txt", "non-intent\n")
		}),
		bind(`the non-Intent file is removed and a file under a sibling intents prefix exists`, func(w *world, _ []string) {
			os.Remove(filepath.Join(w.f.Root, ".kogen/stray.txt"))
			w.f.write(".kogen/intents-other/x.txt", "sibling\n")
		}),
		bind(`the sibling intents file is removed and another Intent step file is uncommitted`, func(w *world, _ []string) {
			os.RemoveAll(filepath.Join(w.f.Root, ".kogen/intents-other"))
			w.f.write("features/steps/other__steps.js", "Given('other: step', function () {});\n")
		}),
		bind(`an uncommitted file in another Intent folder`, func(w *world, _ []string) {
			w.f.write(".kogen/intents/other-intent/note.txt", "in-progress\n")
		}),
		bind(`valid provided files are modified and untracked`, func(w *world, _ []string) {
			trackedContent := "provided-tracked\n"
			untrackedContent := "provided-untracked\n"
			w.f.write("README.md", trackedContent)
			w.f.write("provided/new.txt", untrackedContent)
			b, err := json.Marshal(map[string]string{
				"README.md":        shape.ContentHash([]byte(trackedContent)),
				"provided/new.txt": shape.ContentHash([]byte(untrackedContent)),
			})
			if err != nil {
				w.t.Fatal(err)
			}
			w.f.write(".git/kogen-provided/"+slug+".json", string(b))
		}),
		bind(`an invalid provided files list is written`, func(w *world, _ []string) {
			w.f.write(".git/kogen-provided/"+slug+".json", "{broken")
		}),
		bind(`a null provided files list is written`, func(w *world, _ []string) {
			w.f.write(".git/kogen-provided/"+slug+".json", "null")
		}),
		bind(`a provided files list with an unsafe path is written`, func(w *world, _ []string) {
			w.f.write(".git/kogen-provided/"+slug+".json", fmt.Sprintf(`{"../escape.txt":%q}`, shape.ContentHash([]byte("x"))))
		}),
		bind(`a provided files list with a missing file is written`, func(w *world, _ []string) {
			w.f.write(".git/kogen-provided/"+slug+".json", fmt.Sprintf(`{"missing.txt":%q}`, shape.ContentHash([]byte("x"))))
		}),
		bind(`a provided files list with a mismatched digest is written`, func(w *world, _ []string) {
			content := "actual\n"
			w.f.write("provided.txt", content)
			w.f.write(".git/kogen-provided/"+slug+".json", fmt.Sprintf(`{"provided.txt":%q}`, shape.ContentHash([]byte("expected\n"))))
		}),
		bind(`a provided files list with a symlinked file is written`, func(w *world, _ []string) {
			content := "target\n"
			w.f.write("target.txt", content)
			link := filepath.Join(w.f.Root, "provided-link.txt")
			os.Remove(link)
			if err := os.Symlink("target.txt", link); err != nil {
				w.t.Fatal(err)
			}
			w.f.write(".git/kogen-provided/"+slug+".json", fmt.Sprintf(`{"provided-link.txt":%q}`, shape.ContentHash([]byte(content))))
		}),
		bind(`a corrupt approval file`, func(w *world, _ []string) {
			w.f.write(".kogen/local/approvals/is-even.json", "{not-json")
		}),
		bind(`an empty object approval file`, func(w *world, _ []string) {
			w.f.write(".kogen/local/approvals/is-even.json", "{}")
		}),
		bind(`an approval with no base commit`, func(w *world, _ []string) {
			b, _ := json.Marshal(map[string]any{"slug": slug, "sha256": w.hash, "base": "", "approver": "Spec"})
			w.f.write(".kogen/local/approvals/is-even.json", string(b))
		}),
		bind(`an approval with only a 6 character base prefix`, func(w *world, _ []string) {
			b, _ := json.Marshal(map[string]any{"slug": slug, "sha256": w.hash, "base": w.f.head()[:6], "approver": "Spec"})
			w.f.write(".kogen/local/approvals/is-even.json", string(b))
		}),
		bind(`a Build holds the checkout`, func(w *world, _ []string) {
			lock, err := git.AcquireBuild(w.f.Root, w.f.S)
			if err != nil {
				w.t.Fatal(err)
			}
			w.buildLock = lock
			w.t.Cleanup(func() {
				if w.buildLock != nil {
					w.buildLock.Release()
				}
			})
		}),
		bind(`the unrelated file is restored and the Build releases the checkout and a Git merge is in progress`, func(w *world, _ []string) {
			w.f.write("calc.js", "function add(a, b) { return a + b }\n")
			if w.buildLock != nil {
				w.buildLock.Release()
				w.buildLock = nil
			}
			w.f.write(".git/MERGE_HEAD", w.f.head()+"\n")
		}),
		bind(`the Git merge state is cleared`, func(w *world, _ []string) {
			os.Remove(filepath.Join(w.f.Root, ".git/MERGE_HEAD"))
		}),
		bind(`preflight exits (\d+)`, func(w *world, a []string) { w.equal("exit status", strconv.Itoa(w.exit), a[0]) }),
		bind(`preflight reports ready with no blocker`, func(w *world, _ []string) {
			data, _ := w.data["data"].(map[string]any)
			w.equal("ready", data["ready"], true)
			w.equal("blockers", data["blockers"], []any{})
			checks, _ := data["checks"].([]any)
			w.equal("checks count", len(checks), 5)
			for _, raw := range checks {
				c, _ := raw.(map[string]any)
				w.equal("check "+fmt.Sprint(c["name"]), c["status"], "passed")
			}
			lims, _ := data["limitations"].([]any)
			if len(lims) == 0 {
				w.t.Error("limitations empty")
			}
		}),
		bind(`preflight is blocked by `+quoted, func(w *world, a []string) {
			data, _ := w.data["data"].(map[string]any)
			blockers, _ := data["blockers"].([]any)
			var reasons []any
			for _, b := range blockers {
				m, _ := b.(map[string]any)
				reasons = append(reasons, m["reason"])
			}
			w.equal("blockers", reasons, []any{a[0]})
			w.equal("ready", data["ready"], false)
			w.equal("exit status", w.exit, 1)
		}),
		bind(`preflight is blocked by `+quoted+` and `+quoted, func(w *world, a []string) {
			data, _ := w.data["data"].(map[string]any)
			blockers, _ := data["blockers"].([]any)
			var reasons []any
			for _, b := range blockers {
				m, _ := b.(map[string]any)
				reasons = append(reasons, m["reason"])
			}
			w.equal("blockers", reasons, []any{a[0], a[1]})
			w.equal("ready", data["ready"], false)
			w.equal("exit status", w.exit, 1)
		}),
		bind(`preflight is blocked in class `+quoted+` by `+quoted, func(w *world, a []string) {
			data, _ := w.data["data"].(map[string]any)
			blockers, _ := data["blockers"].([]any)
			var pairs []any
			for _, b := range blockers {
				m, _ := b.(map[string]any)
				pairs = append(pairs, m["class"], m["reason"])
			}
			w.equal("blockers", pairs, []any{a[0], a[1]})
			w.equal("ready", data["ready"], false)
			w.equal("exit status", w.exit, 1)
		}),
		bind(`preflight is blocked in class `+quoted+` by `+quoted+` naming `+quoted, func(w *world, a []string) {
			data, _ := w.data["data"].(map[string]any)
			blockers, _ := data["blockers"].([]any)
			var pairs []any
			var paths []any
			for _, b := range blockers {
				m, _ := b.(map[string]any)
				pairs = append(pairs, m["class"], m["reason"])
				if ps, ok := m["paths"].([]any); ok {
					paths = append(paths, ps...)
				}
			}
			w.equal("blockers", pairs, []any{a[0], a[1]})
			w.equal("blocker paths", paths, []any{a[2]})
			w.equal("ready", data["ready"], false)
			w.equal("exit status", w.exit, 1)
		}),
		bind(`preflight reports an error and no data`, func(w *world, _ []string) {
			w.equal("data", w.data["data"], nil)
			if w.data["error"] == nil {
				w.t.Error("no error")
			}
		}),
		bind(`preflight changed no file`, func(w *world, _ []string) { w.equal("files", w.snapshot(), w.before) }),

		bind(`the recorded approval traces are replayed`, func(w *world, _ []string) { w.replay() }),
		bind(`approval and preflight agreed with the model at every step`, func(w *world, _ []string) {
			w.equal("replay failed", w.t.Failed(), false)
		}),

		bind(`the text of a request whose two scenarios share one outcome is checked`, func(w *world, _ []string) { w.checkText(sameOutcome) }),
		bind(`the text of a request whose two scenarios share one outcome is checked with snapshot`, func(w *world, _ []string) {
			w.before = w.snapshotExcluding(".git", ".kogen/local/request-checks")
			w.checkText(sameOutcome)
		}),
		bind(`the text of a request with a scenario name over 200 characters is checked`, func(w *world, _ []string) { w.checkText(longNameReq) }),
		bind(`the text of a request that depends on an Intent that never landed is checked`, func(w *world, _ []string) {
			w.checkText("Add is_even.\nDepends-on: missing-intent\n")
		}),
		bind(`the text of a request with a malformed silencing permission is checked`, func(w *world, _ []string) { w.checkText(badSilence) }),
		bind(`the check finds `+quoted, func(w *world, a []string) {
			if w.err != nil {
				w.t.Fatal(w.err)
			}
			w.contains("findings", w.stdout, a[0])
		}),
		bind(`the check reports no contradictions`, func(w *world, _ []string) {
			w.equal("contradictions count", len(w.contradicted), 0)
		}),
		bind(`one request_text_check event is recorded`, func(w *world, _ []string) {
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/request-checks/*/events.ndjson"))
			if err != nil || len(matches) != 1 {
				w.t.Fatalf("request-check events = %v (%v)", matches, err)
			}
			rel, _ := filepath.Rel(w.f.Root, matches[0])
			found := 0
			for _, e := range w.f.events(rel) {
				if e["event"] == "request_text_check" && e["request_sha256"] == shape.ContentHash([]byte(sameOutcome)) {
					found++
				}
			}
			w.equal("request_text_check events", found, 1)
		}),
		bind(`the check reports no findings and no contradictions`, func(w *world, _ []string) {
			if w.err != nil {
				w.t.Fatal(w.err)
			}
			w.equal("findings count", len(w.findings), 0)
			w.equal("contradictions count", len(w.contradicted), 0)
		}),
		bind(`the checking model reads a file and reports two contradicting pairs plus invalid pairs`, func(w *world, _ []string) {
			w.script(
				answer(call("rf1", "read_file", map[string]any{"path": "calc.js"})),
				answer(call("k1", "submit_request_check", map[string]any{"request_contradictions": []any{
					map[string]any{"request_quotes": []any{sixLineRequest[1], sixLineRequest[3]}, "why": "a number is not a string"},
					map[string]any{"request_quotes": []any{sixLineRequest[2], sixLineRequest[5]}, "why": "new export conflicts with keep"},
					map[string]any{"request_quotes": []any{"Invented line", sixLineRequest[3]}, "why": "not in request"},
					map[string]any{"request_quotes": []any{"Keep calc.add", sixLineRequest[3]}, "why": "substring only"},
					map[string]any{"request_quotes": []any{"", sixLineRequest[3]}, "why": "empty quote"},
				}})),
			)
		}),
		bind(`the checking model reports no contradictions`, func(w *world, _ []string) {
			w.script(answer(call("k1", "submit_request_check", map[string]any{"request_contradictions": []any{}})))
		}),
		bind(`the checking model repeatedly omits request_contradictions`, func(w *world, _ []string) {
			bad := answer(call("k1", "submit_request_check", map[string]any{}))
			w.script(bad, bad)
		}),
		bind(`the checking model repeatedly answers without a tool call`, func(w *world, _ []string) {
			bad := textAnswer("looks contradictory")
			w.script(bad, bad)
		}),
		bind(`the checking model repeatedly makes two submit_request_check calls at once`, func(w *world, _ []string) {
			bad := answer(
				call("k1", "submit_request_check", map[string]any{"request_contradictions": []any{}}),
				call("k2", "submit_request_check", map[string]any{"request_contradictions": []any{}}),
			)
			w.script(bad, bad)
		}),
		bind(`the checking model repeatedly stalls on the same file read`, func(w *world, _ []string) {
			read := answer(call("rf1", "read_file", map[string]any{"path": "calc.js"}))
			w.script(read, read, read)
		}),
		bind(`the checking model answers with three quotes once and then reports no contradictions`, func(w *world, _ []string) {
			bad := answer(call("k1", "submit_request_check", map[string]any{"request_contradictions": []any{
				map[string]any{"request_quotes": []any{contradicting[0], contradicting[1], contradicting[0]}, "why": "too many"}}}))
			good := answer(call("k2", "submit_request_check", map[string]any{"request_contradictions": []any{}}))
			w.script(bad, good)
		}),
		bind(`a two line request is checked`, func(w *world, _ []string) { w.checkText(strings.Join(contradicting, "\n")) }),
		bind(`a two line request is checked with snapshot`, func(w *world, _ []string) {
			w.before = w.snapshotExcluding(".git", ".kogen/local/request-checks")
			w.checkText(strings.Join(contradicting, "\n"))
		}),
		bind(`a six line request with a duplicate line is checked`, func(w *world, _ []string) { w.checkText(strings.Join(sixLineRequest, "\n")) }),
		bind(`a six line request with a duplicate line is checked with snapshot`, func(w *world, _ []string) {
			w.before = w.snapshotExcluding(".git", ".kogen/local/request-checks")
			w.checkText(strings.Join(sixLineRequest, "\n"))
		}),
		bind(`the check reports the two contradicting pairs with their first line numbers`, func(w *world, _ []string) {
			if w.err != nil {
				w.t.Fatal(w.err)
			}
			w.equal("contradictions", w.contradicted, []shape.RequestContradiction{
				{First: sixLineRequest[1], Second: sixLineRequest[3], FirstLine: 2, SecondLine: 4, Why: "a number is not a string"},
				{First: sixLineRequest[2], Second: sixLineRequest[5], FirstLine: 3, SecondLine: 6, Why: "new export conflicts with keep"},
			})
		}),
		bind(`the check fails with exit (\d+) in class `+quoted+` as `+quoted, func(w *world, a []string) {
			if w.err == nil {
				w.t.Errorf("the check succeeded: findings %q, lines %v", w.stdout, w.contradicted)
				return
			}
			w.exit = shape.ExitCode(w.err)
			w.equal("exit status", strconv.Itoa(w.exit), a[0])
			w.refusal(a[1], a[2])
			w.equal("findings count", len(w.findings), 0)
			w.equal("contradictions count", len(w.contradicted), 0)
		}),
		bind(`the check fails with exit (\d+) in class `+quoted+` with empty results and error event`, func(w *world, a []string) {
			if w.err == nil {
				w.t.Errorf("the check succeeded: findings %q, lines %v", w.stdout, w.contradicted)
				return
			}
			w.exit = shape.ExitCode(w.err)
			w.equal("exit status", strconv.Itoa(w.exit), a[0])
			w.refusal(a[1], "")
			w.equal("findings count", len(w.findings), 0)
			w.equal("contradictions count", len(w.contradicted), 0)
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/request-checks/*/events.ndjson"))
			if err != nil || len(matches) != 1 {
				w.t.Fatalf("request-check events = %v (%v)", matches, err)
			}
			rel, _ := filepath.Rel(w.f.Root, matches[0])
			found := 0
			for _, e := range w.f.events(rel) {
				if e["event"] == "request_text_check" && e["error"] != nil {
					found++
				}
			}
			w.equal("request_text_check error events", found, 1)
		}),
		bind(`the check is refused with exit (\d+) as `+quoted, func(w *world, a []string) {
			if w.err == nil {
				w.t.Errorf("the check succeeded")
				return
			}
			w.exit = shape.ExitCode(w.err)
			w.equal("exit status", strconv.Itoa(w.exit), a[0])
			w.refusal("shape", a[1])
		}),
		bind(`the working tree and files outside request checks have no change`, func(w *world, _ []string) {
			w.equal("git status", w.f.git("status", "--porcelain"), "")
			w.equal("files outside request checks", w.snapshotExcluding(".git", ".kogen/local/request-checks"), w.before)
		}),

		bind(`the reviser rewrites the intent`, func(w *world, _ []string) {
			revised := strings.Replace(intentMD, "returns True for even integers.", revisedText, 1)
			w.script(refinement("v1", intentPath, revised), refinement("v2", intentPath, revised))
		}),
		bind(`the reviser tries an unowned path before rewriting the intent`, func(w *world, _ []string) {
			revised := strings.Replace(intentMD, "returns True for even integers.", revisedText, 1)
			w.script(
				refinement("v0", "calc.js", "hacked"),
				refinement("v1", intentPath, revised),
				refinement("v2", intentPath, revised),
			)
		}),
		bind(`the package is revised under its current hash`, func(w *world, _ []string) { w.revise(w.f.hash()) }),
		bind(`the package is revised under another hash`, func(w *world, _ []string) { w.revise(shape.ContentHash([]byte("another"))) }),
		bind(`the intent holds the revised text`, func(w *world, _ []string) { w.contains("intent.md", w.f.read(intentPath), revisedText) }),
		bind(`calc\.js is unchanged`, func(w *world, _ []string) {
			w.equal("calc.js", w.f.read("calc.js"), "function add(a, b) { return a + b }\n")
		}),
		bind(`no pending revision journal remains`, func(w *world, _ []string) {
			matches, err := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/refinements/pending-*.json"))
			if err != nil || len(matches) != 0 {
				w.t.Errorf("pending revision journals = %v (%v)", matches, err)
			}
		}),
		bind(`the package hash is unchanged`, func(w *world, _ []string) { w.equal("hash", w.f.hash(), w.hash) }),
	}...)
}
