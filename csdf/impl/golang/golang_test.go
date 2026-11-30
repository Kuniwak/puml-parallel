package golang

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf"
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
	src, err := Generate(d, Options{Package: "main", Name: d.Name, Formal: twins})
	if err != nil {
		t.Fatal(err)
	}
	return build(t, src, driver)
}

// build builds the program src with the file main.go holding driver, and
// is what it prints.
func build(t *testing.T, src []byte, driver string) string {
	t.Helper()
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

	src, err := Generate(d, Options{Package: "vending", Name: d.Name})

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
	src, err := Generate(d, Options{Package: "main", Name: d.Name})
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

	src, err := Generate(d, Options{Package: "counter", Name: d.Name, Formal: map[string]*core.Diagram{"python": python}})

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

	_, err = Generate(d, Options{Package: "counter", Name: d.Name, Formal: map[string]*core.Diagram{"python": other}})

	if want := "the python twin version is not the same diagram: the diagram has 2 edges, the python twin 1"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}

func TestAnEndEdgeWhoseGuardHoldsTerminatesTheProcessByTick(t *testing.T) {
	out := run(t, `@startuml Job
state "a" as a
a : n ; Nat
[*] --> a : @eq(n', 0)
a --> a : set?m ; ; @eq(n', m)
a --> [*] : @eq(n, 2)

note as channels
  channel set : Nat
end note
@enduml
`, `package main

import "fmt"

type Nat = int

func main() {
	env := StartJob()
	i, _ := env.Choose(Offer{Channel: Tick}, Offer{Channel: "set", Fields: []Field{Is(2)}})
	fmt.Println(i)
	i, _ = env.Choose(Offer{Channel: Tick})
	fmt.Println(i)
}
`)
	if got, want := strings.TrimSpace(out), "1\n0"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

// runTree generates the program of the composition tree tree whose REFER
// paths name diagrams, in the package main, builds it with driver, and is
// what it prints.
func runTree(t *testing.T, tree string, diagrams map[string]string, driver string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	expr, err := csdf.ParseExpr([]byte(tree))
	if err != nil {
		t.Fatal(err)
	}
	src, err := GenerateTree(expr, sourcesLoader(t, diagrams), TreeOptions{Package: "main", Name: "System"})
	if err != nil {
		t.Fatal(err)
	}
	return build(t, src, driver)
}

func sourcesLoader(t *testing.T, diagrams map[string]string) coreio.Loader {
	return func(path string) (*core.Diagram, error) {
		src, ok := diagrams[path]
		if !ok {
			t.Fatalf("no diagram %s", path)
		}
		return coreio.Read(src)
	}
}

const client = `@startuml Client
state "start" as start
start : n ; Nat
state "wait" as wait
wait : n ; Nat
state "done" as done
done : n ; Nat
[*] --> start : @eq(n', 1)
start --> wait : req!n
wait --> done : res?m ; ; @eq(n', m)
done --> done : show!n

note as channels
  channel req : Nat
  channel res : Nat
  channel show : Nat
end note
@enduml
`

const server = `@startuml Server
state "ready" as ready
ready : v ; Nat
state "busy" as busy
busy : v ; Nat
[*] --> ready : @eq(v', 5)
ready --> busy : req?k
busy --> ready : res!v

note as channels
  channel req : Nat
  channel res : Nat
end note
@enduml
`

func TestTheProcessesOfATreeSynchroniseOnTheirHiddenChannelsWithoutTheEnvironment(t *testing.T) {
	out := runTree(t, `{"op": "HIDE", "channels": ["req", "res"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["req", "res"], "procs": [{"op": "REFER", "path": "client.puml"}, {"op": "REFER", "path": "server.puml"}]}}`,
		map[string]string{"client.puml": client, "server.puml": server}, `package main

import "fmt"

type Nat = int

func main() {
	env := StartSystem()
	_, vs := env.Choose(Offer{Channel: "show", Fields: []Field{Any}})
	fmt.Println(vs[0])
}
`)
	if got, want := strings.TrimSpace(out), "5"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

const clock = `@startuml Clock
state "a" as a
state "b" as b
[*] --> a
a --> b : tick
b --> a : tock
@enduml
`

func TestTwoProcessesOfOneDiagramInterleaveOutsideTheSynchronisationSet(t *testing.T) {
	out := runTree(t, `{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "clock.puml"}, {"op": "REFER", "path": "clock.puml"}]}`,
		map[string]string{"clock.puml": clock}, `package main

import "fmt"

func main() {
	env := StartSystem()
	tick := Offer{Channel: "tick"}
	env.Choose(tick)
	env.Choose(tick)
	fmt.Println("two ticks")
}
`)
	if got, want := strings.TrimSpace(out), "two ticks"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheStubsOfATreeOfSeveralDiagramsAreNamedAfterTheirProcesses(t *testing.T) {
	expr, err := csdf.ParseExpr([]byte(`{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "a.puml"}, {"op": "REFER", "path": "b.puml"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	diagram := func(name string) string {
		return "@startuml " + name + "\nstate \"s\" as s\n[*] --> s\ns --> s : go ; the light is green\n@enduml\n"
	}

	src, err := GenerateTree(expr, sourcesLoader(t, map[string]string{"a.puml": diagram("Alice"), "b.puml": diagram("Bob")}), TreeOptions{Package: "lights", Name: "Lights"})

	if err != nil {
		t.Fatal(err)
	}
	want := `// guardAliceL4 is the guard atom
//
//	the light is green
//
// and every guard atom written as it.
func guardAliceL4() bool {`
	if !strings.Contains(string(src), want) {
		t.Errorf("want\n%s\nin\n%s", want, src)
	}
}

func TestAHiddenFieldNoProcessFixesOfAnyIsRefusedAsNotImplemented(t *testing.T) {
	expr, err := csdf.ParseExpr([]byte(`{"op": "HIDE", "channels": ["pick"], "proc": {"op": "REFER", "path": "a.puml"}}`))
	if err != nil {
		t.Fatal(err)
	}
	a := "@startuml A\nstate \"s\" as s\n[*] --> s\ns --> s : pick?n\n\nnote as channels\n  channel pick : any\nend note\n@enduml\n"

	_, err = GenerateTree(expr, sourcesLoader(t, map[string]string{"a.puml": a}), TreeOptions{Package: "a", Name: "A"})

	if want := "the hidden channel pick: its field 1, which no process under the hiding fixes, is of any, whose values the program is not given"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}

func TestATwinTreeOfAnotherShapeIsRefused(t *testing.T) {
	expr, err := csdf.ParseExpr([]byte(`{"op": "INTERFACE_PARALLEL", "sync": ["tick"], "procs": [{"op": "REFER", "path": "clock.puml"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	twin, err := csdf.ParseExpr([]byte(`{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "clock.puml"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	load := sourcesLoader(t, map[string]string{"clock.puml": clock})

	_, err = GenerateTree(expr, load, TreeOptions{Package: "main", Name: "System", Formal: map[string]FormalTree{"python": {Expr: twin, Load: load}}})

	if want := "the python twin tree is not the same tree: an INTERFACE_PARALLEL synchronises on tick here, on nothing in the python twin tree"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}

func TestAStubOfATreeSaysTheProcessOfEachLineInTheFormalTwins(t *testing.T) {
	tree := `{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "a%[1]s.puml"}, {"op": "REFER", "path": "b%[1]s.puml"}]}`
	expr, err := csdf.ParseExpr([]byte(fmt.Sprintf(tree, "")))
	if err != nil {
		t.Fatal(err)
	}
	twin, err := csdf.ParseExpr([]byte(fmt.Sprintf(tree, "_py")))
	if err != nil {
		t.Fatal(err)
	}
	diagram := func(name, guard string) string {
		return "@startuml " + name + "\nstate \"s\" as s\n[*] --> s\ns --> s : go ; " + guard + "\n@enduml\n"
	}
	load := sourcesLoader(t, map[string]string{
		"a.puml": diagram("Alice", "the light is green"), "b.puml": diagram("Bob", "the light is green"),
		"a_py.puml": diagram("Alice", "LIGHT == GREEN"), "b_py.puml": diagram("Bob", "light() == GREEN"),
	})

	src, err := GenerateTree(expr, load, TreeOptions{Package: "lights", Name: "Lights", Formal: map[string]FormalTree{"python": {Expr: twin, Load: load}}})

	if err != nil {
		t.Fatal(err)
	}
	want := `//	line 4 of Alice, python: LIGHT == GREEN
//	line 4 of Bob, python: light() == GREEN
`
	if !strings.Contains(string(src), want) {
		t.Errorf("want\n%s\nin\n%s", want, src)
	}
}

const registry = `@startuml Registry
state "ready" as ready
ready : m ; Key ⇸ Val
state "answering" as answering
answering : m ; Key ⇸ Val
answering : x ; Val
[*] --> ready : @empty(m')
ready --> ready : put?k?v ; @notin(k, m) ; @update(m', m, k, v)
ready --> answering : ask?k ; ; @eq(x', m[k])
answering --> ready : ans!x

note as channels
  channel put : Key.Val
  channel ask : Key
  channel ans : Val
end note
@enduml
`

func TestTheProcessKeepsAMapByTheBuiltinsAndRefusesToReadAKeyItHasNot(t *testing.T) {
	out := run(t, registry, `package main

import "fmt"

type Key = int
type Val = string

func main() {
	env := StartRegistry()
	env.Choose(Offer{Channel: "put", Fields: []Field{Is(1), Is("a")}})
	i, _ := env.Choose(Offer{Channel: "put", Fields: []Field{Is(1), Is("b")}}, Offer{Channel: "ask", Fields: []Field{Is(2)}}, Offer{Channel: "ask", Fields: []Field{Is(1)}})
	fmt.Println(i)
	_, vs := env.Choose(Offer{Channel: "ans", Fields: []Field{Any}})
	fmt.Println(vs[0])
}
`)
	if got, want := strings.TrimSpace(out), "2\na"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheProcessWritesAndRemovesTheEntriesAFrameLeavesFree(t *testing.T) {
	out := run(t, `@startuml Table
state "r" as r
r : m ; Key ⇸ Val
[*] --> r : @empty(m')
r --> r : set?k?v ; ; @frame(m', m, k) ∧ @eq(m'[k], v)
r --> r : del?k ; @in(k, m) ; @frame(m', m, k) ∧ @notin(k, m')
r --> r : is?k?v ; @eq(m[k], v) ; @frame(m', m)

note as channels
  channel set : Key.Val
  channel del : Key
  channel is : Key.Val
end note
@enduml
`, `package main

import "fmt"

type Key = int
type Val = string

func main() {
	env := StartTable()
	env.Choose(Offer{Channel: "set", Fields: []Field{Is(1), Is("a")}})
	env.Choose(Offer{Channel: "set", Fields: []Field{Is(2), Is("b")}})
	env.Choose(Offer{Channel: "set", Fields: []Field{Is(2), Is("c")}})
	env.Choose(Offer{Channel: "del", Fields: []Field{Is(1)}})
	i, _ := env.Choose(
		Offer{Channel: "is", Fields: []Field{Is(1), Is("a")}},
		Offer{Channel: "is", Fields: []Field{Is(2), Is("b")}},
		Offer{Channel: "is", Fields: []Field{Is(2), Is("c")}},
	)
	fmt.Println(i)
}
`)
	if got, want := strings.TrimSpace(out), "2"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestAnAtomReadingAnEntryIsAStubOfItsValueCalledOnlyWhenTheMapHasIt(t *testing.T) {
	d, err := coreio.Read(`@startuml Scores
state "r" as r
r : m ; Key ⇸ Score
[*] --> r : @empty(m')
r --> r : pass?k ; ${m[k]} is enough ; @frame(m', m)

note as channels
  channel pass : Key
end note
@enduml
`)
	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "scores", Name: d.Name})

	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"return Has(s.m, k) && guardL5(s.m[k])",
		`func guardL5(arg0 Score) bool {
	panic("unimplemented: ${m[k]} is enough")
}`,
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("want\n%s\nin\n%s", want, src)
		}
	}
}

// runPromoted is run of the source of a promoted diagram, named name,
// whose !include lines read includes.
func runPromoted(t *testing.T, name, source string, includes map[string]string, driver string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	d, _, err := coreio.ReadExpandedBytes([]byte(source), coreio.SourcesIncluder(includes))
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(d, Options{Package: "main", Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return build(t, src, driver)
}

const doors = `@startuml Doors
!define PROMOTED
state "Running" as running {
  running : users ; UserId ⇸ User
  state "users : (userId : UserId) ⇸ User" as runningUsers <<promote>> {
    !include USER.puml
  }
}
[*] --> running
@enduml
`

const user = `@startuml USER
state "Not arrived" as usrNone
state "Closed" as usrClosed
state "Open" as usrOpened
[*] --> usrNone
usrNone --> usrClosed : JOIN
usrClosed --> usrOpened : OPEN
usrOpened --> usrClosed : CLOSE
@enduml
`

func TestAnInstanceOfAPromotedDiagramTakesTheEventsOfItsState(t *testing.T) {
	out := runPromoted(t, "Doors", doors, map[string]string{"USER.puml": user}, `package main

import "fmt"

type UserId = int

func main() {
	env := StartDoors()
	env.Choose(Offer{Channel: "JOIN", Fields: []Field{Is(1)}})
	i, _ := env.Choose(
		Offer{Channel: "OPEN", Fields: []Field{Is(2)}},
		Offer{Channel: "CLOSE", Fields: []Field{Is(1)}},
		Offer{Channel: "OPEN", Fields: []Field{Is(1)}},
	)
	fmt.Println(i)
	i, _ = env.Choose(Offer{Channel: "OPEN", Fields: []Field{Is(1)}}, Offer{Channel: "CLOSE", Fields: []Field{Is(1)}})
	fmt.Println(i)
}
`)
	if got, want := strings.TrimSpace(out), "2\n1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestAFieldReceivedThatTheGuardEquatesToAValueIsSent(t *testing.T) {
	out := run(t, `@startuml Peek
state "a" as a
a : v ; Nat
[*] --> a : @eq(v', 3)
a --> a : peek?x ; @eq(x, v)

note as channels
  channel peek : Nat
end note
@enduml
`, `package main

import (
	"fmt"
	"time"
)

type Nat = int

func main() {
	env := StartPeek()
	done := make(chan any)
	go func() {
		_, vs := env.Choose(Offer{Channel: "peek", Fields: []Field{Any}})
		done <- vs[0]
	}()
	select {
	case v := <-done:
		fmt.Println(v)
	case <-time.After(2 * time.Second):
		fmt.Println("deadlock")
	}
}
`)
	if got, want := strings.TrimSpace(out), "3"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestAFieldReceivedThatTheGuardEquatesToALiteralIsSentOfTheFieldsType(t *testing.T) {
	out := run(t, `@startuml Pin
state "a" as a
[*] --> a
a --> a : c?x ; @eq(x, 1)

note as channels
  channel c : Nat
end note
@enduml
`, `package main

import (
	"fmt"
	"time"
)

type Nat int

func main() {
	env := StartPin()
	done := make(chan any)
	go func() {
		_, vs := env.Choose(Offer{Channel: "c", Fields: []Field{Any}})
		done <- vs[0]
	}()
	select {
	case v := <-done:
		fmt.Printf("%T %v\n", v, v)
	case <-time.After(2 * time.Second):
		fmt.Println("deadlock")
	}
}
`)
	if got, want := strings.TrimSpace(out), "main.Nat 1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

const library = `@startuml Library
!define PROMOTED
state "Running" as running {
  running : members ; MemberId ⇸ Member
  state "members : (id : MemberId) ⇸ Member" as runningMembers <<promote>> {
    !include MEMBER.puml
  }
}
[*] --> running
@enduml
`

const member = `@startuml MEMBER
state "none" as memNone
state "active" as memActive
memActive : checkouts ; Nat
state "suspended" as memSuspended
memSuspended : checkouts ; Nat
memSuspended : reason ; Reason
[*] --> memNone
memNone --> memActive : OPEN ; ; @eq(checkouts', 0)
memActive --> memSuspended : SUSPEND?r ; ; @eq(reason', r)
memSuspended --> memSuspended : WHY!reason
memSuspended --> memActive : RESUME
memActive --> memNone : CLOSE ; @eq(checkouts, 0)

note as memberChannels
  channel SUSPEND : Reason
  channel WHY : Reason
end note
@enduml
`

func TestAnInstanceHoldsTheVariablesOfItsStateGivenOrKept(t *testing.T) {
	out := runPromoted(t, "Library", library, map[string]string{"MEMBER.puml": member}, `package main

import "fmt"

type MemberId = int
type Nat = int
type Reason = string

func main() {
	env := StartLibrary()
	env.Choose(Offer{Channel: "OPEN", Fields: []Field{Is(1)}})
	env.Choose(Offer{Channel: "SUSPEND", Fields: []Field{Is(1), Is("late")}})
	_, vs := env.Choose(Offer{Channel: "WHY", Fields: []Field{Is(1), Any}})
	fmt.Println(vs[1])
	env.Choose(Offer{Channel: "RESUME", Fields: []Field{Is(1)}})
	i, _ := env.Choose(Offer{Channel: "WHY", Fields: []Field{Is(1), Any}}, Offer{Channel: "CLOSE", Fields: []Field{Is(1)}})
	fmt.Println(i)
}
`)
	if got, want := strings.TrimSpace(out), "late\n1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

// generatePromoted is the program of the source of a promoted diagram,
// whose !include lines read includes.
func generatePromoted(t *testing.T, source string, includes map[string]string) ([]byte, error) {
	t.Helper()
	d, _, err := coreio.ReadExpandedBytes([]byte(source), coreio.SourcesIncluder(includes))
	if err != nil {
		t.Fatal(err)
	}
	return Generate(d, Options{Package: "library", Name: "Library"})
}

func TestTheStubsOfAnEdgeAPromotionMadeAreNamedAfterItsChannel(t *testing.T) {
	src, err := generatePromoted(t, library, map[string]string{"MEMBER.puml": `@startuml MEMBER
state "none" as memNone
state "active" as memActive
memActive : checkouts ; Nat
[*] --> memNone
memNone --> memActive : OPEN ; ; @eq(checkouts', 0)
memActive --> memNone : CLOSE ; $checkouts is none
@enduml
`})

	if err != nil {
		t.Fatal(err)
	}
	if want := "func guardCLOSE("; !strings.Contains(string(src), want) {
		t.Errorf("want %q in\n%s", want, src)
	}
}

func TestAnEdgeAPromotionMadeIsSaidByItsEventAndSource(t *testing.T) {
	_, err := generatePromoted(t, library, map[string]string{"MEMBER.puml": `@startuml MEMBER
state "none" as memNone
state "active" as memActive
memActive : checkouts ; Nat
[*] --> memNone
memNone --> memActive : OPEN ; ; @ne(checkouts', 1)
@enduml
`})

	if err == nil {
		t.Fatal("want an error, got none")
	}
	if want := "the edge OPEN?id from running: "; !strings.Contains(err.Error(), want) {
		t.Errorf("want %q in %q", want, err.Error())
	}
}

func TestAnExistentialRangesOverTheValuesTheProgramGivesOfItsType(t *testing.T) {
	out := run(t, `@startuml Pick
state "a" as a
[*] --> a
a --> a : c?x ; @exists(y : Small) (@eq(x, y))

note as channels
  channel c : Nat
end note
@enduml
`, `package main

import "fmt"

type Nat = int
type Small = int

func ValuesOfSmall() []Small { return []Small{1, 2} }

func main() {
	env := StartPick()
	i, _ := env.Choose(Offer{Channel: "c", Fields: []Field{Is(3)}}, Offer{Channel: "c", Fields: []Field{Is(2)}})
	fmt.Println(i)
}
`)
	if got, want := strings.TrimSpace(out), "1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestAnExistentialOverAnyIsRefused(t *testing.T) {
	d, err := coreio.Read(`@startuml Pick
state "a" as a
[*] --> a
a --> a : c?x ; @exists(y : any) (@eq(x, y))

note as channels
  channel c : Nat
end note
@enduml
`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = Generate(d, Options{Package: "pick", Name: d.Name})

	if want := "line 4: @exists(y : any) (@eq(x, y)) ranges over any, whose values the program is not given"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("want %q, got %v", want, err)
	}
}

func TestAHiddenEventWhoseFieldNoPartyFixesTakesAValueOfItsType(t *testing.T) {
	takes := `@startuml Takes
state "s0" as s0
state "s1" as s1
[*] --> s0
s0 --> s1 : c?x
s1 --> s1 : a

note as channels
  channel c : Nat
end note
@enduml
`
	// Keeps receives c first, and sends it only then.
	keeps := `@startuml Keeps
state "q0" as q0
state "q1" as q1
q1 : w ; Nat
[*] --> q0
q0 --> q1 : c?y ; ; @eq(w', y)
q1 --> q0 : c!w

note as channels
  channel c : Nat
end note
@enduml
`
	tree := `{"op": "HIDE", "channels": ["c"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["c"], "procs": [{"op": "REFER", "path": "takes.puml"}, {"op": "REFER", "path": "keeps.puml"}]}}`

	out := runTree(t, tree, map[string]string{"takes.puml": takes, "keeps.puml": keeps}, `package main

import (
	"fmt"
	"time"
)

type Nat int

func ValuesOfNat() []Nat { return []Nat{0, 1} }

func main() {
	env := StartSystem()
	done := make(chan int)
	go func() {
		i, _ := env.Choose(Offer{Channel: "a"})
		done <- i
	}()
	select {
	case <-done:
		fmt.Println("a")
	case <-time.After(2 * time.Second):
		fmt.Println("deadlock")
	}
}
`)

	if got, want := strings.TrimSpace(out), "a"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheProgramIsNamedAsTheOptionsSayWhateverTheDiagramIsNamed(t *testing.T) {
	d, err := coreio.Read("@startuml Clock\nstate \"s\" as s\n[*] --> s\ns --> s : tick\n@enduml\n")
	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "clock", Name: "wall clock"})

	if err != nil {
		t.Fatal(err)
	}
	if want := "func StartWallclock() *Party {"; !strings.Contains(string(src), want) {
		t.Errorf("want %q in\n%s", want, src)
	}
}

func TestAProgramWithNoNameIsRefused(t *testing.T) {
	d, err := coreio.Read("@startuml Clock\nstate \"s\" as s\n[*] --> s\ns --> s : tick\n@enduml\n")
	if err != nil {
		t.Fatal(err)
	}
	expr, err := csdf.ParseExpr([]byte(`{"op": "REFER", "path": "a.puml"}`))
	if err != nil {
		t.Fatal(err)
	}

	_, errDiagram := Generate(d, Options{Package: "clock"})
	_, errTree := GenerateTree(expr, sourcesLoader(t, map[string]string{}), TreeOptions{Package: "clock"})

	for _, err := range []error{errDiagram, errTree} {
		if want := "no name to name the program after"; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want one saying %q", err, want)
		}
	}
}
