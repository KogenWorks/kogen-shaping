package shape

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestShapeFollowsPrinciplesFile(t *testing.T) {
	parallel(t)
	const request = "Add calc.is_even(n)."
	const principles = "# Standing rules\n\n1. Keep every public function pure.\n2. Never silently swallow errors.\n"

	t.Run("committed file reaches first model request with guidance", func(t *testing.T) {
		parallel(t)
		f := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
		f.write("PRINCIPLES.md", principles)
		f.git("add", "PRINCIPLES.md")
		f.git("commit", "-qm", "add principles")

		exit, err := f.shape(request)
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d, err %v, want exit 0, err nil\nstdout: %s\nstderr: %s", exit, err, f.Stdout, f.Stderr)
		}
		reqs := f.Prov.requests()
		if len(reqs) == 0 {
			t.Fatal("got 0 model requests, want at least 1")
		}
		body := shpBody(reqs[0])
		shpContains(t, "principles heading", body, "# Project principles (PRINCIPLES.md)")
		shpContains(t, "principles text", body, principles)
		shpContains(t, "contradiction question rule", body, "contradicts a rule in PRINCIPLES.md")
		shpContains(t, "numbered question naming principle", body, "numbered question to the person naming that principle")
		shpContains(t, "follow unmentioned rules", body, "Follow the rules the request does not mention.")
		shpContains(t, "reaches person despite interface and handoff rule", body, "interface and handoff matters")
	})

	t.Run("file over 8 KiB is refused with name and limit", func(t *testing.T) {
		parallel(t)
		f := newShpFx(t)
		oversized := strings.Repeat("a", maxPrinciplesBytes+1)
		f.write("PRINCIPLES.md", oversized)
		f.git("add", "PRINCIPLES.md")
		f.git("commit", "-qm", "add oversized principles")

		exit, err := f.shape(request)
		if exit == 0 || err == nil {
			t.Fatalf("got exit %d, err %v, want non-zero refusal error", exit, err)
		}
		if got := len(f.Prov.requests()); got != 0 {
			t.Fatalf("got %d model requests, want 0", got)
		}
		msg := err.Error()
		if !strings.Contains(msg, "PRINCIPLES.md") || !strings.Contains(msg, "8 KiB") {
			t.Fatalf("got error %q, want it to contain PRINCIPLES.md and 8 KiB", msg)
		}
	})

	t.Run("uncommitted file is ignored and absent file is unchanged", func(t *testing.T) {
		parallel(t)
		fAbsent := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
		if exit, err := fAbsent.shape(request); exit != 0 || err != nil {
			t.Fatalf("absent: got exit %d, err %v, want exit 0, err nil", exit, err)
		}
		fUntracked := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
		fUntracked.write("PRINCIPLES.md", principles)
		if exit, err := fUntracked.shape(request); exit != 0 || err != nil {
			t.Fatalf("untracked: got exit %d, err %v, want exit 0, err nil", exit, err)
		}

		absentBody := shpBody(fAbsent.Prov.requests()[0])
		untrackedBody := shpBody(fUntracked.Prov.requests()[0])
		if strings.Contains(absentBody, "PRINCIPLES.md") {
			t.Fatal("absent case unexpectedly contained PRINCIPLES.md")
		}
		if strings.Contains(untrackedBody, principles) {
			t.Fatal("untracked PRINCIPLES.md unexpectedly reached model")
		}
		absentContract := firstContractBlock(t, fAbsent.Prov.requests()[0])
		untrackedContract := firstContractBlock(t, fUntracked.Prov.requests()[0])
		if absentContract != untrackedContract {
			t.Fatalf("untracked contract block differs from absent contract block")
		}
		if !bytes.Equal(reqMetaWithoutInput(t, fAbsent.Prov.requests()[0]), reqMetaWithoutInput(t, fUntracked.Prov.requests()[0])) {
			t.Fatalf("first model request instructions or tools differed")
		}
	})

	t.Run("exactly 8 KiB file is accepted", func(t *testing.T) {
		parallel(t)
		f := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
		exact := strings.Repeat("b", maxPrinciplesBytes)
		f.write("PRINCIPLES.md", exact)
		f.git("add", "PRINCIPLES.md")
		f.git("commit", "-qm", "add exact 8 KiB principles")

		exit, err := f.shape(request)
		if exit != 0 || err != nil {
			t.Fatalf("got exit %d, err %v, want exit 0, err nil", exit, err)
		}
		shpContains(t, "exact principles body", shpBody(f.Prov.requests()[0]), exact)
	})

	t.Run("principle conflict question reaches person", func(t *testing.T) {
		parallel(t)
		f := newShpFx(t,
			shpSubmit("q1", map[string]any{
				"questions": []any{
					shpQuestion("The request contradicts principle 1 (keep public functions pure). Which should win?", "follow principle 1", "allow impurity for this request"),
				},
			}),
			shpQuestionCheck("qc1", "principle_conflict"),
		)
		f.write("PRINCIPLES.md", principles)
		f.git("add", "PRINCIPLES.md")
		f.git("commit", "-qm", "add principles")

		exit, err := f.shape(request)
		if exit != 5 || err != nil {
			t.Fatalf("got exit %d, err %v, want exit 5, err nil\nstdout: %s\nstderr: %s", exit, err, f.Stdout, f.Stderr)
		}
		if !strings.Contains(f.Stdout.String(), "principle 1") {
			t.Fatalf("stdout %q did not contain the principle question", f.Stdout.String())
		}
		checkReq := shpBody(f.Prov.requests()[1])
		shpContains(t, "question check receives principles", checkReq, principles)
	})
}

func firstContractBlock(t *testing.T, req map[string]any) string {
	t.Helper()
	items, ok := req["input"].([]any)
	if !ok || len(items) == 0 {
		t.Fatalf("missing input items in request")
	}
	msg, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("first input item is %T, want object", items[0])
	}
	content, ok := msg["content"].([]any)
	if !ok || len(content) == 0 {
		t.Fatalf("missing content blocks in first input item")
	}
	block, ok := content[0].(map[string]any)
	if !ok {
		t.Fatalf("first content block is %T, want object", content[0])
	}
	text, ok := block["text"].(string)
	if !ok {
		t.Fatalf("first content block text is %T, want string", block["text"])
	}
	return text
}

func reqMetaWithoutInput(t *testing.T, req map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "input")
	delete(m, "prompt_cache_key")
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
