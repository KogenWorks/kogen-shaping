package shape

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-coordinator/silencing"
)

const silencingRefusal = "Only the request can permit a silenced check. Remove this line and plan the repair instead."

type parsedPermission struct {
	perm silencing.Permission
	line string
}

// parsePermissions extracts valid silencing permission lines with their trimmed source text
// alongside any lines that start like a permission but have a mistake.
func parsePermissions(text string) ([]parsedPermission, []silencing.Mistake) {
	perms, mistakes := silencing.Permissions(text)
	if len(perms) == 0 {
		return nil, mistakes
	}
	lines := strings.Split(text, "\n")
	out := make([]parsedPermission, 0, len(perms))
	for _, p := range perms {
		line := ""
		if p.Line >= 1 && p.Line <= len(lines) {
			line = strings.TrimSpace(lines[p.Line-1])
		}
		out = append(out, parsedPermission{perm: p, line: line})
	}
	return out, mistakes
}

// permissionMistakeReason explains why a line that starts like a silencing permission was rejected.
func permissionMistakeReason(text string) string {
	t := strings.TrimSpace(text)
	if !strings.HasSuffix(t, ".") {
		return "must end with a period"
	}
	colon := strings.Index(t, ":")
	if colon < 0 {
		return "must include ': REASON.'"
	}
	reason := strings.TrimSpace(strings.TrimSuffix(t[colon+1:], "."))
	if reason == "" {
		return "must state a non-empty reason after ':'"
	}
	head := t[:colon]
	if rest, ok := strings.CutPrefix(head, "This change silences "); ok {
		rule, _, hasIn := strings.Cut(rest, " in ")
		if !hasIn {
			return "must use 'This change silences RULE in PATH: REASON.'"
		}
		if strings.TrimSpace(rule) == "*" {
			return "wildcard rule '*' is not allowed; name the specific rule"
		}
		return "path must be an exact repository-relative file path"
	}
	if strings.HasPrefix(head, "This change edits the lint configuration ") {
		return "path must be an exact repository-relative file path"
	}
	return "must use 'This change silences RULE in PATH: REASON.' or 'This change edits the lint configuration PATH: REASON.'"
}

// requestPermissionMistakes returns refusal lines for malformed permission lines in a request
// or correction, naming each line number.
func requestPermissionMistakes(request string) []string {
	_, mistakes := silencing.Permissions(request)
	if len(mistakes) == 0 {
		return nil
	}
	lines := make([]string, 0, len(mistakes))
	for _, m := range mistakes {
		lines = append(lines, fmt.Sprintf("request line %d: malformed silencing permission %q (%s)", m.Line, strings.TrimSpace(m.Text), permissionMistakeReason(m.Text)))
	}
	return lines
}

// silencedCardLines returns the Intent's valid permission lines in order for the approval card.
func silencedCardLines(intentText string) []string {
	parsed, _ := parsePermissions(intentText)
	if len(parsed) == 0 {
		return nil
	}
	lines := make([]string, 0, len(parsed))
	for _, p := range parsed {
		lines = append(lines, p.line)
	}
	return lines
}

