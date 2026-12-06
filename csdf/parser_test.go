package csdf

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestParseValidExamples parses the diagrams of the tests and the examples
// for people alike.
func TestParseValidExamples(t *testing.T) {
	for _, examplesDir := range []string{"testdata/valid", "../examples/csdfparallel"} {
		files, err := os.ReadDir(examplesDir)
		if err != nil {
			t.Fatalf("Failed to read examples directory: %v", err)
		}

		for _, file := range files {
			if filepath.Ext(file.Name()) != ".puml" {
				continue
			}
			t.Run(filepath.Join(examplesDir, file.Name()), func(t *testing.T) {
				filePath := filepath.Join(examplesDir, file.Name())
				content, err := os.ReadFile(filePath)
				if err != nil {
					t.Fatalf("Failed to read file %s: %v", filePath, err)
				}

				parser := newParser(string(content))
				diagram, err := parser.parse()

				if err != nil {
					t.Errorf("Parse error for %s: %v", file.Name(), err)
					return
				}

				if diagram == nil {
					t.Errorf("Parser returned nil diagram for %s", file.Name())
					return
				}

				// Verify basic structure
				if len(diagram.States) == 0 {
					t.Errorf("No states found in %s", file.Name())
				}

				// Verify start edge exists (required for Composable State Diagrams Format)
				if diagram.StartEdge.Dst == "" {
					t.Errorf("No start edge found in %s - required for interface parallel", file.Name())
				}
			})
		}
	}
}

func TestParseInvalidExamples(t *testing.T) {
	examplesDir := "../puml/state/testdata/invalid"

	files, err := os.ReadDir(examplesDir)
	if err != nil {
		t.Fatalf("Failed to read examples directory: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".puml" {
			t.Run(file.Name(), func(t *testing.T) {
				filePath := filepath.Join(examplesDir, file.Name())
				content, err := os.ReadFile(filePath)
				if err != nil {
					t.Fatalf("Failed to read file %s: %v", filePath, err)
				}

				parser := newParser(string(content))
				diagram, err := parser.parse()

				if err == nil {
					t.Errorf("Expected parse error for invalid file %s, but parsing succeeded", file.Name())
					return
				}

				if diagram != nil {
					t.Errorf("Expected nil diagram for invalid file %s, but got non-nil diagram", file.Name())
				}
			})
		}
	}
}

func TestParseEndEdge(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantSrc   StateID
		wantGuard string
		wantLine  int
	}{
		{
			name: "with guard",
			input: `@startuml
state "SKIP" as s0
[*] --> s0
s0 --> [*] : true
@enduml
`,
			wantSrc:   StateID("s0"),
			wantGuard: "true",
			wantLine:  4,
		},
		{
			name: "without guard",
			input: `@startuml
state "Done" as done
[*] --> done
done --> [*]
@enduml
`,
			wantSrc:  StateID("done"),
			wantLine: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			parser := newParser(tt.input)

			// Execute
			diagram, err := parser.parse()

			// Assert
			if err != nil {
				t.Fatalf("parseAccepting() error = %v", err)
			}
			if len(diagram.EndEdges) != 1 {
				t.Fatalf("parseAccepting() EndEdges = %v, want one", diagram.EndEdges)
			}
			if diagram.EndEdges[0].Src != tt.wantSrc {
				t.Errorf("parseAccepting() EndEdge.Src = %q, want %q", diagram.EndEdges[0].Src, tt.wantSrc)
			}
			if textOf(diagram.EndEdges[0].Guard) != Predicate(tt.wantGuard) {
				t.Errorf("parseAccepting() EndEdge.Guard = %q, want %q", textOf(diagram.EndEdges[0].Guard), tt.wantGuard)
			}
			// The line the declaration starts on, like every other edge: it names
			// the end edge's generated predicate aliases downstream.
			if diagram.EndEdges[0].Line != tt.wantLine {
				t.Errorf("parseAccepting() EndEdge.Line = %d, want %d", diagram.EndEdges[0].Line, tt.wantLine)
			}

			// Teardown: no resources to release.
		})
	}
}

// TestParseReadsSeveralEndEdgesAmongTheEdges reads end edges as PlantUML
// does: as many as written, wherever an edge may be.
func TestParseReadsSeveralEndEdgesAmongTheEdges(t *testing.T) {
	// Setup
	input := `@startuml
state "Done" as done
state "Idle" as idle
state "Halted" as halted
[*] --> idle
halted --> [*]
idle --> done : finish
done --> [*] : ready
done --> [*]
idle --> halted : halt
@enduml
`

	// Execute
	diagram, err := newParser(input).parse()

	// Assert
	if err != nil {
		t.Fatalf("parse() error = %v", err)
	}
	var got []string
	for _, e := range diagram.EndEdges {
		got = append(got, fmt.Sprintf("%s:%s:%d", e.Src, textOf(e.Guard), e.Line))
	}
	want := []string{"halted::6", "done:ready:8", "done::9"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("EndEdges mismatch (-want +got):\n%s", diff)
	}
	if len(diagram.Edges) != 2 {
		t.Errorf("Edges = %v, want the two edges", diagram.Edges)
	}
}

