'use strict';
// Acceptance steps of intent-requirements-decidable-from-checkout: compile a small Go test harness
// into package shape via go test -overlay, run it once and assert on the JSON observations.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, Then} = require('@cucumber/cucumber');

const P = 'intent-requirements-decidable-from-checkout: ';
const TARGET = 'shape/intent_requirements_decidable_from_checkout_acceptance_test.go';

const owned = [];
process.on('exit', () => { for (const d of owned) fs.rmSync(d, {recursive: true, force: true}); });

const GO = String.raw`package shape

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func irdcBuildOutsideFinding(intentPath, quote, outsideFile, why string) (string, any, bool) {
	schema := contractReviewSchema()
	props, _ := schema["properties"].(map[string]any)
	known := map[string]bool{
		"findings": true, "environment": true, "properties": true,
		"required_controls": true, "invented": true, "guarantees": true, "failure_modes": true,
	}
	for key, raw := range props {
		if known[key] {
			continue
		}
		arr, _ := raw.(map[string]any)
		if arr["type"] != "array" {
			continue
		}
		itemSchema, _ := arr["items"].(map[string]any)
		itemProps, _ := itemSchema["properties"].(map[string]any)
		if len(itemProps) == 0 {
			continue
		}
		item := map[string]any{}
		for field, fraw := range itemProps {
			fm, _ := fraw.(map[string]any)
			low := strings.ToLower(field)
			if fm["type"] == "object" {
				item[field] = map[string]any{"path": intentPath, "quote": quote}
				continue
			}
			switch {
			case strings.Contains(low, "outside") || strings.Contains(low, "external") || strings.Contains(low, "file"):
				item[field] = outsideFile
			case strings.Contains(low, "quote") || strings.Contains(low, "text") || strings.Contains(low, "requirement") || strings.Contains(low, "expectation"):
				item[field] = quote
			case strings.Contains(low, "path"):
				item[field] = intentPath
			case strings.Contains(low, "why") || strings.Contains(low, "reason"):
				item[field] = why
			default:
				item[field] = outsideFile
			}
		}
		return key, item, true
	}
	return "", nil, false
}

func irdcReviewWithOutside(id, key string, item any) shpStep {
	args := map[string]any{"findings": []any{}, "environment": []any{}}
	if key != "" && item != nil {
		args[key] = []any{item}
	}
	return shpAnswer(shpCall(id, SubmitContractReviewTool, args))
}

func irdcFeedback(f *shpFx) string {
	reqs := f.Prov.requests()
	if len(reqs) < 2 {
		return ""
	}
	return shpOutputs(reqs[1])["c1"]
}

func irdcLiteralRefusals(f *shpFx) int {
	n := 0
	for _, e := range shpNamed(f.events(), "submission_refused") {
		if e["gate"] == "literal_check" {
			n++
		}
	}
	return n
}

func TestIntentRequirementsDecidableAcceptance(t *testing.T) {
	const (
		outsidePath = "/home/user/fix.patch"
		intentQuote = "calc.is_even(n) returns True for even integers."
		whyText     = "the requirement can be decided only by reading " + outsidePath + " outside the checkout"
	)
	obs := map[string]any{}
	key, item, hasOutsideField := irdcBuildOutsideFinding(ccIntentPath, intentQuote, outsidePath, whyText)

	// 1. Confirmed outside-checkout finding refuses publication.
	fConf := newShpFx(t, shpSubmit("c1", shpFiles()), ccIntentOnly("c2"))
	if hasOutsideField {
		fConf.Prov.contract = []shpStep{
			irdcReviewWithOutside("r1", key, item),
			ccConfirm("v1", ccVerdict(1, "confirmed", "cannot verify without reading "+outsidePath)),
		}
	}
	confExit, _ := fConf.shape("Add calc.is_even(n).")
	obs["confirmed"] = map[string]any{
		"has_field":   hasOutsideField,
		"exit":        confExit,
		"refusals":    len(ccRefused(fConf)),
		"feedback":    irdcFeedback(fConf),
		"intent_text": intentQuote,
		"outside":     outsidePath,
	}

	// 2. Refuted outside-checkout finding confirms once and publishes.
	fRef := newShpFx(t, shpSubmit("c1", shpFiles()), ccIntentOnly("c2"))
	if hasOutsideField {
		fRef.Prov.contract = []shpStep{
			irdcReviewWithOutside("r1", key, item),
			ccConfirm("v1", ccVerdict(1, "refuted", "the Intent states the requirement in its own words")),
		}
	}
	refExit, _ := fRef.shape("Add calc.is_even(n).")
	confReqs := 0
	confInput := ""
	for _, r := range fRef.Prov.contractRequests() {
		if contractKind(r) == SubmitContractConfirmationTool {
			confReqs++
			confInput = ccInput(r)
		}
	}
	obs["refuted"] = map[string]any{
		"exit":          refExit,
		"refusals":      len(ccRefused(fRef)),
		"confirmations": confReqs,
		"confirm_input": confInput,
		"published":     fRef.exists(ccIntentPath),
	}

	// 3. Outside file path in a code span is not refused by required literals, while a product literal still is.
	fLit := newShpFx(t, shpSubmit("c1", shpFiles()), ccIntentOnly("c2"))
	litExit, _ := fLit.shape("Apply the change described in \x60" + outsidePath + "\x60: add calc.is_even(n) returning True for even integers.")
	fProdLit := newShpFx(t, shpSubmit("c1", shpFiles()), shpSubmit("c2", shpFiles()), shpSubmit("c3", shpFiles()))
	prodExit, _ := fProdLit.shape("Add calc.is_even(n). Use limit \x604242\x60.")
	obs["literals"] = map[string]any{
		"outside_exit":             litExit,
		"outside_literal_refusals": irdcLiteralRefusals(fLit),
		"outside_published":        fLit.exists(ccIntentPath),
		"product_exit":             prodExit,
		"product_literal_refusals": irdcLiteralRefusals(fProdLit),
	}

	// 4. Shaper and contract review instructions.
	obs["instructions"] = map[string]any{
		"shaper": ShaperInstructions(),
		"review": contractReviewInstructions,
	}

	// 5. Request with only an outside file ends without a package.
	fBlk := newShpFx(t, shpSubmit("c1", map[string]any{"blocked": map[string]any{
		"paths":  []any{outsidePath},
		"reason": "The request only says to apply " + outsidePath + "; the request must carry the content itself.",
	}}))
	blkExit, _ := fBlk.shape("Apply " + outsidePath + ".")
	obs["blocked"] = map[string]any{
		"exit":      blkExit,
		"stdout":    fBlk.Stdout.String(),
		"published": fBlk.exists(ccIntentPath),
		"outside":   outsidePath,
	}

	b, err := json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("IRDC_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
`;

