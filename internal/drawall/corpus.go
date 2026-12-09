// Package drawall is the sheet of every diagram of the repository, those
// of examples and of the tutorial, drawn by pumllayout's layout and the SVG
// renderers, as written and as csdfdecorate decorates it for the animator:
// an HTML page of every drawing with what layoutcheck.Check finds of
// it, for a person to look at and judge (CSDF_RENDER_SHEET, sheet_test.go).
package drawall

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	csdfdecorate "github.com/Kuniwak/puml-parallel/v14/csdf/decorate"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/internal/diagramtest"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
)

// Entry is a diagram to draw: the file, as written or decorated, its
// source and where its !include lines are read from. A diagram
// csdfdecorate refuses has no source and the reason.
type Entry struct {
	Path    string
	Variant string
	Source  []byte
	Include state.Includer
	Refused error
}

// Name tells e apart from the other entries.
func (e Entry) Name() string { return e.Path + " (" + e.Variant + ")" }

// Collect is every diagram under the repository at root, as written and
// decorated, the decorated local diagrams of a promotion written under
// tmp; the glues decorating them read their environment by getenv and
// write their diagnostics to stderr.
func Collect(root, tmp string, getenv func(string) string, stderr io.Writer) ([]Entry, error) {
	paths, err := diagramtest.CorpusDiagrams(root)
	if err != nil {
		return nil, err
	}
	slices.Sort(paths)
	var out []Entry
	for i, path := range paths {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil, err
		}
		rel = filepath.ToSlash(rel)
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		dir := filepath.Dir(path)
		out = append(out, Entry{Path: rel, Variant: "as written", Source: src, Include: state.MainFileIncluder(rel, dir)})
		out = append(out, decoratedEntries(path, rel, LanguageOf(rel, src), filepath.Join(tmp, fmt.Sprintf("%03d", i)), getenv, stderr)...)
	}
	return out, nil
}

// LanguageOf is the language a diagram is decorated in: that of the
// tutorial it is of, else Japanese for one that writes Japanese.
func LanguageOf(path string, src []byte) string {
	switch {
	case strings.HasPrefix(path, "docs/tutorial/ja/"):
		return "ja"
	case strings.HasPrefix(path, "docs/tutorial/en/"):
		return "en"
	}
	for _, r := range string(src) {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
			return "ja"
		}
	}
	return "en"
}

// decoratedEntries are the diagram at path, rel from the root, decorated
// in lang: once, or once in each representation it declares, as csdfswitch
// prints it; the decorated local diagrams of a promotion written under
// includes, by glues reading getenv and writing to stderr.
func decoratedEntries(path, rel, lang, includes string, getenv func(string) string, stderr io.Writer) []Entry {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return []Entry{{Path: rel, Variant: "decorated, " + lang, Refused: err}}
	}
	include := state.MainFileIncluder(rel, filepath.Dir(path))
	names, err := representations(path, src)
	if err != nil {
		return []Entry{{Path: rel, Variant: "decorated, " + lang, Refused: err}}
	}
	if len(names) == 0 {
		dec := Entry{Path: rel, Variant: "decorated, " + lang, Include: include}
		dec.Source, dec.Refused = decorate(path, src, lang, includes, getenv, stderr)
		return []Entry{dec}
	}
	var out []Entry
	for _, name := range names {
		dec := Entry{Path: rel, Variant: "decorated, " + lang + ", " + name, Include: include}
		switched, err := csdf.Switch(path, strings.NewReader(src), name)
		if err != nil {
			dec.Refused = err
		} else {
			dec.Source, dec.Refused = decorate(path, switched, lang, filepath.Join(includes, name), getenv, stderr)
		}
		out = append(out, dec)
	}
	return out
}

// representations are the representations the diagram src at path
// declares, none when it declares none; a diagram whose representations
// cannot be read is refused.
func representations(path, src string) ([]string, error) {
	tree, err := csdf.ParseRepresentations(path, strings.NewReader(src))
	if err != nil {
		return nil, err
	}
	return cst.Representations(tree), nil
}

// decorate is src, the diagram at path, decorated in lang, its local
// diagrams decorated under includes, as csdfdecorate decorates one, the
// markers of each language read through the glue the binary carries of it
// (gluelaunch.BundledGlueOf), which reads getenv and writes to stderr.
func decorate(path, src, lang, includes string, getenv func(string) string, stderr io.Writer) ([]byte, error) {
	w, ok := csdfdecorate.WordsOf(lang)
	if !ok {
		return nil, fmt.Errorf("no words for language %q", lang)
	}
	var out string
	err := gluelaunch.WithSpellingBy(gluelaunch.BundledGlueOf, getenv, stderr, func(lift coreio.Lift, spell core.Spell) error {
		var err error
		out, err = csdfdecorate.File(path, strings.NewReader(src), filepath.Dir(path), includes, lift, w, spell, csdfdecorate.WriteFile)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("csdfdecorate refuses it: %w", err)
	}
	return []byte(out), nil
}
