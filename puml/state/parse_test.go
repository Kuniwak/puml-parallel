package state

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
	"github.com/google/go-cmp/cmp"
)

// summary is what a test compares of a diagram: one line per element, in
// the order of its scope.
func summary(d *Diagram) []string {
	var out []string
	out = append(out, "title "+d.Title, "direction "+string(d.Direction))
	var walk func(s *Scope, indent string)
	walk = func(s *Scope, indent string) {
		for _, st := range s.States {
			line := indent + "state " + st.QName() + " " + st.Label
			if st.Stereotype != "" {
				line += " <<" + st.Stereotype + ">>"
			}
			out = append(out, line)
			for _, desc := range st.Descriptions {
				out = append(out, indent+"  : "+desc)
			}
			if st.Inner != nil {
				walk(st.Inner, indent+"  ")
			}
		}
		for _, e := range s.Edges {
			out = append(out, indent+"edge "+e.Src.String()+" -> "+e.Dst.String()+" : "+e.Label)
		}
		for _, n := range s.Notes {
			var head string
			switch n.Kind() {
			case NoteNamed:
				head = indent + "note " + n.ID
			case NoteAtDiagramSide:
				head = indent + "note " + string(n.Side)
			case NoteOfState:
				head = indent + "note " + string(n.Side) + " of " + n.Of.ID
			}
			out = append(out, head+" "+strings.Join(n.Lines, "|"))
		}
	}
	walk(d.Root, "")
	return out
}

