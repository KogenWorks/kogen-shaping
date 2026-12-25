package shape

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-loop/sys"
)

// The contract check opens the approved pictures an Intent cites. The review reports where the
// Intent and a picture differ, Kogen keeps only what it reports about a picture it really opened,
// and the confirmation opens the picture itself.

const (
	contractPictureSection = "Design references"

	contractPictureReviewText = "Open each picture above before you answer, with view_image or with your own file reading tool. In picture_conflicts report, as {file, picture, path, quote, why}, (1) each visible part of the picture inside governs that no shows line covers and accepted_differences does not name, with path and quote empty, and (2) each sentence of the candidate intent.md or acceptance expectation that requires something visible the picture does not show or shows differently, with its path and exact text, unless accepted_differences names it. In picture say what the picture shows there. Ignore sample names, counts, dates and the device's own status bar."

	contractPictureConfirmationText = "For a picture conflict, open the named picture yourself. Without a quote, answer confirmed only when the picture shows that part inside governs, no shows line covers it and accepted_differences does not name it. With a quote, answer confirmed only when the quoted text requires something visible that the picture does not show or shows differently, and accepted_differences does not name it. Sample names, counts, dates and the device's own status bar are never a conflict. When you cannot open the picture, answer refuted."

	contractPictureBlindText = "This session cannot open images. Do not judge what a picture shows. Answer picture_conflicts []."
)

// contractPicture is the design-reference entry of one cited image.
type contractPicture struct {
	file, path                          string // the entry's file name and the image's repository path
	shows, removes, acceptedDifferences json.RawMessage
}

// contractPictures are the cited pictures of one contract check and what its review did with them.
type contractPictures struct {
	entries []contractPicture
	// images is whether the checker can open images. Without it nothing is asked to be opened.
	images bool
	// tried and opened are by repository path.
	tried, opened map[string]bool
}

// contractPicturesOf is the pictures of the design-reference entries of intentText that name a
// cited image; nil when there is none.
func contractPicturesOf(root, intentText string, images bool) (*contractPictures, error) {
	cited, err := citedImages(root)
	if err != nil || len(cited) == 0 {
		return nil, err
	}
	blocks, unclosed := designReferenceBlocks(intentText)
	var refs []designReference
	if unclosed || len(blocks) != 1 || json.Unmarshal([]byte(blocks[0]), &refs) != nil {
		return nil, nil // the design reference gate judges the block
	}
	p := &contractPictures{images: images, tried: map[string]bool{}, opened: map[string]bool{}}
	for _, r := range refs {
		if _, ok := cited[r.File]; ok {
			p.entries = append(p.entries, contractPicture{r.File, citedDir + "/" + r.File, r.Shows, r.Removes, r.AcceptedDifferences})
		}
	}
	if len(p.entries) == 0 {
		return nil, nil
	}
	return p, nil
}

// section is the body of the input section Design references: each picture, then text.
func (p *contractPictures) section(text string) string {
	list := func(raw json.RawMessage) string {
		var b bytes.Buffer
		if json.Compact(&b, raw) != nil || b.String() == "null" {
			return "[]"
		}
		return b.String()
	}
	var b strings.Builder
	for _, e := range p.entries {
		fmt.Fprintf(&b, "- %s\n  shows: %s\n  removes: %s\n  accepted_differences: %s\n",
			e.path, list(e.shows), list(e.removes), list(e.acceptedDifferences))
	}
	return b.String() + "\n" + text
}

// contractPictureInstructions are the instructions of a call that may open pictures.
func contractPictureInstructions(instructions string) string {
	return strings.Replace(instructions, "use only read_file, list_files and search_text", "use only read_file, list_files, search_text and view_image", 1)
}