// TestPlainRefusesEndEdgeNotAlone refuses, at its position, an end edge
// from a state with another edge out, giving the reason and then the end
// edge written as a tau edge, its guard on it, into a state of a name the
// diagram does not hold, which only terminates.
func TestPlainRefusesEndEdgeNotAlone(t *testing.T) {
	tests := map[string]struct {
		input    string
		line     int
		out      string
		explicit string
	}{
		"from a state with an event edge out": {
			input:    "@startuml\nstate \"Idle\" as idle\nstate \"Busy\" as busy\n[*] --> idle\nidle --> busy : coin\nbusy --> idle : done\nidle --> [*]\n@enduml\n",
			line:     7,
			out:      "idle --> busy : coin at line 5",
			explicit: "state \"done\" as idle_done\nidle --> idle_done : tau\nidle_done --> [*]",
		},
		"from a state with a tau edge out": {
			input:    "@startuml\nstate \"Idle\" as idle\nstate \"Busy\" as busy\n[*] --> idle\nidle --> busy : tau\nbusy --> idle : done\nidle --> [*]\n@enduml\n",
			line:     7,
			out:      "idle --> busy : tau at line 5",
			explicit: "state \"done\" as idle_done\nidle --> idle_done : tau\nidle_done --> [*]",
		},
		"from a state with a self-loop": {
			input:    "@startuml\nstate \"Idle\" as idle\n[*] --> idle\nidle --> idle : tick\nidle --> [*]\n@enduml\n",
			line:     5,
			out:      "idle --> idle : tick at line 4",
			explicit: "state \"done\" as idle_done\nidle --> idle_done : tau\nidle_done --> [*]",
		},
		"the guard of the end edge on the tau edge": {
			input:    "@startuml\nstate \"Idle\" as idle\n[*] --> idle\nidle --> idle : tick\nidle --> [*] : ready\n@enduml\n",
			line:     5,
			out:      "idle --> idle : tick at line 4",
			explicit: "state \"done\" as idle_done\nidle --> idle_done : tau ; ready\nidle_done --> [*]",
		},
		"a name the diagram does not hold": {
			input:    "@startuml\nstate \"Idle\" as idle\nstate \"Done\" as idle_done\n[*] --> idle\nidle --> idle_done : tick\nidle --> [*]\n@enduml\n",
			line:     6,
			out:      "idle --> idle_done : tick at line 5",
			explicit: "state \"done\" as idle_done2\nidle --> idle_done2 : tau\nidle_done2 --> [*]",
		},
		"a name no other end edge leaves from": {
			input:    "@startuml\nstate \"Idle\" as idle\n[*] --> idle\nidle --> idle : tick\nidle --> [*]\nidle_done --> [*]\n@enduml\n",
			line:     5,
			out:      "idle --> idle : tick at line 4",
			explicit: "state \"done\" as idle_done2\nidle --> idle_done2 : tau\nidle_done2 --> [*]",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			parser := newParser(tt.input)

			// Execute
			_, err := parser.parse()

			// Assert
			var pe *ParseError
			if !errors.As(err, &pe) {
				t.Fatalf("parse() error = %v, want a ParseError refusing the end edge", err)
			}
			if pe.Line != tt.line || pe.Col != 1 {
				t.Errorf("refused at line %d, col %d, want the end edge's line %d, col 1", pe.Line, pe.Col, tt.line)
			}
			want := fmt.Sprintf("csdf.Plain: the end edge from idle at line %d leaves a state with another edge out, %s: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md), written so:\n%s", tt.line, tt.out, tt.explicit)
			if err.Error() != want {
				t.Errorf("parse() error = %q, want %q", err, want)
			}
		})
	}
}

