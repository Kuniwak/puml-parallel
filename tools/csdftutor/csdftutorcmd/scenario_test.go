package csdftutorcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeScenario writes files, by their paths, into a new directory and
// answers the path of scenario.json there.
func writeScenario(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "scenario.json")
}

const oneStep = `{
  "title": {"ja": "はじめて"},
  "source_lang": "ja",
  "diagrams": {"vm": "vm.puml"},
  "chapters": [{"title": {"ja": "状態"}, "steps": [
    {"text": {"ja": "1.md"}, "diagram": "vm", "view": "source",
     "actions": [{"op": "enter", "values": []}, {"op": "choose", "event": "coin"}],
     "emphasis": {"states": ["idle"]}, "ui": {"hide": ["save"]}}
  ]}]
}`

func TestReadScenarioReadsTheStepsAndTheirTextsRelativeToIt(t *testing.T) {
	// Setup
	path := writeScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "# 状態とは\n", "vm.puml": "x"})

	// Execute
	s, err := ReadScenario(path)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	step := s.Chapters[0].Steps[0]
	if step.Diagram != "vm" || step.View != "source" || len(step.Actions) != 2 || string(step.Emphasis) != `{"states": ["idle"]}` {
		t.Errorf("step = %+v", step)
	}
	if got := s.Diagrams["vm"]; got != (DiagramFiles{Formal: filepath.Join(filepath.Dir(path), "vm.puml")}) {
		t.Errorf("diagram vm = %+v", got)
	}
	if got := s.Texts[TextKey{0, 0, "ja"}]; got != "# 状態とは\n" {
		t.Errorf("text = %q", got)
	}
}

func TestReadScenarioRefusesWhatItCannotTake(t *testing.T) {
	tests := map[string]struct {
		scenario string
		files    map[string]string
		want     string
	}{
		"an unknown field": {
			scenario: strings.Replace(oneStep, `"view": "source"`, `"veiw": "source"`, 1),
			want:     `unknown field "veiw"`,
		},
		"an unknown diagram": {
			scenario: strings.Replace(oneStep, `"diagram": "vm"`, `"diagram": "vn"`, 1),
			want:     `chapter 1, step 1: no diagram "vn": vm`,
		},
		"a text of no file": {
			scenario: strings.Replace(oneStep, `"1.md"`, `"2.md"`, 1),
			want:     `chapter 1, step 1: cannot read the text in ja`,
		},
		"a step with no text in the source language": {
			scenario: strings.Replace(oneStep, `{"ja": "1.md"}`, `{"en": "1.md"}`, 1),
			want:     `chapter 1, step 1: no text in ja, the source language`,
		},
		"a language with no messages": {
			scenario: strings.Replace(oneStep, `{"ja": "1.md"}`, `{"ja": "1.md", "fr": "1.md"}`, 1),
			want:     `chapter 1, step 1: unknown language "fr" (want en or ja)`,
		},
		"a chapter with no title in the source language": {
			scenario: strings.Replace(oneStep, `{"ja": "状態"}`, `{"en": "States"}`, 1),
			want:     `chapter 1: no title in ja, the source language`,
		},
		"an unknown view": {
			scenario: strings.Replace(oneStep, `"view": "source"`, `"view": "graph"`, 1),
			want:     `chapter 1, step 1: no view "graph" (want diagram, source or table)`,
		},
		"an unknown action": {
			scenario: strings.Replace(oneStep, `"op": "enter"`, `"op": "type"`, 1),
			want:     `chapter 1, step 1, action 1: no op "type" (want enter, choose, back, toStart or reset)`,
		},
		"a choice of no event": {
			scenario: strings.Replace(oneStep, `"event": "coin"`, `"dst": "paid"`, 1),
			want:     `chapter 1, step 1, action 2: choose needs an event`,
		},
		"a step with no diagram": {
			scenario: strings.Replace(oneStep, `"diagram": "vm", `, ``, 1),
			want:     `chapter 1, step 1: no diagram "": vm`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			path := writeScenario(t, map[string]string{"scenario.json": tt.scenario, "1.md": "", "vm.puml": "x"})

			// Execute
			_, err := ReadScenario(path)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want one saying %q", err, tt.want)
			}
		})
	}
}

func TestReadScenarioReadsATwinRelativeToIt(t *testing.T) {
	// Setup
	scenario := strings.Replace(oneStep, `"diagrams": {"vm": "vm.puml"}`, `"diagrams": {"vm": {"formal": "vm_formal.puml", "prose": "vm_ja.puml", "checks": "checks.py"}}`, 1)
	path := writeScenario(t, map[string]string{"scenario.json": scenario, "1.md": ""})

	// Execute
	s, err := ReadScenario(path)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	if got, want := s.Diagrams["vm"], (DiagramFiles{Formal: filepath.Join(dir, "vm_formal.puml"), Prose: filepath.Join(dir, "vm_ja.puml"), Checks: filepath.Join(dir, "checks.py")}); got != want {
		t.Errorf("diagram vm = %+v, want %+v", got, want)
	}
}

func TestReadScenarioRefusesATwinWithoutItsFormalFile(t *testing.T) {
	// Setup
	scenario := strings.Replace(oneStep, `"diagrams": {"vm": "vm.puml"}`, `"diagrams": {"vm": {"prose": "vm_ja.puml"}}`, 1)
	path := writeScenario(t, map[string]string{"scenario.json": scenario, "1.md": ""})

	// Execute
	_, err := ReadScenario(path)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "formal") {
		t.Errorf("err = %v, want one asking for the formal file", err)
	}
}
