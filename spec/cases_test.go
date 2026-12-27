//go:build spec

package spec

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-shaping/shape"
)

const (
	approver     = "Spec Approver <approver@example.invalid>"
	approvalFile = ".kogen/local/approvals/is-even.json"
	calcJS       = "function add(a, b) { return a + b }\n"
)

var a64 = strings.Repeat("a", 64)

var malformedSlugs = []string{"", "a", "ab", strings.Repeat("a", 49), strings.Repeat("a", 100), "Abc", "abC", "ABC", "a_c", "a/b", "a.b", "a b", " abc", "abc ", "abc\n", "\nabc", "abc\nabc", "äbc", "!abc", "abc!", "abc/..", "../abc"}

var wellFormedSlugs = []string{"abc", "000", "---", "a-0", "z9-", "is-even", strings.Repeat("x", 47), strings.Repeat("9", 48)}

var malformedDigests = []string{"", "a", "abc123", strings.Repeat("a", 63), a64 + "a", a64 + a64, strings.Repeat("A", 64), a64[1:] + "F", "F" + a64[1:], strings.Repeat("g", 64), a64[1:] + "g", "g" + a64[1:], a64 + "\n", " " + a64, a64[1:] + " ", "sha256:" + a64}

var wellFormedDigests = []string{a64, strings.Repeat("0123456789abcdef", 4)}

var blankRequests = []string{"", " ", "\t", "\n", "\r", "\r\n", "\r\n\r\n", " \n\t\n", "\v\f", "\u00a0", "\u0085", "\u2003\n"}

var nonUTF8Requests = []string{"\xff\xfea", "Add is_even.\xff", "Add is_even.\n\xc3", "caf\xe9", "\xed\xa0\x80"}

func (w *world) cli(stdin string, args ...string) {
	dir := w.t.TempDir()
	if w.f != nil {
		dir = w.f.Root
	}
	w.command(dir, stdin, args)
}

func (w *world) cliRefused(label, exit, part string) {
	w.t.Helper()
	doc := w.result()
	w.equal(label+": exit status", strconv.Itoa(w.exit), exit)
	w.equal(label+": exit_code", fmt.Sprint(doc["exit_code"]), exit)
	w.equal(label+": intent", doc["intent"], nil)
	message, _ := doc["error"].(string)
	w.contains(label+": error", message, part)
}

func (w *world) requestFile(text string) string {
	path := filepath.Join(w.t.TempDir(), "request.txt")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		w.t.Fatal(err)
	}
	return path
}

func (w *world) approvalText() string {
	b, _ := os.ReadFile(filepath.Join(w.f.Root, approvalFile))
	return string(b)
}

func (w *world) approvalRefused(label, hash, by, exit, reason string) {
	w.t.Helper()
	before := w.approvalText()
	w.approve(hash, by)
	w.equal(label+": exit status of "+w.told(), strconv.Itoa(w.exit), exit)
	w.refusal("intent", reason)
	w.equal(label+": approval file", w.approvalText(), before)
	if w.t.Failed() {
		w.t.Fatalf("approval form %q (%q, %q)", label, hash, by)
	}
}

func flipFirstHex(h string) string {
	if h[0] == '0' {
		return "1" + h[1:]
	}
	return "0" + h[1:]
}

func wrongHashes(h string) []string {
	out := []string{shape.ContentHash([]byte("another")), flipFirstHex(h), flipLastHex(h), flipFirstHex(h[:6]), flipLastHex(h[:6]), flipLastHex(h[:7]), flipLastHex(h[:12]), flipLastHex(h[:63]),
		middleSubstring6(h), suffix6(h), h[1:], h[32:], h + "0", h + h, h[:6] + "\n", " " + h, h + " ", "sha256:" + h}
	for _, v := range []string{strings.ToUpper(h), strings.ToUpper(h[:12])} {
		if v != strings.ToLower(v) {
			out = append(out, v)
		}
	}
	return out
}

type providerFailure struct {
	name  string
	turns []turn
}

func status(code int, body map[string]any) turn {
	return turn{fail: true, failStatus: code, failBody: map[string]any{"error": body}}
}

func thrice(t turn) []turn { return []turn{t, t, t} }

func providerFailures() []providerFailure {
	return []providerFailure{
		{"400", []turn{failTurn()}},
		{"401", []turn{failLogin()}},
		{"403", []turn{status(403, map[string]any{"code": "forbidden", "message": "no"})}},
		{"unknown model", []turn{status(404, map[string]any{"code": "model_not_found", "message": "no such model"})}},
		{"context length", []turn{status(400, map[string]any{"code": "context_length_exceeded", "message": "too long"})}},
		{"usage limit", []turn{failUsageLimit()}},
		{"rate limit", thrice(status(429, map[string]any{"code": "rate_limit_exceeded", "message": "slow down"}))},
		{"500", thrice(failTransient())},
		{"503", thrice(status(503, map[string]any{"code": "server_is_overloaded", "message": "busy"}))},
		{"dropped connection", thrice(turn{drop: true})},
	}
}

func (f providerFailure) then(turns ...turn) []turn {
	if len(f.turns) > 1 {
		return f.turns
	}
	return append(slices.Clone(f.turns), turns...)
}

func fewerFailures(names ...string) []providerFailure {
	var out []providerFailure
	for _, f := range providerFailures() {
		if slices.Contains(names, f.name) {
			out = append(out, f)
		}
	}
	return out
}

func (w *world) shapeFails(label string) {
	w.t.Helper()
	w.equal(label+": exit status of "+w.told(), w.exit, 4)
	w.refusal("shape", "provider_failed")
	w.equal(label+": intent.md exists", w.exists(intentPath), false)
	w.equal(label+": approval exists", w.exists(approvalFile), false)
	if w.t.Failed() {
		w.t.Fatalf("provider failure %q", label)
	}
}

func ask(id string, questions ...map[string]any) turn {
	list := make([]any, len(questions))
	for i, q := range questions {
		list[i] = q
	}
	return answer(call(id, "submit", map[string]any{"questions": list}))
}

func yesNo(text string) map[string]any {
	return map[string]any{"question": text, "options": []any{map[string]any{"label": "yes"}, map[string]any{"label": "no"}}}
}

func fileOf(path, content string) map[string]any {
	return map[string]any{"path": path, "content": content}
}

func (w *world) cleanTree() {
	w.f.git("reset", "-q", "--hard")
	w.f.git("clean", "-qfd")
}