func TestParseCommentsAndTypedStateVars(t *testing.T) {
	// Setup
	parser := newParser(`@startuml /' diagram comment '/ "Example /' name '/"
' before first state
state /' before name '/ "Initial /' literal '/ and ' apostrophe" /' before as '/ as /' before id '/ s0 /' after id '/
' before first variable
s0 /' before colon '/ : /' before variable '/ ready /' before type marker '/ ; /' before type '/ bool /' after type '/
/' between variables '/
s0: cache ; map[string]/' inside type '/value
s0: optional ;
' before next state
state "Done" as s1
' before start edge
[*] /' before arrow '/ --> /' before destination '/ s0 /' before colon '/ : /' before post '/ initialize/' inside post '/now
' before regular edge
s0 /' before arrow '/ --> /' before destination '/ s1 /' before colon '/ : /' before event '/ finish/' before field '/?result/' between fields '/?code /' before guard '/ ; /' before guard text '/ ready/' inside guard '/&& done /' before post '/ ; /' before post text '/ complete/' inside post '/now
' before end edge
s1 /' before arrow '/ --> /' before destination '/ [*] /' before colon '/ : /' before guard '/ "guard /' literal '/"
' comments are allowed after the end edge
/' final block comment '/
@enduml
`)

	// Execute
	diagram, err := parser.parse()

	// Assert
	if err != nil {
		t.Fatalf("parseAccepting() error = %v", err)
	}
	initial := diagram.States["s0"]
	if initial.Name != "Initial /' literal '/ and ' apostrophe" {
		t.Errorf("parseAccepting() state name = %q", initial.Name)
	}
	wantVars := []StateVar{
		{Name: "ready", Type: "bool"},
		{Name: "cache", Type: "map[string] value"},
		{Name: "optional"},
	}
	if len(initial.Vars) != len(wantVars) {
		t.Fatalf("parseAccepting() vars = %#v, want %#v", initial.Vars, wantVars)
	}
	for i, want := range wantVars {
		if initial.Vars[i] != want {
			t.Errorf("parseAccepting() vars[%d] = %#v, want %#v", i, initial.Vars[i], want)
		}
	}
	if textOf(diagram.StartEdge.Post) != "initialize now" {
		t.Errorf("parseAccepting() start post = %q, want %q", textOf(diagram.StartEdge.Post), "initialize now")
	}
	if len(diagram.Edges) != 1 {
		t.Fatalf("parseAccepting() edges = %#v, want one edge", diagram.Edges)
	}
	edge := diagram.Edges[0]
	if edge.Event != "finish?result?code" {
		t.Errorf("parseAccepting() event = %q, want %q", edge.Event, "finish?result?code")
	}
	if textOf(edge.Guard) != "ready && done" {
		t.Errorf("parseAccepting() guard = %q, want %q", textOf(edge.Guard), "ready && done")
	}
	if textOf(edge.Post) != "complete now" {
		t.Errorf("parseAccepting() post = %q, want %q", textOf(edge.Post), "complete now")
	}
	if len(diagram.EndEdges) != 1 {
		t.Fatal("parseAccepting() end edge = nil")
	}
	// A clause language's quotes are not the tools': the comment is removed.
	if textOf(diagram.EndEdges[0].Guard) != `"guard "` {
		t.Errorf("parseAccepting() end guard = %q", textOf(diagram.EndEdges[0].Guard))
	}

	// Teardown: no resources to release.
}

func TestParseRecordsEdgeLine(t *testing.T) {
	// Setup: each edge sits on a known source line.
	parser := newParser(`@startuml
state "a" as a
state "b" as b
[*] --> a
a --> b : tau
b --> a : e1
@enduml
`)

	// Execute
	diagram, err := parser.parse()

	// Assert
	if err != nil {
		t.Fatalf("parseAccepting() error = %v", err)
	}
	if diagram.StartEdge.Line != 4 {
		t.Errorf("parseAccepting() start edge line = %d, want 4", diagram.StartEdge.Line)
	}
	if len(diagram.Edges) != 2 {
		t.Fatalf("parseAccepting() edges = %#v, want two edges", diagram.Edges)
	}
	if diagram.Edges[0].Line != 5 {
		t.Errorf("parseAccepting() edges[0] line = %d, want 5", diagram.Edges[0].Line)
	}
	if diagram.Edges[1].Line != 6 {
		t.Errorf("parseAccepting() edges[1] line = %d, want 6", diagram.Edges[1].Line)
	}

	// Teardown: no resources to release.
}

