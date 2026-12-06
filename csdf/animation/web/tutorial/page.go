package tutorial

import (
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing/fstest"
	"text/template"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

//go:embed assets/tutorial.html.tmpl assets/tutorial.css assets/*.ts
var assets embed.FS

// ScriptNames are the names of the scripts a tutorial reads of the
// scripts it is given (WriteTutorial): those of its animators and its own.
var ScriptNames = append(append([]string{}, web.ScriptNames...), "tutorial.js", "tutorial_messages.js")

// ScriptSources are the TypeScript of the scripts of a tutorial, which
// one tsc compiles: package web's, which its animators run, and its own
// (tutorial.ts and tutorial_messages.ts), which use package web's types.
func ScriptSources() fs.FS {
	sources := fstest.MapFS{}
	own, err := fs.Sub(assets, "assets")
	if err != nil {
		panic(fmt.Sprintf("tutorial.ScriptSources: %v", err))
	}
	for _, from := range []fs.FS{web.ScriptSources(), own} {
		err := fs.WalkDir(from, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := fs.ReadFile(from, path)
			if err != nil {
				return err
			}
			sources[path] = &fstest.MapFile{Data: data}
			return nil
		})
		if err != nil {
			panic(fmt.Sprintf("tutorial.ScriptSources: %v", err))
		}
	}
	return sources
}

// shownScenario is the scenario as the page's script reads it, in the
// language of the page: each title and text in it, else in English, else
// in the source language (shownText), a text rendered as HTML.
type shownScenario struct {
	Title    string         `json:"title"`
	Language string         `json:"language"`
	Chapters []shownChapter `json:"chapters"`
}

type shownChapter struct {
	Title string      `json:"title"`
	Steps []shownStep `json:"steps"`
}

type shownStep struct {
	HTML     string          `json:"html"`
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
	web.Kit
	Lang, Generator, Title, Scenario, TutorialCSS, TutorialMessages, TutorialScript string
	Animators                                                                       []animatorData
}

// WriteTutorial writes the tutorial s in the language lang as one HTML
// file that needs nothing but a browser: an animator of each diagram, of
// its page in pages, by its name, and the steps, each text rendered as
// HTML, and the kit of the animators, of engine and scripts, carried once
// with the tutorial's own scripts: scripts are those ScriptSources
// compiles, by their names (ScriptNames).
func WriteTutorial(w io.Writer, s *Scenario, lang string, pages map[string]web.Page, engine web.Engine, scripts fs.FS) error {
	kit, err := web.KitOf(engine, scripts)
	if err != nil {
		return fmt.Errorf("tutorial.WriteTutorial: %w", err)
	}
	shown, err := shownOf(s, lang)
	if err != nil {
		return fmt.Errorf("tutorial.WriteTutorial: %w", err)
	}
	// json.Marshal writes <, > and & as \u escapes, so no </script> ends
	// the scenario early.
	encoded, err := json.Marshal(shown)
	if err != nil {
		return fmt.Errorf("tutorial.WriteTutorial: %w", err)
	}
	data := pageData{
		Kit:       kit,
		Lang:      html.EscapeString(lang),
		Generator: html.EscapeString("csdftutor " + version.Version),
		Title:     html.EscapeString(shown.Title),
		Scenario:  string(encoded),
	}
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		page := pages[name]
		page.Language = lang
		config, err := web.ConfigOf(page)
		if err != nil {
			return fmt.Errorf("tutorial.WriteTutorial: %s: %w", name, err)
		}
		var parts strings.Builder
		if err := web.WriteAnimator(&parts, page); err != nil {
			return fmt.Errorf("tutorial.WriteTutorial: %s: %w", name, err)
		}
		data.Animators = append(data.Animators, animatorData{Name: html.EscapeString(name), HTML: parts.String(), Config: string(config)})
	}
	css, err := assets.ReadFile("assets/tutorial.css")
	if err != nil {
		return fmt.Errorf("tutorial.WriteTutorial: %w", err)
	}
	data.TutorialCSS = string(css)
	for path, field := range map[string]*string{
		"tutorial_messages.js": &data.TutorialMessages,
		"tutorial.js":          &data.TutorialScript,
	} {
		bs, err := fs.ReadFile(scripts, path)
		if err != nil {
			return fmt.Errorf("tutorial.WriteTutorial: %w", err)
		}
		*field = string(bs)
	}
	tmpl, err := template.ParseFS(assets, "assets/tutorial.html.tmpl")
	if err != nil {
		return fmt.Errorf("tutorial.WriteTutorial: %w", err)
	}
	return tmpl.Execute(w, data)
}

// shownOf is s in the language lang, the text of each step rendered.
func shownOf(s *Scenario, lang string) (shownScenario, error) {
	out := shownScenario{Title: s.Title[shownText(s.Title, lang, s.SourceLang)], Language: lang, Chapters: []shownChapter{}}
	for c, ch := range s.Chapters {
		sc := shownChapter{Title: ch.Title[shownText(ch.Title, lang, s.SourceLang)], Steps: []shownStep{}}
		for i, st := range ch.Steps {
			written := shownText(st.Text, lang, s.SourceLang)
			rendered, err := renderMarkdown(s.Texts[TextKey{c, i, written}])
			if err != nil {
				return shownScenario{}, fmt.Errorf("chapter %d, step %d: the text in %s: %w", c+1, i+1, written, err)
			}
			sc.Steps = append(sc.Steps, shownStep{
				HTML: rendered, Diagram: st.Diagram, View: st.View, UI: st.UI, Actions: st.Actions, Emphasis: st.Emphasis, Focus: st.Focus,
			})
		}
		out.Chapters = append(out.Chapters, sc)
	}
	return out, nil
}

// shownText is the language a text of texts is shown in on a page in lang:
// lang, else English, else source, in which a text is always written.
func shownText(texts Texts, lang, source string) string {
	for _, l := range []string{lang, "en"} {
		if _, ok := texts[l]; ok {
			return l
		}
	}
	return source
}