func (w *world) remove(rel string) {
	if err := os.Remove(filepath.Join(w.f.Root, rel)); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) dirtyPaths(label string, want ...string) {
	w.t.Helper()
	data, _ := w.data["data"].(map[string]any)
	blockers, _ := data["blockers"].([]any)
	var got []string
	for _, b := range blockers {
		m, _ := b.(map[string]any)
		w.equal(label+": blocker", []any{m["class"], m["reason"]}, []any{"environment", "dirty_tree"})
		paths, _ := m["paths"].([]any)
		for _, p := range paths {
			got = append(got, fmt.Sprint(p))
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	w.equal(label+": blocked paths", got, want)
	w.equal(label+": ready", data["ready"], false)
	w.equal(label+": exit status", w.exit, 1)
	if w.t.Failed() {
		w.t.Fatalf("uncommitted change %q", label)
	}
}

var editVerbs = strings.Fields("edit modify change update rewrite overwrite replace delete remove append patch alter write create add fix adjust extend")

var editedForms = strings.Fields("edited modified changed updated rewritten overwritten replaced deleted removed appended patched altered written created added fixed adjusted extended")

func (w *world) evidenceCase(label, reason string, files map[string]any, change func()) {
	w.t.Helper()
	w.project(ready)
	w.f.write(bundle+"note.txt", listedContent)
	w.f.write(bundle+"extra.txt", extraListedBody)
	w.f.write(bundle+"sub/nested.txt", removedBody)
	if files == nil {
		files = map[string]any{"note.txt": shape.ContentHash([]byte(listedContent)), "extra.txt": shape.ContentHash([]byte(extraListedBody)), "sub/nested.txt": shape.ContentHash([]byte(removedBody))}
	}
	w.stage(map[string]any{"row": "spec", "files": files})
	change()
	w.shape(request)
	w.equal(label+": exit status of "+w.told(), w.exit, 1)
	w.refusal("shape", reason)
	w.equal(label+": model requests", len(w.f.Prov.requests()), 0)
	if w.t.Failed() {
		w.t.Fatalf("evidence case %q", label)
	}
}

func (w *world) moveBehindLink(dir string) {
	from := filepath.Join(w.f.Root, dir)
	if err := os.Rename(from, from+"-moved"); err != nil {
		w.t.Fatal(err)
	}
	w.mustLink(filepath.Base(dir)+"-moved", dir)
}

func (w *world) viaFile(text string) {
	w.requestPath = filepath.Join(w.f.Aux, "request.md")
	w.f.writeAbs(w.requestPath, text)
}

func (w *world) settled(what string) {
	w.t.Helper()
	if w.t.Failed() {
		w.t.Fatalf("case: %s", what)
	}
}

var readingArgs = map[string]map[string]any{"read_file": {"path": "README.md"}, "list_files": {"path": "."}, "search_text": {"path": ".", "query": "calc"}}

type defect struct{ text, finding string }

var defects = []defect{
	{sameOutcome, "same observable outcome"},
	{threeSameOutcome, "same observable outcome"},
	{"## Acceptance\n1. " + strings.Repeat("a", 201) + ". Outcome: is_even returns true.\n", "character name"},
	{"## Acceptance\n1. Even. Outcome: is_even returns true.\n2. " + strings.Repeat("é", 201) + ". Outcome: is_even returns false.\n", "character name"},
	{badSilence, "malformed silencing permission"},
	{badSilenceNoPeriod, "malformed silencing permission"},
	{"Add is_even.\nDepends-on: missing-intent\n", "`Depends-on: missing-intent`"},
	{"Add is_even.\nDepends-on: calc/missing-intent\n", "`Depends-on: missing-intent`"},
	{"Add is_even.\nDepends-on: CALC/missing-intent\n", "`Depends-on: missing-intent`"},
	{"Add is_even.\nDepends-on: landed\n", "`Depends-on: landed`"},
	{"Add is_even.\nDepends-on: intent\n", "`Depends-on: intent`"},
	{"Add is_even.\nDepends-on: landed.intent\n", "`Depends-on: landed.intent`"},
	{"Add is_even.\nDepends-on: LANDED-INTENT\n", "`Depends-on: LANDED-INTENT`"},
	{"Add is_even.\nDepends-on: elsewhere-intent\n", "`Depends-on: elsewhere-intent`"},
	{"Add is_even.\nDepends-on: mentioned-intent\n", "`Depends-on: mentioned-intent`"},
	{"Add is_even.\nDepends-on: landed-intent\nDepends-on: missing-intent\n", "`Depends-on: missing-intent`"},
	{"Depends-on: missing-intent\r\n\r\nAdd is_even.\r\n", "`Depends-on: missing-intent`"},
	{"Add is_even.\nDepends-on: calc/missing-intent\nDepends-on: other-repo/unlanded-intent\n", "`Depends-on: missing-intent`"},
}

func (w *world) mustLink(target, rel string) {
	os.RemoveAll(filepath.Join(w.f.Root, rel))
	if err := os.Symlink(target, filepath.Join(w.f.Root, rel)); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) stageRaw(text string) {
	w.f.write(bundle+"manifest.json", text)
	w.manifest, w.digest = bundle+"manifest.json", shape.ContentHash([]byte(text))
}

func caseBindings() []binding {
	quoted := `"([^"]*)"`
	base := func(extra ...string) []string {
		return append([]string{"--project", ".", "--slug", "is-even", "--request", "-"}, extra...)
	}
	digestArgs := map[string]func(string) []string{
		"revision hash":   func(v string) []string { return base("--revise", v) },
		"evidence digest": func(v string) []string { return base("--evidence-manifest", "m.json", "--evidence-manifest-sha256", v) },
	}
	return []binding{
		bind(`every malformed slug is refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			for _, s := range malformedSlugs {
				w.cli(request, "--project", ".", "--slug", s, "--request", "-")
				w.cliRefused(fmt.Sprintf("slug %q", s), a[0], a[1])
			}
		}),
		bind(`every well-formed slug reaches shaping, refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			for _, s := range wellFormedSlugs {
				w.cli(request, "--project", ".", "--slug", s, "--request", "-")
				w.cliRefused(fmt.Sprintf("slug %q", s), a[0], a[1])
			}
		}),
		bind(`an empty project and an empty request argument are refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			w.cli(request, "--project", "", "--slug", "is-even", "--request", "-")
			w.cliRefused("empty project", a[0], a[1])
			w.cli(request, "--project", ".", "--slug", "is-even", "--request", "")
			w.cliRefused("empty request", a[0], a[1])
		}),
		bind(`every malformed (revision hash|evidence digest) is refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			for _, v := range malformedDigests {
				w.cli(request, digestArgs[a[0]](v)...)
				w.cliRefused(fmt.Sprintf("%s %q", a[0], v), a[1], a[2])
			}
		}),
		bind(`every full (revision hash|evidence digest) reaches shaping, refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			for _, v := range wellFormedDigests {
				w.cli(request, digestArgs[a[0]](v)...)
				w.cliRefused(fmt.Sprintf("%s %q", a[0], v), a[1], a[2])
			}
		}),
		bind(`every (blank|non-UTF-8) request from stdin and from a file is refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			list := blankRequests
			if a[0] == "non-UTF-8" {
				list = nonUTF8Requests
			}
			for _, text := range list {
				w.cli(text, base()...)
				w.cliRefused(fmt.Sprintf("stdin %q", text), a[1], a[2])
				w.cli("", "--project", ".", "--slug", "is-even", "--request", w.requestFile(text))
				w.cliRefused(fmt.Sprintf("file %q", text), a[1], a[2])
			}
		}),
		bind(`a request between blank lines from stdin and from a file reaches shaping, refused with exit (\d+) saying `+quoted, func(w *world, a []string) {
			text := " \r\n" + request + "\r\n\r\n"
			w.cli(text, base()...)
			w.cliRefused("stdin", a[0], a[1])
			w.cli("", "--project", ".", "--slug", "is-even", "--request", w.requestFile(text))
			w.cliRefused("file", a[0], a[1])
		}),

		bind(`the shaper submits a package with unusual bytes`, func(w *world, _ []string) {
			w.want = map[string]string{
				intentPath:   strings.Replace(intentMD, "even integers.", "even integers — naïve “quotes”, a tab\tand trailing spaces.  ", 1) + "\n\n",
				featurePath:  "# é comment  \n" + feature + "\n  # last\t\n",
				stepFilePath: steps + "// crlf\r\n// no final newline \t",
			}
			w.f.setReportFor(w.want[featurePath], "FAILED", 1)
			w.script(submit("c1", map[string]any{"files": []any{
				fileOf(intentPath, w.want[intentPath]), fileOf(featurePath, w.want[featurePath]), fileOf(stepFilePath, w.want[stepFilePath])}}),
				ackFor("c2", w.want[featurePath]))
		}),
		bind(`no other file of the checkout changed`, func(w *world, _ []string) {
			paths, err := w.f.Repo.ChangedPaths()
			if err != nil {
				w.t.Fatal(err)
			}
			slices.Sort(paths)
			want := []string{intentPath, featurePath, stepFilePath}
			slices.Sort(want)
			w.equal("changed paths", paths, want)
		}),
		start(`every provider failure of the first model request exits 4 as "provider_failed" and publishes nothing`, func(w *world, _ []string) {
			for i, f := range providerFailures() {
				w.project(ready)
				if i%2 == 1 {
					w.viaFile(request)
				}
				w.script(f.then(packageTurns()...)...)
				w.shape(request)
				w.shapeFails(f.name)
			}
		}),
		start(`every provider failure after the shaper proposed files exits 4 as "provider_failed" and publishes nothing`, func(w *world, _ []string) {
			for _, f := range providerFailures() {
				w.project(ready)
				w.script(answer(call("i1", "read_file", map[string]any{"path": "README.md"}), call("p1", "propose_files", filesSubmission())))
				w.script(f.then(packageTurns()...)...)
				w.shape(request)
				w.shapeFails(f.name)
			}
		}),
		start(`every provider failure after an answered question exits 4 as "provider_failed" and publishes nothing`, func(w *world, _ []string) {
			for _, f := range fewerFailures("401", "context length", "rate limit", "dropped connection") {
				w.project(ready)
				w.script(ask("q1", yesNo("Should odd numbers raise?")))
				w.script(f.then(packageTurns()...)...)
				w.shape(request)
				w.equal(f.name+": first exit", w.exit, 5)
				w.shape("1: a\n")
				w.shapeFails(f.name)
			}
		}),
		start(`every provider failure of the `+quoted+` check exits 4 as "provider_failed" with no ready pass or approval`, func(w *world, a []string) {
			for _, f := range fewerFailures("unknown model", "500") {
				w.project(ready)
				w.f.Prov.mu.Lock()
				w.f.Prov.failChecker, w.f.Prov.failWith = a[0], f.turns[0]
				w.f.Prov.mu.Unlock()
				text := request
				switch a[0] {
				case "submit_question_check":
					w.script(ask("q1", yesNo("Should odd numbers raise?")))
				case "submit_example_check":
					w.f.setReportFor(outlineFeature, "FAILED", 1)
					w.script(submit("c1", outlineSubmission()), ackFor("c2", outlineFeature))
				case "submit_literal_check":
					text = "Add `is_even` returning `true`."
					w.script(packageTurns()...)
				default:
					w.script(packageTurns()...)
				}
				w.shape(text)
				w.equal(f.name+": exit status of "+w.told(), w.exit, 4)
				w.refusal("shape", "provider_failed")
				w.equal("passed.json exists", w.exists(".kogen/local/shaping/is-even/passed.json"), false)
				w.equal("receipt exists", w.exists(".kogen/local/provenance/is-even/current.json"), false)
				w.equal("approval exists", w.exists(approvalFile), false)
				if w.t.Failed() {
					w.t.Fatalf("%s: provider failure %q", a[0], f.name)
				}
			}
		}),
		bind(`the provider drops after 29 minutes and 59 seconds before submitting the package`, func(w *world, _ []string) {
			w.script(stalledFor(30*time.Minute - time.Second))
			w.script(packageTurns()...)
		}),
		bind(`the provider stalls after the shaper proposed files`, func(w *world, _ []string) {
			w.script(answer(call("i1", "read_file", map[string]any{"path": "README.md"}), call("p1", "propose_files", filesSubmission())), stalled())
		}),
		bind(`the checkout is signed out`, func(w *world, _ []string) {
			if err := os.Remove(filepath.Join(w.f.Home, ".kogen/credentials/chatgpt.json")); err != nil {
				w.t.Fatal(err)
			}
		}),
		bind(`the credentials are corrupted`, func(w *world, _ []string) { w.f.signInCorrupt() }),
		bind(`a different request is shaped`, func(w *world, _ []string) { w.shape("Add calc.is_odd(n).") }),
		bind(`the shaper asks for two recommended choices before it submits`, func(w *world, _ []string) {
			w.f.Prov.mu.Lock()
			w.f.Prov.qClasses = []string{"handoff", "handoff"}
			w.f.Prov.mu.Unlock()
			w.script(ask("q1",
				map[string]any{"question": "Grant access?", "kind": "handoff", "options": []any{
					map[string]any{"label": "yes", "recommended": true}, map[string]any{"label": "no", "recommended": false}}},
				map[string]any{"question": "Keep the key?", "kind": "handoff", "options": []any{
					map[string]any{"label": "keep", "recommended": false}, map[string]any{"label": "drop", "recommended": true}}}))
			w.script(packageTurns()...)
		}),
		bind(`the answers `+quoted+` and `+quoted+` are shaped together`, func(w *world, a []string) { w.shape(a[0] + "\n" + a[1] + "\n") }),
		bind(`the source receipt records the answers (.+)`, func(w *world, a []string) {
			var want []map[string]any
			if err := json.Unmarshal([]byte(a[0]), &want); err != nil {
				w.t.Fatal(err)
			}
			var doc struct {
				Rounds []struct {
					Resolved map[string]any `json:"resolved_answers"`
				} `json:"rounds"`
				Request struct {
					Text string `json:"text"`
				} `json:"request"`
			}
			raw := w.f.read(".kogen/local/provenance/is-even/current.json")
			if err := json.Unmarshal([]byte(raw), &doc); err != nil {
				w.t.Fatal(err)
			}
			var got []map[string]any
			for _, r := range doc.Rounds {
				got = append(got, r.Resolved)
			}
			w.equal("recorded answers", got, want)
			w.contains("source receipt", raw, request)
		}),
		bind(`the resumed model request carries both rounds`, func(w *world, _ []string) {
			w.checkResumedTranscript([]string{"q1", "q2"}, []string{"1: yes (answer: 1: a)", "1: no (answer: 1: b)"})
		}),
		bind(`an Intent landed only on another branch`, func(w *world, _ []string) {
			w.f.git("checkout", "-q", "-b", "other")
			w.f.git("commit", "-q", "--allow-empty", "-m", "Land elsewhere\n\nKogen-Intent: elsewhere-intent")
			w.f.git("checkout", "-q", "-")
			w.f.git("commit", "-q", "--allow-empty", "-m", "Mention\n\nKogen-Intent: mentioned-intent soon")
		}),
		bind(`every defective request, as text and from a file, needs rewriting naming only its defect`, func(w *world, _ []string) {
			for _, d := range defects {
				for _, file := range []bool{false, true} {
					w.requestPath = ""
					if file {
						w.viaFile(d.text)
					}
					w.shape(d.text)
					w.equal("exit status", w.exit, 1)
					w.refusal("request", "needs_rewrite")
					if e, ok := sys.AsError(w.err); ok {
						w.equal("refused lines", len(e.Lines), 1)
						w.contains("refused line", strings.Join(e.Lines, "\n"), d.finding)
					}
					w.equal("intent.md exists", w.exists(intentPath), false)
					w.settled(d.text)
				}
			}
		}),
		bind(`every defective request is returned as one finding with no contradictions and no error`, func(w *world, _ []string) {
			for _, d := range defects {
				w.checkText(d.text)
				w.equal("error", w.err, nil)
				w.equal("findings", len(w.findings), 1)
				w.contains("finding", w.stdout, d.finding)
				w.equal("contradictions", len(w.contradicted), 0)
				w.settled(d.text)
			}
		}),
		bind(`the checkout is not signed in`, func(w *world, _ []string) {
			os.Remove(filepath.Join(w.f.Home, ".kogen/credentials/chatgpt.json"))
		}),
		bind(`the shaper uses every tool but the reading ones and then submits`, func(w *world, _ []string) {
			w.script(answer(
				call("p1", "propose_files", filesSubmission()),
				call("d1", "documentation", map[string]any{"operation": "unsupported"}),
				call("pr1", "probe", map[string]any{"command": "true"}),
				call("cp1", "check_package", map[string]any{}),
				call("v1", "view_image", map[string]any{"path": "README.md"}),
			))
			for i := 0; i < 3; i++ {
				w.script(answer(call(fmt.Sprintf("c%d", i), "submit", filesSubmission())))
			}
		}),
		bind(`the shaper reads once, asks in two rounds and then submits unread`, func(w *world, _ []string) {
			w.script(answer(call("i1", "read_file", map[string]any{"path": "README.md"})), ask("q1", yesNo("Should odd numbers raise?")), ask("q2", yesNo("Should zero be even?")),
				answer(call("c1", "submit", filesSubmission())), answer(call("c2", "submit", map[string]any{"files": []any{fileOf(featurePath, feature)}})))
		}),
		bind(`the shaper asks in two rounds and then submits unread`, func(w *world, _ []string) {
			w.script(ask("q1", yesNo("Should odd numbers raise?")), ask("q2", yesNo("Should zero be even?")))
			for i := 0; i < 3; i++ {
				w.script(answer(call(fmt.Sprintf("c%d", i), "submit", filesSubmission())))
			}
		}),
		bind(`the request is given as a file`, func(w *world, _ []string) { w.viaFile(request) }),
		bind(`the correction is given as a file`, func(w *world, _ []string) { w.viaFile(correction) }),
		bind(`the checking model answers with a null list of contradictions`, func(w *world, _ []string) {
			w.script(answer(call("k1", "submit_request_check", map[string]any{"request_contradictions": nil})))
		}),
		start(`every malformed Studio rules file refuses the request with exit 3 and no model call`, func(w *world, _ []string) {
			const good = "version: 1\nurl: http://127.0.0.1:1\nworkspace_id: w\nproduct_id: p\nrepo: r\ntoken_env: SPEC_STUDIO_TOKEN\non_unavailable: unavailable\n"
			for _, text := range []string{strings.Replace(good, "version: 1", "version: 2", 1), good + "unknown_field: true\n", strings.Replace(good, "url: http://127.0.0.1:1\n", "", 1), good + "broken: [\n"} {
				w.project(ready)
				w.f.write(".kogen/studio-rules.yaml", text)
				w.f.git("add", "-A")
				w.f.git("commit", "-qm", "rules")
				w.script(packageTurns()...)
				w.shape(request)
				w.equal("exit status", w.exit, 3)
				w.refusal("environment", "project_config_invalid")
				w.equal("model requests", len(w.f.Prov.requests()), 0)
				w.equal("intent.md exists", w.exists(intentPath), false)
				refused := 0
				for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
					if e["event"] == "studio_rules_refused" {
						refused++
					}
				}
				w.equal("studio_rules_refused events", refused, 1)
				w.settled(text)
			}
		}),
		bind(`the shaper asks in two rounds before a provider failure and then submits`, func(w *world, _ []string) {
			w.script(ask("q1", yesNo("Should odd numbers raise?")), ask("q2", yesNo("Should zero be even?")), failTurn())
			w.script(packageTurns()...)
		}),
		bind(`the shaper proposes the package unread, asks a question and then submits unread`, func(w *world, _ []string) {
			w.script(answer(
				call("p1", "propose_files", filesSubmission()),
				call("d1", "documentation", map[string]any{"operation": "unsupported"}),
				call("pr1", "probe", map[string]any{"command": "true"}),
				call("v1", "view_image", map[string]any{"path": "README.md"}),
			), ask("q1", yesNo("Should odd numbers raise?")))
			for i := 0; i < 3; i++ {
				w.script(answer(call(fmt.Sprintf("c%d", i), "submit", filesSubmission())))
			}
		}),
		bind(`the shaper calls only `+quoted+` before it asks a question`, func(w *world, a []string) {
			w.script(answer(call("i1", a[0], readingArgs[a[0]])), ask("q1", yesNo("Should odd numbers raise?")),
				answer(call("c1", "submit", filesSubmission())), answer(call("c2", "submit", map[string]any{"files": []any{fileOf(featurePath, feature)}})))
		}),
		bind(`the shaper calls only `+quoted+` before it submits`, func(w *world, a []string) {
			w.script(answer(call("i1", a[0], readingArgs[a[0]])),
				answer(call("c1", "submit", filesSubmission())), answer(call("c2", "submit", map[string]any{"files": []any{fileOf(featurePath, feature)}})))
		}),
		bind(`every submission was answered with `+quoted, func(w *world, a []string) {
			for _, id := range []string{"c0", "c1"} {
				w.contains("answer to submission "+id, w.toolOutputFor(id), a[0])
			}
		}),
		bind(`each listed file was served once and then refused`, func(w *world, _ []string) {
			for id, c := range map[string]struct{ body, reason string }{
				"mod": {listedBody, "evidence_file_digest"}, "ren": {renamedBody, "evidence_file_identity"}, "lnk": {linkedBody, "evidence_link"}, "rem": {removedBody, "evidence_missing_file"}, "plnk": {parentLinkedBody, "evidence_link"}} {
				w.contains("first read "+id, w.toolOutputFor("e-"+id), c.body)
				w.contains("second read "+id, w.toolOutputFor("r-"+id), c.reason)
				w.missing("second read "+id, w.toolOutputFor("r-"+id), c.body)
			}
		}),
		bind(`the provider fails`, func(w *world, _ []string) { w.script(failTurn()) }),
		bind(`re-approval by another name, by a prefix and by the Git identity archives nothing`, func(w *world, _ []string) {
			for _, c := range []struct{ hash, by string }{{w.hash, "Another Approver <another@example.invalid>"}, {w.hash[:12], approver}, {w.hash, ""}, {w.hash[:6], ""}} {
				w.approve(c.hash, c.by)
				w.equal("exit status of "+w.told(), w.exit, 0)
				matches, _ := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/approvals/history/is-even/*"))
				w.equal("archived approvals", len(matches), 0)
				w.settled(fmt.Sprintf("%v", c))
			}
		}),
		bind(`the hash before the change is refused from text and from a file, before and after a commit, with package and approval as they were`, func(w *world, _ []string) {
			current, before := w.f.hash(), w.approvalText()
			for _, moved := range []bool{false, true} {
				if moved {
					w.f.git("commit", "-q", "--allow-empty", "-m", "other work")
				}
				for _, file := range []bool{false, true} {
					w.requestPath = ""
					if file {
						w.viaFile(correction)
					}
					w.reviseWith(w.hash, correction)
					w.equal("exit status of "+w.told(), w.exit, 1)
					w.refusal("intent", "refinement_stale")
					w.equal("hash", w.f.hash(), current)
					w.equal("approval file", w.approvalText(), before)
					w.equal("model requests", len(w.f.Prov.requests()), 0)
					w.settled(fmt.Sprintf("commit since %v, from a file %v", moved, file))
				}
			}
			w.requestPath = ""
		}),
		start(`every manifest with an unsafe listed path is refused as "evidence_unsafe_key"`, func(w *world, _ []string) {
			h := shape.ContentHash([]byte(listedContent))
			for _, key := range []string{"..", "../outside.txt", "../bundle/note.txt", "sub/..", "sub/../note.txt", "sub/../../outside.txt", ".", "/etc/hosts", "/note.txt"} {
				w.evidenceCase(key, "evidence_unsafe_key", map[string]any{key: h}, func() {})
				w.evidenceCase(key+" with a safe one", "evidence_unsafe_key", map[string]any{"note.txt": h, key: h}, func() {})
			}
		}),
		bind(`the stale approval names an earlier commit`, func(w *world, _ []string) { w.f.git("commit", "-q", "--allow-empty", "-m", "other work") }),
		bind(`the archived approval is the earlier one byte for byte`, func(w *world, _ []string) {
			matches, _ := filepath.Glob(filepath.Join(w.f.Root, ".kogen/local/approvals/history/is-even/*.json"))
			w.equal("archived approvals", len(matches), 1)
			if len(matches) == 1 {
				b, _ := os.ReadFile(matches[0])
				w.equal("archived approval", string(b), w.approvalBefore)
			}
		}),
		bind(`the earlier approval is noted`, func(w *world, _ []string) { w.approvalBefore = w.approvalText() }),
		bind(`the provider stalls after an answered question`, func(w *world, _ []string) {
			w.script(ask("q1", yesNo("Should odd numbers raise?")), stalled())
		}),
		bind(`each of the two runs recorded one response budget of `+quoted, func(w *world, a []string) {
			var budgets []any
			for _, e := range w.f.events(".kogen/local/shaping/is-even/events.ndjson") {
				if e["event"] == "response_budget" {
					budgets = append(budgets, e["budget"])
				}
			}
			w.equal("response budgets", budgets, []any{a[0], a[0]})
		}),
		bind(`the shaper asks one question and then two before it submits`, func(w *world, _ []string) {
			w.f.Prov.mu.Lock()
			w.f.Prov.qRounds = [][]string{{"ui_ux"}, {"ui_ux", "ui_ux"}}
			w.f.Prov.mu.Unlock()
			w.script(ask("q1", yesNo("Should odd numbers raise?")), ask("q2", yesNo("Should zero be even?"), yesNo("Should text raise?")))
			w.script(packageTurns()...)
		}),
		bind(`a changed checkout or checkpoint refuses the answer `+quoted+` with exit 1 and no model call`, func(w *world, a []string) {
			const statePath = ".kogen/local/shaping/is-even/state.json"
			state, head := w.f.read(statePath), w.f.head()
			restore := func() {
				w.f.git("reset", "-q", "--hard", head)
				w.f.git("clean", "-qfd")
				if err := os.WriteFile(filepath.Join(w.f.Root, statePath), []byte(state), 0o600); err != nil {
					w.t.Fatal(err)
				}
			}
			edit := func(old, new string) func() {
				return func() {
					w.equal("found "+old, strings.Contains(state, old), true)
					w.f.write(statePath, strings.Replace(state, old, new, 1))
				}
			}
			for _, c := range []struct {
				label, reason string
				change        func()
			}{
				{"edited file", "question_custody_checkout_changed", func() { w.f.write("calc.js", "changed\n") }},
				{"new file", "question_custody_checkout_changed", func() { w.f.write("stray.txt", "x\n") }},
				{"new commit", "question_custody_checkout_changed", func() { w.f.git("commit", "-q", "--allow-empty", "-m", "other work") }},
				{"changed request", "question_custody_invalid", edit(request, "Add calc.is_odd(n).")},
				{"changed question", "question_custody_invalid", edit("Should odd numbers raise?", "Should even numbers raise?")},
				{"changed conversation", "question_custody_invalid", edit(`"call_id":"q1"`, `"call_id":"q9"`)},
				{"added answer", "question_custody_invalid", edit(`"answers":{}`, `"answers":{"1":"b"}`)},
			} {
				c.change()
				os.Chmod(filepath.Join(w.f.Root, statePath), 0o600)
				w.shape(a[0] + "\n")
				w.equal(c.label+": exit status", w.exit, 1)
				w.refusal("shape", c.reason)
				w.equal(c.label+": model requests", len(w.f.Prov.requests()), w.asked)
				w.equal(c.label+": intent.md exists", w.exists(intentPath), false)
				w.settled(c.label)
				restore()
			}
		}),
		bind(`every request for the committed draft is refused as "exists" with exit 5 and no model call, approved or not`, func(w *world, _ []string) {
			for _, approved := range []bool{false, true} {
				if approved {
					w.approve(w.hash, approver)
					w.equal("approval exit", w.exit, 0)
				}
				before := w.approvalText()
				for _, text := range []string{request, "Add calc.is_odd(n)."} {
					for _, file := range []bool{false, true} {
						w.requestPath = ""
						if file {
							w.viaFile(text)
						}
						w.shape(text)
						w.equal("exit status", w.exit, 5)
						w.refusal("intent", "exists")
						w.equal("model requests", len(w.f.Prov.requests()), 0)
						w.equal("hash", w.f.hash(), w.hash)
						w.equal("approval file", w.approvalText(), before)
						w.settled(fmt.Sprintf("approved %v, request %q, file %v", approved, text, file))
					}
				}
			}
		}),
		bind(`a request with every defect needs rewriting naming all of them`, func(w *world, _ []string) {
			for _, file := range []bool{false, true} {
				text := "## Acceptance\n1. " + strings.Repeat("b", 201) + ". Outcome: is_even returns true.\n2. Four. Outcome: IS_EVEN gives True!\n\nThis change silences * in calc.js: reason.\nDepends-on: missing-intent\n"
				if file {
					w.viaFile(text)
				}
				w.shape(text)
				w.equal("exit status", w.exit, 1)
				w.refusal("request", "needs_rewrite")
				for _, part := range []string{"character name", "same observable outcome", "malformed silencing permission", "Depends-on: missing-intent"} {
					w.contains("refusal", w.told(), part)
				}
				w.equal("intent.md exists", w.exists(intentPath), false)
				w.settled(fmt.Sprintf("from a file %v", file))
			}
		}),
		start(`a signed-in project with one protected file for each edit verb`, func(w *world, _ []string) {
			w.project(setup{config: fmt.Sprintf(protectConfig, "settings/*.cfg"), signedIn: true})
			for _, v := range append(slices.Clone(editVerbs), editedForms...) {
				w.f.write("settings/"+v+"-it.cfg", "x\n")
			}
			w.f.git("add", "-A")
			w.f.git("commit", "-qm", "settings")
		}),
		bind(`a request that demands each edit is shaped`, func(w *world, _ []string) {
			text := "Add calc.is_even(n).\n"
			for i, v := range editVerbs {
				if i%2 == 0 {
					v = strings.ToUpper(v[:1]) + v[1:]
				}
				text += v + " the file `settings/" + strings.ToLower(v) + "-it.cfg` now.\n"
			}
			for _, v := range editedForms {
				text += "Then `settings/" + v + "-it.cfg` must be " + v + ".\n"
			}
			w.shape(text)
		}),
		bind(`every demand was replaced by the statement that its file must not be touched`, func(w *world, _ []string) {
			first := w.f.Prov.requests()
			if len(first) == 0 {
				w.t.Fatal("the model was never asked")
			}
			for _, v := range append(slices.Clone(editVerbs), editedForms...) {
				w.equal("statements for "+v, strings.Count(first[0], "`settings/"+v+"-it.cfg` is protected: the change must not touch it."), 1)
				w.missing("first request", first[0], "`settings/"+v+"-it.cfg` now.")
				w.missing("first request", first[0], "`settings/"+v+"-it.cfg` must be")
			}
		}),

		bind(`every wrong hash is refused as "hash_mismatch" and leaves the approval file as it was`, func(w *world, _ []string) {
			for i, h := range wrongHashes(w.f.hash()) {
				w.approvalRefused(fmt.Sprintf("wrong hash %q", h), h, []string{approver, ""}[i%2], "1", "hash_mismatch")
			}
		}),
		bind(`prefixes of 6, 7, 12, 40 and 63 characters each approve the package`, func(w *world, _ []string) {
			for _, n := range []int{6, 7, 12, 40, 63} {
				os.Remove(filepath.Join(w.f.Root, approvalFile))
				w.approve(w.hash[:n], approver)
				w.equal("exit status of "+w.told(), w.exit, 0)
				if w.t.Failed() {
					w.t.Fatalf("prefix of %d characters", n)
				}
				w.equal("sha256", w.approval()["sha256"], w.hash)
				w.equal("base", w.approval()["base"], w.f.head())
			}
		}),
		bind(`every form of approval is refused as `+quoted+` with exit (\d+) and leaves the approval file as it was`, func(w *world, a []string) {
			h := w.f.hash()
			w.approvalRefused("no hash", "", "", a[1], a[0])
			w.approvalRefused("no hash, named approver", "", approver, a[1], a[0])
			for _, n := range []int{6, 12, 63, 64} {
				w.approvalRefused("named approver", h[:n], approver, a[1], a[0])
				w.approvalRefused("Git identity", h[:n], "", a[1], a[0])
			}
		}),
		bind(`every approval that needs the Git identity is refused as "approval_identity_unavailable" with exit 2`, func(w *world, _ []string) {
			for _, keys := range [][]string{{"user.name", "user.email"}, {"user.email"}, {"user.name"}} {
				w.f.git("config", "user.name", "Fixture")
				w.f.git("config", "user.email", "fixture@example.invalid")
				for _, k := range keys {
					w.f.git("config", "--unset", k)
				}
				for _, h := range []string{"", w.hash, w.hash[:6], w.hash[:12], w.hash[:63]} {
					w.approvalRefused(fmt.Sprintf("without %v", keys), h, "", "2", "approval_identity_unavailable")
				}
			}
		}),
		bind(`preflight blocks each approval that is not a record of this package`, func(w *world, _ []string) {
			head := w.f.head()
			record := func(m map[string]any) string { b, _ := json.Marshal(m); return string(b) }
			good := func() map[string]any {
				return map[string]any{"slug": slug, "sha256": w.hash, "base": head, "approver": "Spec"}
			}
			with := func(key string, value any) string {
				m := good()
				if value == nil {
					delete(m, key)
				} else {
					m[key] = value
				}
				return record(m)
			}
			w.f.write(approvalFile, record(good()))
			w.preflight(w.f.Root)
			w.equal("exit status of the control record", w.exit, 0)
			for _, text := range []string{"", "{not-json", "{}", "null", "[]", `"` + w.hash + `"`,
				with("sha256", nil), with("sha256", ""), with("sha256", w.hash[:6]), with("sha256", w.hash[:63]), with("sha256", w.hash+"0"), with("sha256", flipLastHex(w.hash)), with("sha256", shape.ContentHash([]byte("another"))),
				with("base", nil), with("base", ""), with("base", head[:6]), with("base", head[:12]), with("base", head[:39]), with("base", flipLastHex(head))} {
				w.f.write(approvalFile, text)
				w.preflight(w.f.Root)
				data, _ := w.data["data"].(map[string]any)
				w.equal("ready", data["ready"], false)
				w.equal("exit status", w.exit, 1)
				w.contains("result", w.f.Stdout.String(), "approval_changed")
				w.settled(text)
			}
			w.remove(approvalFile)
		}),
		bind(`preflight is ready with each uncommitted file that belongs to an Intent`, func(w *world, _ []string) {
			ok := func(label string) {
				w.preflight(w.f.Root)
				w.equal(label+": exit status", w.exit, 0)
				w.settled(label)
			}
			w.f.write(".kogen/intents/other-intent/intent.md", "# Other\n")
			ok("untracked file of another Intent")
			w.f.git("add", "-A")
			ok("staged file of another Intent")
			for _, c := range []struct{ path, text string }{{intentPath, strings.Replace(intentMD, "even integers.", "even whole numbers.", 1)}, {featurePath, feature + "\n"}, {stepFilePath, steps + "\n"}} {
				w.f.write(c.path, c.text)
				w.approve(w.f.hash(), approver)
				ok("modified " + c.path)
				w.f.git("add", "-A")
				ok("staged " + c.path)
			}
		}),
		bind(`every refused revision leaves package and approval as they were and asks no model, from text and from a file`, func(w *world, _ []string) {
			h := w.f.hash()
			clear := func() {
				os.RemoveAll(filepath.Join(w.f.Root, ".kogen/local/shaping/is-even"))
				w.f.write("calc.js", calcJS)
				os.Remove(filepath.Join(w.f.Root, "stray.txt"))
				os.Remove(filepath.Join(w.f.Root, "features/steps/other__steps.js"))
				w.f.git("reset", "-q")
				if w.buildLock != nil {
					w.buildLock.Release()
					w.buildLock = nil
				}
			}
			nothing := func() {}
			type refusal struct {
				label, hash, class, reason string
				exit                       int
				text                       string
				change                     func()
			}
			cases := []refusal{
				{"another hash", shape.ContentHash([]byte("another")), "intent", "refinement_stale", 1, correction, nothing},
				{"last character", flipLastHex(h), "intent", "refinement_stale", 1, correction, nothing},
				{"first character", flipFirstHex(h), "intent", "refinement_stale", 1, correction, nothing},
				{"six characters", h[:6], "intent", "refinement_hash", 2, correction, nothing},
				{"63 characters", h[:63], "intent", "refinement_hash", 2, correction, nothing},
				{"65 characters", h + "0", "intent", "refinement_hash", 2, correction, nothing},
				{"upper case", strings.ToUpper(h), "intent", "refinement_hash", 2, correction, nothing},
				{"pending question", h, "shape", "questions_pending", 5, correction, func() {
					w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Which way?"}],"answers":{}}]}`)
				}},
				{"partly answered questions", h, "shape", "questions_pending", 5, correction, func() {
					w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Which way?"},{"question":"How far?"}],"answers":{"1":"a"}}]}`)
				}},
				{"second round", h, "shape", "questions_pending", 5, correction, func() {
					w.f.write(".kogen/local/shaping/is-even/state.json", `{"rounds":[{"questions":[{"question":"Which way?"}],"answers":{"1":"a"}},{"questions":[{"question":"How far?"}],"answers":{}}]}`)
				}},
				{"file beside the step file", h, "environment", "dirty_tree", 5, correction, func() { w.f.write("features/steps/other__steps.js", "x\n") }},
				{"modified file", h, "environment", "dirty_tree", 5, correction, func() { w.f.write("calc.js", "changed\n") }},
				{"untracked file", h, "environment", "dirty_tree", 5, correction, func() { w.f.write("stray.txt", "x\n") }},
				{"staged file", h, "environment", "dirty_tree", 5, correction, func() { w.f.write("stray.txt", "x\n"); w.f.git("add", "stray.txt") }},
				{"deleted file", h, "environment", "dirty_tree", 5, correction, func() { w.remove("calc.js") }},
				{"running Build", h, "environment", "build_running", 3, correction, func() {
					lock, err := git.AcquireBuild(w.f.Root, w.f.S)
					if err != nil {
						w.t.Fatal(err)
					}
					w.buildLock = lock
				}},
				{"malformed permission", h, "request", "needs_rewrite", 1, badSilence, nothing},
				{"permission without a period", h, "request", "needs_rewrite", 1, badSilenceNoPeriod, nothing},
			}
			for _, moved := range []bool{false, true} {
				if moved {
					w.f.git("commit", "-q", "--allow-empty", "-m", "other work")
				}
				for _, c := range cases {
					for _, file := range []bool{false, true} {
						w.requestPath = ""
						if file {
							w.viaFile(c.text)
						}
						before := w.approvalText()
						c.change()
						w.reviseWith(c.hash, c.text)
						w.equal("exit status of "+w.told(), w.exit, c.exit)
						w.refusal(c.class, c.reason)
						w.equal("hash", w.f.hash(), h)
						w.equal("approval file", w.approvalText(), before)
						w.equal("model requests", len(w.f.Prov.requests()), 0)
						w.settled(fmt.Sprintf("%s, from a file %v, commit since %v", c.label, file, moved))
						clear()
					}
				}
			}
			w.requestPath = ""
		}),
		bind(`the old full hash and its prefixes are refused as "hash_mismatch" and leave the approval file as it was`, func(w *world, _ []string) {
			for _, n := range []int{6, 12, 63, 64} {
				w.approvalRefused("old hash", w.hash[:n], approver, "1", "hash_mismatch")
			}
		}),
		bind(`approval runs with the first (\d+) characters of the current hash`, func(w *world, a []string) {
			n, _ := strconv.Atoi(a[0])
			w.approve(w.f.hash()[:n], approver)
		}),
		bind(`the approval file is as it was before the card`, func(w *world, _ []string) {
			w.equal("approval file", w.approvalText(), w.approvalBefore)
		}),
		bind(`the card is requested`, func(w *world, _ []string) {
			w.approvalBefore = w.approvalText()
			w.approve("", "")
		}),
		bind(`the card names no stale approval`, func(w *world, _ []string) {
			w.missing("card", w.f.Stdout.String(), "Stale approval:")
			w.missing("card", w.f.Stdout.String(), "Approved base: "+w.oldHead+"; current base: "+w.f.head()+"\nStale")
		}),
		bind(`approval records exactly the slug, hash, approver and base commit`, func(w *world, _ []string) {
			doc := w.approval()
			w.equal("record", []any{doc["slug"], doc["sha256"], doc["approver"], doc["base"]}, []any{slug, w.f.hash(), approver, w.f.head()})
		}),

		bind(`preflight names each kind of uncommitted change outside Intents`, func(w *world, _ []string) {
			for _, c := range []struct {
				label  string
				change func()
				want   []string
			}{
				{"modified", func() { w.f.write("calc.js", "changed\n") }, []string{"calc.js"}},
				{"modified and staged", func() { w.f.write("calc.js", "changed\n"); w.f.git("add", "calc.js") }, []string{"calc.js"}},
				{"deleted", func() { w.remove("calc.js") }, []string{"calc.js"}},
				{"deleted and staged", func() { w.f.git("rm", "-q", "calc.js") }, []string{"calc.js"}},
				{"renamed", func() { w.f.git("mv", "calc.js", "sum.js") }, []string{"calc.js", "sum.js"}},
				{"mode", func() { os.Chmod(filepath.Join(w.f.Root, "calc.js"), 0o755) }, []string{"calc.js"}},
				{"untracked", func() { w.f.write("stray.txt", "x\n") }, []string{"stray.txt"}},
				{"empty untracked", func() { w.f.write("empty.txt", "") }, []string{"empty.txt"}},
				{"untracked in a new folder", func() { w.f.write("new/deep/x.txt", "x\n") }, []string{"new/deep/x.txt"}},
				{"added", func() { w.f.write("staged.txt", "x\n"); w.f.git("add", "staged.txt") }, []string{"staged.txt"}},
				{"space and accent", func() { w.f.write("a é.txt", "x\n") }, []string{"a é.txt"}},
				{"hidden", func() { w.f.write(".hidden", "x\n") }, []string{".hidden"}},
				{"under .kogen", func() { w.f.write(".kogen/stray.txt", "x\n") }, []string{".kogen/stray.txt"}},
				{"sibling of intents", func() { w.f.write(".kogen/intents-other/x.txt", "x\n") }, []string{".kogen/intents-other/x.txt"}},
				{"another Intent's step file", func() { w.f.write("features/steps/other__steps.js", "x\n") }, []string{"features/steps/other__steps.js"}},
				{"shared step file", func() { w.f.write("features/steps/calc_steps.js", w.f.read("features/steps/calc_steps.js")+"\n") }, []string{"features/steps/calc_steps.js"}},
				{"two at once", func() { w.f.write("calc.js", "changed\n"); w.f.write("stray.txt", "x\n") }, []string{"calc.js", "stray.txt"}},
			} {
				w.cleanTree()
				c.change()
				w.preflight(w.f.Root)
				w.dirtyPaths(c.label, c.want...)
			}
			w.cleanTree()
		}),
		bind(`preflight in each state leaves every file as it was`, func(w *world, _ []string) {
			check := func(label string) {
				for _, human := range []bool{false, true} {
					before := w.snapshot()
					if human {
						w.preflightHuman(w.f.Root)
					} else {
						w.preflight(w.f.Root)
					}
					if !reflect.DeepEqual(w.snapshot(), before) {
						w.t.Fatalf("preflight changed files: %s", label)
					}
				}
			}
			check("current approval")
			w.f.write("calc.js", "changed\n")
			check("uncommitted file")
			w.f.write("calc.js", calcJS)
			w.f.write(intentPath, intentMD+"\n")
			check("changed package")
			w.f.write(intentPath, intentMD)
			w.f.write(".git/MERGE_HEAD", w.f.head()+"\n")
			check("merge")
			w.remove(".git/MERGE_HEAD")
			lock, err := git.AcquireBuild(w.f.Root, w.f.S)
			if err != nil {
				w.t.Fatal(err)
			}
			check("Build")
			lock.Release()
			w.f.write(approvalFile, "{not-json")
			check("corrupt approval")
			w.remove(approvalFile)
			check("no approval")
			w.f.write(".kogen/project.yaml", "version: [invalid\n")
			check("invalid configuration")
			w.remove(".kogen/project.yaml")
			check("no configuration")
		}),

		start(`every provider failure of the check is an error with exit 4 in class "provider" and no result`, func(w *world, _ []string) {
			for _, after := range []bool{false, true} {
				for _, f := range providerFailures() {
					w.project(ready)
					if after {
						w.script(answer(call("rf1", "read_file", map[string]any{"path": "calc.js"})))
					}
					w.script(f.then(answer(call("k1", "submit_request_check", map[string]any{"request_contradictions": []any{}})))...)
					w.checkText(strings.Join(contradicting, "\n"))
					if w.err == nil {
						w.t.Fatalf("%s: the check succeeded", f.name)
					}
					w.exit = shape.ExitCode(w.err)
					w.equal(f.name+": exit status", w.exit, 4)
					w.refusal("provider", "")
					w.equal(f.name+": findings", len(w.findings), 0)
					w.equal(f.name+": contradictions", len(w.contradicted), 0)
				}
			}
		}),
		bind(`the checking model quotes a later line before an earlier one`, func(w *world, _ []string) {
			pairs := []any{
				map[string]any{"request_quotes": []any{"Third  line. ", "First line."}, "why": "reversed"},
				map[string]any{"request_quotes": []any{"First line.", "Last line."}, "why": "ends"},
			}
			for _, bad := range []string{"", " ", "first line.", "First", "First line", "line.", "irst line", "First line. ", " First line.", "First line.\n", "First  line.", "Third line.", "Third  line.", "- Listed line.", "First line.\n\nLast line.", "Invented line."} {
				pairs = append(pairs,
					map[string]any{"request_quotes": []any{bad, "Last line."}, "why": "first quote " + bad},
					map[string]any{"request_quotes": []any{"Last line.", bad}, "why": "second quote " + bad})
			}
			w.script(answer(call("k1", "submit_request_check", map[string]any{"request_contradictions": pairs})))
		}),
		start(`every invalid report is refused with exit 1 as "request_check_invalid"`, func(w *world, _ []string) {
			valid := map[string]any{"request_quotes": []any{contradicting[0], contradicting[1]}, "why": "both"}
			entry := func(why any, quotes ...any) map[string]any {
				return map[string]any{"request_quotes": quotes, "why": why}
			}
			x, y := any(contradicting[0]), any(contradicting[1])
			lists := []any{"none", 1, true, map[string]any{}, valid}
			for _, bad := range []any{
				"bad", 1, nil, []any{x, y}, map[string]any{}, entry("w"), entry("w", x), entry("w", x, y, x), entry("w", 1, y), entry("w", x, 1), entry("w", nil, y), entry("w", x, nil),
				entry("w", x, []any{y}), entry(nil, x, y), entry(1, x, y), entry([]any{"w"}, x, y), map[string]any{"request_quotes": []any{x, y}}, map[string]any{"why": "w"}, map[string]any{"request_quotes": contradicting[0], "why": "w"},
			} {
				lists = append(lists, []any{bad}, []any{valid, bad}, []any{bad, valid})
			}
			w.project(ready)
			for _, list := range lists {
				bad := answer(call("k1", "submit_request_check", map[string]any{"request_contradictions": list}))
				w.script(bad, bad)
				w.checkText(strings.Join(contradicting, "\n"))
				if w.err == nil {
					w.t.Fatalf("the check accepted %v", list)
				}
				w.exit = shape.ExitCode(w.err)
				w.equal("exit status", w.exit, 1)
				w.equal("contradictions", len(w.contradicted), 0)
				w.refusal("shape", "request_check_invalid")
				w.settled(fmt.Sprintf("%v", list))
			}
		}),
		bind(`a request with blank lines is checked`, func(w *world, _ []string) {
			w.checkText("\nFirst line.\n\nThird  line. \nFirst line.\n\nLast line.\n  - Listed line.")
		}),
		bind(`the check reports the quoted lines in the model's order with their line numbers`, func(w *world, _ []string) {
			if w.err != nil {
				w.t.Fatal(w.err)
			}
			w.equal("contradictions", w.contradicted, []shape.RequestContradiction{
				{First: "Third  line. ", Second: "First line.", FirstLine: 4, SecondLine: 2, Why: "reversed"},
				{First: "First line.", Second: "Last line.", FirstLine: 2, SecondLine: 7, Why: "ends"},
			})
		}),
		bind(`the feature and step file are unchanged`, func(w *world, _ []string) {
			w.equal("acceptance.feature", w.f.read(featurePath), feature)
			w.equal("step file", w.f.read(stepFilePath), steps)
		}),
		start(`every bundle with a changed listed file is refused as "evidence_file_digest"`, func(w *world, _ []string) {
			for _, name := range []string{"note.txt", "extra.txt", "sub/nested.txt"} {
				body := map[string]string{"note.txt": listedContent, "extra.txt": extraListedBody, "sub/nested.txt": removedBody}[name]
				for label, text := range map[string]string{"other": changedBody, "same length": strings.ToLower(body), "longer": body + "\n", "shorter": body[:len(body)-1], "empty": ""} {
					w.evidenceCase(name+" "+label, "evidence_file_digest", nil, func() { w.f.write(bundle+name, text) })
				}
			}
		}),
		start(`every bundle with a listed folder or an oversized listed file is refused`, func(w *world, _ []string) {
			for _, name := range []string{"note.txt", "extra.txt", "sub/nested.txt"} {
				w.evidenceCase(name+" folder", "evidence_not_regular", nil, func() {
					w.remove(bundle + name)
					if err := os.MkdirAll(filepath.Join(w.f.Root, bundle+name), 0o755); err != nil {
						w.t.Fatal(err)
					}
				})
				big := strings.Repeat("x", 1048577)
				w.evidenceCase(name+" oversized", "evidence_oversized_file", map[string]any{name: shape.ContentHash([]byte(big))}, func() { w.f.write(bundle+name, big) })
			}
		}),
		start(`every manifest of another form is refused as "evidence_malformed_manifest"`, func(w *world, _ []string) {
			h := shape.ContentHash([]byte(listedContent))
			for _, text := range []string{`[]`, `"x"`, `null`, `{}`, `{"row":"spec"`, ``, `{"row":null,"files":{}}`, `{"row":1,"files":{}}`, `{"row":["x"],"files":{}}`, `{"files":{"note.txt":"` + h + `"}}`,
				`{"row":"spec"}`, `{"row":"spec","files":null}`, `{"row":"spec","files":["note.txt"]}`, `{"row":"spec","files":{"note.txt":1}}`, `{"row":"spec","files":{"note.txt":true}}`, `{"row":"spec","files":{"note.txt":["` + h + `"]}}`} {
				w.evidenceCase(text, "evidence_malformed_manifest", nil, func() { w.stageRaw(text) })
			}
		}),
		start(`every manifest with a malformed listed digest is refused as "evidence_malformed_entry"`, func(w *world, _ []string) {
			digests := []any{nil}
			for _, v := range malformedDigests {
				digests = append(digests, v)
			}
			for _, v := range digests {
				for _, name := range []string{"note.txt", "extra.txt"} {
					files := map[string]any{"note.txt": shape.ContentHash([]byte(listedContent)), "extra.txt": shape.ContentHash([]byte(extraListedBody))}
					files[name] = v
					w.evidenceCase(fmt.Sprintf("%s %v", name, v), "evidence_malformed_entry", files, func() {})
				}
			}
		}),
		bind(`the (bundle folder|local folder) is moved behind a symbolic link before the shaper reads a listed file again`, func(w *world, a []string) {
			dir := strings.TrimSuffix(bundle, "/")
			if a[0] == "local folder" {
				dir = ".kogen/local"
			}
			read := func(id string) turn {
				return answer(call(id, "read_file", map[string]any{"path": bundle + "note.txt"}))
			}
			second := read("t2")
			second.before = func() {
				w.moveBehindLink(dir)
			}
			w.script(read("t1"), second)
			w.script(packageTurns()...)
		}),
		bind(`only the read before the move returned the file`, func(w *world, _ []string) {
			w.contains("first read", w.toolOutputFor("t1"), listedBody)
			w.contains("second read", w.toolOutputFor("t2"), "evidence_link")
			w.missing("second read", w.toolOutputFor("t2"), listedBody)
		}),
		bind(`the answer `+quoted+` with another manifest or path is refused as "evidence_attachment_changed"`, func(w *world, a []string) {
			manifestText, path, digest := w.f.read(w.manifest), w.manifest, w.digest
			refused := func(label string) {
				w.shape(a[0] + "\n")
				w.equal(label+": exit status", w.exit, 1)
				w.refusal("shape", "evidence_attachment_changed")
				w.equal(label+": model requests", len(w.f.Prov.requests()), w.asked)
				w.settled(label)
			}
			w.stageRaw(strings.Replace(manifestText, `"spec"`, `"spec2"`, 1))
			refused("restaged at the same path")
			w.f.write(bundle+"extra.txt", extraListedBody)
			w.stage(map[string]any{"row": "spec", "files": map[string]any{"note.txt": shape.ContentHash([]byte(listedContent)), "extra.txt": shape.ContentHash([]byte(extraListedBody))}})
			refused("one more file")
			w.f.write(".kogen/local/copy/note.txt", listedContent)
			w.f.write(".kogen/local/copy/manifest.json", manifestText)
			w.manifest, w.digest = ".kogen/local/copy/manifest.json", digest
			refused("same bytes at another path")
			w.f.write(path, manifestText)
			w.manifest, w.digest = path, digest
		}),
		start(`every bundle with a missing listed file is refused as "evidence_missing_file"`, func(w *world, _ []string) {
			for _, name := range []string{"note.txt", "extra.txt", "sub/nested.txt"} {
				w.evidenceCase(name, "evidence_missing_file", nil, func() { w.remove(bundle + name) })
			}
			w.evidenceCase("folder", "evidence_missing_file", nil, func() { os.RemoveAll(filepath.Join(w.f.Root, bundle+"sub")) })
		}),
		start(`every bundle reached through a symbolic link is refused as "evidence_link"`, func(w *world, _ []string) {
			outside := func() string {
				path := filepath.Join(w.f.Aux, "outside.txt")
				w.f.writeAbs(path, listedContent)
				return path
			}
			w.evidenceCase("absolute link out of the checkout", "evidence_link", nil, func() { w.mustLink(outside(), bundle+"note.txt") })
			w.evidenceCase("second file", "evidence_link", nil, func() { w.f.write(bundle+"real.txt", extraListedBody); w.mustLink("real.txt", bundle+"extra.txt") })
			w.evidenceCase("nested file", "evidence_link", nil, func() { w.f.write(bundle+"real.txt", removedBody); w.mustLink("../real.txt", bundle+"sub/nested.txt") })
			w.evidenceCase("dangling link", "evidence_link", nil, func() { w.mustLink("absent.txt", bundle+"note.txt") })
			w.evidenceCase("linked folder", "evidence_link", nil, func() { w.f.write(bundle+"real/nested.txt", removedBody); w.mustLink("real", bundle+"sub") })
			w.evidenceCase("manifest", "evidence_link", nil, func() {
				w.f.write(bundle+"real.json", w.f.read(w.manifest))
				w.mustLink("real.json", w.manifest)
			})
			w.evidenceCase("bundle folder", "evidence_link", nil, func() { w.moveBehindLink(strings.TrimSuffix(bundle, "/")) })
		}),
		start(`every manifest with a field other than row and files is refused as "evidence_malformed_manifest"`, func(w *world, _ []string) {
			h := shape.ContentHash([]byte(listedContent))
			for _, field := range []string{`"extra":true`, `"Row":"x"`, `"FILES":{}`, `"":null`, `"version":1`, `"note":"x"`, `"authority":"authoritative"`} {
				w.evidenceCase(field, "evidence_malformed_manifest", nil, func() { w.stageRaw(`{"row":"spec",` + field + `,"files":{"note.txt":"` + h + `"}}`) })
			}
		}),
		start(`every manifest digest but the exact one is refused as "evidence_digest_mismatch"`, func(w *world, _ []string) {
			for label, change := range map[string]func(){
				"last character":  func() { w.digest = flipLastHex(w.digest) },
				"first character": func() { w.digest = flipFirstHex(w.digest) },
				"zeros":           func() { w.digest = strings.Repeat("0", 64) },
				"added newline":   func() { w.f.write(w.manifest, w.f.read(w.manifest)+"\n") },
				"changed row":     func() { w.f.write(w.manifest, strings.Replace(w.f.read(w.manifest), `"spec"`, `"sbec"`, 1)) },
				"listed digest":   func() { w.digest = shape.ContentHash([]byte(listedContent)) },
			} {
				w.evidenceCase(label, "evidence_digest_mismatch", nil, change)
			}
		}),
		bind(`the request is shaped with the local folder itself as the manifest`, func(w *world, _ []string) {
			w.manifest = ".kogen/local"
			w.shape(request)
		}),
		start(`a signed-in project with a bundle at every size limit`, func(w *world, _ []string) {
			w.project(ready)
			big := strings.Repeat("x", 1048576)
			w.f.write(bundle+"big.txt", big)
			files := map[string]any{"big.txt": shape.ContentHash([]byte(big))}
			h := shape.ContentHash([]byte("x"))
			for i := 0; i < 255; i++ {
				name := fmt.Sprintf("f%03d.txt", i)
				w.f.write(bundle+name, "x")
				files[name] = h
			}
			b, _ := json.Marshal(map[string]any{"row": "", "files": files})
			b, _ = json.Marshal(map[string]any{"row": strings.Repeat("r", 65536-len(b)), "files": files})
			w.equal("manifest size", len(b), 65536)
			w.stageRaw(string(b))
		}),
		bind(`the first model request names the row and the manifest digest`, func(w *world, _ []string) {
			all := w.f.Prov.requests()
			if len(all) == 0 {
				w.t.Fatal("the model was never asked")
			}
			w.contains("first request", all[0], w.digest)
			w.contains("first request", all[0], `\"row\":\"spec\"`)
		}),
		bind(`the listed file reads returned exactly the listed lines`, func(w *world, _ []string) {
			w.equal("whole read", w.toolOutputFor("r-listed"), "1\t"+listedBody+"\n2\t"+listedLine2)
			w.equal("ranged read", w.toolOutputFor("r-range"), "2\t"+listedLine2)
		}),
		bind(`the shaper reads unlisted bundle files by other spellings before submitting`, func(w *world, _ []string) {
			w.mustLink(strings.TrimSuffix(bundle, "/"), "shortcut")
			w.mustLink(".kogen/local", "above")
			w.script(answer(
				call("o-abs", "read_file", map[string]any{"path": filepath.Join(w.f.Root, bundle+"other.txt")}),
				call("o-dot", "read_file", map[string]any{"path": "./" + bundle + "./other.txt"}),
				call("o-up", "read_file", map[string]any{"path": bundle + "sub/../other.txt"}),
				call("o-range", "read_file", map[string]any{"path": bundle + "other.txt", "start_line": 1, "end_line": 1}),
				call("o-absent", "read_file", map[string]any{"path": bundle + "absent.txt"}),
				call("o-link", "read_file", map[string]any{"path": "shortcut/other.txt"}),
				call("o-link-listed", "read_file", map[string]any{"path": "shortcut/note.txt"}),
				call("o-link-manifest", "read_file", map[string]any{"path": "shortcut/manifest.json"}),
				call("o-up-link", "read_file", map[string]any{"path": "above/bundle/other.txt"}),
				call("o-near", "read_file", map[string]any{"path": bundle + "note.txt/x"}),
				call("o-labs", "list_files", map[string]any{"path": filepath.Join(w.f.Root, bundle)}),
				call("o-sabs", "search_text", map[string]any{"path": filepath.Join(w.f.Root, bundle), "query": "BODY"}),
				call("o-sfile", "search_text", map[string]any{"path": bundle + "other.txt", "query": "BODY"}),
				call("o-slisted", "search_text", map[string]any{"path": bundle + "note.txt", "query": "BODY"}),
			))
			w.script(packageTurns()...)
		}),
		bind(`each of those reads was refused as `+quoted, func(w *world, a []string) {
			for _, id := range []string{"o-abs", "o-dot", "o-up", "o-range", "o-absent", "o-link", "o-link-listed", "o-link-manifest", "o-up-link", "o-near", "o-labs", "o-sabs", "o-sfile", "o-slisted"} {
				w.contains("tool output "+id, w.toolOutputFor(id), a[0])
			}
		}),
		bind(`the shaper reads a listed file before and after it changes`, func(w *world, _ []string) {
			read := func(id string) turn {
				return answer(call(id, "read_file", map[string]any{"path": bundle + "note.txt"}))
			}
			second := answer(call("t2", "read_file", map[string]any{"path": bundle + "note.txt"}),
				call("t2r", "read_file", map[string]any{"path": bundle + "note.txt", "start_line": 1, "end_line": 1}))
			second.before = func() { w.f.write(bundle+"note.txt", strings.Replace(listedContent, "LISTED-BODY", "FORGED-BODY", 1)) }
			w.script(read("t1"), second)
			w.script(packageTurns()...)
		}),
		bind(`only the read before the change returned the file`, func(w *world, _ []string) {
			w.contains("first read", w.toolOutputFor("t1"), listedBody)
			for _, id := range []string{"t2", "t2r"} {
				w.contains("read "+id, w.toolOutputFor(id), "evidence_file_digest")
			}
			w.missing("model requests", w.sent(), "FORGED-BODY")
		}),
	}
}
