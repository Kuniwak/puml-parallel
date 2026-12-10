package tocsdf

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/cspm/opsem"
	"github.com/google/go-cmp/cmp"
)

func write(t *testing.T, source, name string) (string, error) {
	t.Helper()
	env, err := opsem.LoadSource("", strings.NewReader(source))
	if err != nil {
		t.Fatalf("LoadSource: %v", err)
	}
	return Write(env, name, 1000)
}

func TestWriteWritesTheProcessAsACSDF(t *testing.T) {
	tests := map[string]struct {
		source string
		want   string
	}{
		"an internal choice by τ, each state labelled by its term, and the definitions in a note for the reader": {
			source: "channel a, b, c\nQ = c -> STOP\nP = a -> P |~| b -> P\n",
			want: `@startuml P
state "P" as s0
state "a -> P" as s1
state "b -> P" as s2
[*] --> s0
s0 --> s1 : tau
s0 --> s2 : tau
s1 --> s0 : a
s2 --> s0 : b
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  P = a -> P |~| b -> P
end note
' CSDF-IGNORE-END
@enduml
`,
		},
		"termination as the end edge, and the definitions the process refers to, in the order written": {
			source: "channel a\nA = {a}\nQ = a -> SKIP\nP = Q \\ A\n",
			want: `@startuml P
state "P" as s0
state "SKIP \ A" as s1
[*] --> s0
s0 --> s1 : tau
s1 --> [*]
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  A = {a}
  Q = a -> SKIP
  P = Q \ A
end note
' CSDF-IGNORE-END
@enduml
`,
		},
		"termination beside another event as a tau edge into the state SKIP, which only terminates": {
			source: "channel a\nP = a -> SKIP [] SKIP\n",
			want: `@startuml P
state "P" as s0
state "SKIP" as s1
[*] --> s0
s0 --> s1 : a
s0 --> s1 : tau
s1 --> [*]
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  P = a -> SKIP [] SKIP
end note
' CSDF-IGNORE-END
@enduml
`,
		},
		"termination beside another event, SKIP not reached, as a tau edge into a state SKIP written for it": {
			source: "channel a\nP = a -> STOP [] SKIP\n",
			want: `@startuml P
state "P" as s0
state "STOP" as s1
state "SKIP" as s2
[*] --> s0
s0 --> s1 : a
s0 --> s2 : tau
s2 --> [*]
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  P = a -> STOP [] SKIP
end note
' CSDF-IGNORE-END
@enduml
`,
		},
		"termination beside another event, by a name defined as SKIP, as a tau edge into a state SKIP apart from the name's": {
			source: "channel a\nQ = SKIP\nP = a -> Q [] Q\n",
			want: `@startuml P
state "P" as s0
state "Q" as s1
state "SKIP" as s2
[*] --> s0
s0 --> s1 : a
s0 --> s2 : tau
s1 --> [*]
s2 --> [*]
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  Q = SKIP
  P = a -> Q [] Q
end note
' CSDF-IGNORE-END
@enduml
`,
		},
		"the marks of Creole in a term escaped by ~, so that PlantUML draws it as written": {
			source: "channel a, b__c___d\nP = (a -> STOP) [[ a <- b__c___d ]]\n",
			want: `@startuml P
state "P" as s0
state "STOP~[[a <- b~__c___d]]" as s1
[*] --> s0
s0 --> s1 : b~__c___d
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  P = (a -> STOP)~[[a <- b~__c___d]]
end note
' CSDF-IGNORE-END
@enduml
`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := write(t, tt.source, "P")

			// Assert
			if err != nil {
				t.Fatalf("Write: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Write mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWriteRefusesWhatACSDFCannotSay(t *testing.T) {
	tests := map[string]struct {
		source string
		want   string
	}{
		"a channel named tau": {
			source: "channel tau\nP = tau -> STOP",
			want:   "tocsdf.Write: tocsdf.Diagram: the channel tau is the internal event of CSDF, so rename it",
		},
		"a channel with a prime": {
			source: "channel a'\nP = a' -> STOP",
			want:   `tocsdf.Write: tocsdf.Diagram: the channel a' is no name of CSDF: "a'" is not an identifier, which is letters, digits and _`,
		},
		"a state limit reached": {
			source: "channel a\nP = a -> (P ||| P)",
			want:   "tocsdf.Write: opsem.Explore: P reaches more than 1000 states",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := write(t, tt.source, "P")

			// Assert
			if err == nil {
				t.Fatal("want an error")
			}
			if err.Error() != tt.want {
				t.Errorf("error = %q, want %q", err, tt.want)
			}
		})
	}
}

func TestWriteWritesWhatTheCSDFReaderReadsBack(t *testing.T) {
	// Setup
	source := "channel a, b, c\nA = {| a |}\nP = ((a -> b -> SKIP) [[ b <- c ]] [| {c} |] c -> SKIP) \\ A\n"

	// Execute
	text, err := write(t, source, "P")

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	d, err := coreio.Read("test.puml", strings.NewReader(text))
	if err != nil {
		t.Fatalf("coreio.Read: %v\n%s", err, text)
	}
	var labels []string
	for _, s := range d.States {
		labels = append(labels, d.Labels[s])
	}
	want := []string{
		"P",
		`(b -> SKIP)[[b <- c]] [| {c} |] c -> SKIP \ A`,
		`SKIP[[b <- c]] [| {c} |] SKIP \ A`,
		`SKIP[[b <- c]] [| {c} |] ✓ \ A`,
		`✓ [| {c} |] SKIP \ A`,
		`✓ [| {c} |] ✓ \ A`,
	}
	if diff := cmp.Diff(want, labels); diff != "" {
		t.Errorf("labels mismatch (-want +got):\n%s\n%s", diff, text)
	}
	if len(d.Ends) != 1 || d.Ends[0].Src != "s5" {
		t.Errorf("Ends = %v, want one from s5", d.Ends)
	}
}

// TestWriteLabelsAStateWithItsTerm reads back, as the term, the label of
// each state, which the writer escapes where Creole would read it as markup.
func TestWriteLabelsAStateWithItsTerm(t *testing.T) {
	// Setup
	source := "channel a, b__c___d\nP = ((a -> STOP) [[ a <- b__c___d ]] |~| SKIP) \\ {a}\n"
	env, err := opsem.LoadSource("", strings.NewReader(source))
	if err != nil {
		t.Fatalf("LoadSource: %v", err)
	}
	l, err := env.Explore("P", 1000)
	if err != nil {
		t.Fatalf("Explore: %v", err)
	}
	var want []string
	for _, label := range l.States {
		if label != "✓" {
			want = append(want, label)
		}
	}

	// Execute
	text, err := Write(env, "P", 1000)

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	d, err := coreio.Read("test.puml", strings.NewReader(text))
	if err != nil {
		t.Fatalf("coreio.Read: %v", err)
	}
	var got []string
	for _, s := range d.States {
		got = append(got, d.Labels[s])
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("labels mismatch (-want +got):\n%s", diff)
	}
}

func TestDiagramMakesTheLTSADiagram(t *testing.T) {
	tests := map[string]struct {
		lts  opsem.LTS
		want *core.Diagram
	}{
		"a visible event and a τ as edges, each state labelled by its term": {
			lts: opsem.LTS{
				States: []string{"P", "a -> P"},
				Init:   0,
				Trans: []opsem.Transition{
					{Src: 0, Dst: 1, Label: opsem.Label{Kind: opsem.Tau}},
					{Src: 1, Dst: 0, Label: opsem.Label{Kind: opsem.Visible, Event: "a"}},
				},
			},
			want: &core.Diagram{PostMode: core.PostModePredicate,
				Name:   "P",
				States: []string{"s0", "s1"},
				Labels: map[string]string{"s0": "P", "s1": "a -> P"},
				Init:   "s0",
				Edges: []core.Edge{
					{Src: "s0", Dst: "s1", Event: core.Event{Channel: core.Tau}},
					{Src: "s1", Dst: "s0", Event: core.Event{Channel: "a"}},
				},
			},
		},
		"a ✓ as an end edge, the state Ω it leads to left out": {
			lts: opsem.LTS{
				States: []string{"P", "✓", "SKIP"},
				Init:   0,
				Trans: []opsem.Transition{
					{Src: 0, Dst: 2, Label: opsem.Label{Kind: opsem.Visible, Event: "a"}},
					{Src: 2, Dst: 1, Label: opsem.Label{Kind: opsem.Tick}},
				},
			},
			want: &core.Diagram{PostMode: core.PostModePredicate,
				Name:   "P",
				States: []string{"s0", "s1"},
				Labels: map[string]string{"s0": "P", "s1": "SKIP"},
				Init:   "s0",
				Edges:  []core.Edge{{Src: "s0", Dst: "s1", Event: core.Event{Channel: "a"}}},
				Ends:   []core.End{{Src: "s1"}},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Diagram("P", &tt.lts)

			// Assert
			if err != nil {
				t.Fatalf("Diagram: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Diagram mismatch (-want +got):\n%s", diff)
			}
			if err := got.WellFormed(); err != nil {
				t.Errorf("WellFormed() = %v, want what Diagram builds well formed", err)
			}
		})
	}
}

func TestDiagramRefusesAChannelACSDFCannotName(t *testing.T) {
	tests := map[string]struct {
		channel string
		want    string
	}{
		"a channel named tau": {
			channel: "tau",
			want:    "tocsdf.Diagram: the channel tau is the internal event of CSDF, so rename it",
		},
		"a channel with a prime": {
			channel: "a'",
			want:    `tocsdf.Diagram: the channel a' is no name of CSDF: "a'" is not an identifier, which is letters, digits and _`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			l := &opsem.LTS{
				States: []string{"P", "STOP"},
				Trans:  []opsem.Transition{{Src: 0, Dst: 1, Label: opsem.Label{Kind: opsem.Visible, Event: tt.channel}}},
			}

			// Execute
			_, err := Diagram("P", l)

			// Assert
			if err == nil {
				t.Fatal("want an error")
			}
			if err.Error() != tt.want {
				t.Errorf("error = %q, want %q", err, tt.want)
			}
		})
	}
}
