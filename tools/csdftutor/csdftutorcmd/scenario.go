package csdftutorcmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
)

// Scenario is a tutorial as its scenario file writes it: its title, the
// language its texts are first written in (SourceLang), the diagrams its
// steps show by their names, and its chapters. Every text is given by the
// language it is written in. Diagrams holds the files of each diagram read
// relative to the scenario file, and Texts the Markdown of each step.
type Scenario struct {
	Title      Texts                   `json:"title"`
	SourceLang string                  `json:"source_lang"`
	Diagrams   map[string]DiagramFiles `json:"diagrams"`
	Chapters   []Chapter               `json:"chapters"`
	Texts      map[TextKey]string      `json:"-"`
}

// Texts are a text by the language it is written in.
type Texts map[string]string

// DiagramFiles are the files of a diagram: Formal, the diagram the
// animator explores; Prose, when the diagram is a twin, the same diagram
// with its clauses written for people, line for line, which the animator
// draws and whose clauses it shows; and Checks, the checks module the
// animator suggests values with, csdfbmc.python_glue reading the clauses
// of Formal with it. A scenario writes the path of a diagram alone, or
// {"formal": ..., "prose": ..., "checks": ...}.
type DiagramFiles struct {
	Formal string `json:"formal"`
	Prose  string `json:"prose,omitempty"`
	Checks string `json:"checks,omitempty"`
}

// UnmarshalJSON reads the files of a diagram from a path or an object.
func (f *DiagramFiles) UnmarshalJSON(bs []byte) error {
	var path string
	if err := json.Unmarshal(bs, &path); err == nil {
		*f = DiagramFiles{Formal: path}
		return nil
	}
	type plain DiagramFiles
	dec := json.NewDecoder(bytes.NewReader(bs))
	dec.DisallowUnknownFields()
	var p plain
	if err := dec.Decode(&p); err != nil {
		return err
	}
	if p.Formal == "" {
		return fmt.Errorf("a diagram needs its formal file")
	}
	*f = DiagramFiles(p)
	return nil
}

// Chapter is a chapter of the tutorial: its title and its steps.
type Chapter struct {
	Title Texts  `json:"title"`
	Steps []Step `json:"steps"`
}

// Step is a step of the tutorial: the Markdown file of its text by
// language, the diagram it shows, and what the animator of the diagram
// is made to show on entering it. Its session is started again and walked
// by the actions of every step of the chapter from the first in a row
// showing the same diagram up to it; UI, View, Emphasis and Focus are the
// animator's setUI, setView, emphasize and focus, of this step alone.
type Step struct {
	Text     Texts           `json:"text"`
	Diagram  string          `json:"diagram"`
	View     string          `json:"view,omitempty"`
	UI       json.RawMessage `json:"ui,omitempty"`
	Actions  []Action        `json:"actions,omitempty"`
	Emphasis json.RawMessage `json:"emphasis,omitempty"`
	Focus    json.RawMessage `json:"focus,omitempty"`
}

// Action is a call of the animator's: Op names it, and the rest are its
// arguments, as the animator takes them.
type Action struct {
	Op     string            `json:"op"`
	Values []json.RawMessage `json:"values,omitempty"`
	Event  string            `json:"event,omitempty"`
	Src    string            `json:"src,omitempty"`
	Dst    string            `json:"dst,omitempty"`
}

// TextKey is the step Step of the chapter Chapter, from 0, in Lang.
type TextKey struct {
	Chapter, Step int
	Lang          string
}

// views and ops are the views and the actions of an animator a step names.
var (
	views = []string{"diagram", "source", "table"}
	ops   = []string{"enter", "choose", "back", "toStart", "reset"}
)

// ReadScenario reads the scenario file path and the texts it names, and
// refuses one that names what it has not, or that the tutorial cannot
// show, saying where.
func ReadScenario(path string) (*Scenario, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read the scenario: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var s Scenario
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	dir := filepath.Dir(path)
	if err := s.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for name, files := range s.Diagrams {
		files.Formal = filepath.Join(dir, files.Formal)
		if files.Prose != "" {
			files.Prose = filepath.Join(dir, files.Prose)
		}
		if files.Checks != "" {
			files.Checks = filepath.Join(dir, files.Checks)
		}
		s.Diagrams[name] = files
	}
	s.Texts = map[TextKey]string{}
	for c, ch := range s.Chapters {
		for i, st := range ch.Steps {
			for lang, file := range st.Text {
				bs, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					return nil, fmt.Errorf("%s: chapter %d, step %d: cannot read the text in %s: %w", path, c+1, i+1, lang, err)
				}
				s.Texts[TextKey{c, i, lang}] = string(bs)
			}
		}
	}
	return &s, nil
}

func (s *Scenario) check() error {
	if err := checkTexts(s.Title, s.SourceLang, "title"); err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(s.Diagrams))
	for c, ch := range s.Chapters {
		if err := checkTexts(ch.Title, s.SourceLang, "title"); err != nil {
			return fmt.Errorf("chapter %d: %w", c+1, err)
		}
		for i, st := range ch.Steps {
			if err := st.check(s.SourceLang, names); err != nil {
				return fmt.Errorf("chapter %d, step %d%w", c+1, i+1, err)
			}
		}
	}
	return nil
}

// check refuses st, saying why after a colon, or after the action it is
// of.
func (st Step) check(sourceLang string, diagrams []string) error {
	if err := checkTexts(st.Text, sourceLang, "text"); err != nil {
		return fmt.Errorf(": %w", err)
	}
	if !slices.Contains(diagrams, st.Diagram) {
		return fmt.Errorf(": no diagram %q: %s", st.Diagram, strings.Join(diagrams, ", "))
	}
	if st.View != "" && !slices.Contains(views, st.View) {
		return fmt.Errorf(": no view %q (want %s)", st.View, orList(views))
	}
	for k, a := range st.Actions {
		if !slices.Contains(ops, a.Op) {
			return fmt.Errorf(", action %d: no op %q (want %s)", k+1, a.Op, orList(ops))
		}
		if a.Op == "choose" && a.Event == "" {
			return fmt.Errorf(", action %d: choose needs an event", k+1)
		}
	}
	return nil
}

// checkTexts refuses texts, the what of a part, written in a language with
// no messages or not in sourceLang.
func checkTexts(texts Texts, sourceLang, what string) error {
	langs := animation.Languages()
	for _, lang := range slices.Sorted(maps.Keys(texts)) {
		if _, ok := animation.PhrasesOf(lang); !ok {
			return fmt.Errorf("unknown language %q (want %s)", lang, strings.Join(langs, " or "))
		}
	}
	if _, ok := texts[sourceLang]; !ok {
		return fmt.Errorf("no %s in %s, the source language", what, sourceLang)
	}
	return nil
}

// orList is words joined as "a, b or c".
func orList(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}
