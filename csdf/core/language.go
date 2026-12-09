package core

import (
	"errors"
	"fmt"
)

// ResolveLanguage is the language a tool reads the clauses of a diagram
// in, by name: recorded is the one the diagram records by CSDF-LANGUAGE,
// nil for none, and given the one the glue given on the command line
// reads, "" for none. One of them alone is the language; both are the
// language when they agree, and a *LanguageConflict naming both when they
// do not. Neither is ErrNoLanguage: no language is implied (#437).
func ResolveLanguage(recorded *Language, given string) (string, error) {
	var fromDiagram, fromCLI *string
	if recorded != nil {
		fromDiagram = &recorded.Name
	}
	if given != "" {
		fromCLI = &given
	}
	name, err := ResolveDirective("CSDF-LANGUAGE", "the glue given", fromDiagram, fromCLI, "")
	var conflict *DirectiveConflict
	if errors.As(err, &conflict) {
		return "", &LanguageConflict{Conflict: conflict}
	}
	if err == nil && name == "" {
		return "", ErrNoLanguage
	}
	return name, err
}

// ErrNoLanguage is ResolveLanguage refusing a diagram recording no
// language, read with no glue given.
var ErrNoLanguage = errors.New("the diagram records no language, and no glue is given to read it in: give one glue, or record the language (csdflint -rewrite)")

// LanguageConflict is a diagram recording a language other than the one
// the glue given reads: Conflict is the conflict of CSDF-LANGUAGE and the
// glue given, which it wraps. Its own message is the one to show
// (usererr.UserFacing).
type LanguageConflict struct {
	Conflict *DirectiveConflict
}

func (c *LanguageConflict) Error() string {
	return fmt.Sprintf("the diagram records the language %s, but the glue given reads %s", c.Conflict.FromDiagram, c.Conflict.FromCLI)
}

// UserFacing marks the message of c as the one to show its reader.
func (c *LanguageConflict) UserFacing() {}

func (c *LanguageConflict) Unwrap() error {
	return c.Conflict
}
