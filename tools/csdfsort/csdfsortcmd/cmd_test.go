package csdfsortcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncOK(t *testing.T) {
	type testCase struct {
		Args  []string
		Stdin string
		Want  string
	}

	testCases := map[string]testCase{
		"a file argument (a hand-written diagram in authoring order)": {
			Args: []string{filepath.Join("testdata", "unsorted.puml")},
			Want: `@startuml
state "First" as s0
state "Second" as s1
[*] --> s1
s0 --> s1 : a
s1 --> s0 : a ; g
s1 --> s0 : b
' CSDF-POST-MODE predicate
@enduml
`,
		},
		"a local diagram keeps its observations": {
			Args: []string{},
			Stdin: `@startuml
' CSDF-OBSERVE live = s1
state "s1" as s1
state "s0" as s0
[*] --> s0
s0 --> s1 : a
' CSDF-POST-MODE predicate
@enduml
`,
			Want: `@startuml
' CSDF-OBSERVE live = s1
state "s0" as s0
state "s1" as s1
[*] --> s0
s0 --> s1 : a
' CSDF-POST-MODE predicate
@enduml
`,
		},
		"a diagram whose input function only a marker spells keeps its post mode": {
			Args: []string{},
			Stdin: `@startuml
' CSDF-LANGUAGE go 2
state "a" as a
a : n ; N
[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
a --> a : start?job ; csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job)) ; csdfbuiltin.Eq($n', $job)
note as channels
  channel start : Job
end note
' CSDF-POST-MODE predicate
@enduml
`,
			Want: `@startuml
' CSDF-LANGUAGE go 2
state "a" as a
a : n ; N
[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
a --> a : start?job ; csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job)) ; csdfbuiltin.Eq($n', $job)
note as channels
  channel start : Job
end note
' CSDF-POST-MODE predicate
@enduml
`,
		},
		"standard input (equivalent to a file argument)": {
			Args: []string{},
			Stdin: `@startuml
state "s1" as s1
state "s0" as s0
[*] --> s0
s0 --> s1 : a
' CSDF-POST-MODE predicate
@enduml
`,
			Want: `@startuml
state "s0" as s0
state "s1" as s1
[*] --> s0
s0 --> s1 : a
' CSDF-POST-MODE predicate
@enduml
`,
		},
		"a diagram whose clauses hold markers (clauses kept as written)": {
			Args: []string{filepath.Join("testdata", "builtins.puml")},
			Want: `@startuml
' CSDF-LANGUAGE go 2
state "Door" as door
door : doors ; doors
door : loc ; loc
state "Shop" as shop
shop : doors ; doors
shop : loc ; loc
[*] --> shop : csdfbuiltin.Empty($doors') ∧ $loc' = 0
door --> shop : close ; csdfbuiltin.Ne($loc, csdfbuiltin.Int(0)) ; csdfbuiltin.Eq($doors', $doors) ∧ csdfbuiltin.Eq($loc', $loc)
shop --> shop : add?k ; csdfbuiltin.Notin($k, $doors) ; csdfbuiltin.Update($doors', $doors, $k, $k) ∧ csdfbuiltin.Eq($loc', $loc)
shop --> door : open?k ; csdfbuiltin.In($k, $doors) ∧ csdfbuiltin.At(${doors[k]}, "shut") ; csdfbuiltin.Frame($doors', $doors, $k) ∧ csdfbuiltin.At(${doors'[k]}, "wide") ∧ csdfbuiltin.Eq($loc', $k)
note as channels
  channel add : k
  channel open : k
end note
' CSDF-POST-MODE predicate
@enduml
`,
		},
		"-v (representative value)": {
			Args: []string{"-v"},
			Want: version.Version + "\n",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Execute
			exitStatus := cmdFunc(testCase.Args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Errorf("want 0, got %d", exitStatus)
			}
			if diff := cmp.Diff(testCase.Want, spy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	type testCase struct {
		Args       []string
		Stdin      string
		WantStderr string
	}

	testCases := map[string]testCase{
		"a construct of the tools' own syntax": {
			Args:       []string{filepath.Join("testdata", "builtin_syntax.puml")},
			WantStderr: "csdflint -rewrite",
		},
		"text that is not a diagram": {
			Args:       []string{},
			Stdin:      "not a diagram\n",
			WantStderr: "expected @startuml at line 1, col 1",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Execute
			exitStatus := cmdFunc(testCase.Args, spy.New(t.Context()))

			// Assert
			if exitStatus != 1 {
				t.Errorf("want 1, got %d", exitStatus)
			}
			if !strings.Contains(spy.Stderr.String(), testCase.WantStderr) {
				t.Errorf("want %q on stderr, got %q", testCase.WantStderr, spy.Stderr.String())
			}
			if spy.Stdout.String() != "" {
				t.Errorf("want nothing on stdout, got %q", spy.Stdout.String())
			}
		})
	}
}

// csdfsort prints a global diagram as written, so that a review diff shows
// what the author edited. It reads no included file: as a git textconv it
// gets a blob with no directory around it.
func TestNewMainFuncPrintsAGlobalDiagramAsWritten(t *testing.T) {
	// Setup
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "csdfpromote", "RECEIPTS.puml"))
	if err != nil {
		t.Fatal(err)
	}
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(string(source)))

	// Execute
	exitStatus := cmdFunc([]string{}, spy.New(t.Context()))

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Fatalf("want 0, got %d", exitStatus)
	}
	want := `@startuml RECEIPTS
state "稼働中" as running {
  running : receipts ; ReceiptId ⇸ Receipt
  running : cycles ; Date ⇸ Cycle
  state "cycles : (基準日 : Date) ⇸ Cycle" as runningCycles <<promote>> {
    !include local/CYCLE.puml
  }
  state "receipts : (入荷ID : ReceiptId) ⇸ Receipt" as runningReceipts <<promote>> {
    !include local/RECEIPT.puml
  }
}
[*] --> running
note as sync1
  sync LOG : receipts(入荷ID), cycles(基準日)
end note
note as cons2
  constrain LOG?入荷ID?基準日?数量 ; $基準日 は $入荷ID の入荷日である
end note
note as constrain2
  constrain RECEIVE?入荷ID?数量 ; $数量 は箱入数の倍数である
end note
' CSDF-POST-MODE predicate
@enduml
`
	if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

// csdfsort keeps the language a global diagram records, which says how its
// clauses read.
func TestNewMainFuncKeepsTheLanguageAGlobalDiagramRecords(t *testing.T) {
	// Setup
	source := `@startuml G
' CSDF-LANGUAGE go 2
state "稼働中" as running {
  state "cs : (k : K) ⇸ Counter" as rC <<promote>> {
    !include local/COUNTER.puml
  }
}
[*] --> running
' CSDF-POST-MODE predicate
@enduml
`
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(source))

	// Execute
	exitStatus := cmdFunc([]string{}, spy.New(t.Context()))

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Fatalf("want 0, got %d", exitStatus)
	}
	want := "@startuml G\n' CSDF-LANGUAGE go 2\nstate "
	if got := spy.Stdout.String(); !strings.HasPrefix(got, want) {
		t.Errorf("got\n%s\nwant it to start with\n%s", got, want)
	}
}
