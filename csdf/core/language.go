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
	var fromDiagram, fromCLI *string
	if recorded != nil {
		fromDiagram = &recorded.Name
	}
	if given != "" {
		fromCLI = &given
	}
	name, err := ResolveDirective("CSDF-LANGUAGE", "the glue given", fromDiagram, fromCLI, DefaultLanguage)
	if err != nil {
		return "", fmt.Errorf("the diagram records the language %s, but the glue given reads %s", recorded.Name, given)
	}
	return name, nil
}
