package csdftutorialcmd

import (
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"maps"
	"slices"
	"strings"
	"text/template"

	"github.com/Kuniwak/puml-parallel/v9/tools/replweb"
	"github.com/Kuniwak/puml-parallel/v9/version"
)

//go:embed assets/tutorial.html.tmpl assets/tutorial.css assets/tutorial.js assets/messages.js
var assets embed.FS

// shownScenario is the scenario as the page's script reads it: every text
// of a step rendered as HTML by its language.
type shownScenario struct {
	Title      Texts          `json:"title"`
	SourceLang string         `json:"source_lang"`
	Chapters   []shownChapter `json:"chapters"`
}

type shownChapter struct {
	Title Texts       `json:"title"`
	Steps []shownStep `json:"steps"`
}

type shownStep struct {
	HTML     Texts           `json:"html"`
	Diagram  string          `json:"diagram"`
	View     string          `json:"view,omitempty"`
	UI       json.RawMessage `json:"ui,omitempty"`
	Actions  []Action        `json:"actions,omitempty"`
	Emphasis json.RawMessage `json:"emphasis,omitempty"`
	Focus    json.RawMessage `json:"focus,omitempty"`
}

// animatorData is one animator of the page: its diagram's name, its parts
// and its config.
type animatorData struct {
	Name, HTML, Config string
}

// pageData fills tutorial.html.tmpl; every field is put in as it is, so
// each is HTML already or text a <script> or <style> holds.
type pageData struct {
	replweb.Kit
	Lang, Generator, Title, Scenario, TutorialCSS, TutorialMessages, TutorialScript string
	Animators                                                                       []animatorData
}

// WriteTutorial writes the tutorial s as one HTML file that needs nothing
// but a browser: an animator of each diagram, of its page in pages, by its
// name, and the steps, each text rendered as HTML, the kit of the
// animators carried once.
func WriteTutorial(w io.Writer, s *Scenario, pages map[string]replweb.Page, kit replweb.Kit) error {
	shown, err := shownOf(s)
	if err != nil {
		return fmt.Errorf("csdftutorialcmd.WriteTutorial: %w", err)
	}
	// json.Marshal writes <, > and & as \u escapes, so no </script> ends
	// the scenario early.
	encoded, err := json.Marshal(shown)
	if err != nil {
		return fmt.Errorf("csdftutorialcmd.WriteTutorial: %w", err)
	}
	data := pageData{
		Kit:       kit,
		Lang:      html.EscapeString(s.SourceLang),
		Generator: html.EscapeString("csdftutorial " + version.Version),
		Title:     html.EscapeString(s.Title[s.SourceLang]),
		Scenario:  string(encoded),
	}
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		config, err := replweb.ConfigOf(pages[name])
		if err != nil {
			return fmt.Errorf("csdftutorialcmd.WriteTutorial: %s: %w", name, err)
		}
		var parts strings.Builder
		if err := replweb.WriteAnimator(&parts, pages[name]); err != nil {
			return fmt.Errorf("csdftutorialcmd.WriteTutorial: %s: %w", name, err)
		}
		data.Animators = append(data.Animators, animatorData{Name: html.EscapeString(name), HTML: parts.String(), Config: string(config)})
	}
	for path, field := range map[string]*string{
		"assets/tutorial.css": &data.TutorialCSS,
		"assets/messages.js":  &data.TutorialMessages,
		"assets/tutorial.js":  &data.TutorialScript,
	} {
		bs, err := assets.ReadFile(path)
		if err != nil {
			return fmt.Errorf("csdftutorialcmd.WriteTutorial: %w", err)
		}
		*field = string(bs)
	}
	tmpl, err := template.ParseFS(assets, "assets/tutorial.html.tmpl")
	if err != nil {
		return fmt.Errorf("csdftutorialcmd.WriteTutorial: %w", err)
	}
	return tmpl.Execute(w, data)
}

// shownOf is s with the text of each step rendered.
func shownOf(s *Scenario) (shownScenario, error) {
	out := shownScenario{Title: s.Title, SourceLang: s.SourceLang, Chapters: []shownChapter{}}
	for c, ch := range s.Chapters {
		sc := shownChapter{Title: ch.Title, Steps: []shownStep{}}
		for i, st := range ch.Steps {
			texts := Texts{}
			for lang := range st.Text {
				rendered, err := renderMarkdown(s.Texts[TextKey{c, i, lang}])
				if err != nil {
					return shownScenario{}, fmt.Errorf("chapter %d, step %d: the text in %s: %w", c+1, i+1, lang, err)
				}
				texts[lang] = rendered
			}
			sc.Steps = append(sc.Steps, shownStep{
				HTML: texts, Diagram: st.Diagram, View: st.View, UI: st.UI, Actions: st.Actions, Emphasis: st.Emphasis, Focus: st.Focus,
			})
		}
		out.Chapters = append(out.Chapters, sc)
	}
	return out, nil
}
