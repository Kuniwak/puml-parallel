package csdfdecoratecmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncReadsTheKeptVariablesFromTheMarkersAndPrintsTheClausesAsWritten(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	file := lifttest.Written(t, lifttest.GoMarkers)

	// Execute
	exit := cmdFunc([]string{file}, spy.New())

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	var stop string
	for _, line := range strings.Split(spy.Stdout.String(), "\n") {
		if strings.HasPrefix(line, "busy --> idle") {
			stop = line
		}
	}
	if !strings.Contains(stop, "Kept:") || strings.Contains(stop, "csdfbuiltin.Eq") {
		t.Errorf("want n kept, read from its marker, got %q", stop)
	}
	if !strings.Contains(spy.Stdout.String(), "csdfbuiltin.Ne(") {
		t.Errorf("want the guard as written, got\n%s", spy.Stdout.String())
	}
}

func TestNewMainFuncRefusesALanguageOtherThanGoWithoutItsGlue(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	file := lifttest.Written(t, lifttest.PythonMarkers)

	// Execute
	exit := cmdFunc([]string{file}, spy.New())

	// Assert
	if exit != 2 || !strings.Contains(spy.Stderr.String(), "python 2") {
		t.Errorf("want 2 naming python 1, got %d: %s", exit, spy.Stderr.String())
	}
}

// drawn is a state variable or field name drawn as csdfdecorate draws it,
// coloured and followed by where it comes from.
func drawn(name, from string) string {
	return `<color:#0b57d0>` + name + `</color><size:9><color:#555>` + from + `</color></size>`
}

// decoratedLine is the line of csdfdecorate's output of file starting with
// prefix; the run must exit 0.
func decoratedLine(t *testing.T, file, prefix string) string {
	t.Helper()
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	if exit := cmdFunc([]string{file}, spy.New()); exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	for _, line := range strings.Split(spy.Stdout.String(), "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func TestNewMainFuncPrintsEachConjunctAGlueLiftsOnALineOfItsOwnWrittenBackAsTheDiagramSpellsIt(t *testing.T) {
	const head = "@startuml\n' CSDF-LANGUAGE go 2\nstate \"Idle\" as idle\nidle : n ; Small\nidle : m ; Small\n" +
		"[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0)) && csdfbuiltin.Eq($m', csdfbuiltin.Int(0))\n"
	kept := `<color:#888>Kept:</color> <color:#0b57d0>m</color>\l`
	tests := map[string]struct {
		edge, prefix, want string
	}{
		"a guard and a post of an edge": {
			edge:   `idle --> idle : tick ; $n < 2 && $m < 2 ; $n' == $n + 1 && csdfbuiltin.Eq($m', $m)`,
			prefix: "idle --> idle",
			want: `idle --> idle : <color:#888>Event:</color> <b>tick</b>\l<color:#888>Condition:</color> ` + drawn("n", "before") + ` &#60; 2\l    ` + drawn("m", "before") + ` &#60; 2\l` +
				`<color:#888>Change:</color> ` + drawn("n", "after") + ` == ` + drawn("n", "before") + ` + 1\l` + kept,
		},
		"the post of the start edge, a construct as its marker": {
			edge:   `idle --> idle : tick`,
			prefix: "[*] --> idle",
			want:   `[*] --> idle : <color:#888>Change:</color> csdfbuiltin.Eq(` + drawn("n", "after") + `, csdfbuiltin.Int(0))\l    csdfbuiltin.Eq(` + drawn("m", "after") + `, csdfbuiltin.Int(0))\l`,
		},
		"the guard of an end edge": {
			edge:   `idle --> [*] : $n == 2 && $m == 2`,
			prefix: "idle --> [*]",
			want:   `idle --> [*] : <color:#888>Condition:</color> ` + drawn("n", "before") + ` == 2\l    ` + drawn("m", "before") + ` == 2\l`,
		},
		"an exists whose body is an and, on one line": {
			edge:   `idle --> idle : pick ; ; csdfbuiltin.Exists("Small", ?v, $n' == ?v && ?v < 2) && csdfbuiltin.Eq($m', $m)`,
			prefix: "idle --> idle",
			want:   `idle --> idle : <color:#888>Event:</color> <b>pick</b>\l<color:#888>Change:</color> csdfbuiltin.Exists("Small", ?v, ` + drawn("n", "after") + ` == ?v && ?v &#60; 2)\l` + kept,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			file := lifttest.Written(t, head+tt.edge+"\n@enduml\n")

			// Execute
			got := decoratedLine(t, file, tt.prefix)

			// Assert
			if got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// promotedGo is promoted recording the language go, its edge PAUSE guarded
// by a conjunction of the Go glue.
const promotedGo = `@startuml
!define PROMOTED
' CSDF-LANGUAGE go 2
state "on" as on {
  on : members ; MemberId ⇸ Member
  state "members : (id : MemberId) ⇸ Member" as onMembers <<promote>> {
    !include local/MEMBER.puml
  }
}
state "off" as off {
  off : members ; MemberId ⇸ Member
}
[*] --> on
on --> off : PAUSE ; csdfbuiltin.Empty($members) && true
@enduml
`

// memberGo is member recording the language go.
const memberGo = `@startuml MEMBER
' CSDF-LANGUAGE go 2
state "none" as memNone
state "active" as memActive
memActive : n ; Nat
[*] --> memNone
memNone --> memActive : OPEN ; ; csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
@enduml
`

// promotedIn is the path of global written into a directory of t's own,
// with local at local/MEMBER.puml, which global includes.
func promotedIn(t *testing.T, global, local string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "local", "MEMBER.puml"), []byte(local), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "MEMBERS.puml")
	if err := os.WriteFile(file, []byte(global), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestNewMainFuncWritesTheClausesOfAPromotedDiagramBackInTheLanguageItRecords(t *testing.T) {
	// Setup
	file := promotedIn(t, promotedGo, memberGo)

	// Execute
	got := decoratedLine(t, file, "on --> off")

	// Assert
	want := `on --> off : <color:#888>Event:</color> <b>PAUSE</b>\l<color:#888>Condition:</color> csdfbuiltin.Empty(members)\l    true\l`
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
