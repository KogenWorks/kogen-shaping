package shape

import (
	"fmt"
	"slices"

	"github.com/KogenAI/kogen-coordinator/git"
)

type staticPassKey struct{ name, command, tree string }
type staticPass struct {
	check staticCheck
	round int
}

func (g *staticGateRunner) reusePasses(run *staticRun) []staticPassKey {
	keys := make([]staticPassKey, len(run.Checks))
	if g.passes == nil || run.Tree == "" {
		return keys
	}
	for i := range run.Checks {
		c := &run.Checks[i]
		if c.Status == staticNotRun {
			continue
		}
		keys[i] = staticPassKey{c.Name, c.Run, run.Tree}
		if pass, ok := g.passes[keys[i]]; ok && pass.round < g.round {
			*c = pass.check
			c.Reused, c.WallMS, c.BaseWallMS = true, 0, 0
			g.progress(fmt.Sprintf("kogen: static check %s reused from round %d", c.Name, pass.round))
		}
	}
	return keys
}

func (g *staticGateRunner) staticTreeFiles(tree string, paths []string) ([]staticFile, error) {
	entries, err := g.repo.TreeEntries(tree)
	if err != nil {
		return nil, err
	}
	files := []staticFile{}
	for _, p := range paths {
		i := slices.IndexFunc(entries, func(e git.TreeEntry) bool { return e.Path == p })
		if i < 0 || (entries[i].Mode != "100644" && entries[i].Mode != "100755") {
			continue
		}
		content, err := g.repo.OK("cat-file", "blob", entries[i].Object)
		if err != nil {
			return nil, err
		}
		files = append(files, staticFile{p, ContentHash([]byte(content))})
	}
	return files, nil
}
