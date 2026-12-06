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

	// Execute
	exit := cmdFunc([]string{lifttest.Written(t, lifttest.GoMarkers)}, spy.New())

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

	// Execute
	exit := cmdFunc([]string{lifttest.Written(t, lifttest.PythonMarkers)}, spy.New())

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

func TestNewMainFuncPrintsEachConjunctAGlueLiftsOnALineOfItsOwnWrittenBackAsTheDiagramSpellsIt(t *testing.T) {
	const head = "@startuml\n' CSDF-LANGUAGE go 2\nstate \"Idle\" as idle\nidle : n ; Small\nidle : m ; Small\n"
	kept := `<color:#888>Kept:</color> <color:#0b57d0>m</color>\l`
	tests := map[string]struct {
		edge, prefix, want string
	}{
		"a guard and a post of an edge": {
			edge:   `idle --> idle : tick ; $n < 2 && $m < 2 ; $n' == $n + 1 && csdfbuiltin.Eq($m', $m)`,
			prefix: "idle --> idle",
			want: `idle --> idle : <color:#888>Event:</color> <b>tick</b>\l<color:#888>Condition:</color> ` + drawn("n", "before") + ` ~< 2\l    ` + drawn("m", "before") + ` ~< 2\l` +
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
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			source := head + "[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0)) && csdfbuiltin.Eq($m', csdfbuiltin.Int(0))\n" + tt.edge + "\n@enduml\n"

			// Execute
			exit := cmdFunc([]string{lifttest.Written(t, source)}, spy.New())

			// Assert
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
			}
			var got string
			for _, line := range strings.Split(spy.Stdout.String(), "\n") {
				if strings.HasPrefix(line, tt.prefix) {
					got = line
				}
			}
			if got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestNewMainFuncPrintsAnExistsAGlueLiftsOnOneLine(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	source := "@startuml\n' CSDF-LANGUAGE go 2\nstate \"Idle\" as idle\nidle : n ; Small\nidle : m ; Small\n" +
		"[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0)) && csdfbuiltin.Eq($m', csdfbuiltin.Int(0))\n" +
		`idle --> idle : pick ; ; csdfbuiltin.Exists("Small", ?v, $n' == ?v && ?v < 2) && csdfbuiltin.Eq($m', $m)` + "\n@enduml\n"

	// Execute
	exit := cmdFunc([]string{lifttest.Written(t, source)}, spy.New())

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	var got string
	for _, line := range strings.Split(spy.Stdout.String(), "\n") {
		if strings.HasPrefix(line, "idle --> idle") {
			got = line
		}
	}
	change, kept, found := strings.Cut(got, "<color:#888>Kept:</color>")
	if !found || kept != ` <color:#0b57d0>m</color>\l` || strings.Count(change, `\l`) != 2 || !strings.Contains(change, "<color:#888>Change:</color> csdfbuiltin.Exists(") || strings.Contains(change, "csdfbuiltin.Eq") {
		t.Errorf("want the exists on one line of the change, m kept, got %q", got)
	}
}

func TestNewMainFuncWritesTheClausesOfAPromotedDiagramBackInTheLanguageItRecords(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "local"), 0o755); err != nil {
		t.Fatal(err)
	}
	local := "@startuml MEMBER\n' CSDF-LANGUAGE go 2\n" + strings.TrimPrefix(member, "@startuml MEMBER\n")
	local = strings.Replace(local, "$n' は 0", "csdfbuiltin.Eq($n', csdfbuiltin.Int(0))", 1)
	if err := os.WriteFile(filepath.Join(dir, "local", "MEMBER.puml"), []byte(local), 0o644); err != nil {
		t.Fatal(err)
	}
	global := strings.Replace(promoted, "!define PROMOTED\n", "!define PROMOTED\n' CSDF-LANGUAGE go 2\n", 1)
	global = strings.Replace(global, "on --> off : PAUSE", "on --> off : PAUSE ; csdfbuiltin.Empty($members) && true", 1)
	file := filepath.Join(dir, "MEMBERS.puml")
	if err := os.WriteFile(file, []byte(global), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	exit := cmdFunc([]string{file}, spy.New())

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	var got string
	for _, line := range strings.Split(spy.Stdout.String(), "\n") {
		if strings.HasPrefix(line, "on --> off") {
			got = line
		}
	}
	want := `on --> off : <color:#888>Event:</color> <b>PAUSE</b>\l<color:#888>Condition:</color> csdfbuiltin.Empty(members)\l    true\l`
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