func TestParseEvents(t *testing.T) {
	tests := []struct {
		name        string
		event       string
		wantEvent   Event
		wantChannel string
		wantFields  []Field
	}{
		{name: "a channel alone", event: "reset", wantEvent: "reset", wantChannel: "reset"},
		{name: "received and chosen fields", event: "c?x!y", wantEvent: "c?x!y", wantChannel: "c",
			wantFields: []Field{{Dir: Received, Name: "x"}, {Dir: Sent, Name: "y"}}},
		{name: "unicode, digits and snake case", event: "REVIEW_BEGIN?審査ID?item2", wantEvent: "REVIEW_BEGIN?審査ID?item2", wantChannel: "REVIEW_BEGIN",
			wantFields: []Field{{Dir: Received, Name: "審査ID"}, {Dir: Received, Name: "item2"}}},
		{name: "block comments and spaces between tokens removed", event: "send /' implementation detail '/ ? m", wantEvent: "send?m", wantChannel: "send",
			wantFields: []Field{{Dir: Received, Name: "m"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := newParser(`@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : ` + tt.event + ` ; ready ; done
@enduml
`)

			diagram, err := parser.parse()
			if err != nil {
				t.Fatalf("parseAccepting() error = %v", err)
			}
			e := diagram.Edges[0].Event
			if e != tt.wantEvent {
				t.Errorf("parseAccepting() event = %q, want %q", e, tt.wantEvent)
			}
			if e.Channel() != tt.wantChannel {
				t.Errorf("Channel() = %q, want %q", e.Channel(), tt.wantChannel)
			}
			if !slices.Equal(e.Fields(), tt.wantFields) {
				t.Errorf("Fields() = %#v, want %#v", e.Fields(), tt.wantFields)
			}
		})
	}
}

func TestParseRejectsEventsOutsideTheGrammar(t *testing.T) {
	for _, event := range []string{"finish(result)", "依頼 accepted", "c?", "c?x?", "?x", "c!!y", "c x", "a.b"} {
		t.Run(event, func(t *testing.T) {
			parser := newParser(`@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : ` + event + `
@enduml
`)
			if _, err := parser.parse(); err == nil {
				t.Fatalf("parseAccepting() error = nil, want %q refused", event)
			}
		})
	}
}

func TestParseRefusesAnEventThatRepeatsAFieldName(t *testing.T) {
	for _, event := range []string{"c?x!x", "c?x?x", "c!x!x", "c?x?y!x"} {
		t.Run(event, func(t *testing.T) {
			// Setup
			parser := newParser(`@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : ` + event + `
@enduml
`)

			// Execute
			_, err := parser.parse()

			// Assert
			if err == nil || !strings.Contains(err.Error(), event) || !strings.Contains(err.Error(), "repeats the field x") {
				t.Fatalf("parse() error = %v, want %q refused for repeating the field x", err, event)
			}
		})
	}
}

func TestParseRejectsEmptyEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "empty", event: ""},
		{name: "whitespace", event: " \t "},
		{name: "comment only", event: " /' comment '/ "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := newParser(`@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : ` + tt.event + `
@enduml
`)

			diagram, err := parser.parse()
			if err == nil {
				t.Fatal("parseAccepting() error = nil, want empty event rejection")
			}
			if diagram != nil {
				t.Errorf("parseAccepting() diagram = %#v, want nil", diagram)
			}
		})
	}
}

