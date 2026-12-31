package searchbus

import (
	"slices"
	"strings"
	"unicode"
)

// stopWords are words of a question that say nothing about what is being looked for.
var stopWords = wordSet(`
	a about after all also am an and any anything are as ask at be been before being
	but by can could did do does doing done down for from get got had has have having
	he her here hers him his how i if in into is it its just know last latest me mine
	more most my need next no not note notes now of off on one or our out over said
	say says she should show so some something still task tasks tell than that the
	their them then there these they thing things this those to told too up us was we
	were what when where which who whom why will with would yet you your
`)

func wordSet(s string) map[string]bool {
	set := make(map[string]bool)
	for _, w := range strings.Fields(s) {
		set[w] = true
	}
	return set
}

// keywords returns the words of a question worth matching. They hold only letters
// and digits.
func keywords(question string) []string {
	fields := strings.FieldsFunc(strings.ToLower(question), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	var words []string
	for _, w := range fields {
		if len([]rune(w)) < 2 || stopWords[w] {
			continue
		}
		// Matching is by the start of a word, so the singular finds both.
		if len(w) > 4 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
			w = strings.TrimSuffix(w, "s")
		}
		if !slices.Contains(words, w) && len(words) < maxKeywords {
			words = append(words, w)
		}
	}
	return words
}
