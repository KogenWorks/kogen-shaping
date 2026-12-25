package shape

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// designReferenceInfo is the fence info string of the block listing cited design images.
const designReferenceInfo = "kogen-design-reference"

const citedDir = ".kogen/local/knowledge/cited"

const shapeKnowledgePath = ".kogen/local/knowledge/shape.md"

var acceptedDecisionHeadingRe = regexp.MustCompile(`^### (.+?)\s+\((?:accepted|confirmed) decision ([A-Za-z0-9][A-Za-z0-9._-]*)(?:, revision [0-9]+)?\)$`)

// designPictureDecides is the sentence an Intent with cited images must carry outside the
// kogen-design-reference block.
const designPictureDecides = "An approved picture decides everything visible in the part it governs, above every other sentence of this Intent and above what the current screen does. Only its accepted differences are exceptions."

const designReferenceRule = "design references: intent.md must carry one ```kogen-design-reference fenced block holding a JSON array with one object per image file in " + citedDir + "/, each with file, sha256 (lowercase hex SHA-256 of the file bytes), governs (a non-blank sentence) and capture (the name of a PNG file, no path, that an acceptance scenario of this Intent leaves in the directory named by the environment variable KOGEN_CAPTURE_DIR during the acceptance run; Review compares that file with the picture). governs names the whole screen unless the request limits the picture to a part of it. The picture decides everything visible in that part, and the built screen adds nothing to it. When an accepted Studio decision in the omissions section of " + shapeKnowledgePath + " waives something that the picture shows or authorizes something the picture does not show, add the optional field accepted_differences to the entry: an array of objects with difference (one sentence: what the built screen shows and what the picture shows) and decision (the exact accepted decision ID listed in that section whose recorded decision authorizes that specific visual difference). Prose in the request (such as \"leave everything else as it is today\") never authorizes an accepted difference: only an accepted decision ID listed in the omissions section of " + shapeKnowledgePath + " does. Never add a difference without a matching accepted decision ID; if the request asks to keep an existing difference or depart from the approved picture without a matching accepted decision ID in the omissions section of " + shapeKnowledgePath + ", do not list it in accepted_differences and do not silently drop what the request asked: submit questions asking the owner to record an accepted decision and name its ID in the request, or to confirm that the approved picture governs. Review refuses every difference that is not listed with a verified accepted decision ID. Open the picture and the current screen's code before you write the entry. In shows list every visible part of the picture inside governs: each element, icon, colour, text style, place and divider, with now (same, different or missing on the current screen) and the words of this Intent that require it. In removes list everything the current screen shows inside governs that the picture does not show, with the words of this Intent that remove it. Something waived by an accepted Studio decision ID is an accepted difference, not a removal. A sentence such as \"unchanged\" or \"as today\" about something visible is right only when now is same" + removesIdentifiersRuleSuffix

// removesIdentifiersRuleSuffix ends the rule line.
const removesIdentifiersRuleSuffix = ". Each object in removes also has identifiers: the names of the removed part in the code, or its exact visible text. An earlier scenario that requires a removed part must be changed or retired by this package"

var citedImageExt = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".svg", ".avif", ".tif", ".tiff"}

var sha256HexRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

// designReference is one object of the kogen-design-reference block.
type designReference struct {
	File    string `json:"file"`
	SHA256  string `json:"sha256"`
	Governs string `json:"governs"`
	Capture string `json:"capture"`
	// AcceptedDifferences is optional and kept raw, so a malformed value is refused by the
	// name of its file and not as an unreadable block.
	AcceptedDifferences json.RawMessage `json:"accepted_differences"`
	Shows               json.RawMessage `json:"shows"`
	Removes             json.RawMessage `json:"removes"`
}

// designShow is one item of an entry's shows list: a visible part of the picture, how the
// current screen has it, and the words of the Intent that require it.
type designShow struct {
	part, now, words string
}

// designRemoval is one item of an entry's removes list: something the current screen shows
// that the picture does not, and the words of the Intent that remove it.
type designRemoval struct {
	part, words string
	identifiers []string
}

