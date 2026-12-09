package rewrite

import (
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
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
// *rendering.Error (docs/REPRESENTATIONS.md, Other tools).
func RewriteThrough(r io.Reader, glueOf GlueOf) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
	}
	source := string(raw)
	tree, err := csdf.ParseRepresentationsStep2("", strings.NewReader(source))
	if err != nil {
		return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
	}
	names := cst.Representations(tree)
	if names == nil {
		return RewriteRepresentation(strings.NewReader(source), "", glueOf)
	}
	out := source
	for _, name := range names {
		one, err := csdf.SwitchStep2("", strings.NewReader(out), name)
		if err != nil {
			return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
		}
		rewritten, err := RewriteRepresentation(strings.NewReader(one), name, glueOf)
		if err != nil {
			return "", err
		}
		if out, err = csdf.Unswitch("", strings.NewReader(out), name, strings.NewReader(rewritten)); err != nil {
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
func RewriteRepresentation(r io.Reader, name string, glueOf GlueOf) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("rewrite.RewriteRepresentation: %w", err)
	}
	source := string(raw)
	language, err := RecordedLanguage(strings.NewReader(source))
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
	return Rewrite(strings.NewReader(source), g, reads)
}