// checkPackageSilencing checks points 2 to 4 without calling any model:
//   - malformed permission lines in intent.md;
//   - when compareRequest is true, permission lines in intent.md that do not stand verbatim
//     (ignoring leading/trailing spaces) in allowedTexts, and permission lines in allowedTexts
//     missing from intent.md;
//   - package files (step files, drivers, and the new content of replaced protected files in
//     protected-changes.json) compared against head with silencing.Compare.
func checkPackageSilencing(repo *git.Repo, root, head, slug, intentText string, intent *project.Intent, merged map[string]string, compareRequest bool, allowedTexts []string) ([]string, error) {
	var problems []string
	intentPerms, intentMistakes := parsePermissions(intentText)
	for _, m := range intentMistakes {
		problems = append(problems, fmt.Sprintf("intent.md line %d: malformed silencing permission %q (%s)", m.Line, strings.TrimSpace(m.Text), permissionMistakeReason(m.Text)))
	}

	var authorized []silencing.Permission
	if compareRequest {
		allowedSet := map[string]bool{}
		var allowedOrder []string
		for _, src := range allowedTexts {
			ps, _ := parsePermissions(src)
			for _, p := range ps {
				if !allowedSet[p.line] {
					allowedSet[p.line] = true
					allowedOrder = append(allowedOrder, p.line)
				}
			}
		}
		intentSet := map[string]bool{}
		for _, p := range intentPerms {
			intentSet[p.line] = true
			if !allowedSet[p.line] {
				problems = append(problems, fmt.Sprintf("%s — %s", p.line, silencingRefusal))
			} else {
				authorized = append(authorized, p.perm)
			}
		}
		for _, line := range allowedOrder {
			if !intentSet[line] {
				problems = append(problems, fmt.Sprintf("Permission line from the request is missing from intent.md: %s", line))
			}
		}
	} else {
		for _, p := range intentPerms {
			authorized = append(authorized, p.perm)
		}
	}

	ov := overlayOf(merged)
	if intent == nil {
		if read, err := project.ReadIntent(root, slug, ov); err == nil {
			intent = read
		}
	}

	content := map[string]string{}
	if intent != nil {
		for _, p := range intent.StepFiles() {
			if body, ok := merged[p]; ok {
				content[p] = body
			} else if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p))); err == nil {
				content[p] = string(b)
			}
		}
	}
	skip := map[string]bool{
		project.IntentMDPath(slug):                 true,
		project.FeaturePath(slug):                  true,
		project.ModelPath(slug):                    true,
		project.IntentDir(slug) + "/controls.json": true,
		protectedChangesPath(slug):                 true,
	}
	for p, body := range merged {
		if skip[p] {
			continue
		}
		if _, exists := content[p]; !exists {
			content[p] = body
		}
	}
	if diff, err := protectedDiff(root, slug, ov); err == nil && diff != nil {
		if rows, err := replacementRows(diff); err == nil {
			for _, row := range rows {
				if after, err := base64.StdEncoding.DecodeString(row.After); err == nil {
					content[row.Path] = string(after)
				}
			}
		}
	}

	if len(content) > 0 && repo != nil && head != "" {
		res, err := silencing.Compare(repo, head, head, silencing.Options{
			Content:     content,
			Permissions: authorized,
		})
		if err != nil {
			return nil, err
		}
		for _, rise := range res.Rises {
			for _, fr := range rise.Files {
				if len(fr.Markers) == 0 {
					problems = append(problems, fmt.Sprintf("%s: added %s silence for rule %s. Remove the silence and repair the driver instead.", fr.Path, rise.Tool, rise.Rule))
					continue
				}
				for _, m := range fr.Markers {
					problems = append(problems, fmt.Sprintf("%s:%d: added %s silence for rule %s (%s). Remove the silence and repair the driver instead.", fr.Path, m.Line, m.Tool, m.Rule, m.Text))
				}
			}
		}
		for _, cc := range res.Configs {
			problems = append(problems, fmt.Sprintf("%s: lint configuration %s without permission. Remove this change and repair the driver instead.", cc.Path, cc.Change))
		}
	}
	return problems, nil
}

func requestHasPermission(reqPerms []parsedPermission, p silencing.Permission) bool {
	for _, rp := range reqPerms {
		if rp.perm.Path == p.Path && rp.perm.Rule == p.Rule {
			return true
		}
	}
	return false
}

// silencingBlockCovered reports whether reason holds a valid permission line for path that
// request lacks.
func silencingBlockCovered(path, reason, request string) bool {
	reasonPerms, _ := parsePermissions(reason)
	if len(reasonPerms) == 0 {
		return false
	}
	reqPerms, _ := parsePermissions(request)
	for _, rp := range reasonPerms {
		if rp.perm.Path == path && !requestHasPermission(reqPerms, rp.perm) {
			return true
		}
	}
	return false
}

// silencingBlockLines returns the valid permission lines in reason for paths that request lacks.
func silencingBlockLines(paths []string, reason, request string) []string {
	reasonPerms, _ := parsePermissions(reason)
	reqPerms, _ := parsePermissions(request)
	var lines []string
	seen := map[string]bool{}
	for _, rp := range reasonPerms {
		if slices.Contains(paths, rp.perm.Path) && !requestHasPermission(reqPerms, rp.perm) && !seen[rp.line] {
			seen[rp.line] = true
			lines = append(lines, rp.line)
		}
	}
	return lines
}

