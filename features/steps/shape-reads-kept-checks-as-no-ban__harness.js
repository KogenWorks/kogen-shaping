'use strict';
module.exports = `package shape

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestShapeReadsKeptChecksAsNoBanAcceptance(t *testing.T) {
	var in struct {
		Request string
		Declaration string
		Refused bool
	}
	if err := json.Unmarshal([]byte(os.Getenv("SRKC_CASE")), &in); err != nil {
		t.Fatal(err)
	}
	files := shpFiles()
	for _, raw := range files["files"].([]any) {
		m := raw.(map[string]any)
		if strings.HasSuffix(m["path"].(string), "/intent.md") {
			m["content"] = strings.Replace(m["content"].(string), "## Decisions", in.Declaration+"\\n\\n## Decisions", 1)
		}
	}
	second := shpAck("c2")
	steps := []shpStep{shpSubmit("c1", files), second}
	if in.Refused {
		steps = []shpStep{shpSubmit("c1", files), shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("Confirm?")}}), shpUI(1)}
	}
	f := newShpFx(t, steps...)
	exit, err := f.shape(in.Request)
	obs := map[string]any{"exit": exit, "stdout": f.Stdout.String()}
	if err != nil {
		obs["err"] = err.Error()
	}
	if reqs := shpShaperRequests(f.Prov.requests()); len(reqs) >= 2 {
		obs["feedback"] = shpOutputs(reqs[1])["c1"]
	}
	published := exit == 0 && f.exists(".kogen/intents/is-even/intent.md")
	obs["published"] = published
	if published {
		obs["intent"] = f.read(".kogen/intents/is-even/intent.md")
		f.Stdout.Reset()
		if _, err := Approve(context.Background(), f.S, ApproveInput{Project: f.Root, Slug: shpSlug, Tools: fixtureTools(f.S)}); err != nil {
			obs["card_err"] = err.Error()
		}
		obs["card"] = f.Stdout.String()
	}
	data, err := json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SRKC_OUT"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}
`;
