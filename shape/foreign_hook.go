package shape

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// foreignHookError is the refusal of a candidate whose readiness run failed a hook declared in a
// step file outside the new Intent: the new package's state collided with another file's.
type foreignHookError struct{ items []string }

func (e *foreignHookError) Error() string { return strings.SplitN(e.text(), "\n", 2)[0] }

func (e *foreignHookError) text() string {
	return "step file collision: a hook in a step file outside this Intent failed while your scenarios ran against the unbuilt tree; nothing was published. " +
		"Keep the new package's state out of keys other files use: rename its World state (use keys prefixed with this Intent's slug), then submit again.\n" +
		strings.Join(e.items, "\n")
}

// foreignHookFailures judges the Cucumber Messages report of a readiness run: every failed hook
// (scenario, step and run hooks) whose source file is not among the Intent's acceptance paths,
// once per file and line. A hook without a source file is not foreign. An unreadable report
// judges nothing.
func foreignHookFailures(report, root string, acceptance []string) error {
	f, err := os.Open(report)
	if err != nil {
		return nil
	}
	defer f.Close()
	own := map[string]bool{}
	for _, p := range acceptance {
		own[filepath.ToSlash(filepath.Clean(p))] = true
	}
	type hookRef struct {
		file string
		line int
	}
	hooks := map[string]hookRef{}
	stepHook := map[string]string{}
	runHook := map[string]string{}
	var failed []auditObj // finished results paired with their hook id
	d := json.NewDecoder(f)
	for {
		var m auditObj
		if err := d.Decode(&m); err == io.EOF {
			break
		} else if err != nil {
			return nil
		}
		if h := auditGet(m, "hook"); h != nil {
			src := auditGet(h, "sourceReference")
			line, _ := auditGet(src, "location")["line"].(float64)
			hooks[auditText(h, "id")] = hookRef{auditText(src, "uri"), int(line)}
		}
		if tc := auditGet(m, "testCase"); tc != nil {
			for _, s := range auditList(tc, "testSteps") {
				st := auditAs(s)
				if id := auditText(st, "hookId"); id != "" {
					stepHook[auditText(st, "id")] = id
				}
			}
		}
		if s := auditGet(m, "testRunHookStarted"); s != nil {
			runHook[auditText(s, "id")] = auditText(s, "hookId")
		}
		if s := auditGet(m, "testStepFinished"); s != nil {
			if id := stepHook[auditText(s, "testStepId")]; id != "" {
				failed = append(failed, auditObj{"hook": id, "result": auditGet(s, "testStepResult")})
			}
		}
		if s := auditGet(m, "testRunHookFinished"); s != nil {
			if id := runHook[auditText(s, "testRunHookStartedId")]; id != "" {
				failed = append(failed, auditObj{"hook": id, "result": auditGet(s, "result")})
			}
		}
	}
	e := &foreignHookError{}
	var seen []hookRef
	for _, r := range failed {
		res := auditGet(r, "result")
		if auditText(res, "status") != "FAILED" {
			continue
		}
		h := hooks[auditText(r, "hook")]
		if h.file == "" {
			continue
		}
		file := filepath.Clean(h.file)
		if filepath.IsAbs(file) {
			rel, err := filepath.Rel(root, file)
			if err != nil {
				continue
			}
			file = rel
		}
		file = filepath.ToSlash(file)
		if own[file] {
			continue
		}
		key := hookRef{file, h.line}
		if slices.Contains(seen, key) {
			continue
		}
		seen = append(seen, key)
		exc := auditGet(res, "exception")
		msg := auditText(exc, "message")
		if msg == "" {
			msg = auditText(res, "message")
		}
		if msg == "" {
			msg = auditText(exc, "type")
		}
		first, _, _ := strings.Cut(strings.TrimSpace(msg), "\n")
		loc := file
		if h.line > 0 {
			loc = fmt.Sprintf("%s:%d", file, h.line)
		}
		e.items = append(e.items, fmt.Sprintf("- %s: %s", loc, strings.TrimSpace(first)))
	}
	if len(e.items) == 0 {
		return nil
	}
	return e
}
