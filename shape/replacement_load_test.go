package shape

import "testing"

// A replaced step file that does not load goes back to the shaper; a loadable resubmission ends ready.
func TestShapeRefusesUnloadableReplacementAndAcceptsLoadableOne(t *testing.T) {
	parallel(t)
	broken := "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', function () {\n  await Promise.resolve();\n});\n"
	fixed := "const { Then } = require('@cucumber/cucumber');\nThen('old-calc: add', async function () {\n  await Promise.resolve();\n});\n"
	f := newShpFx(t,
		shpSubmit("c1", isEvenWith("Update "+oldCalcSteps+".")),
		shpSubmit("c2", replacementOf(oldCalcSteps, broken)),
		shpSubmit("c3", replacementOf(oldCalcSteps, fixed)),
		shpAck("c4"))
	f.withOldCalc()
	exit, err := f.shape("Remove merge from the calculator.")
	if err != nil || exit != 0 {
		t.Fatalf("exit %d, err %v\n%s", exit, err, f.Stderr)
	}
	if !anyContains(f.allToolOutputs(), "replacement does not load: nothing was published.") ||
		!anyContains(f.allToolOutputs(), "- "+oldCalcSteps+":3: SyntaxError: await is only valid in async functions") {
		t.Fatalf("the unloadable replacement was not refused: %q", f.allToolOutputs())
	}
}
