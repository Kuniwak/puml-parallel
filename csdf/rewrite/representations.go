package rewrite

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// GlueOf is the rendering glue of a language, "" for that of a diagram
// recording none, and the marker versions it reads.
type GlueOf func(language string) (rendering.Glue, []string, error)

// Only is the GlueOf giving g, reading reads, of every language: a run of
// one glue, as -evaluator-go names.
func Only(g rendering.Glue, reads []string) GlueOf {
	return func(string) (rendering.Glue, []string, error) { return g, reads, nil }
}

// RewriteThrough is source rewritten (Rewrite) through the glue glueOf
// gives of the language it records. A diagram declaring representations
// has each rewritten through the glue of the language that representation
// records, as csdfswitch prints it, and written back into source
// (csdf.Unswitch); a representation recording no language is a
// *rendering.Error (docs/REPRESENTATIONS.md, Other tools). The post mode
// of the diagram, one for all its representations, is the one it records
// and given, the one an option gives, nil for none, resolve to
// (core.RewritePostMode); one recording another than given is a
// *core.DirectiveConflict, and two representations recording different
// ones a *PostModeDisagreement. Each representation recording none is first
// given the line recording its mode, before @enduml: csdf.Unswitch writes
// back only the lines a representation holds.
func RewriteThrough(source string, glueOf GlueOf, given *core.PostMode) (string, error) {
	tree, err := csdf.ParseRepresentationsStep2("", source)
	if err != nil {
		return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
	}
	recorded := map[string]string{}
	for _, m := range cst.ElementsOf[*cst.PostModeSyntax](tree.Body) {
		recorded[m.Representation] = m.Mode
	}
	names := cst.Representations(tree)
	first := firstRecording(names, recorded)
	for _, name := range names {
		if m := recorded[name]; m != "" && m != recorded[first] {
			return "", &PostModeDisagreement{First: first, FirstMode: recorded[first], Other: name, OtherMode: m}
		}
	}
	mode, err := core.RewritePostMode(recorded[first], given)
	if err != nil {
		return "", err
	}
	if names == nil {
		return RewriteRepresentation(source, "", glueOf, mode)
	}
	out, err := recordPostModes(source, names, recorded, mode)
	if err != nil {
		return "", err
	}
	for _, name := range names {
		one, err := csdf.SwitchStep2("", out, name)
		if err != nil {
			return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
		}
		rewritten, err := RewriteRepresentation(one, name, glueOf, mode)
		if err != nil {
			return "", err
		}
		if out, err = csdf.Unswitch("", out, name, rewritten); err != nil {
			return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
		}
	}
	return out, nil
}

// RewriteRepresentation is source, a diagram of one representation, the
// representation name as csdfswitch prints it or, name "", a diagram
// declaring none, rewritten (Rewrite) through the glue glueOf gives of the
// language it records. A representation recording no language is a
// *rendering.Error: its language cannot be the one glue given, as that of
// a diagram declaring none is.
func RewriteRepresentation(source, name string, glueOf GlueOf, mode core.PostMode) (string, error) {
	language, err := RecordedLanguage(source)
	if err != nil {
		return "", &rendering.Error{Err: err}
	}
	if name != "" && language == "" {
		return "", &rendering.Error{Err: fmt.Errorf("the representation %s records no language; record it by ' %s %s LANG VERSION", name, cst.LanguageMarker, name)}
	}
	g, reads, err := glueOf(language)
	if err != nil {
		return "", err
	}
	return Rewrite(source, g, reads, mode)
}

// recordPostModes is source with a line ' CSDF-POST-MODE NAME MODE before
// its @enduml for each of the representations names recording no post
// mode, in their order, MODE mode.
func recordPostModes(source string, names []string, recorded map[string]string, mode core.PostMode) (string, error) {
	var lines []string
	for _, name := range names {
		if recorded[name] == "" {
			lines = append(lines, "' "+cst.PostModeMarker+" "+name+" "+mode.String())
		}
	}
	if len(lines) == 0 {
		return source, nil
	}
	at := strings.LastIndex(source, "@enduml")
	if at < 0 {
		return "", errors.New("rewrite.RewriteThrough: the diagram has no @enduml to record its post modes before")
	}
	at = strings.LastIndexByte(source[:at], '\n') + 1
	newline := "\n"
	if end := strings.IndexByte(source[at:], '\n'); end > 0 && source[at+end-1] == '\r' {
		newline = "\r\n"
	}
	return source[:at] + strings.Join(lines, newline) + newline + source[at:], nil
}

// firstRecording is the first of names recording a post mode, "", the
// diagram's own, for none.
func firstRecording(names []string, recorded map[string]string) string {
	for _, name := range names {
		if recorded[name] != "" {
			return name
		}
	}
	return ""
}

// PostModeDisagreement is two representations of one diagram recording
// different post modes: one diagram has one post mode
// (docs/DIRECTIVES.md).
type PostModeDisagreement struct {
	First, FirstMode, Other, OtherMode string
}

func (d *PostModeDisagreement) Error() string {
	return fmt.Sprintf("the representation %s records ' %s %s, but %s records %s; one diagram has one post mode", d.First, cst.PostModeMarker, d.FirstMode, d.Other, d.OtherMode)
}