func TestParseIgnoreRegion(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name: "directives wrapped in markers",
			input: `@startuml
' CSDF-IGNORE-BEGIN
left to right direction
skinparam backgroundColor #EEEBDC
' CSDF-IGNORE-END
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : finish
@enduml
`,
		},
		{
			name: "indented markers",
			input: `@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0
    ' CSDF-IGNORE-BEGIN
    left to right direction
    ' CSDF-IGNORE-END
s0 --> s1 : finish
@enduml
`,
		},
		{
			name: "no space after apostrophe",
			input: `@startuml
'CSDF-IGNORE-BEGIN
left to right direction
'CSDF-IGNORE-END
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : finish
@enduml
`,
		},
		{
			// Each region closes at its first CSDF-IGNORE-END (not greedy to the
			// last one); the state declared between the two regions must survive.
			name: "two regions close at first end each",
			input: `@startuml
' CSDF-IGNORE-BEGIN
left to right direction
' CSDF-IGNORE-END
state "Initial" as s0
' CSDF-IGNORE-BEGIN
skinparam backgroundColor #EEEBDC
' CSDF-IGNORE-END
state "Done" as s1
[*] --> s0
s0 --> s1 : finish
@enduml
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			parser := newParser(tt.input)

			// Execute
			diagram, err := parser.parse()

			// Assert
			if err != nil {
				t.Fatalf("parseAccepting() error = %v", err)
			}
			if len(diagram.States) != 2 {
				t.Errorf("parseAccepting() states = %#v, want two states", diagram.States)
			}
			if diagram.StartEdge.Dst != "s0" {
				t.Errorf("parseAccepting() start edge dst = %q, want s0", diagram.StartEdge.Dst)
			}
			if len(diagram.Edges) != 1 {
				t.Fatalf("parseAccepting() edges = %#v, want one edge", diagram.Edges)
			}
			if diagram.Edges[0].Event != "finish" {
				t.Errorf("parseAccepting() event = %q, want finish", diagram.Edges[0].Event)
			}

			// Teardown: no resources to release.
		})
	}
}

func TestParseRejectsUnterminatedIgnoreRegion(t *testing.T) {
	// Setup
	parser := newParser(`@startuml
' CSDF-IGNORE-BEGIN
left to right direction
@enduml
`)

	// Execute
	diagram, err := parser.parse()

	// Assert
	if err == nil {
		t.Fatal("parseAccepting() error = nil, want unterminated CSDF-IGNORE region error")
	}
	if diagram != nil {
		t.Errorf("parseAccepting() diagram = %#v, want nil", diagram)
	}
	if !strings.Contains(err.Error(), "unterminated CSDF-IGNORE region at line 2, col 1") {
		t.Errorf("parseAccepting() error = %q, want unterminated region at line 2, col 1", err)
	}

	// Teardown: no resources to release.
}

func TestParseRejectsUnterminatedBlockComment(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantPos string
	}{
		{
			name: "between declarations",
			input: `@startuml
/' never closed
`,
			wantPos: "line 2, col 1",
		},
		{
			name: "inside declaration",
			input: `@startuml
state /' never closed
`,
			wantPos: "line 2, col 7",
		},
		{
			name: "inside free text",
			input: `@startuml
state "Initial" as s0
[*] --> s0
s0 --> s0 : retry ; ready /' never closed
`,
			wantPos: "line 4, col 27",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			parser := newParser(tt.input)

			// Execute
			diagram, err := parser.parse()

			// Assert
			if err == nil {
				t.Fatal("parseAccepting() error = nil, want unterminated block comment error")
			}
			if diagram != nil {
				t.Errorf("parseAccepting() diagram = %#v, want nil", diagram)
			}
			if !strings.Contains(err.Error(), "unterminated block comment at "+tt.wantPos) {
				t.Errorf("parseAccepting() error = %q, want block comment start at %s", err, tt.wantPos)
			}

			// Teardown: no resources to release.
		})
	}
}

func TestParseDiagramName(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{name: "quoted", title: `"Vending Machine"`, want: `"Vending Machine"`},
		{name: "bare", title: "VendingMachine", want: "VendingMachine"},
		{name: "bare with spaces", title: "Vending Machine", want: "Vending Machine"},
		{name: "bare with extension", title: "vending-machine.png", want: "vending-machine.png"},
		{name: "trailing whitespace", title: "VendingMachine  ", want: "VendingMachine"},
		{name: "comment delimiters are plain text", title: "Vending /' Machine", want: "Vending /' Machine"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			parser := newParser(`@startuml ` + tt.title + `
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : e
@enduml
`)

			// Execute
			diagram, err := parser.parse()

			// Assert
			if err != nil {
				t.Fatalf("parseAccepting() error = %v, want nil", err)
			}
			if len(diagram.States) != 2 {
				t.Errorf("parseAccepting() states = %#v, want two states", diagram.States)
			}
			if len(diagram.Edges) != 1 {
				t.Fatalf("parseAccepting() edges = %#v, want one edge", diagram.Edges)
			}
			if diagram.Name != tt.want {
				t.Errorf("parseAccepting().Name = %q, want %q", diagram.Name, tt.want)
			}

			// Teardown: no resources to release.
		})
	}
}

func TestParseWithoutDiagramName(t *testing.T) {
	// Setup
	parser := newParser(`@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : e
@enduml
`)

	// Execute
	diagram, err := parser.parse()

	// Assert
	if err != nil {
		t.Fatalf("parseAccepting() error = %v, want nil", err)
	}
	if diagram.Name != "" {
		t.Errorf("parseAccepting().Name = %q, want empty", diagram.Name)
	}

	// Teardown: no resources to release.
}

func TestParseUnicodeIdentifiers(t *testing.T) {
	input := `@startuml "ja"
[*] --> 受付済み
state "受付済み" as 受付済み
受付済み : 受付内容 ; 受付内容
受付済み --> [*]: 完了
@enduml
`

	diagram, err := newParser(input).parse()
	if err != nil {
		t.Fatalf("parseAccepting() error = %v, want nil", err)
	}

	state, ok := diagram.States["受付済み"]
	if !ok {
		t.Fatalf("diagram.States has no state 受付済み, got %v", diagram.States)
	}
	if len(state.Vars) != 1 || state.Vars[0].Name != "受付内容" {
		t.Errorf("state.Vars = %v, want [受付内容]", state.Vars)
	}
	if diagram.StartEdge.Dst != "受付済み" {
		t.Errorf("diagram.StartEdge.Dst = %q, want %q", diagram.StartEdge.Dst, "受付済み")
	}
}

// TestParseReadsAStateVariableAsPlantUMLDrawsIt reads the type of a state
// variable as PlantUML draws it in the state.
func TestParseReadsAStateVariableAsPlantUMLDrawsIt(t *testing.T) {
	// Setup
	input := "@startuml\nstate \"S\" as s\ns : x ; A ~** B ** C &#38; D\n[*] --> s\n@enduml\n"

	// Execute
	diagram, err := newParser(input).parse()

	// Assert
	if err != nil {
		t.Fatalf("parse() error = %v", err)
	}
	if got, want := diagram.States["s"].Vars[0].Type, "A ** B ** C & D"; got != want {
		t.Errorf("the type = %q, want %q", got, want)
	}
}

func TestParseClausesWithTheToolsVocabulary(t *testing.T) {
	parser := newParser(`@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0 : ok
s0 --> s1 : go ; f(x) \; g(x) ∧ h ; a \∧ b
s1 --> [*] : mail \@ host
@enduml
`)

	diagram, err := parser.parse()
	if err != nil {
		t.Fatalf("parseAccepting() error = %v", err)
	}
	if got, want := textOf(diagram.Edges[0].Guard), Predicate(`f(x) \; g(x) ∧ h`); got != want {
		t.Errorf("guard = %q, want %q", got, want)
	}
	if got, want := textOf(diagram.Edges[0].Post), Predicate(`a \∧ b`); got != want {
		t.Errorf("post = %q, want %q", got, want)
	}
}

func TestParseTakesNoQuotesOfAClauseLanguage(t *testing.T) {
	parser := newParser(`@startuml
state "Initial" as s0
state "Done" as s1
[*] --> s0
s0 --> s1 : go ; s == "a;b" ∧ t == "a\;b"
@enduml
`)

	diagram, err := parser.parse()
	if err != nil {
		t.Fatalf("parseAccepting() error = %v", err)
	}
	if got, want := textOf(diagram.Edges[0].Guard), Predicate(`s == "a`); got != want {
		t.Errorf("guard = %q, want %q", got, want)
	}
	if got, want := textOf(diagram.Edges[0].Post), Predicate(`b" ∧ t == "a\;b"`); got != want {
		t.Errorf("post = %q, want %q", got, want)
	}
}

