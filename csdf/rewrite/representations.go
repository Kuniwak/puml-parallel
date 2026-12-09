package rewrite

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// GlueOf is the rendering glue of a language, "" for that of a diagram
// recording none, and the marker versions it reads.
type GlueOf func(language string) (rendering.Glue, []string, error)

// RewriteThrough is source rewritten (Rewrite) through the glue glueOf
// gives of the language it records. A diagram declaring representations
// has each rewritten through the glue of the language that representation
// records, as csdfswitch prints it, and written back into source
// (csdf.Unswitch); a representation recording no language is a
// *rendering.Error (docs/REPRESENTATIONS.md, Other tools).
func RewriteThrough(source string, glueOf GlueOf) (string, error) {
	tree, err := csdf.ParseRepresentationsStep2("", source)
	if err != nil {
		return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
	}
	names := cst.Representations(tree)
	if names == nil {
		return rewriteOne(source, glueOf, "")
	}
	out := source
	for _, name := range names {
		one, err := csdf.SwitchStep2("", out, name)
		if err != nil {
			return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
		}
		rewritten, err := rewriteOne(one, glueOf, name)
		if err != nil {
			return "", err
		}
		if out, err = csdf.Unswitch("", out, name, rewritten); err != nil {
			return "", fmt.Errorf("rewrite.RewriteThrough: %w", err)
		}
	}
	return out, nil
}

// rewriteOne is source, a diagram of one representation, of the
// representation name ("" for a diagram declaring none), rewritten through
// the glue glueOf gives of the language it records.
func rewriteOne(source string, glueOf GlueOf, name string) (string, error) {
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
	return Rewrite(source, g, reads)
}
