package shape

import (
	"path/filepath"
	"strings"
)

// scopedStepPath is the namespace for newly proposed step files: a step module directly under
// the steps folder, or a helper file inside the slug-owned directory <slug>__<suffix>/ there.
func scopedStepPath(stepsDir, slug, path string) bool {
	if filepath.Dir(path) == stepsDir {
		if filepath.Ext(path) != ".js" {
			return false
		}
		suffix, ok := strings.CutPrefix(strings.TrimSuffix(filepath.Base(path), ".js"), slug+"__")
		return ok && suffix != ""
	}
	if stepsDir == "" {
		return false
	}
	below, ok := strings.CutPrefix(path, stepsDir+"/")
	if !ok {
		return false
	}
	owned, rest, ok := strings.Cut(below, "/")
	suffix, owns := strings.CutPrefix(owned, slug+"__")
	return ok && owns && suffix != "" && rest != "" && normalPath(rest)
}
