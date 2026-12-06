package core

import "fmt"

// ResolveDirective is the value of a setting that a diagram may give by
// the directive named directive, and a command line by the option named
// option: fromDiagram and fromCLI are the values they give, nil for none.
// One of them alone is the value; neither is def; both are the value when
// they agree, and a *DirectiveConflict when they do not.
func ResolveDirective(directive, option string, fromDiagram, fromCLI *string, def string) (string, error) {
	switch {
	case fromDiagram == nil && fromCLI == nil:
		return def, nil
	case fromCLI == nil:
		return *fromDiagram, nil
	case fromDiagram == nil || *fromDiagram == *fromCLI:
		return *fromCLI, nil
	}
	return "", &DirectiveConflict{Directive: directive, Option: option, FromDiagram: *fromDiagram, FromCLI: *fromCLI}
}

// DirectiveConflict is a diagram giving the directive Directive the value
// FromDiagram where the command line gives the option Option FromCLI.
type DirectiveConflict struct {
	Directive, Option    string
	FromDiagram, FromCLI string
}

func (c *DirectiveConflict) Error() string {
	return fmt.Sprintf("the diagram gives ' %s %s, but %s gives %s", c.Directive, c.FromDiagram, c.Option, c.FromCLI)
}