// designShows reads an entry's shows list and reports whether it is malformed. It returns the
// well-formed items also when others are not.
func designShows(raw json.RawMessage) (items []designShow, malformed bool) {
	if raw == nil {
		return nil, true
	}
	var list []any
	if err := json.Unmarshal(raw, &list); err != nil || len(list) == 0 {
		return nil, true
	}
	for _, v := range list {
		m, _ := v.(map[string]any)
		part, ok1 := m["part"].(string)
		now, ok2 := m["now"].(string)
		words, ok3 := m["words"].(string)
		if len(m) != 3 || !ok1 || !ok2 || !ok3 ||
			strings.TrimSpace(part) == "" || strings.TrimSpace(words) == "" ||
			(now != "same" && now != "different" && now != "missing") {
			malformed = true
			continue
		}
		items = append(items, designShow{part, now, words})
	}
	return items, malformed
}

// designRemovals reads an entry's removes list and reports whether it is malformed. It returns
// the well-formed items also when others are not. An empty array is valid.
func designRemovals(raw json.RawMessage) (items []designRemoval, malformed bool) {
	if raw == nil {
		return nil, true
	}
	var list []any
	if err := json.Unmarshal(raw, &list); err != nil || list == nil {
		return nil, true
	}
	for _, v := range list {
		m, _ := v.(map[string]any)
		part, ok1 := m["part"].(string)
		words, ok2 := m["words"].(string)
		rawIDs, ok3 := m["identifiers"].([]any)
		var ids []string
		idsOK := ok3 && len(rawIDs) > 0
		for _, x := range rawIDs {
			id, isStr := x.(string)
			if !isStr || strings.TrimSpace(id) == "" {
				idsOK = false
				break
			}
			ids = append(ids, id)
		}
		if len(m) != 3 || !ok1 || !ok2 || !idsOK ||
			strings.TrimSpace(part) == "" || strings.TrimSpace(words) == "" {
			malformed = true
			continue
		}
		items = append(items, designRemoval{part, words, ids})
	}
	return items, malformed
}

type acceptedDifference struct {
	difference, decision string
}

func acceptedDifferences(raw json.RawMessage) (items []acceptedDifference, missingDecision []string, malformed bool) {
	if raw == nil {
		return nil, nil, false
	}
	var list []any
	if err := json.Unmarshal(raw, &list); err != nil || list == nil {
		return nil, nil, true
	}
	for _, v := range list {
		m, _ := v.(map[string]any)
		difference, _ := m["difference"].(string)
		decision, _ := m["decision"].(string)
		diff := strings.TrimSpace(difference)
		dec := strings.TrimSpace(decision)
		if len(m) == 2 && diff != "" && dec != "" {
			items = append(items, acceptedDifference{difference, dec})
		} else if diff != "" && dec == "" {
			missingDecision = append(missingDecision, oneLine(difference))
		} else {
			malformed = true
		}
	}
	return items, missingDecision, malformed
}

func acceptedKnowledgeDecisions(root string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(root, shapeKnowledgePath))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return parseAcceptedKnowledgeDecisions(string(data)), nil
}

func parseAcceptedKnowledgeDecisions(text string) map[string]string {
	out := map[string]string{}
	inSection := false
	fence := ""
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(raw)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			run := len(trimmed) - len(strings.TrimLeft(trimmed, trimmed[:1]))
			fence = trimmed[:run]
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			heading := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")))
			inSection = strings.Contains(heading, "omission") && !strings.Contains(heading, "retired") && !strings.Contains(heading, "superseded") && !strings.Contains(heading, "rejected")
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			inSection = false
			continue
		}
		if !inSection {
			continue
		}
		if m := acceptedDecisionHeadingRe.FindStringSubmatch(trimmed); m != nil {
			if title := strings.TrimSpace(m[1]); title != "" {
				out[m[2]] = title
			}
		}
	}
	return out
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// designReferenceBlocks returns the bodies of every kogen-design-reference fenced block
// and reports whether one was left unclosed.
func designReferenceBlocks(text string) (blocks []string, unclosed bool) {
	blocks, _, unclosed = designReferenceBlocksAndOutside(text)
	return blocks, unclosed
}