// noteExternal records what an external session's event shows about reading a picture.
func (p *contractPictures) noteExternal(root string, event map[string]any) {
	if path := externalReadPath(root, event); path != "" {
		p.tried[path], p.opened[path] = true, true
		return
	}
	if event["event"] == "executor_tool" && event["name"] == "Read" {
		// A denied or failed read was still tried.
		args, _ := event["arguments"].(map[string]any)
		file, _ := args["file_path"].(string)
		if path := checkoutPath(root, file); path != "" {
			p.tried[path] = true
		}
	}
}

// noteView records a view_image call of a native session; image is whether it returned one.
func (p *contractPictures) noteView(root string, args map[string]any, image bool) {
	file, _ := args["path"].(string)
	if path := checkoutPath(root, file); path != "" {
		p.tried[path] = true
		p.opened[path] = p.opened[path] || image
	}
}

// question asks the review to open the pictures it has not tried; "" when it tried them all.
func (p *contractPictures) question() string {
	return p.questionFor(SubmitContractReviewTool)
}

func (p *contractPictures) questionFor(submitTool string) string {
	var untried []string
	for _, e := range p.entries {
		if !p.tried[e.path] {
			untried = append(untried, e.path)
		}
	}
	if len(untried) == 0 {
		return ""
	}
	return "You answered without opening " + strings.Join(untried, ", ") + ". Open it with view_image or with your own file reading tool, then call " +
		submitTool + " again or give your structured result again. The same answer is valid."
}

// unopened are the paths of the pictures the review was to open and did not.
func (p *contractPictures) unopened() []string {
	var out []string
	for _, e := range p.entries {
		if p.images && !p.opened[e.path] && !slices.Contains(out, e.path) {
			out = append(out, e.path)
		}
	}
	return out
}

// openedImage is the repository path of the opened picture that file names, by its path or by
// its entry's file name; "" when there is none.
func (p *contractPictures) openedImage(file string) string {
	if p == nil || !p.images {
		return ""
	}
	for _, e := range p.entries {
		if (file == e.path || file == e.file) && p.opened[e.path] {
			return e.path
		}
	}
	return ""
}

// noFurtherAnswer is whether err only says that a session gave no further answer. An interrupt
// and a custody stop are not that; an executor reports an interrupt as an error of its own class.
func (sh *shaping) noFurtherAnswer(ctx context.Context, err error) bool {
	if interrupted(ctx, sh.s) != nil {
		return false
	}
	if errors.Is(err, stopped) {
		return true
	}
	e, ok := sys.AsError(err)
	return ok && (e.Class == "executor" || e.Class == "provider" || e.Reason == "executor_round_limit" || e.Reason == "goal_unchanged")
}

// ---- findings ----

// contractPictureFinding is one difference between a picture and the Intent the review reports.
type contractPictureFinding struct {
	file, picture, path, quote, why string
}

// contractPictureItem is one picture conflict with what Kogen decided about it.
type contractPictureItem struct {
	finding      contractPictureFinding
	image        string // the opened picture's repository path
	evidenced    bool
	verdict      string
	confirmation *string
}

func parsePictureConflicts(v any) ([]contractPictureFinding, string) {
	list, ok := v.([]any)
	if !ok {
		return nil, "picture_conflicts must be a list"
	}
	var out []contractPictureFinding
	for _, raw := range list {
		m, ok := raw.(map[string]any)
		if !ok || !exactKeys(m, "file", "picture", "path", "quote", "why") {
			return nil, "a picture_conflicts item must be an object with exactly the fields file, picture, path, quote, why"
		}
		var f contractPictureFinding
		var ok1, ok2, ok3, ok4, ok5 bool
		f.file, ok1 = m["file"].(string)
		f.picture, ok2 = m["picture"].(string)
		f.path, ok3 = m["path"].(string)
		f.quote, ok4 = m["quote"].(string)
		f.why, ok5 = m["why"].(string)
		if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
			return nil, "a picture_conflicts item has a field of the wrong type"
		}
		out = append(out, f)
	}
	return out, ""
}