func correctControlOverlay(root, slug string, merged map[string]string) (controlsOverlay, bool) {
	rel := project.IntentDir(slug) + "/controls.json"
	raw, ok := merged[rel]
	if !ok {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return controlsOverlay{}, false
		}
		raw = string(b)
	}
	var top map[string]any
	if err := json.Unmarshal([]byte(raw), &top); err != nil {
		return controlsOverlay{}, false
	}
	correct, ok := top["correct"].(map[string]any)
	if !ok {
		return controlsOverlay{}, false
	}
	rawFiles, ok := correct["files"].(map[string]any)
	if !ok || len(rawFiles) == 0 {
		return controlsOverlay{}, false
	}
	files := map[string]string{}
	patches := map[string]string{}
	for p, v := range rawFiles {
		if !normalPath(p) {
			continue
		}
		switch val := v.(type) {
		case string:
			files[p] = val
		case map[string]any:
			if patch, ok := val["patch"].(string); ok && patch != "" {
				patches[p] = patch
			}
		}
	}
	if len(files)+len(patches) == 0 {
		return controlsOverlay{}, false
	}
	return controlsOverlay{files: files, patches: patches}, true
}

func materializeCorrectControl(repo *git.Repo, root, head string, ov controlsOverlay) map[string]string {
	content := map[string]string{}
	for p, body := range ov.files {
		content[p] = body
	}
	if len(ov.patches) == 0 {
		return content
	}
	tmp, err := os.MkdirTemp("", "kogen-control-silencing-")
	if err != nil {
		return content
	}
	defer os.RemoveAll(tmp)
	for p := range ov.patches {
		base, ok := repo.Show(head, p)
		if !ok {
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
			if err != nil {
				continue
			}
			base = string(b)
		}
		target := filepath.Join(tmp, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			continue
		}
		_ = os.WriteFile(target, []byte(base), 0o644)
	}
	for p, patch := range ov.patches {
		if err := writeOverlay(tmp, controlsOverlay{patches: map[string]string{p: patch}}); err != nil {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(tmp, filepath.FromSlash(p))); err == nil {
			content[p] = string(b)
		}
	}
	return content
}

func checkCorrectControlSilencing(repo *git.Repo, root, head, slug, intentText string, merged map[string]string, compareRequest bool, allowedTexts []string) ([]string, []string, error) {
	if repo == nil || head == "" {
		return nil, nil, nil
	}
	ov, ok := correctControlOverlay(root, slug, merged)
	if !ok {
		return nil, nil, nil
	}
	content := materializeCorrectControl(repo, root, head, ov)
	if len(content) == 0 {
		return nil, nil, nil
	}
	intentPerms, _ := parsePermissions(intentText)
	var authorized []silencing.Permission
	var allowedPerms []parsedPermission
	if compareRequest {
		allowedSet := map[string]bool{}
		for _, src := range allowedTexts {
			ps, _ := parsePermissions(src)
			for _, p := range ps {
				allowedSet[p.line] = true
				allowedPerms = append(allowedPerms, p)
			}
		}
		for _, p := range intentPerms {
			if allowedSet[p.line] {
				authorized = append(authorized, p.perm)
			}
		}
	} else {
		for _, p := range intentPerms {
			authorized = append(authorized, p.perm)
		}
	}
	res, err := silencing.Compare(repo, head, head, silencing.Options{
		Content:     content,
		Permissions: authorized,
	})
	if err != nil {
		return nil, nil, err
	}
	var riseProblems []string
	for _, rise := range res.Rises {
		for _, fr := range rise.Files {
			if len(fr.Markers) == 0 {
				riseProblems = append(riseProblems, fmt.Sprintf("controls.json correct implementation: %s: added %s silence for rule %s. Remove the silence from controls.json and repair the correct implementation instead.", fr.Path, rise.Tool, rise.Rule))
				continue
			}
			for _, m := range fr.Markers {
				riseProblems = append(riseProblems, fmt.Sprintf("controls.json correct implementation: %s:%d: added %s silence for rule %s (%s). Remove the silence from controls.json and repair the correct implementation instead.", fr.Path, m.Line, m.Tool, m.Rule, m.Text))
			}
		}
	}
	var configPaths []string
	for _, cc := range res.Configs {
		if compareRequest && requestHasPermission(allowedPerms, silencing.Permission{Path: cc.Path}) {
			continue
		}
		if !slices.Contains(configPaths, cc.Path) {
			configPaths = append(configPaths, cc.Path)
		}
	}
	sort.Strings(configPaths)
	return riseProblems, configPaths, nil
}
