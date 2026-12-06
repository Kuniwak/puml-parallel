package rewrite

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/representation"
)

// RewriteRepresentations is source, a diagram declaring the
// representations of tree (csdf.ParseRepresentationsStep2), with each
// representation rewritten as Rewrite rewrites a diagram of one, through
// the glue of glues of the language it records, and written back
// (csdf.Unswitch); a representation recording no language, or one no glue
// of glues reads, is refused (representation.Glues.Of).
func RewriteRepresentations(file, source string, tree *csdf.SyntaxTree, glues representation.Glues) (string, error) {
	languages := csdf.RecordedLanguages(tree)
	out := source
	for _, name := range csdf.Representations(tree) {
		one, err := csdf.SwitchStep2(file, out, name)
		if err != nil {
			return "", err
		}
		g, err := glues.Of(name, languages[name])
		if err != nil {
			return "", err
		}
		rewritten, err := Rewrite(one, g, g.Reads())
		if err != nil {
			return "", err
		}
		if out, err = csdf.Unswitch(file, out, name, rewritten); err != nil {
			return "", err
		}
	}
	return out, nil
}
