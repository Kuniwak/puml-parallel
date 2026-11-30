package golang

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/coreio"
)

// run generates the program of the diagram source in the package main,
// builds it with the file main.go holding driver, and is what it prints.
func run(t *testing.T, source, driver string) string {
	t.Helper()
	return runWith(t, source, nil, driver)
}

// runWith is run with the formal twins of source, their sources by their
// languages.
func runWith(t *testing.T, source string, formal map[string]string, driver string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	d, err := coreio.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	twins := map[string]*core.Diagram{}
	for lang, src := range formal {
		if twins[lang], err = coreio.Read(src); err != nil {
			t.Fatal(err)
		}
	}
	src, err := Generate(d, Options{Package: "main", Formal: twins})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module generated\n\ngo 1.23\n")
	write(t, filepath.Join(dir, "process.go"), string(src))
	write(t, filepath.Join(dir, "main.go"), driver)
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s\n--- process.go\n%s", err, out, src)
	}
	return string(out)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheEnvironmentTakesTheEventsTheProcessOffers(t *testing.T) {
	out := run(t, `@startuml Clock
state "a" as a
state "b" as b
[*] --> a
a --> b : tick
b --> a : tock
@enduml
`, `package main

import "fmt"

func main() {
	env := StartClock()
	for range 2 {
		i, _ := env.Choose(Offer{Channel: "tick"}, Offer{Channel: "tock"})
		fmt.Println(i)
	}
}
`)
	if got, want := strings.TrimSpace(out), "0\n1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheProcessReceivesSendsAndKeepsValuesByItsFormalClauses(t *testing.T) {
	out := run(t, `@startuml Echo
state "idle" as idle
idle : last ; Msg
state "got" as got
got : last ; Msg
[*] --> idle : @eq(last', 0)
idle --> got : in?m ; @ne(m, last) ; @eq(last', m)
got --> idle : out!last ; ; @eq(last', last)

note as channels
  channel in : Msg
  channel out : Msg
end note
@enduml
`, `package main

import "fmt"

type Msg = int

func main() {
	env := StartEcho()
	i, _ := env.Choose(Offer{Channel: "in", Fields: []Field{Is(0)}}, Offer{Channel: "in", Fields: []Field{Is(7)}})
	fmt.Println(i)
	_, vs := env.Choose(Offer{Channel: "out", Fields: []Field{Any}})
	fmt.Println(vs[0])
}
`)
	if got, want := strings.TrimSpace(out), "1\n7"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheProcessRefusesAValueOutsideTheTypeOfAField(t *testing.T) {
	out := run(t, `@startuml Sink
state "a" as a
[*] --> a
a --> a : in?m

note as channels
  channel in : Msg
end note
@enduml
`, `package main

import "fmt"

type Msg int

func main() {
	env := StartSink()
	i, _ := env.Choose(Offer{Channel: "in", Fields: []Field{Is(7)}}, Offer{Channel: "in", Fields: []Field{Is(Msg(7))}})
	fmt.Println(i)
}
`)
	if got, want := strings.TrimSpace(out), "1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

const vending = `@startuml Vending
state "idle" as idle
idle : stock ; Stock
state "dropping" as dropping
dropping : stock ; Stock
dropping : item ; Item
[*] --> idle : $stock' is full
idle --> dropping : choose?product ; $product is in $stock ; @eq(item', product) ∧ $stock' is $stock without $product
dropping --> idle : drop!item ; ; @eq(stock', stock)

note as channels
  channel choose : Item
  channel drop : Item
end note
@enduml
`

func TestAnAtomIsAStubThatPanicsWithItsText(t *testing.T) {
	d, err := coreio.Read(vending)
	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "vending"})

	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`func postL8(stock Stock, product Item) (stockNext Stock) {
	panic("unimplemented: $stock' is $stock without $product")
}`,
		`func guardL8(product Item, stock Stock) bool {
	panic("unimplemented: $product is in $stock")
}`,
		`func postL7() (stockNext Stock) {
	panic("unimplemented: $stock' is full")
}`,
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("want\n%s\nin\n%s", want, src)
		}
	}
}

