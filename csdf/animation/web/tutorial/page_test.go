package tutorial

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload/scripttest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial/tutorialtest"
)

func TestWriteTutorialCarriesAnAnimatorADiagramAndTheStepsWithTheirTextsRendered(t *testing.T) {
	// Setup
	path := tutorialtest.WriteScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "# 状態とは\n", "vm.puml": "x"})
	s, err := ReadScenario(path)
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]web.Page{"vm": {Title: "vm", SVG: []byte(`<svg id="drawing"></svg>`)}}
	var buf bytes.Buffer
	scripts, err := scripttest.Scripts(ScriptNames())()
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = WriteTutorial(&buf, s, "ja", pages, "csdftutor", web.Engine{WasmGz: []byte("ENGINE"), Glue: []byte("GLUE")}, scripts)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	html := buf.String()
	if !regexp.MustCompile(`(?s)<template data-animator="vm">.*<svg id="drawing"></svg>.*</template>`).MatchString(html) {
		t.Error("the page holds no animator of vm")
	}
	if !strings.Contains(html, `<script type="application/json" data-config="vm">{`) {
		t.Error("the page holds no config of vm")
	}
	if !strings.Contains(html, "<title>はじめて</title>") || !strings.Contains(html, `<html lang="ja">`) {
		t.Error("the page is not titled in its language")
	}
	m := regexp.MustCompile(`(?s)<script type="application/json" id="csdftutor-scenario">(.*?)</script>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatal("the page holds no scenario")
	}
	var got struct {
		Language string `json:"language"`
		Chapters []struct {
			Steps []struct {
				HTML    string            `json:"html"`
				Diagram string            `json:"diagram"`
				Actions []json.RawMessage `json:"actions"`
			} `json:"steps"`
		} `json:"chapters"`
	}
	if err := json.Unmarshal([]byte(m[1]), &got); err != nil {
		t.Fatal(err)
	}
	step := got.Chapters[0].Steps[0]
	if got.Language != "ja" || step.HTML != "<h1>状態とは</h1>\n" || step.Diagram != "vm" || len(step.Actions) != 2 {
		t.Errorf("scenario = %+v", got)
	}
}

func TestShownTextIsInTheLanguageOfThePageElseInEnglishElseInTheSourceLanguage(t *testing.T) {
	tests := map[string]struct {
		texts Texts
		lang  string
		want  string
	}{
		"in the language":     {texts: Texts{"ja": "a", "en": "b"}, lang: "ja", want: "ja"},
		"in English":          {texts: Texts{"ja": "a", "en": "b"}, lang: "fr", want: "en"},
		"in the source alone": {texts: Texts{"ja": "a"}, lang: "en", want: "ja"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := shownText(tc.texts, tc.lang, "ja")

			// Assert
			if got != tc.want {
				t.Errorf("shownText = %q, want %q", got, tc.want)
			}
		})
	}
}
