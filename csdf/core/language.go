package core

import "fmt"

// DefaultLanguage is the language of the clauses of a diagram recording
// none, read with no glue given: English, the natural-language glue's.
const DefaultLanguage = "en"

// ResolveLanguage is the language a tool reads the clauses of a diagram
// in, by name: recorded is the one the diagram records by CSDF-LANGUAGE,
// nil for none, and given the one the glue given on the command line
// reads, "" for none. One of them alone is the language; neither is
// DefaultLanguage; both are the language when they agree, and an error
// naming both when they do not.
func ResolveLanguage(recorded *Language, given string) (string, error) {
	switch {
	case recorded == nil && given == "":
		return DefaultLanguage, nil
	case given == "":
		return recorded.Name, nil
	case recorded == nil || recorded.Name == given:
		return given, nil
	}
	return "", fmt.Errorf("the diagram records the language %s, but the glue given reads %s", recorded.Name, given)
}
