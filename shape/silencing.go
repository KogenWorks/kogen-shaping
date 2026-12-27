package shape

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-coordinator/silencing"
)

const (
	silencingRefusal = "Only the request can permit a silenced check. Remove this line and plan the repair instead."
	commentsRule     = "added comments"
)

func permissionMistakeLines(source string, mistakes []silencing.Mistake) []string {
	var lines []string
	for _, m := range mistakes {
		text := strings.TrimSpace(m.Text)
		kind := "silencing"
		if strings.HasPrefix(text, "This change adds comments") {
			kind = "comment"
		}
		lines = append(lines, fmt.Sprintf("%s line %d: malformed %s permission %q (%s)", source, m.Line, kind, text, permissionMistakeReason(m.Text)))
	}
	return lines
}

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
	if strings.HasPrefix(head, "This change adds comments") {
		if !strings.HasPrefix(head, "This change adds comments in ") {
			return "must use 'This change adds comments in PATH: REASON.'"
		}
		return "path must be an exact repository-relative file path"
	}
	return "must use 'This change silences RULE in PATH: REASON.', 'This change edits the lint configuration PATH: REASON.' or 'This change adds comments in PATH: REASON.'"
}

// requestPermissionMistakes returns refusal lines for malformed permission lines in a request
// or correction, naming each line number.
func requestPermissionMistakes(request string) []string {
	_, mistakes := silencing.Permissions(request)
	return permissionMistakeLines("request", mistakes)
}

// silencedCardLines returns the Intent's valid silencing and lint-configuration permission
// lines in order for the approval card.
func silencedCardLines(intentText string) []string {
	return cardLines(intentText, false)
}

