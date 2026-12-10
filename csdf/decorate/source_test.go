package decorate

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

const global = `@startuml
state "on" as on {
  on : members ; MemberId ⇸ Member
  state "members : (id : MemberId) ⇸ Member" as onMembers <<promote>> {
    !include local/M.puml
  }
}
[*] --> on
' CSDF-POST-MODE predicate
@enduml
`

const local = `@startuml M
state "none" as memNone
state "active" as memActive
[*] --> memNone
memNone --> memActive : OPEN
' CSDF-POST-MODE predicate
@enduml
`

func TestSource(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"plain", local, "memNone --> memActive : <color:#888>Event:</color> <b>OPEN</b>"},
		{"global", global, "    !include local/M.puml"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			include := coreio.SourcesIncluder(map[string]string{"local/M.puml": local})

			// Execute
			out, err := Source("test.puml", strings.NewReader(c.source), include, coreio.NoLift, English, core.AsWritten)

			// Assert
			if err != nil {
				t.Fatalf("Source() error = %v", err)
			}
			if !strings.Contains(out, c.want) {
				t.Errorf("Source() = %q, want it to hold %q", out, c.want)
			}
		})
	}
}

func TestWithIncludesShouldWriteTheLocalDiagramsDecoratedAtThePathsUnderDir(t *testing.T) {
	for name, eol := range map[string]string{"LF": "\n", "CRLF": "\r\n"} {
		t.Run(name, func(t *testing.T) {
			// Setup
			sources := map[string]string{"local/M.puml": strings.ReplaceAll(local, "\n", eol)}
			includer := func(string) coreio.Include { return coreio.SourcesIncluder(sources) }
			dir := t.TempDir()
			written := map[string]string{}
			write := func(path string, data []byte) error {
				written[path] = string(data)
				return nil
			}

			// Execute
			out, err := WithIncludes("test.puml", strings.NewReader(strings.ReplaceAll(global, "\n", eol)), coreio.SourcesIncluder(sources), includer, dir, coreio.NoLift, English, core.AsWritten, write)

			// Assert
			if err != nil {
				t.Fatalf("WithIncludes() error = %v", err)
			}
			target := filepath.Join(dir, "local", "M.puml")
			if want := eol + "    !include " + target + eol; !strings.Contains(out, want) {
				t.Errorf("WithIncludes() = %q, want it to hold %q", out, want)
			}
			if want := "memNone --> memActive : <color:#888>Event:</color> <b>OPEN</b>"; !strings.Contains(written[target], want) {
				t.Errorf("written[%s] = %q, want it to hold %q", target, written[target], want)
			}
		})
	}
}

// nextStateFuncs is a diagram whose posts are next-state functions
// (docs/NEXT_STATE_FUNCTIONS.md): the post of inc a function, that of stay
// omitted, the identity on the variables of its target.
const nextStateFuncs = `@startuml
' CSDF-POST-MODE next-state-func
state "counting" as c
c : n ; int
[*] --> c : [{'n': 0}]
c --> c : inc ; $n < 3 ; [{'n': $n + 1}]
c --> c : stay
@enduml
`

func TestSourceRefusesAnOmittedNextStatePostGivingNoValue(t *testing.T) {
	tests := map[string]struct {
		source, wantErr string
	}{
		"an edge to a variable its source does not hold": {source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"a\" as a\nstate \"b\" as b\nb : n ; int\n[*] --> a\na --> b : go\n@enduml\n", wantErr: "a --> b : go: an omitted post keeps the variables of the target, and b holds n, which a does not"},
		"a start edge to a state holding a variable":     {source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"a\" as a\na : n ; int\n[*] --> a\n@enduml\n", wantErr: "the start edge to a: an omitted post keeps nothing at the start, and a holds n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Source("test.puml", strings.NewReader(tt.source), coreio.SourcesIncluder(nil), coreio.NoLift, English, core.AsWritten)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Source() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestSourceDecoratesADiagramOfNextStateFunctions(t *testing.T) {
	tests := map[string]struct {
		want string
	}{
		"a post, the function under Change":       {want: `c --> c : <color:#888>Event:</color> <b>inc</b>\l<color:#888>Condition:</color> <color:#0b57d0>n</color><size:9><color:#555>before</color></size> &#60; 3\l<color:#888>Change:</color> [{'n': <color:#0b57d0>n</color><size:9><color:#555>before</color></size> + 1}]\l`},
		"an omitted post, the target's vars kept": {want: `c --> c : <color:#888>Event:</color> <b>stay</b>\l<color:#888>Kept:</color> <color:#0b57d0>n</color>\l`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			out, err := Source("test.puml", strings.NewReader(nextStateFuncs), coreio.SourcesIncluder(nil), coreio.NoLift, English, core.AsWritten)

			// Assert
			if err != nil {
				t.Fatalf("Source() error = %v", err)
			}
			if !strings.Contains(out, tt.want) {
				t.Errorf("Source() = %q, want it to hold %q", out, tt.want)
			}
		})
	}
}

func TestTreeWritesAConjunctAsItsGlueWroteItInPlaceOfItsSpell(t *testing.T) {
	// Setup: a glue showing each conjunct it lifts as SHOWN, whose spell
	// would write it as RENDERED.
	source := "@startuml\nstate \"a\" as a\na : x ; Nat\n[*] --> a : $x' is zero\n' CSDF-POST-MODE predicate\n@enduml\n"
	tree, err := csdf.Parse("test.puml", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	shown := clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text("SHOWN")}}}}
	lift := func(f clause.And, _ core.Role, _ *core.Language) (core.Lifted, error) {
		var out core.Lifted
		out.Clause = f
		for _, c := range clause.Flat(f) {
			out.Conjuncts = append(out.Conjuncts, core.Conjunct{Read: clause.And{Conjuncts: []clause.Formula{c}}, Shown: shown})
		}
		return out, nil
	}
	spell := func(clause.And, core.Role, *core.Language) (clause.And, error) {
		return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text("RENDERED")}}}}, nil
	}

	// Execute
	out, err := Tree("test.puml", source, tree, coreio.SourcesIncluder(nil), lift, English, spell)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "SHOWN") || strings.Contains(out, "RENDERED") {
		t.Errorf("Tree() = %q, want the conjunct as SHOWN", out)
	}
}