// designReferenceBlocksAndOutside returns the bodies of every kogen-design-reference fenced
// block, the text outside those blocks, and whether one was left unclosed.
func designReferenceBlocksAndOutside(text string) (blocks []string, outside string, unclosed bool) {
	var cur, rest []string
	inFence := false
	collecting := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if strings.HasPrefix(trimmed, "```") {
				inFence = true
				if strings.TrimSpace(strings.TrimPrefix(trimmed, "```")) == designReferenceInfo {
					collecting = true
					cur = nil
					continue
				}
			}
			rest = append(rest, line)
			continue
		}
		if trimmed == "```" {
			if collecting {
				blocks = append(blocks, strings.Join(cur, "\n"))
				collecting = false
				cur = nil
				inFence = false
				rest = append(rest, "")
				continue
			}
			inFence = false
			rest = append(rest, line)
			continue
		}
		if collecting {
			cur = append(cur, line)
		} else {
			rest = append(rest, line)
		}
	}
	return blocks, strings.Join(rest, "\n"), collecting
}

// citedImages maps each image file name under the cited folder to its SHA-256.
func citedImages(root string) (map[string]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, citedDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := map[string]string{}
	for _, e := range entries {
		if !slices.Contains(citedImageExt, strings.ToLower(filepath.Ext(e.Name()))) {
			continue
		}
		if !e.Type().IsRegular() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, citedDir, e.Name()))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		out[e.Name()] = hex.EncodeToString(sum[:])
	}
	return out, nil
}

// designReferenceExample is the example block of the task text. Its values are made up.
const designReferenceExample = "```" + designReferenceInfo + `
[
  {
    "file": "example-home.png",
    "sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
    "governs": "The whole home screen.",
    "capture": "home-screen.png",
    "accepted_differences": [
      {
        "difference": "The built screen shows a Help link that the picture does not show.",
        "decision": "example-keep-help"
      }
    ],
    "shows": [
      {
        "part": "Rounded icon left of the heading",
        "now": "missing",
        "words": "The heading has a rounded icon on its left."
      }
    ],
    "removes": [
      {
        "part": "Search button",
        "words": "The Search button goes away.",
        "identifiers": ["homeSearchButton"]
      }
    ]
  }
]
` + "```\n"

// appendDesignReferenceSection writes the task text's section about cited images: what the gate
// design_references asks of intent.md. Without cited images it writes nothing.
func appendDesignReferenceSection(b *strings.Builder, root string) error {
	cited, err := citedImages(root)
	if err != nil || len(cited) == 0 {
		return err
	}
	b.WriteString("# Cited pictures\n\n")
	b.WriteString(designReferenceRule + "\n")
	b.WriteString("The field accepted_differences is optional: leave it out when no accepted Studio decision authorizes a difference.\n\n")
	b.WriteString("intent.md must state this sentence outside the kogen-design-reference block:\n" + designPictureDecides + "\n\n")
	b.WriteString("Every `words` value is copied character by character from intent.md outside the block, code marks included, and runs of white space count as one space.\n\n")
	b.WriteString("The cited image files in " + citedDir + "/:\n")
	for _, name := range sortedKeys(cited) {
		b.WriteString("- " + name + ": sha256 " + cited[name] + "\n")
	}
	decisions, err := acceptedKnowledgeDecisions(root)
	if err != nil {
		return err
	}
	if len(decisions) == 0 {
		b.WriteString("\nAccepted Studio decision IDs in the omissions section of " + shapeKnowledgePath + ": none (accepted_differences must be omitted).\n")
	} else {
		b.WriteString("\nAccepted Studio decision IDs in the omissions section of " + shapeKnowledgePath + " (only these may appear in accepted_differences, and only for the specific visual difference each decision authorizes):\n")
		for _, id := range sortedKeys(decisions) {
			b.WriteString("- " + id + ": " + decisions[id] + "\n")
		}
	}
	b.WriteString("\nAn example of the block with one entry. Its values are made up: take none of them.\n\n" + designReferenceExample + "\n")
	return nil
}

