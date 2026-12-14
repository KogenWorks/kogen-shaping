package shape

import (
	"strings"
	"testing"
)

func TestPrivateSnapshotPath(t *testing.T) {
	const job = "knowledge-666918e089924d95b5c1eec3977a561a"
	for _, path := range []string{
		".kogen/local/knowledge-snapshots/" + job + "/assets",
		"path.join(\n '.kogen',\n 'local', 'knowledge-snapshots',\n '" + job + "', 'assets')",
	} {
		if !privateSnapshotPath.MatchString(path) {
			t.Errorf("missed %q", path)
		}
	}
	for _, path := range []string{"assets/logo.svg", ".kogen/local/knowledge-snapshots", job} {
		if privateSnapshotPath.MatchString(path) {
			t.Errorf("false match %q", path)
		}
	}
}

func TestShapeRejectsJobBoundSteps(t *testing.T) {
	candidate := shpFiles()
	files := candidate["files"].([]any)
	files[2].(map[string]any)["content"] = shpSteps + "const local = require('path').join('.kogen', 'local', 'knowledge-snapshots', 'knowledge-666918e089924d95b5c1eec3977a561a', 'assets');\n"
	f := newShpFx(t, shpSubmit("c1", candidate), shpSubmit("c2", candidate), shpSubmit("c3", candidate))
	f.write(".kogen/local/knowledge/shape.md", "Use the approved asset.")
	exit, err := f.shape("Add calc.is_even(n).")
	shpEq(t, "exit", exit, 1)
	problem := shpWantError(t, err, "intent", "no_progress", "", 1)
	shpContains(t, "repair guidance", problem.Error()+strings.Join(problem.Lines, "\n"), "approved SHA-256")
	if len(f.Prov.decisionRequests())+len(f.Prov.literalRequests()) != 0 {
		t.Fatal("job-bound steps reached review")
	}
}
