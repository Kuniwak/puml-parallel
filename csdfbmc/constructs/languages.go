package constructs

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// LanguagesJSON is languages.json: the punctuation of each natural
// language whose templates the table gives, by marker version.
//
//go:embed languages.json
var LanguagesJSON []byte

// Punctuation is a natural language's punctuation in a marker version
// (csdfbmc.nl_glue.Punctuation): the pairs enclosing a marker, an atom in
// a form, a conjunction within a form, a name and a list; the words
// joining a conjunction's items, a list's items and alternative names; and
// the phrase of a binding of a hole {0} to a TERM {1}, empty in a version
// that spells none.
type Punctuation struct {
	Marker      [2]string `json:"marker"`
	Atom        [2]string `json:"atom"`
	Group       [2]string `json:"group"`
	Name        [2]string `json:"name"`
	List        [2]string `json:"list"`
	Conjunction string    `json:"conjunction"`
	Separator   string    `json:"separator"`
	Alternative string    `json:"alternative"`
	Binding     string    `json:"binding"`
}

// Languages is the punctuation of each natural language, by marker
// version and then by language.
var Languages = sync.OnceValue(func() map[string]map[string]Punctuation {
	var languages map[string]map[string]Punctuation
	if err := json.Unmarshal(LanguagesJSON, &languages); err != nil {
		panic(fmt.Sprintf("constructs: languages.json: %v", err))
	}
	return languages
})