// The grammar (docs/SYNTAX.md) holds no ";" in a clause, an event's text, a
// type or an assumption, but as the separator between an edge's event,
// guard and post, and between a sync's or a constrain's head and guard; and
// no separator of segments where nothing is written per representation.
// TestParseReadsAnEdgeLabelAsPlantUMLDrawsIt reads the escapes of Creole
// in the label of each edge, as PlantUML draws them.
func TestParseReadsAnEdgeLabelAsPlantUMLDrawsIt(t *testing.T) {
	// Setup
	input := "@startuml\nstate \"S\" as s\nstate \"T\" as t\n[*] --> s : $x' = 1 ~** 2 ** 3\ns --> t : e ; $x &#62; 0 ; $x' = $x ~// 2 // 3\nt --> [*] : &#45;$x < 0\n@enduml\n"

	// Execute
	diagram, err := newParser(input).parse()

	// Assert
	if err != nil {
		t.Fatalf("parse() error = %v", err)
	}
	got := []Predicate{textOf(diagram.StartEdge.Post), textOf(diagram.Edges[0].Guard), textOf(diagram.Edges[0].Post), textOf(diagram.EndEdges[0].Guard)}
	want := []Predicate{`$x' = 1 ** 2 ** 3`, `$x > 0`, `$x' = $x // 2 // 3`, `-$x < 0`}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("clauses mismatch (-want +got):\n%s", diff)
	}
}

// TestParseCutsALabelAtTheSemicolonsPlantUMLDraws cuts the label of an edge
// at each ; PlantUML draws, unless an odd number of backslashes PlantUML
// draws is before it: a clause's escaped ;.
func TestParseCutsALabelAtTheSemicolonsPlantUMLDraws(t *testing.T) {
	tests := map[string]struct {
		label       string
		guard, post Predicate
	}{
		`\; is the clause's ;`:                  {label: `e ; a\;b`, guard: `a\;b`},
		`\\; is drawn \;`:                       {label: `e ; a\\;b`, guard: `a\;b`},
		`a reference to \ before ; is drawn \;`: {label: `e ; a&#92;;b`, guard: `a\;b`},
		`\\\\; is drawn \\;, which cuts`:        {label: `e ; a\\\\;b`, guard: `a\\`, post: `b`},
		`\\\\\; is drawn \\\;, the clause's ;`:  {label: `e ; a\\\\\;b`, guard: `a\\\;b`},
		`\\ at the end of the line is drawn \`:  {label: `e ; a\\`, guard: `a\`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			input := "@startuml\nstate \"S\" as s\n[*] --> s\ns --> s : " + tt.label + "\n@enduml\n"

			// Execute
			diagram, err := newParser(input).parse()

			// Assert
			if err != nil {
				t.Fatalf("parse() error = %v", err)
			}
			e := diagram.Edges[0]
			if got := []Predicate{textOf(e.Guard), textOf(e.Post)}; !cmp.Equal(got, []Predicate{tt.guard, tt.post}) {
				t.Errorf("guard and post = %q, want %q", got, []Predicate{tt.guard, tt.post})
			}
		})
	}
}

// TestParseReadsANoteAsPlantUMLDrawsIt reads the escapes of Creole in each
// piece of the directives of a note, as PlantUML draws them; a line of
// prose, which no tool reads, is kept as written.
func TestParseReadsANoteAsPlantUMLDrawsIt(t *testing.T) {
	// Setup
	input := "@startuml\nstate \"S\" as s\n[*] --> s\nnote as n\n  channel b~__c__d : T\n  assume x ~** 2 ** 3 &#38; y\n  constrain b~__c__d ; $x ~// 2 // 3\n  sync b~__c__d : m(i) ; $y ~// 2 // 3\nend note\nnote as p\n  **prose**\nend note\n@enduml\n"

	// Execute
	tree, err := Parse("", input)

	// Assert
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	var got []string
	for _, e := range tree.Body {
		n, ok := e.(*NoteSyntax)
		if !ok {
			continue
		}
		for _, l := range n.Lines {
			switch l := l.(type) {
			case *ChannelSyntax:
				got = append(got, "channel "+l.Name+" : "+strings.Join(l.Fields, "."))
			case *AssumeSyntax:
				got = append(got, "assume "+l.Text())
			case *ConstrainSyntax:
				got = append(got, "constrain "+l.Event.Text+" ; "+string(textOf(l.Segments[0].Guard)))
			case *SyncSyntax:
				got = append(got, "sync "+l.Event+" ; "+string(textOf(l.Segments[0].Guard)))
			case *ProseSyntax:
				got = append(got, "prose "+l.Text)
			}
		}
	}
	want := []string{
		"channel b__c__d : T",
		"assume x ** 2 ** 3 & y",
		"constrain b__c__d ; $x // 2 // 3",
		"sync b__c__d ; $y // 2 // 3",
		"prose **prose**",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("note lines mismatch (-want +got):\n%s", diff)
	}
}

// TestParseReadsAStateNameAsPlantUMLDrawsIt reads the escapes of Creole
// in a state name, as PlantUML draws them.
func TestParseReadsAStateNameAsPlantUMLDrawsIt(t *testing.T) {
	// Setup
	input := "@startuml\nstate \"STOP~[[a <- c]] &#126; a\\\\nb &#34;\" as s\n[*] --> s\n@enduml\n"

	// Execute
	diagram, err := newParser(input).parse()

	// Assert
	if err != nil {
		t.Fatalf("parse() error = %v", err)
	}
	if got, want := diagram.States["s"].Name, `STOP[[a <- c]] ~ a\nb "`; got != want {
		t.Errorf("the state name = %q, want %q", got, want)
	}
}

