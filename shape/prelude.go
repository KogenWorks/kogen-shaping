package shape

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
)

const preludeDirectoryDepth = 2

func repositoryPrelude(repo *git.Repo) (string, int, error) {
	tracked, err := repo.Tracked()
	if err != nil {
		return "", 0, err
	}
	return preludeText(tracked), len(tracked), nil
}

func preludeText(tracked []string) string {
	var rootFiles []string
	filesBelow := map[string]int{}
	for _, path := range tracked {
		parts := strings.Split(path, "/")
		if len(parts) == 1 {
			rootFiles = append(rootFiles, path)
		}
		for depth := 1; depth < len(parts) && depth <= preludeDirectoryDepth; depth++ {
			filesBelow[strings.Join(parts[:depth], "/")+"/"]++
		}
	}
	slices.Sort(rootFiles)
	var b strings.Builder
	b.WriteString("# Repository prelude\n\nTracked files, already listed for you: root files by name, then directories to depth 2 with their file counts.\n")
	for _, path := range rootFiles {
		b.WriteString(path + "\n")
	}
	for _, dir := range sortedKeys(filesBelow) {
		fmt.Fprintf(&b, "%s %d\n", dir, filesBelow[dir])
	}
	return b.String()
}