function cleanEnv(extra) {
  const out = {};
  for (const [k, v] of Object.entries(process.env)) {
    if (!k.startsWith('KOGEN_ACCEPTANCE_')) out[k] = v;
  }
  return {...out, ...extra};
}

let cache = null;
function observe() {
  if (cache) return cache;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'irdc-'));
  owned.push(dir);
  const src = path.join(dir, 'h_test.go');
  fs.writeFileSync(src, GO);
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[path.resolve(TARGET)]: src}}));
  const out = path.join(dir, 'obs.json');
  const r = spawnSync('go', ['test', '-count=1', '-vet=off', '-overlay', overlay, '-run', '^TestIntentRequirementsDecidableAcceptance$', './shape'], {
    env: cleanEnv({IRDC_OUT: out}),
    encoding: 'utf8',
    timeout: 110000,
    maxBuffer: 1 << 26,
  });
  assert.equal(r.status, 0, 'go test TestIntentRequirementsDecidableAcceptance exited ' + r.status + ':\n' + r.stdout + r.stderr);
  assert.ok(fs.existsSync(out), 'TestIntentRequirementsDecidableAcceptance wrote no observation file');
  cache = JSON.parse(fs.readFileSync(out, 'utf8'));
  return cache;
}

Given(P + 'the checkout-decidability harness has run', {timeout: 115000}, function () {
  observe();
});