func TestParse(t *testing.T) {
	tests := map[string]struct {
		src      string
		includes map[string]string
		want     []string
	}{
		"a CSDF diagram, its variables as descriptions": {
			src: `@startuml カウンター
' a comment
state "カウント中" as s
s : カウント数 ; Nat

[*] --> s : $カウント数' = 0
s --> s : カウント ; ; $カウント数' = $カウント数 + 1
s --> [*]
@enduml
`,
			want: []string{
				"title ", "direction TB",
				"state s カウント中",
				"  : カウント数 ; Nat",
				"edge [*] -> s : $カウント数' = 0",
				"edge s -> s : カウント ; ; $カウント数' = $カウント数 + 1",
				"edge s -> [*] : ",
			},
		},
		"a state first written in an edge, block comments, and a decorated label": {
			src: `@startuml
[*] --> a /' here '/
a --> b : <color:#888>イベント:</color> <b>x</b>\l
@enduml
`,
			want: []string{
				"title ", "direction TB",
				"state a a", "state b b",
				"edge [*] -> a : ",
				`edge a -> b : <color:#888>イベント:</color> <b>x</b>\l`,
			},
		},
		"what an ignore region holds is read: a note, a direction and a title": {
			src: `@startuml
' CSDF-IGNORE-BEGIN
left to right direction
title The title
' CSDF-IGNORE-END
state "S 3" as s3
[*] --> s3
' CSDF-IGNORE-BEGIN
note right of s3 : これが延々と続く
' CSDF-IGNORE-END
note as channels
  channel c : T
  channel d
end note
note left of s3
  one
  two
end note
@enduml
`,
			want: []string{
				"title The title", "direction LR",
				"state s3 S 3",
				"edge [*] -> s3 : ",
				"note right of s3 これが延々と続く",
				"note channels channel c : T|channel d",
				"note left of s3 one|two",
			},
		},
		"composite states, stereotypes, and a local diagram included under a define": {
			src: `@startuml G
!define PROMOTED
state "稼働中" as running {
  running : users ; UserId ⇸ User
  state "users : (利用者ID : UserId) ⇸ User" as runningUsers <<promote>> {
    !include local/USER.puml
  }
}
state "縮退中" as degraded {
  state "users" as degradedUsers <<promote>>
}
[*] --> running
running --> degraded : DEGRADE
note bottom of runningUsers
  constrain JOIN?利用者ID ; ok
end note
@enduml
`,
			includes: map[string]string{
				"local/USER.puml": `@startuml USER
' CSDF-IGNORE-BEGIN
!ifndef PROMOTED
title 利用者
!endif
' CSDF-IGNORE-END
state "未参加" as usrNone
[*] --> usrNone
usrNone --> usrNone : JOIN
@enduml
`,
			},
			want: []string{
				"title ", "direction TB",
				"state running 稼働中",
				"  : users ; UserId ⇸ User",
				"  state running.runningUsers users : (利用者ID : UserId) ⇸ User <<promote>>",
				"    state running.runningUsers.usrNone 未参加",
				"    edge [*] -> usrNone : ",
				"    edge usrNone -> usrNone : JOIN",
				"state degraded 縮退中",
				"  state degraded.degradedUsers users <<promote>>",
				"edge [*] -> running : ",
				"edge running -> degraded : DEGRADE",
				"note bottom of runningUsers constrain JOIN?利用者ID ; ok",
			},
		},
		"an ifdef keeps its lines when the name is defined, and an else the others": {
			src: `@startuml
!define A
!ifdef A
title yes
!else
title no
!endif
!ifdef B
[*] --> b
!else
[*] --> c
!endif
@enduml
`,
			want: []string{
				"title yes", "direction TB",
				"state c c",
				"edge [*] -> c : ",
			},
		},
		"a note at a side of the diagram, attached to nothing": {
			src: `@startuml
[*] --> a
note bottom
  one
  two
end note
note left
  three
end note
@enduml
`,
			want: []string{
				"title ", "direction TB",
				"state a a",
				"edge [*] -> a : ",
				"note bottom one|two",
				"note left three",
			},
		},
		"arrows of any length and direction hint, and an escaped backslash in a name": {
			src: `@startuml
state "say \\hi" as a
a -> b
b -down-> c
c -[#red]-> a
@enduml
`,
			want: []string{
				"title ", "direction TB",
				`state a say &#92;hi`, "state b b", "state c c",
				"edge a -> b : ", "edge b -> c : ", "edge c -> a : ",
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			inc := func(from, path string) (string, []byte, error) {
				src, ok := tt.includes[path]
				if !ok {
					return "", nil, errors.New("no such file")
				}
				return path, []byte(src), nil
			}
			d, err := Parse("", []byte(tt.src), inc)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, summary(d)); diff != "" {
				t.Errorf("Parse() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseKeepsAnEscapedBackslashFromCreole(t *testing.T) {
	// Setup: PlantUML draws "a\\nb" as a\nb, on one line.
	src := "@startuml\nstate \"a\\\\nb\" as a\n[*] --> a\nnote \"x\\\\ly\" as n\n@enduml\n"

	// Execute
	d, err := Parse("", []byte(src), NoIncluder)

	// Assert
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := drawn(d.Root.States[0].Label); got != `a\nb` {
		t.Errorf("the label draws %q, want %q", got, `a\nb`)
	}
	if got := drawn(d.Root.Notes[0].Lines[0]); got != `x\ly` {
		t.Errorf("the note draws %q, want %q", got, `x\ly`)
	}
}

// drawn is the text Creole draws of s, its lines joined by |.
func drawn(s string) string {
	var lines []string
	for _, l := range creole.Parse(s) {
		var b strings.Builder
		for _, sp := range l.Spans {
			b.WriteString(sp.Text)
		}
		lines = append(lines, b.String())
	}
	return strings.Join(lines, "|")
}

func TestParseRefuses(t *testing.T) {
	tests := map[string]struct {
		src  string
		want string
	}{
		"a line of no known shape": {
			src:  "@startuml\n[*] --> a\nwhat is this\n@enduml\n",
			want: "line 3",
		},
		"an unclosed composite state": {
			src:  "@startuml\nstate a {\n@enduml\n",
			want: "line 2",
		},
		"an unclosed note": {
			src:  "@startuml\nnote as n\n  x\n@enduml\n",
			want: "line 2",
		},
		"an include that cannot be read": {
			src:  "@startuml\n!include nowhere.puml\n@enduml\n",
			want: "line 2",
		},
		"no @startuml": {
			src:  "[*] --> a\n@enduml\n",
			want: "@startuml",
		},
		"no @enduml": {
			src:  "@startuml\n[*] --> a\n",
			want: "@enduml",
		},
		"a colon with no label after it": {
			src:  "@startuml\n[*] --> a\na --> b : \n@enduml\n",
			want: "line 3",
		},
		"a note anchored to no state": {
			src:  "@startuml\nnote left of nobody : x\n@enduml\n",
			want: "line 2",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			inc := func(from, path string) (string, []byte, error) { return "", nil, errors.New("no such file") }
			_, err := Parse("", []byte(tt.src), inc)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("want %q in the error, got %v", tt.want, err)
			}
		})
	}
}

func TestParseWarnsOfWhatItDoesNotDraw(t *testing.T) {
	src := "@startuml\nskinparam backgroundColor #EEEBDC\nskinparam state {\n  BackgroundColor red\n}\nhide empty description\n[*] --> a\n@enduml\n"
	d, err := Parse("", []byte(src), NoIncluder)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	var got []int
	for _, w := range d.Warnings {
		got = append(got, w.Line)
	}
	if diff := cmp.Diff([]int{2, 3, 6}, got); diff != "" {
		t.Errorf("warning lines mismatch (-want +got):\n%s", diff)
	}
}

func TestParseByNoIncluderRefusesAnIncludeNamingItsPathAsAnIncluderDoes(t *testing.T) {
	// Setup
	src := "@startuml\n!include \"lib.puml\"\n@enduml\n"

	// Execute
	_, err := Parse("", []byte(src), NoIncluder)

	// Assert
	want := "line 2: cannot !include lib.puml: no file is read here"
	if err == nil || err.Error() != want {
		t.Errorf("Parse() error = %v, want %q", err, want)
	}
}
