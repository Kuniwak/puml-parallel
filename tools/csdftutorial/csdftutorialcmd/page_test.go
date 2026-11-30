package csdftutorialcmd

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/tools/replweb"
)

func TestWriteTutorialCarriesAnAnimatorADiagramAndTheStepsWithTheirTextsRendered(t *testing.T) {
	// Setup
	path := writeScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "# 状態とは\n", "vm.puml": "x"})
	s, err := ReadScenario(path)
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]replweb.Page{"vm": {Title: "vm", SVG: []byte(`<svg id="drawing"></svg>`)}}
	var buf bytes.Buffer

	// Execute
	err = WriteTutorial(&buf, s, pages, replweb.Kit{Engine: "ENGINE"})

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
		t.Error("the page is not titled in the source language")
	}
	m := regexp.MustCompile(`(?s)<script type="application/json" id="csdftutorial-scenario">(.*?)</script>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatal("the page holds no scenario")
	}
	var got struct {
		SourceLang string `json:"source_lang"`
		Chapters   []struct {
			Steps []struct {
				HTML    map[string]string `json:"html"`
				Diagram string            `json:"diagram"`
				Actions []json.RawMessage `json:"actions"`
			} `json:"steps"`
		} `json:"chapters"`
	}
	if err := json.Unmarshal([]byte(m[1]), &got); err != nil {
		t.Fatal(err)
	}
	step := got.Chapters[0].Steps[0]
	if got.SourceLang != "ja" || step.HTML["ja"] != "<h1>状態とは</h1>\n" || step.Diagram != "vm" || len(step.Actions) != 2 {
		t.Errorf("scenario = %+v", got)
	}
}
