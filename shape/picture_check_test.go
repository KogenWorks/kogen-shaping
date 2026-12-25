package shape

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestPicturePackageSingleTurnPictureCheck(t *testing.T) {
	picturePath := ".kogen/local/knowledge/cited/tasks.png"
	readEvent := []map[string]any{{"event": "executor_tool", "name": "Read", "arguments": map[string]any{"file_path": picturePath}, "denied": false, "result_error": false}}
	omission := result(map[string]any{"picture_conflicts": []any{
		map[string]any{"file": "tasks.png", "picture": "Blue Add button at bottom", "path": "", "quote": "", "why": "not covered by shows"},
	}})
	contradiction := result(map[string]any{"picture_conflicts": []any{
		map[string]any{"file": "tasks.png", "picture": "Heading says Tasks", "path": pictureIntentPath, "quote": "The task screen shows the title of each task.", "why": "heading text differs"},
	}})
	clean := result(map[string]any{"picture_conflicts": []any{}})

	t.Run("clean picture package passes in one picture check turn", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
		x.pictureCheck = []func(int, string) (executor.RoundResult, error){clean}
		x.pictureCheckEvents = map[int][]map[string]any{1: readEvent}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0\n%s", exit, err, f.Stderr)
		}
		f.wantNothingRan(x)
		shpEq(t, "picture check sessions", len(x.pictureCheckStarts), 1)
		shpEq(t, "picture check calls", x.pictureCheckCalls, 1)
	})

	t.Run("planted omission is refused on opened picture", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		files := pictureFiles(pictureFeature, "- none")
		fixed := pictureProposal(pictureIntentPath, strings.Replace(pictureIntentText("- "+pictureFeaturePath+"\n", "- none"), "Title", "Title and Add button", 1), pictureFeaturePath, pictureFeature)
		x := &shapeExec{
			t: t, images: true,
			rounds:             []func(int, string) (executor.RoundResult, error){result(files), result(fixed)},
			pictureCheck:       []func(int, string) (executor.RoundResult, error){omission, clean},
			pictureCheckEvents: map[int][]map[string]any{1: readEvent, 2: readEvent},
		}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0 after fix\n%s", exit, err, f.Stderr)
		}
		f.wantNothingRan(x)
		shpEq(t, "picture check sessions", len(x.pictureCheckStarts), 2)
		shpContains(t, "refusal feedback", x.inputs[1].Feedback, "Blue Add button at bottom")
		shpContains(t, "refusal headline", x.inputs[1].Feedback, pictureHeadline(1))
	})

	t.Run("planted contradiction is refused with quoted line", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		files := pictureFiles(pictureFeature, "- none")
		fixed := pictureProposal(pictureIntentPath, strings.Replace(pictureIntentText("- "+pictureFeaturePath+"\n", "- none"), "Title", "Tasks heading", 1), pictureFeaturePath, pictureFeature)
		x := &shapeExec{
			t: t, images: true,
			rounds:             []func(int, string) (executor.RoundResult, error){result(files), result(fixed)},
			pictureCheck:       []func(int, string) (executor.RoundResult, error){contradiction, clean},
			pictureCheckEvents: map[int][]map[string]any{1: readEvent, 2: readEvent},
		}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0 after fix\n%s", exit, err, f.Stderr)
		}
		shpContains(t, "refusal feedback", x.inputs[1].Feedback, "Heading says Tasks")
		shpContains(t, "quoted line", x.inputs[1].Feedback, "The task screen shows the title of each task.")
	})

	t.Run("unopened picture asks once more and drops conflict if still unopened", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
		x.pictureCheck = []func(int, string) (executor.RoundResult, error){omission, omission}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0 when picture stays unopened\n%s", exit, err, f.Stderr)
		}
		shpEq(t, "picture check calls", x.pictureCheckCalls, 2)
		shpContains(t, "follow-up asks to open", x.pictureCheckInputs[1].Feedback, picturePath)
		shpContains(t, "follow-up names tool", x.pictureCheckInputs[1].Feedback, SubmitPictureCheckTool)
		shpContains(t, "unopened stderr", f.Stderr.String(), "kogen: picture check: picture not opened: "+picturePath)
	})

	t.Run("executor without images skips picture check", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
		x.images = false
		x.pictureCheck = []func(int, string) (executor.RoundResult, error){omission}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0\n%s", exit, err, f.Stderr)
		}
		shpEq(t, "picture check sessions", len(x.pictureCheckStarts), 0)
	})

	for _, tc := range []struct {
		name    string
		payload func(n int) any
	}{
		{"same problem", func(n int) any { return strings.Repeat("x", n) }},
		{"alternating problems", func(n int) any {
			if n%2 == 0 {
				return []any{"x"}
			}
			return "x"
		}},
	} {
		t.Run("invalid answers that differ are incomplete: "+tc.name, func(t *testing.T) {
			f := newPictureFx(t, 0o755, true)
			x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
			n := 0
			x.pictureCheck = []func(int, string) (executor.RoundResult, error){func(round int, root string) (executor.RoundResult, error) {
				n++
				return result(map[string]any{"picture_conflicts": tc.payload(n)})(round, root)
			}}
			x.pictureCheckEvents = map[int][]map[string]any{1: readEvent}
			if exit, err := f.shapeWith(x, "The task screen shows the title of each task."); exit != 0 || err != nil {
				t.Fatalf("got exit %d %v, want 0\n%s", exit, err, f.Stderr)
			}
			shpContains(t, "incomplete stderr", f.Stderr.String(), "kogen: picture check incomplete")
		})
	}

	t.Run("revision also runs single-turn picture check", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
		x.pictureCheckEvents = map[int][]map[string]any{1: readEvent}
		if exit, err := f.shapeWith(x, "The task screen shows the title of each task."); exit != 0 || err != nil {
			t.Fatalf("initial shape: exit %d %v\n%s", exit, err, f.Stderr)
		}
		revised1 := strings.Replace(pictureFeature, "Buy milk", "Buy bread", 1)
		revised2 := strings.Replace(pictureFeature, "Buy milk", "Buy tea", 1)
		rx := &shapeExec{
			t: t, images: true,
			rounds:             []func(int, string) (executor.RoundResult, error){result(pictureProposal(pictureFeaturePath, revised1)), result(pictureProposal(pictureFeaturePath, revised2))},
			pictureCheck:       []func(int, string) (executor.RoundResult, error){omission, clean},
			pictureCheckEvents: map[int][]map[string]any{1: readEvent, 2: readEvent},
		}
		if exit, err := f.refine(rx, f.packageHash()); exit != 0 || err != nil {
			t.Fatalf("revision: exit %d %v\n%s", exit, err, f.Stderr)
		}
		f.wantNothingRan(rx)
		shpEq(t, "revision picture check sessions", len(rx.pictureCheckStarts), 2)
		shpContains(t, "revision refusal", rx.inputs[1].Feedback, "Blue Add button at bottom")
	})

	t.Run("unchanged resubmit reuses refusal and writes contract contradictions", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		files := pictureFiles(pictureFeature, "- none")
		x := &shapeExec{
			t: t, images: true,
			rounds:             []func(int, string) (executor.RoundResult, error){result(files)},
			pictureCheck:       []func(int, string) (executor.RoundResult, error){omission},
			pictureCheckEvents: map[int][]map[string]any{1: readEvent, 2: readEvent, 3: readEvent},
		}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 1 || err == nil {
			t.Fatalf("got exit %d %v, want refused exit 1", exit, err)
		}
		shpEq(t, "picture check sessions", len(x.pictureCheckStarts), 1)
		shpEq(t, "picture check calls", x.pictureCheckCalls, 1)
		recordPath := filepath.Join(f.Root, ".kogen/local/shaping/is-even", contractContradictionsFile)
		info, statErr := os.Stat(recordPath)
		if statErr != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("record %v %v", info, statErr)
		}
		var rec contractContradictions
		b, readErr := os.ReadFile(recordPath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if err := json.Unmarshal(b, &rec); err != nil || rec.SHA256 != f.packageHash() || len(rec.Lines) != 1 || !strings.Contains(rec.Lines[0], "Blue Add button at bottom") {
			t.Fatalf("record %q (%v)", b, err)
		}
		shpWantError(t, approveContractContradictions(f.Root, shpSlug, rec.SHA256), "intent", "contract_contradicts", "", 1)
		s := sys.NewWith(f.Env, f.Root)
		var out strings.Builder
		s.Stdout, s.Stderr = &out, &out
		aExit, aErr := Approve(context.Background(), s, ApproveInput{Project: f.Root, Tools: fixtureTools(s), Slug: shpSlug, Hash: rec.SHA256})
		if aExit != 1 || aErr == nil {
			t.Fatalf("approve: exit %d err %v, want refused exit 1", aExit, aErr)
		}
		if f.exists(".kogen/local/approvals/is-even.json") {
			t.Fatal("an approval marker was written")
		}
	})

	t.Run("co-refusal trailing decision check writes contract contradictions", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		makeFiles := func(tag string) map[string]any {
			intent := strings.Replace(pictureIntentText("- "+pictureFeaturePath+"\n", "- none"), "Addressed: the title of each task.", "Addressed: the title of each task ("+tag+").", 1)
			return pictureProposal(pictureIntentPath, intent, pictureFeaturePath, pictureFeature)
		}
		decisionRefusal := result(map[string]any{
			"items": []any{map[string]any{
				"statement":      "- The task screen shows the title of each task. (source: request)",
				"request_quotes": []any{"The task screen shows the title of each task."},
				"verdict":        "contradicts",
				"intent_value":   "title only",
				"request_value":  "The task screen shows the title of each task.",
				"difference":     "mismatch",
				"alternatives":   []any{},
				"why":            "contradicts request",
			}},
			"request_contradictions": []any{},
		})
		x := &shapeExec{
			t: t, images: true,
			rounds: []func(int, string) (executor.RoundResult, error){
				result(makeFiles("v1")),
				result(makeFiles("v2")),
				result(makeFiles("v3")),
			},
			decision:     []func(int, string) (executor.RoundResult, error){decisionRefusal},
			pictureCheck: []func(int, string) (executor.RoundResult, error){omission},
			pictureCheckEvents: map[int][]map[string]any{
				1: readEvent, 2: readEvent, 3: readEvent,
			},
		}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 1 || err == nil {
			t.Fatalf("got exit %d %v, want refused exit 1", exit, err)
		}
		recordPath := filepath.Join(f.Root, ".kogen/local/shaping/is-even", contractContradictionsFile)
		b, readErr := os.ReadFile(recordPath)
		if readErr != nil {
			t.Fatalf("missing contract-contradictions record: %v", readErr)
		}
		var rec contractContradictions
		if err := json.Unmarshal(b, &rec); err != nil || rec.SHA256 != f.packageHash() || len(rec.Lines) != 1 || !strings.Contains(rec.Lines[0], "Blue Add button at bottom") {
			t.Fatalf("record %q (%v)", b, err)
		}
		shpWantError(t, approveContractContradictions(f.Root, shpSlug, rec.SHA256), "intent", "contract_contradicts", "", 1)
	})

	t.Run("round gate tracker records picture check and prior passed gates", func(t *testing.T) {
		tr := newRoundGateTracker()
		tr.setTime(pictureCheckGate, 42)
		gates := tr.build(outcome{kind: outReady})
		picIdx := -1
		for i, g := range gates {
			if g["name"] == pictureCheckGate {
				picIdx = i
				if g["result"] != "passed" || g["wall_ms"] != int64(42) {
					t.Fatalf("passed picture_check gate: got %v", g)
				}
			}
		}
		if picIdx <= 0 || gates[picIdx-1]["name"] != "example_check" {
			t.Fatalf("picture_check position: idx=%d gates=%v", picIdx, gates)
		}

		tr2 := newRoundGateTracker()
		tr2.set(pictureCheckGate, "refused", 0)
		gates2 := tr2.build(outcome{kind: outInvalid})
		refIdx := -1
		for i, g := range gates2 {
			if g["name"] == pictureCheckGate {
				refIdx = i
				if g["result"] != "refused" {
					t.Fatalf("refused picture_check gate: got %v", g)
				}
			}
		}
		if refIdx <= 0 || refIdx >= len(gates2)-1 {
			t.Fatalf("refused picture_check missing: idx=%d gates=%v", refIdx, gates2)
		}
		if gates2[refIdx-1]["name"] != "example_check" || gates2[refIdx-1]["result"] != "passed" {
			t.Fatalf("gate before picture_check: got %v, want example_check passed", gates2[refIdx-1])
		}
		if gates2[refIdx+1]["name"] != "readiness" || gates2[refIdx+1]["result"] != "skipped" {
			t.Fatalf("gate after picture_check: got %v, want readiness skipped", gates2[refIdx+1])
		}

		tr3 := newRoundGateTracker()
		for _, g := range tr3.build(outcome{kind: outReady}) {
			if g["name"] == pictureCheckGate {
				t.Fatalf("non-picture round included picture_check: %v", g)
			}
		}

		f := newPictureFx(t, 0o755, true)
		files := pictureFiles(pictureFeature, "- none")
		fixed := pictureProposal(pictureIntentPath, strings.Replace(pictureIntentText("- "+pictureFeaturePath+"\n", "- none"), "Title", "Title and Add button", 1), pictureFeaturePath, pictureFeature)
		x := &shapeExec{
			t: t, images: true,
			rounds:             []func(int, string) (executor.RoundResult, error){result(files), result(fixed)},
			pictureCheck:       []func(int, string) (executor.RoundResult, error){omission, clean},
			pictureCheckEvents: map[int][]map[string]any{1: readEvent, 2: readEvent},
		}
		if exit, err := f.shapeWith(x, "The task screen shows the title of each task."); exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0\n%s", exit, err, f.Stderr)
		}
		recs := readAllRunRecords(t, f.Root)
		rounds := recordEventsOf(recs[0], "round")
		if len(rounds) < 1 {
			t.Fatalf("expected round events, got %v", rounds)
		}
		rawGates, _ := rounds[0]["gates"].([]any)
		byName := map[string]string{}
		for _, raw := range rawGates {
			m, _ := raw.(map[string]any)
			name, _ := m["name"].(string)
			res, _ := m["result"].(string)
			byName[name] = res
		}
		shpEq(t, "round 1 picture_check", byName[pictureCheckGate], "refused")
		shpEq(t, "round 1 example_check", byName["example_check"], "passed")
		shpEq(t, "round 1 readiness", byName["readiness"], "skipped")
	})

	t.Run("external usage line includes picture check rounds", func(t *testing.T) {
		sh := shaping{
			role:           project.Role{Executor: "antigravity", Model: "gemini", Effort: "low"},
			decisionRounds: 1, literalRounds: 2, contractRounds: 3, questionRounds: 4, pictureRounds: 2,
		}
		shpEq(t, "usage line", sh.externalUsageLine(5, 37*time.Millisecond),
			"shape gemini/low antigravity 17 round(s) wall_ms=37")

		f := newPictureFx(t, 0o755, true)
		x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
		x.pictureCheck = []func(int, string) (executor.RoundResult, error){clean}
		x.pictureCheckEvents = map[int][]map[string]any{1: readEvent}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0\n%s", exit, err, f.Stderr)
		}
		shpContains(t, "usage includes picture check round", f.Stderr.String()+f.Stdout.String(), " 3 round(s) ")
	})

	t.Run("one-time-only picture package runs picture check without acceptance.feature", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		oneTimeIntent := "# Remove old banner\n\nSlug: is-even\nModel: not applicable — pure removal\nAcceptance:\n\n" +
			"The task screen shows the title of each task.\n\n" + designPictureDecides + "\n\n" +
			"```" + designReferenceInfo + "\n[{\"file\":\"tasks.png\",\"sha256\":\"" + ContentHash([]byte(picturePNG)) + "\",\"governs\":\"The whole task screen.\",\"capture\":\"tasks.png\"," +
			"\"shows\":[{\"part\":\"Title\",\"now\":\"same\",\"words\":\"The task screen shows the title of each task.\"}],\"removes\":[]}]\n```\n\n" +
			"## Decisions\n- The task screen shows the title of each task. (source: request)\n\n" +
			"## Source comparison\n- Addressed: the title of each task.\n\n" +
			"## One-time proofs\n- old banner absent: `! grep -q oldBanner features/steps/screen_steps.js`\n\n" +
			"## Tests\n- none: pure removal\n\n## Feasibility\n- none\n"
		x := pictureExec(t, pictureProposal(pictureIntentPath, oneTimeIntent))
		x.pictureCheck = []func(int, string) (executor.RoundResult, error){clean}
		x.pictureCheckEvents = map[int][]map[string]any{1: readEvent}
		exit, err := f.shapeWith(x, "The task screen shows the title of each task.")
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d %v, want 0\n%s", exit, err, f.Stderr)
		}
		f.wantNothingRan(x)
		shpEq(t, "picture check sessions", len(x.pictureCheckStarts), 1)
		brief := x.pictureCheckStarts[0].Brief.Stable + x.pictureCheckStarts[0].Brief.Dynamic
		if strings.Contains(brief, "Candidate acceptance.feature") {
			t.Fatalf("one-time-only brief included acceptance.feature:\n%s", brief)
		}
	})

	t.Run("request contradiction question still wins alongside picture check refusal", func(t *testing.T) {
		f := newPictureFx(t, 0o755, true)
		line1 := "The task screen shows the title of each task."
		line2 := "The task screen hides the title of each task."
		x := pictureExec(t, pictureFiles(pictureFeature, "- none"))
		x.decision = []func(int, string) (executor.RoundResult, error){
			result(map[string]any{"items": []any{}, "request_contradictions": []any{rcReported(line1, line2)}}),
		}
		x.pictureCheck = []func(int, string) (executor.RoundResult, error){omission}
		x.pictureCheckEvents = map[int][]map[string]any{1: readEvent}
		exit, err := f.shapeWith(x, line1+"\n"+line2)
		if exit != 5 || err != nil {
			t.Fatalf("got exit %d %v, want 5 questions\n%s", exit, err, f.Stderr)
		}
		shpEq(t, "picture check sessions", len(x.pictureCheckStarts), 1)
	})
}
