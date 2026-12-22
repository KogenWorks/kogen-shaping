package shape

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// designReferenceInfo is the fence info string of the block listing cited design images.
const designReferenceInfo = "kogen-design-reference"

const citedDir = ".kogen/local/knowledge/cited"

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
}

// acceptedDifference is one item of an entry's accepted_differences: what the built screen
// shows that the picture does not, and the words that ask for it.
type acceptedDifference struct {
	difference, request string
}

// acceptedDifferences reads an entry's accepted_differences and reports whether it is
// malformed. It returns the well-formed items also when others are not; an entry without the
// field has none.
func acceptedDifferences(raw json.RawMessage) (items []acceptedDifference, malformed bool) {
	if raw == nil {
		return nil, false
	}
	var list []any
	if err := json.Unmarshal(raw, &list); err != nil || list == nil {
		return nil, true
	}
	for _, v := range list {
		m, _ := v.(map[string]any)
		difference, _ := m["difference"].(string)
		request, _ := m["request"].(string)
		if len(m) != 2 || strings.TrimSpace(difference) == "" || strings.TrimSpace(request) == "" {
			malformed = true
			continue
		}
		items = append(items, acceptedDifference{difference, request})
	}
	return items, malformed
}

// oneLine is s with every run of white space as one space and none at either end.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// saidIn reports whether words occur in one of the texts, white space aside.
func saidIn(words string, texts map[string]string) bool {
	for _, t := range texts {
		if strings.Contains(oneLine(t), oneLine(words)) {
			return true
		}
	}
	return false
}

// designReferenceBlocks returns the bodies of every kogen-design-reference fenced block
// and reports whether one was left unclosed.
func designReferenceBlocks(text string) (blocks []string, unclosed bool) {
	var cur []string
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
				}
			}
			continue
		}
		if trimmed == "```" {
			if collecting {
				blocks = append(blocks, strings.Join(cur, "\n"))
				collecting = false
				cur = nil
			}
			inFence = false
			continue
		}
		if collecting {
			cur = append(cur, line)
		}
	}
	return blocks, collecting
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

// designReferenceProblems checks the kogen-design-reference block of an Intent against the
// image files cited under the checkout. It returns nothing when there are no cited images.
// It has no request, so it does not judge who asked for an accepted difference.
func designReferenceProblems(root, intentText string) ([]string, error) {
	return judgeDesignReferences(root, intentText, nil)
}

// judgeDesignReferences is designReferenceProblems that, given the texts of the request and
// of the answers (literalSources), also refuses accepted request words found in none of them.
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
	rule := "design references: intent.md must carry one ```kogen-design-reference fenced block holding a JSON array with one object per image file in " + citedDir + "/, each with file, sha256 (lowercase hex SHA-256 of the file bytes), governs (a non-blank sentence) and capture (the name of a PNG file, no path, that an acceptance scenario of this Intent leaves in the directory named by the environment variable KOGEN_CAPTURE_DIR during the acceptance run; Review compares that file with the picture). governs names the whole screen unless the request limits the picture to a part of it. The picture decides everything visible in that part, and the built screen adds nothing to it. When the request asks for something that the picture does not show or shows differently, add the optional field accepted_differences to the entry: an array of objects with difference (one sentence: what the built screen shows and what the picture shows) and request (the words of the request that ask for it, copied exactly). Never add a difference the request does not ask for. Review refuses every difference that is not listed"
	blocks, unclosed := designReferenceBlocks(intentText)
	if unclosed {
		lines := []string{rule, "- kogen-design-reference block is not closed"}
		for _, n := range names {
			lines = append(lines, "- "+n+": no entry (the block is not closed)")
		}
		return lines, nil
	}
	if len(blocks) == 0 {
		lines := []string{rule}
		for _, n := range names {
			lines = append(lines, "- "+n+": no entry (the block is missing)")
		}
		return lines, nil
	}
	if len(blocks) > 1 {
		return []string{rule, fmt.Sprintf("- %d kogen-design-reference blocks found; keep exactly one", len(blocks))}, nil
	}
	var refs []designReference
	dec := json.NewDecoder(strings.NewReader(blocks[0]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&refs); err != nil {
		return []string{rule, "- the block is not a valid JSON array of objects with only the fields file, sha256, governs, capture and the optional accepted_differences: " + err.Error()}, nil
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return []string{rule, "- the block must contain only one JSON array"}, nil
	}
	var lines []string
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
		differences, malformed := acceptedDifferences(r.AcceptedDifferences)
		if malformed {
			lines = append(lines, "- "+r.File+": accepted_differences must be an array of objects with exactly two non-blank strings, difference and request")
		}
		if sources == nil {
			continue
		}
		for _, d := range differences {
			if !saidIn(d.request, sources) {
				lines = append(lines, fmt.Sprintf("- %s: accepted_differences request %q is not in the request or in an answer; copy the words that ask for the difference, or remove it", r.File, d.request))
			}
		}
	}
	for _, n := range names {
		if !seen[n] {
			lines = append(lines, "- "+n+": no entry")
		}
	}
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
			differences, _ := acceptedDifferences(r.AcceptedDifferences)
			for _, d := range differences {
				lines = append(lines, "      accepted difference: "+oneLine(d.difference))
			}
		}
	}
	if len(lines) == 1 {
		return nil
	}
	return lines
}
