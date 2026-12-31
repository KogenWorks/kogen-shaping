package shape

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-verification/verify"
)

const (
	specModelDir    = "spec/quint"
	specFeatureDir  = "spec/features"
	specModelExt    = ".qnt"
	specFeatureExt  = ".feature"
	specModelGlob   = specModelDir + "/*" + specModelExt
	specFeatureGlob = specFeatureDir + "/*" + specFeatureExt
)

func isSpecFile(p string) bool {
	if !normalPath(p) {
		return false
	}
	switch filepath.Dir(p) {
	case specModelDir:
		return filepath.Ext(p) == specModelExt
	case specFeatureDir:
		return filepath.Ext(p) == specFeatureExt
	}
	return false
}

func existingSpecFiles(root string) ([]string, error) {
	var files []string
	for _, pattern := range []string{specFeatureGlob, specModelGlob} {
		matches, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			rel, err := filepath.Rel(root, match)
			if err != nil {
				return nil, err
			}
			if p := filepath.ToSlash(rel); refineRegularPath(root, p) {
				files = append(files, p)
			}
		}
	}
	return files, nil
}

func specFileProblems(ctx context.Context, env []string, root string, tools verify.Tools, paths []string) ([]string, error) {
	var problems []string
	for _, p := range paths {
		if !isSpecFile(p) {
			continue
		}
		if filepath.Ext(p) == specFeatureExt {
			text, err := os.ReadFile(filepath.Join(root, p))
			if err != nil {
				return nil, err
			}
			if _, err := project.ParseGherkin(string(text)); err != nil {
				problems = append(problems, p+": "+err.Error())
			}
			continue
		}
		if err := tools.RequireInstall(true); err != nil {
			return nil, err
		}
		cmd := exec.CommandContext(ctx, tools.Node, tools.Quint, "typecheck", p)
		cmd.Dir, cmd.Env = root, env
		output, err := cmd.CombinedOutput()
		var failed *exec.ExitError
		switch {
		case errors.As(err, &failed) && ctx.Err() == nil:
			problems = append(problems, p+": quint typecheck failed\n"+verify.Diagnostic(string(output)))
		case err != nil:
			return nil, err
		}
	}
	return problems, nil
}