Then(P + 'the confirmed outside-checkout run publishes nothing and refuses quoting the Intent text, naming the outside file and saying how to correct it', function () {
  const c = observe().confirmed;
  assert.equal(c.has_field, true, 'contractReviewSchema() must declare an outside-checkout finding array');
  assert.notEqual(c.exit, 0, 'confirmed outside-checkout finding must not publish (exit was 0)');
  assert.ok(c.refusals >= 1, 'expected at least 1 contract refusal, got ' + c.refusals);
  const feed = String(c.feedback || '');
  assert.ok(feed.includes(c.intent_text), 'refusal must quote the Intent text:\n' + feed);
  assert.ok(feed.includes(c.outside), 'refusal must name the outside file:\n' + feed);
  const low = feed.toLowerCase();
  assert.ok(low.includes('request') && (low.includes('state') || low.includes('own words')), 'refusal must tell the shaper to state the requirement from the request:\n' + feed);
});

Then(P + 'the refuted outside-checkout run confirms the finding once and publishes the package', function () {
  const c = observe().refuted;
  assert.equal(c.confirmations, 1, 'expected 1 confirmation request for the outside-checkout finding, got ' + c.confirmations);
  assert.equal(c.refusals, 0, 'refuted outside-checkout finding must not refuse, got ' + c.refusals);
  assert.equal(c.exit, 0, 'refuted outside-checkout run must exit 0, got ' + c.exit);
  assert.equal(c.published, true, 'refuted outside-checkout run must publish intent.md');
});

Then(P + 'the outside-file code-span run publishes without a literal_check refusal while a missing product literal is still refused', function () {
  const c = observe().literals;
  assert.equal(c.outside_literal_refusals, 0, 'outside file code span must not trigger literal_check refusal, got ' + c.outside_literal_refusals);
  assert.equal(c.outside_exit, 0, 'outside file code-span run must exit 0, got ' + c.outside_exit);
  assert.equal(c.outside_published, true, 'outside file code-span run must publish intent.md');
  assert.notEqual(c.product_exit, 0, 'missing product code-span literal must still prevent publication');
  assert.ok(c.product_literal_refusals >= 1, 'missing product code-span literal must still trigger literal_check refusal');
});

Then(P + 'the shaper and contract reviewer instructions both state that requirements must be decidable from the checkout and the Intent and that the Review reads only the checkout', function () {
  const ins = observe().instructions;
  for (const [name, text] of [['shaper', String(ins.shaper || '')], ['contract reviewer', String(ins.review || '')]]) {
    const low = text.toLowerCase();
    assert.ok(low.includes('decidable from the checkout and the intent'), name + ' instructions must state requirements must be decidable from the checkout and the Intent');
    assert.ok(low.includes('review reads only the checkout'), name + ' instructions must state that the Review reads only the checkout');
  }
});

Then(P + 'the outside-only blocked run ends without publishing a package and names the outside file and says the request must carry the content itself', function () {
  const c = observe().blocked;
  assert.notEqual(c.exit, 0, 'outside-only blocked run must exit nonzero, got ' + c.exit);
  assert.equal(c.published, false, 'outside-only blocked run must not publish intent.md');
  const out = String(c.stdout || '');
  assert.ok(out.includes(c.outside), 'blocked output must name the outside file:\n' + out);
  assert.ok(out.toLowerCase().includes('carry the content itself') || out.toLowerCase().includes('carries the required content itself'), 'blocked output must say the request must carry the content itself:\n' + out);
  assert.ok(!out.includes('protected_conflict'), 'outside-only blocked output must not report a protected_conflict:\n' + out);
});
