// Package rendersheet draws every diagram of the repository, those of
// examples and of the tutorial, by pumllayout's layout and the SVG
// renderers, as written and as csdfdecorate decorates it for the animator,
// and checks the drawings: by Go tests, for the faults layout.Check finds,
// and by a sheet, an HTML page of every drawing with what was checked of
// it, for a person to look at and judge (CSDF_RENDER_SHEET, sheet_test.go).
package rendersheet

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	csdfdecorate "github.com/Kuniwak/puml-parallel/v14/csdf/decorate"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/diagramtest"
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
// tmp.
func Collect(root, tmp string) ([]Entry, error) {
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
		out = append(out, Entry{Path: rel, Variant: "as written", Source: src, Include: relativeTo(rel, dir)})
		lang := LanguageOf(rel, src)
		dec := Entry{Path: rel, Variant: "decorated, " + lang}
		includes := filepath.Join(tmp, fmt.Sprintf("%03d", i))
		dec.Source, dec.Refused = decorate(path, lang, includes)
		dec.Include = relativeTo(rel, dir)
		out = append(out, dec)
	}
	return out, nil
}

// relativeTo reads the !include lines of the diagram read as name
// relative to dir, as PlantUML run in the diagram's directory does.
func relativeTo(name, dir string) state.Includer {
	files := state.FileIncluder(dir)
	return func(from, p string) (string, []byte, error) {
		if from == name {
			from = ""
		}
		return files(from, p)
	}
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

// decorate is the diagram at path decorated in lang, its local diagrams
// decorated under includes, as render.sh decorates one by csdfdecorate.
func decorate(path, lang, includes string) ([]byte, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return nil, err
	}
	w, ok := csdfdecorate.WordsOf(lang)
	if !ok {
		return nil, fmt.Errorf("no words for language %q", lang)
	}
	var out string
	err = tools.WithSpelling(csdfbmc.GlueCommand{}, cli.NewProcInout(), func(lift coreio.Lift, spell core.Spell) error {
		var locals map[string][]byte
		var err error
		out, locals, err = csdfdecorate.WithIncludes(src, coreio.FileIncluder(filepath.Dir(path)), coreio.FileIncluder, includes, lift, w, spell)
		if err != nil {
			return err
		}
		for target, local := range locals {
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(target, local, 0o644); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("csdfdecorate refuses it: %w", err)
	}
	return []byte(out), nil
}