func cardLines(intentText string, comments bool) []string {
	parsed, _ := parsePermissions(intentText)
	var lines []string
	for _, p := range parsed {
		if (p.perm.Rule == commentsRule) == comments {
			lines = append(lines, p.line)
		}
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
	problems = append(problems, permissionMistakeLines("intent.md", intentMistakes)...)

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
			if allowedSet[p.line] || p.perm.Rule == commentsRule {
				authorized = append(authorized, p.perm)
			} else {
				problems = append(problems, fmt.Sprintf("%s — %s", p.line, silencingRefusal))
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
		if rp.perm.Rule != commentsRule && rp.perm.Path == path && !requestHasPermission(reqPerms, rp.perm) {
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
		if rp.perm.Rule != commentsRule && slices.Contains(paths, rp.perm.Path) && !requestHasPermission(reqPerms, rp.perm) && !seen[rp.line] {
			seen[rp.line] = true
			lines = append(lines, rp.line)
		}
	}
	return lines
}

// correctControlOverlay reads controls.json from merged or the checkout and extracts only the
// correct implementation's files (whole contents and unified patches), ignoring wrong
// implementations.
func correctControlOverlay(root, slug string, merged map[string]string) (controlsOverlay, bool) {
	rel := project.IntentDir(slug) + "/controls.json"
	var raw []byte
	if body, ok := merged[rel]; ok {
		raw = []byte(body)
	} else {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return controlsOverlay{}, false
		}
		raw = b
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return controlsOverlay{}, false
	}
	correct, ok := doc["correct"].(map[string]any)
	if !ok {
		return controlsOverlay{}, false
	}
	filesMap, ok := correct["files"].(map[string]any)
	if !ok || len(filesMap) == 0 {
		return controlsOverlay{}, false
	}
	files := map[string]string{}
	patches := map[string]string{}
	for p, v := range filesMap {
		if !normalPath(p) {
			continue
		}
		if s, ok := v.(string); ok {
			files[p] = s
		} else if obj, ok := v.(map[string]any); ok {
			if patch, ok := obj["patch"].(string); ok && patch != "" {
				patches[p] = patch
			}
		}
	}
	if len(files) == 0 && len(patches) == 0 {
		return controlsOverlay{}, false
	}
	return controlsOverlay{files: files, patches: patches}, true
}

// materializeCorrectControl materializes the files of ov against head via writeOverlay and
// returns their resulting contents.
func materializeCorrectControl(repo *git.Repo, head string, ov controlsOverlay) (map[string]string, error) {
	if len(ov.files) == 0 && len(ov.patches) == 0 {
		return nil, nil
	}
	if len(ov.patches) == 0 {
		return maps.Clone(ov.files), nil
	}
	tmp, err := os.MkdirTemp("", "kogen-correct-control-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	for p := range ov.patches {
		if !normalPath(p) {
			continue
		}
		if blob, ok := repo.Show(head, p); ok {
			target := filepath.Join(tmp, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(target, []byte(blob), 0o644); err != nil {
				return nil, err
			}
		}
	}
	if err := writeOverlay(tmp, ov); err != nil {
		return nil, err
	}
	content := make(map[string]string, len(ov.files)+len(ov.patches))
	for _, group := range []map[string]string{ov.files, ov.patches} {
		for p := range group {
			b, err := os.ReadFile(filepath.Join(tmp, filepath.FromSlash(p)))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			content[p] = string(b)
		}
	}
	return content, nil
}

// checkCorrectControlSilencing compares the materialized controls.json correct overlay against
// head using silencing.Compare with the authorized permissions. It splits the result into:
//   - rises: added silencing comment refusal lines prefixed with "controls.json correct implementation:"
//   - configLines: unpermitted lint-configuration edit lines for check_package
//   - configPaths: unpermitted lint-configuration paths not already permitted by allowedTexts
func checkCorrectControlSilencing(repo *git.Repo, root, head, slug, intentText string, merged map[string]string, compareRequest bool, allowedTexts []string) (rises, configLines, configPaths []string, err error) {
	if repo == nil || head == "" {
		return nil, nil, nil, nil
	}
	ov, ok := correctControlOverlay(root, slug, merged)
	if !ok {
		return nil, nil, nil, nil
	}
	intentPerms, _ := parsePermissions(intentText)
	var authorized []silencing.Permission
	var requestPerms []parsedPermission
	if compareRequest {
		allowedSet := map[string]bool{}
		for _, src := range allowedTexts {
			ps, _ := parsePermissions(src)
			for _, p := range ps {
				requestPerms = append(requestPerms, p)
				allowedSet[p.line] = true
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

	content, err := materializeCorrectControl(repo, head, ov)
	if err != nil {
		var pe *controlsPatchError
		if errors.As(err, &pe) {
			if len(ov.files) == 0 {
				return nil, nil, nil, nil
			}
			content = maps.Clone(ov.files)
		} else {
			return nil, nil, nil, err
		}
	}
	if len(content) == 0 {
		return nil, nil, nil, nil
	}
	res, err := silencing.Compare(repo, head, head, silencing.Options{
		Content:     content,
		Permissions: authorized,
	})
	if err != nil {
		return nil, nil, nil, err
	}
	const prefix = "controls.json correct implementation: "
	for _, rise := range res.Rises {
		for _, fr := range rise.Files {
			if len(fr.Markers) == 0 {
				rises = append(rises, fmt.Sprintf("%s%s: added %s silence for rule %s. Remove the silence and repair the code instead.", prefix, fr.Path, rise.Tool, rise.Rule))
				continue
			}
			for _, m := range fr.Markers {
				rises = append(rises, fmt.Sprintf("%s%s:%d: added %s silence for rule %s (%s). Remove the silence and repair the code instead.", prefix, fr.Path, m.Line, m.Tool, m.Rule, m.Text))
			}
		}
	}
	seenCfg := map[string]bool{}
	for _, cc := range res.Configs {
		if compareRequest && requestHasPermission(requestPerms, silencing.Permission{Path: cc.Path}) {
			continue
		}
		configLines = append(configLines, fmt.Sprintf("%s%s: lint configuration %s without permission. Remove this change or request a silencing permission line.", prefix, cc.Path, cc.Change))
		if !seenCfg[cc.Path] {
			seenCfg[cc.Path] = true
			configPaths = append(configPaths, cc.Path)
		}
	}
	sort.Strings(configPaths)
	return rises, configLines, configPaths, nil
}