func TestParseRefusesWhatTheGrammarHasNot(t *testing.T) {
	const s = "@startuml\nstate \"S\" as s\n"
	const two = "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n"
	tests := map[string]struct {
		source, wantErr string
	}{
		"in an end edge's guard": {
			source:  s + "[*] --> s\ns --> [*] : a ; b\n@enduml\n",
			wantErr: "unexpected ';' in end edge guard at line 4, col 15",
		},
		"in a start edge's post": {
			source:  s + "[*] --> s : a ; b\n@enduml\n",
			wantErr: "unexpected ';' in start edge post at line 3, col 15",
		},
		"in a later segment of a start edge": {
			source:  two + "[*] --> s : a \\n ; b\n@enduml\n",
			wantErr: "unexpected ';' in start edge post at line 4, col 18",
		},
		"in an edge's post": {
			source:  s + "[*] --> s\ns --> s : e ; g ; p ; q\n@enduml\n",
			wantErr: "unexpected ';' in edge post at line 4, col 21",
		},
		"in a sync's guard": {
			source:  s + "note as n\n  sync e : m(i) ; g ; h\nend note\n@enduml\n",
			wantErr: "unexpected ';' in sync guard at line 4, col 21",
		},
		"in a constrain's guard": {
			source:  s + "note as n\n  constrain e ; g ; h\nend note\n@enduml\n",
			wantErr: "unexpected ';' in constrain guard at line 4, col 19",
		},
		"in a constrain's guard past a line break": {
			source:  s + "note as n\n  constrain e /' a\n b '/ ; g ; h\nend note\n@enduml\n",
			wantErr: "unexpected ';' in constrain guard at line 5, col 11",
		},
		"in a later segment of a constrain": {
			source:  two + "note as n\n  constrain e ; g \\n ; h ; i\nend note\n@enduml\n",
			wantErr: "unexpected ';' in constrain guard at line 5, col 26",
		},
		"in an assume": {
			source:  s + "note as n\n  assume a ; b\nend note\n@enduml\n",
			wantErr: "unexpected ';' in assume at line 4, col 12",
		},
		"in a later segment of an assume": {
			source:  two + "note as n\n  assume a \\n ; b\nend note\n@enduml\n",
			wantErr: "unexpected ';' in assume at line 5, col 15",
		},
		"in a channel's field type": {
			source:  s + "note as n\n  channel c : a ; b\nend note\n@enduml\n",
			wantErr: "unexpected ';' in channel type at line 4, col 17",
		},
		"a separator in a channel's type": {
			source:  two + "note as n\n  channel c : a \\n b\nend note\n@enduml\n",
			wantErr: "unexpected '\\n' in channel type at line 5, col 17",
		},
		"in a state variable's type": {
			source:  s + "s : x ; T ; U\n[*] --> s\n@enduml\n",
			wantErr: "unexpected ';' in variable type at line 3",
		},
		"markup in an edge's guard": {
			source:  s + "[*] --> s\ns --> s : e ; x ** 2 ** 3\n@enduml\n",
			wantErr: `line 4, the guard: "**" is a wiki marker of a style`,
		},
		"a visibility at the start of a start edge's post": {
			source:  s + "[*] --> s : -x\n@enduml\n",
			wantErr: `line 3, the post: "-" is the visibility of a member`,
		},
		"markup in an event": {
			source:  s + "[*] --> s\ns --> s : a__b__c\n@enduml\n",
			wantErr: `line 4: "__" is a wiki marker of a style`,
		},
		"a line break in an edge's post": {
			source:  s + "[*] --> s\ns --> s : e ; ; \\lst\n@enduml\n",
			wantErr: `line 4, the post: "\\l" is a line break`,
		},
		// PlantUML draws a line of a label whole, so a marker may close in
		// another part of the line than its own.
		"markup across an event and a guard": {
			source:  s + "[*] --> s\ns --> s : a__b ; c__d\n@enduml\n",
			wantErr: `line 4: "__" is a wiki marker of a style`,
		},
		"markup across a constrain's event and guard": {
			source:  s + "note as n\n  constrain a__b ; c__d\nend note\n@enduml\n",
			wantErr: `line 4: "__" is a wiki marker of a style`,
		},
		// A ; PlantUML draws cuts a label where no backslash escapes it, so
		// it is written as a ;.
		"a reference to a ; that cuts a label": {
			source:  s + "[*] --> s\ns --> s : e ; a&#59;b\n@enduml\n",
			wantErr: `line 4, col 16: "&#59;" is a ; that ends the part: write ;`,
		},
		"a reference to a ; that cuts a directive": {
			source:  s + "note as n\n  constrain e ; a&#59;b\nend note\n@enduml\n",
			wantErr: `line 4: "&#59;" is a ; that ends the part: write ;`,
		},
		"a ; after \\\\ in a directive, which PlantUML draws as two": {
			source:  s + "note as n\n  constrain e ; a\\\\;b\nend note\n@enduml\n",
			wantErr: `unexpected ';' in constrain guard`,
		},
		// PlantUML continues a line ending in a backslash on the next.
		"a line ending in a backslash": {
			source:  s + "[*] --> s : x \\\n@enduml\n",
			wantErr: `line 3: a line ending in a backslash, which PlantUML continues on the next`,
		},
		"a line of a note ending in a backslash": {
			source:  s + "note as n\n  x \\\nend note\n@enduml\n",
			wantErr: `line 4: a line ending in a backslash, which PlantUML continues on the next`,
		},
		"markup in a state variable": {
			source:  s + "s : b__c__d ; N\n[*] --> s\n@enduml\n",
			wantErr: `line 3, col 5: "__" is a wiki marker of a style`,
		},
		"markup across a state variable and its type": {
			source:  s + "s : b__c ; D__E\n[*] --> s\n@enduml\n",
			wantErr: `line 3: "__" is a wiki marker of a style`,
		},
		"markup in the type of a state variable": {
			source:  s + "s : x ; <b>N</b>\n[*] --> s\n@enduml\n",
			wantErr: `line 3, the type: "<b>" is a tag`,
		},
		"markup in an assume": {
			source:  s + "note as n\n  assume x ** 2 ** 3\nend note\n@enduml\n",
			wantErr: `line 4: "**" is a wiki marker of a style`,
		},
		"markup in a constrain's guard": {
			source:  s + "note as n\n  constrain e ; x // 2 // 3\nend note\n@enduml\n",
			wantErr: `line 4, the guard: "//" is a wiki marker of a style`,
		},
		"markup in a channel": {
			source:  s + "note as n\n  channel b__c__d\nend note\n@enduml\n",
			wantErr: `line 4: "__" is a wiki marker of a style`,
		},
		// CSDF reads a state name as PlantUML draws it, so markup in it is
		// refused: PlantUML would draw it otherwise than as written.
		"markup in a state name": {
			source:  "@startuml\nstate \"a **b** c\" as s\n[*] --> s\n@enduml\n",
			wantErr: `the state name at line 2, col 7: "**" is a wiki marker of a style`,
		},
		// PlantUML refuses a state name holding \", so CSDF does too.
		"an escaped double quote in a state name": {
			source:  "@startuml\nstate \"a\\\"b\" as s\n[*] --> s\n@enduml\n",
			wantErr: `a state name holds no \", which PlantUML refuses, at line 2, col 9`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the source is the whole input.

			// Execute
			_, err := ParseRepresentations("", tt.source)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}

			// Teardown: no resources to release.
		})
	}
}

func TestParseRefusesARetiredHintSpelling(t *testing.T) {
	tests := map[string]struct {
		source  string
		wantErr string
	}{
		"CSDF-UNCHANGED": {
			source:  "@startuml\n' CSDF-UNCHANGED F = x\n@enduml\n",
			wantErr: "the CSDF-UNCHANGED line at line 2: write CSDF-HINT-UNCHANGED",
		},
		"CSDF-COPIES": {
			source:  "@startuml\n' CSDF-COPIES F = x ← y\n@enduml\n",
			wantErr: "the CSDF-COPIES line at line 2: write CSDF-HINT-COPIES",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Parse("", tt.source)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}
