package protocol

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// languageName is the grammar of a language wherever it is read.
var languageName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidLanguage refuses a language not of the grammar [a-z0-9][a-z0-9-]*.
func ValidLanguage(language string) error {
	if !languageName.MatchString(language) {
		return fmt.Errorf("the language %q is not of the grammar [a-z0-9][a-z0-9-]*", language)
	}
	return nil
}

// Lines are the command lines of glues by their language, as the words
// LANG=CMD of -evaluator and -prover give them (docs/GLUE_COMMANDS.md,
// Naming a glue).
type Lines map[string]string

// Give puts in l the glue word gives, LANG=CMD: a word with no language
// or no command line, a language not of the grammar and a language given
// a glue twice are refused.
func (l *Lines) Give(word string) error {
	lang, line, ok := strings.Cut(word, "=")
	if !ok || line == "" {
		return fmt.Errorf("want LANG=CMD, the language of the glue and its command line, got %q", word)
	}
	if err := ValidLanguage(lang); err != nil {
		return err
	}
	if _, ok := (*l)[lang]; ok {
		return fmt.Errorf("a glue of %s is given twice: give one glue of each language", lang)
	}
	if *l == nil {
		*l = Lines{}
	}
	(*l)[lang] = line
	return nil
}

// Languages are the languages of l in order.
func (l Lines) Languages() []string {
	langs := make([]string, 0, len(l))
	for lang := range l {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}

// Words are the words LANG=CMD Give reads l from, in the order of their
// languages.
func (l Lines) Words() []string {
	words := make([]string, 0, len(l))
	for _, lang := range l.Languages() {
		words = append(words, lang+"="+l[lang])
	}
	return words
}
