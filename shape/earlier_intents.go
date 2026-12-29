package shape

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// An external Shape session whose request and answers name no earlier Intent is told to leave
// earlier Intents closed. The native shaper and Refine are not.

// earlierIntentsClosed stands in such a session's first prompt for both passages that tell the
// shaper to search and update earlier Intents.
const earlierIntentsClosed = "Earlier Intents are history: do not open or update any file under another Intent's folder in `.kogen/intents/`, nor the step and helper files listed under its `Acceptance:`, neither to learn their form, which is stated here, nor to look for assertions. Nothing runs their scenarios. Behaviour this change alters must be covered by the repository's own tests in this change: name each such test under `## Tests`."

// closedShaperInstructions is ShaperInstructions with the search passage replaced and the
// sentence about earlier acceptance tests made false by a removal left out.
func closedShaperInstructions() string {
	s := replacePassage(ShaperInstructions(),
		"When the requested change removes or changes behavior, before you submit search every earlier Intent's",
		"cite an earlier Intent by its slug when you only refer to it.",
		earlierIntentsClosed)
	return replacePassage(s,
		" Earlier Intents' acceptance tests made false by a removal",
		"protected-edit allowance and retirement path.",
		"")
}

// replacePassage replaces the text from the start of from through the end of through. Both are
// parts of an embedded prompt, so a missing one is a programming error.
func replacePassage(text, from, through, with string) string {
	before, rest, found := strings.Cut(text, from)
	_, after, ended := strings.Cut(rest, through)
	if !found || !ended {
		panic("shape: the prompt has no passage from " + from + " through " + through)
	}
	return before + with + after
}

// namesEarlierIntent reports whether the request or a resolved answer holds, as a whole name,
// the folder name of another Intent or a path listed under its Acceptance section. A path of a
// file in its folder holds the folder name.
func namesEarlierIntent(root, slug, request string, rounds []map[string]any) (bool, error) {
	entries, err := os.ReadDir(filepath.Join(root, ".kogen", "intents"))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	names, err := removedIdentifierFiles(root, slug)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.IsDir() && e.Name() != slug {
			names = append(names, e.Name())
		}
	}
	for _, text := range literalSources(request, rounds) {
		for _, name := range names {
			if holdsWholeName(text, name) {
				return true, nil
			}
		}
	}
	return false, nil
}

// holdsWholeName reports whether text holds name other than as a part of a longer name. A "/"
// ends a name, and so does a "." that no further name character follows or precedes.
func holdsWholeName(text, name string) bool {
	inName := func(r rune) bool {
		return r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
	}
	for off := 0; off < len(text); {
		i := strings.Index(text[off:], name)
		if i < 0 {
			return false
		}
		start := off + i
		before, _ := utf8.DecodeLastRuneInString(strings.TrimSuffix(text[:start], "."))
		after, _ := utf8.DecodeRuneInString(strings.TrimPrefix(text[start+len(name):], "."))
		if !inName(before) && !inName(after) {
			return true
		}
		off = start + 1
	}
	return false
}