// pictureItem decides whether a picture conflict is evidenced: it names a picture the review
// opened, says what the picture shows and why, and either quotes nothing or quotes the named
// candidate file.
func (e contractEvidence) pictureItem(f contractPictureFinding, pictures *contractPictures) contractPictureItem {
	it := contractPictureItem{finding: f, image: pictures.openedImage(f.file)}
	if it.image == "" || strings.TrimSpace(f.picture) == "" || strings.TrimSpace(f.why) == "" {
		return it
	}
	if f.path == "" && f.quote == "" {
		it.evidenced = true
		return it
	}
	text, ok := e.expectations[f.path]
	if f.path == e.intentPath {
		text, ok = e.intent, true
	}
	it.evidenced = ok && normalizeWhitespace(f.quote) != "" && containsNormalized(text, f.quote)
	return it
}

func contractPictureBody(it contractPictureItem) string {
	nw := normalizeWhitespace
	body := fmt.Sprintf("%s | picture: %s", it.image, nw(it.finding.picture))
	if it.finding.quote != "" {
		body += fmt.Sprintf(" | quote: %s: %s", nw(it.finding.path), nw(it.finding.quote))
	}
	return body + " | why: " + nw(it.finding.why)
}

// contractPictureFindingLine is the confirmation input's line for picture conflict n.
func contractPictureFindingLine(n int, it contractPictureItem) string {
	return fmt.Sprintf("%d. picture conflict: %s", n, contractPictureBody(it))
}

func pictureHeadline(n int) string {
	return fmt.Sprintf("Design picture check: %d conflict(s) between an approved design picture and the Intent; nothing was published. "+
		"Make the Intent, its scenarios and its shows lines follow the picture, or list the difference in accepted_differences with an accepted decision ID from the omissions section of "+shapeKnowledgePath+". "+
		"Resubmitting this candidate unchanged is refused again.", n)
}

// applyPictureVerdicts gives each evidenced item its counted verdict, numbered from first, and
// returns the item lines of the confirmed ones.
func applyPictureVerdicts(items []contractPictureItem, first int, verdicts []contractVerdict) (lines []string) {
	counted := countedVerdicts(verdicts)
	n := first
	for i := range items {
		it := &items[i]
		if !it.evidenced {
			continue
		}
		v, ok := counted[n]
		n++
		if !ok {
			it.verdict = "refuted"
			continue
		}
		it.verdict = v.verdict
		why := v.why
		it.confirmation = &why
		if v.verdict == "confirmed" {
			lines = append(lines, fmt.Sprintf("- %s | confirmed: %s", contractPictureBody(*it), normalizeWhitespace(v.why)))
		}
	}
	return lines
}

func withPictureEvent(event map[string]any, items []contractPictureItem) map[string]any {
	if len(items) == 0 {
		return event
	}
	list := make([]any, len(items))
	for i, it := range items {
		var verdict, confirmation any
		if it.verdict != "" {
			verdict = it.verdict
		}
		if it.confirmation != nil {
			confirmation = *it.confirmation
		}
		list[i] = map[string]any{
			"file": it.finding.file, "picture": it.finding.picture, "path": it.finding.path, "quote": it.finding.quote,
			"why": it.finding.why, "evidenced": it.evidenced, "verdict": verdict, "confirmation": confirmation,
		}
	}
	event["picture_conflicts"] = list
	return event
}

// copyCitedImages gives the copy of the checkout at root the cited images, which are all of
// .kogen/local that its contract check needs.
func copyCitedImages(root, copyRoot string) error {
	cited, err := citedImages(root)
	if err != nil || len(cited) == 0 {
		return err
	}
	if err := os.MkdirAll(filepath.Join(copyRoot, citedDir), 0o755); err != nil {
		return err
	}
	for name := range cited {
		data, err := os.ReadFile(filepath.Join(root, citedDir, name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(copyRoot, citedDir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