func TestTheProgramPanicsWithTheTextOfTheFirstAtomItEvaluates(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	d, err := coreio.Read(vending)
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(d, Options{Package: "main"})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module generated\n\ngo 1.23\n")
	write(t, filepath.Join(dir, "process.go"), string(src))
	write(t, filepath.Join(dir, "main.go"), "package main\n\ntype Stock map[Item]int\ntype Item string\n\nfunc main() {\n\tStartVending().Choose(Offer{Channel: \"drop\", Fields: []Field{Any}})\n}\n")
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatalf("want a panic, got\n%s", out)
	}
	if !strings.Contains(string(out), "panic: unimplemented: $stock' is full") {
		t.Errorf("want the panic of the start edge's atom, got\n%s", out)
	}
}

const counterProse = `@startuml Counter
state "Counting" as s
s : count ; Nat
[*] --> s : $count' is 0
s --> s : tap ; $count is below 2 ; $count' is $count plus 1
s --> s : show!count

note as channels
  channel show : Nat
end note
@enduml
`

const counterGo = `@startuml Counter
state "Counting" as s
s : count ; Nat
[*] --> s : $count' == 0
s --> s : tap ; $count < 2 ; $count' == $count + 1
s --> s : show!count

note as channels
  channel show : Nat
end note
@enduml
`

func TestTheAtomsOfAFormalTwinInGoAreTheBodiesOfTheirFunctions(t *testing.T) {
	out := runWith(t, counterProse, map[string]string{"go": counterGo}, `package main

import "fmt"

type Nat = int

func main() {
	env := StartCounter()
	tap := Offer{Channel: "tap"}
	show := Offer{Channel: "show", Fields: []Field{Any}}
	env.Choose(tap)
	env.Choose(tap)
	i, vs := env.Choose(tap, show)
	fmt.Println(i, vs[0])
}
`)
	if got, want := strings.TrimSpace(out), "1 2"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

const counterPython = `@startuml Counter
state "Counting" as s
s : count ; Nat
[*] --> s : $count' == 0
s --> s : tap ; $count < 2 ; $count' == $count + 1
s --> s : show!count

note as channels
  channel show : Nat
end note
@enduml
`

func TestAStubShowsTheClausesOfTheFormalTwinsInOtherLanguages(t *testing.T) {
	d, err := coreio.Read(counterProse)
	if err != nil {
		t.Fatal(err)
	}
	python, err := coreio.Read(counterPython)
	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "counter", Formal: map[string]*core.Diagram{"python": python}})

	if err != nil {
		t.Fatal(err)
	}
	want := `// guardL5 is the guard atom
//
//	$count is below 2
//
// and every guard atom written as it. The guards of its edges in the
// formal twins:
//
//	line 5, python: $count < 2
func guardL5(count Nat) bool {
	panic("unimplemented: $count is below 2")
}`
	if !strings.Contains(string(src), want) {
		t.Errorf("want\n%s\nin\n%s", want, src)
	}
}

func TestATwinOfAnotherDiagramIsRefused(t *testing.T) {
	d, err := coreio.Read(counterProse)
	if err != nil {
		t.Fatal(err)
	}
	other, err := coreio.Read(strings.Replace(counterPython, "s --> s : show!count\n", "", 1))
	if err != nil {
		t.Fatal(err)
	}

	_, err = Generate(d, Options{Package: "counter", Formal: map[string]*core.Diagram{"python": other}})

	if want := "the python twin version is not the same diagram: the diagram has 2 edges, the python twin 1"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}

func TestAnEndEdgeIsRefusedAsNotImplemented(t *testing.T) {
	d, err := coreio.Read(`@startuml Once
state "a" as a
[*] --> a
a --> [*]
@enduml
`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = Generate(d, Options{Package: "once"})

	if want := "the end edge from a: termination is not implemented yet"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}
