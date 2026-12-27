package cardset

import (
	"encoding/json"

	"github.com/dp9v/erastack-game/web"
)

// Texts holds one text in several languages, by language code.
type Texts map[string]string

var supported = func() map[string]string {
	var names map[string]string
	if err := json.Unmarshal(web.Languages, &names); err != nil {
		panic(err)
	}
	return names
}()