func designReferenceProblems(root, intentText string) ([]string, error) {
	return judgeDesignReferences(root, intentText, nil)
}

func judgeDesignReferences(root, intentText string, sources map[string]string) ([]string, error) {
	cited, err := citedImages(root)
	if err != nil {
		return nil, err
	}
	if len(cited) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(cited))
	for n := range cited {
		names = append(names, n)
	}
	slices.Sort(names)
	rule := designReferenceRule
	blocks, outside, unclosed := designReferenceBlocksAndOutside(intentText)
	var decidesLines []string
	outsideOneLine := oneLine(outside)
	if sources != nil && !strings.Contains(outsideOneLine, oneLine(designPictureDecides)) {
		decidesLines = append(decidesLines, "- intent.md must state outside the kogen-design-reference block: "+designPictureDecides)
	}
	if unclosed {
		lines := []string{rule, "- kogen-design-reference block is not closed"}
		for _, n := range names {
			lines = append(lines, "- "+n+": no entry (the block is not closed)")
		}
		return append(lines, decidesLines...), nil
	}
	if len(blocks) == 0 {
		lines := []string{rule}
		for _, n := range names {
			lines = append(lines, "- "+n+": no entry (the block is missing)")
		}
		return append(lines, decidesLines...), nil
	}
	if len(blocks) > 1 {
		lines := []string{rule, fmt.Sprintf("- %d kogen-design-reference blocks found; keep exactly one", len(blocks))}
		return append(lines, decidesLines...), nil
	}
	var refs []designReference
	dec := json.NewDecoder(strings.NewReader(blocks[0]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&refs); err != nil {
		lines := []string{rule, "- the block is not a valid JSON array of objects with only the fields file, sha256, governs, capture and the optional accepted_differences: " + err.Error()}
		return append(lines, decidesLines...), nil
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		lines := []string{rule, "- the block must contain only one JSON array"}
		return append(lines, decidesLines...), nil
	}
	var lines []string
	var decisions map[string]string
	decisionsLoaded := false
	seen := map[string]bool{}
	for _, r := range refs {
		want, known := cited[r.File]
		switch {
		case r.File == "":
			lines = append(lines, "- an entry has no file")
			continue
		case !known:
			lines = append(lines, "- "+r.File+": not an image file in "+citedDir+"/")
			continue
		case seen[r.File]:
			lines = append(lines, "- "+r.File+": more than one entry")
			continue
		}
		seen[r.File] = true
		if !sha256HexRe.MatchString(r.SHA256) || r.SHA256 != want {
			lines = append(lines, "- "+r.File+": sha256 is wrong; the SHA-256 of the file bytes is "+want)
		}
		if strings.TrimSpace(r.Governs) == "" {
			lines = append(lines, "- "+r.File+": governs is blank")
		}
		if strings.TrimSpace(r.Capture) == "" || r.Capture != filepath.Base(r.Capture) || strings.ContainsAny(r.Capture, `/\`) || r.Capture == "." || r.Capture == ".." {
			lines = append(lines, "- "+r.File+": capture must be a file name without a path")
		}
		differences, missingDecision, malformed := acceptedDifferences(r.AcceptedDifferences)
		if malformed {
			lines = append(lines, "- "+r.File+": accepted_differences must be an array of objects with exactly two non-blank strings, difference and decision")
		}
		for _, diff := range missingDecision {
			lines = append(lines, fmt.Sprintf("- %s: accepted_differences %q has no decision ID; record an accepted Studio decision that authorizes it and name its decision ID in the request so that the omissions section of %s lists it, or remove it and submit questions", r.File, diff, shapeKnowledgePath))
		}
		if len(differences) > 0 {
			if !decisionsLoaded {
				decisions, err = acceptedKnowledgeDecisions(root)
				if err != nil {
					return nil, err
				}
				decisionsLoaded = true
			}
			for _, d := range differences {
				if _, ok := decisions[d.decision]; !ok {
					lines = append(lines, fmt.Sprintf("- %s: accepted_differences %q cites decision %q, which is not an accepted decision ID in the omissions section of %s; record an accepted Studio decision that authorizes it and name its decision ID in the request so that it is listed there, or remove it and submit questions", r.File, oneLine(d.difference), d.decision, shapeKnowledgePath))
				}
			}
		}
		if sources == nil {
			continue
		}
		shows, showsMalformed := designShows(r.Shows)
		if showsMalformed {
			lines = append(lines, "- "+r.File+": shows must be a non-empty array of objects with exactly three non-blank strings, part, now (same, different or missing) and words")
		}
		for _, sh := range shows {
			if !strings.Contains(outsideOneLine, oneLine(sh.words)) {
				lines = append(lines, fmt.Sprintf("- %s: shows words %q are not in intent.md outside the kogen-design-reference block", r.File, sh.words))
			}
		}
		removals, removalsMalformed := designRemovals(r.Removes)
		if removalsMalformed {
			lines = append(lines, "- "+r.File+": removes must be an array of objects with exactly two non-blank strings, part and words, and identifiers, a non-empty array of non-blank strings")
		}
		for _, rm := range removals {
			if !strings.Contains(outsideOneLine, oneLine(rm.words)) {
				lines = append(lines, fmt.Sprintf("- %s: removes words %q are not in intent.md outside the kogen-design-reference block", r.File, rm.words))
			}
			for _, id := range rm.identifiers {
				found, err := trackedOutsideIntents(root, id)
				if err != nil {
					return nil, err
				}
				if !found {
					lines = append(lines, fmt.Sprintf("- %s: removes identifier %q occurs in no tracked file outside .kogen/intents/; name the part as it appears in the code or its exact visible text", r.File, id))
				}
			}
		}
	}
	for _, n := range names {
		if !seen[n] {
			lines = append(lines, "- "+n+": no entry")
		}
	}
	lines = append(lines, decidesLines...)
	if len(lines) == 0 {
		return nil, nil
	}
	return append([]string{rule}, lines...), nil
}

// designReferenceCardLines formats the `Design references` section of the approval card.
func designReferenceCardLines(intentText string) []string {
	blocks, unclosed := designReferenceBlocks(intentText)
	if unclosed || len(blocks) != 1 {
		return nil
	}
	var refs []designReference
	if err := json.Unmarshal([]byte(blocks[0]), &refs); err != nil || len(refs) == 0 {
		return nil
	}
	lines := []string{"Design references"}
	for _, r := range refs {
		if name := strings.TrimSpace(r.File); name != "" {
			lines = append(lines, "  - "+name)
			differences, _, _ := acceptedDifferences(r.AcceptedDifferences)
			for _, d := range differences {
				lines = append(lines, "      accepted difference: "+oneLine(d.difference))
			}
			removals, _ := designRemovals(r.Removes)
			for _, rm := range removals {
				lines = append(lines, "      removed from the screen: "+oneLine(rm.part))
			}
		}
	}
	if len(lines) == 1 {
		return nil
	}
	return lines
}

// trackedOutsideIntents reports whether id occurs in a file tracked at HEAD outside .kogen/intents/.
func trackedOutsideIntents(root, id string) (bool, error) {
	if id == "" || strings.ContainsAny(id, "\n\r\x00") {
		return false, nil
	}
	cmd := exec.Command("git", "-C", root, "grep", "-F", "-q", "-e", id, "HEAD", "--", ".", ":(exclude).kogen/intents")
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("git grep for removed identifier %q: %w", id, err)
}

// removedIdentifiers returns every identifier of every removal in the design-reference block of intentText.
func removedIdentifiers(intentText string) []string {
	blocks, unclosed := designReferenceBlocks(intentText)
	if unclosed || len(blocks) != 1 {
		return nil
	}
	var refs []designReference
	if err := json.Unmarshal([]byte(blocks[0]), &refs); err != nil {
		return nil
	}
	var out []string
	for _, r := range refs {
		removals, _ := designRemovals(r.Removes)
		for _, rm := range removals {
			for _, id := range rm.identifiers {
				if !slices.Contains(out, id) {
					out = append(out, id)
				}
			}
		}
	}
	return out
}
