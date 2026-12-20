package shape

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

// The replaced step file load check: a package that replaces step files of an earlier Intent is
// checked as Build will see it. Every replacement is applied to a scratch copy of the candidate
// tree and each replaced step file is required with Node and the step library, running no scenario.

const replacementLoadHeadline = "replacement does not load: nothing was published. Submit the complete new content of each failing file again so that it loads."

const replacementLoadScript = `
const path = require('path');
const cc = require('@cucumber/cucumber');
let input = '';
process.stdin.setEncoding('utf8');
process.stdin.on('data', chunk => { input += chunk; });
process.stdin.on('end', () => {
  const inp = JSON.parse(input);
  let n = 0;
  cc.supportCodeLibraryBuilder.reset(process.cwd(), () => String(n++));
  const failures = [];
  for (const f of inp.files) {
    const abs = path.resolve(f);
    try { require(abs); } catch (e) {
      const stack = String((e && e.stack) || '');
      const m = stack.split(abs + ':').slice(1).map(s => /^(\d+)/.exec(s)).find(Boolean);
      const message = String((e && e.message) || e).split('\n')[0];
      const name = (e && e.name) || 'Error';
      failures.push({file: f, line: m ? Number(m[1]) : 0, message: message.startsWith(name) ? message : name + ': ' + message});
    }
  }
  process.stdout.write('\nKOGEN_REPLACEMENT_LOAD:' + JSON.stringify(failures) + '\n');
});
`

// replacedStepFiles are the JavaScript files directly under the steps directory that the
// package replaces, and every replacement row.
func (sh *shaping) replacedStepFiles() (steps []string, rows []replacementRow) {
	diff, err := (&project.Intent{Root: sh.root, Slug: sh.slug}).ProtectedDiff()
	if err != nil || diff == nil {
		return nil, nil
	}
	rows, err = replacementRows(diff)
	if err != nil {
		return nil, nil
	}
	dir := sh.stepsDir()
	for _, r := range rows {
		if path.Dir(r.Path) == dir && path.Ext(r.Path) == ".js" && !slices.Contains(steps, r.Path) {
			steps = append(steps, r.Path)
		}
	}
	return steps, rows
}

// replacementLoadCheck returns the refusal text of replaced step files that fail to load, empty
// when all load, none is replaced, or Node or the step library is unavailable.
func (sh *shaping) replacementLoadCheck(ctx context.Context) (string, error) {
	steps, rows := sh.replacedStepFiles()
	if len(steps) == 0 {
		return "", nil
	}
	node, cucumber := sh.stepTool(sh.rd.Tools.Node, "KOGEN_NODE"), sh.stepTool(sh.rd.Tools.Cucumber, "KOGEN_CUCUMBER")
	if node == "" || cucumber == "" {
		return "", nil
	}
	if _, err := os.Stat(filepath.Join(cucumber, "@cucumber/cucumber")); err != nil {
		return "", nil
	}
	scratch := sys.TmpPath("kogen-replacement-load")
	defer os.RemoveAll(scratch)
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		return "", err
	}
	if err := verify.CopyTree(sh.root, scratch); err != nil {
		return "", err
	}
	for _, r := range rows {
		after, err := base64.StdEncoding.DecodeString(r.After)
		if err != nil {
			return "", nil // the replacement proposal is reported by its own checks
		}
		target := filepath.Join(scratch, filepath.FromSlash(r.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(target, after, 0o644); err != nil {
			return "", err
		}
	}
	in, _ := json.Marshal(map[string]any{"files": steps})
	cmd := exec.CommandContext(ctx, node, "-e", replacementLoadScript)
	cmd.Dir = scratch
	cmd.Env = append(slices.Clone(sh.s.Env), "NODE_PATH="+cucumber)
	cmd.Stdin = bytes.NewReader(in)
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var failures []struct {
		File    string `json:"file"`
		Line    int    `json:"line"`
		Message string `json:"message"`
	}
	judged := false
	for _, line := range strings.Split(out.String(), "\n") {
		if rest, ok := strings.CutPrefix(line, "KOGEN_REPLACEMENT_LOAD:"); ok {
			judged = json.Unmarshal([]byte(rest), &failures) == nil
		}
	}
	if !judged || len(failures) == 0 {
		return "", nil
	}
	lines := []string{replacementLoadHeadline}
	for _, f := range failures {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		msg := strings.ReplaceAll(f.Message, scratch+string(filepath.Separator), "")
		lines = append(lines, fmt.Sprintf("- %s: %s", loc, strings.TrimSpace(msg)))
	}
	return strings.Join(lines, "\n"), nil
}
