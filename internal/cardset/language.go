package cardset

import (
	"encoding/json"
	"strings"

	"github.com/dp9v/erastack-game/web"
)

// Texts holds one text in several languages, by language code.
type Texts map[string]string

// unknownLanguage stands for the language of an old set that did not name one.
const unknownLanguage = "und"

var supported = func() map[string]string {
	var names map[string]string
	if err := json.Unmarshal(web.Languages, &names); err != nil {
		panic(err)
	}
	return names
}()

// legacyLanguage turns the free-text label of a version 1 set into a language
// code. Other labels are kept, so that such sets can still be played.
// The migration 002_languages.sql and web/src/sets.ts follow the same rules.
func legacyLanguage(label string) string {
	label = strings.TrimSpace(label)
	lower := strings.ToLower(label)
	base, _, _ := strings.Cut(lower, "-")
	for code, name := range supported {
		if base == code || lower == strings.ToLower(name) {
			return code
		}
	}
	if label == "" {
		return unknownLanguage
	}
	return label
}

// legacy tells whether the set is in a language that only version 1 allowed.
func (s *Set) legacy() bool {
	return len(s.Languages) == 1 && supported[s.Languages[0]] == ""
}
