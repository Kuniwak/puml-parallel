package golang

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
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
	d, err := step2test.Read("test.puml", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	twins := map[string]*core.Diagram{}
	for lang, src := range formal {
		if twins[lang], err = step2test.Read("test.puml", strings.NewReader(src)); err != nil {
			t.Fatal(err)
		}
	}
	src, err := Generate(d, Options{Package: "main", Name: d.Name, Formal: twins, Spell: goSpell})
	if err != nil {
		t.Fatal(err)
	}
	return build(t, src, driver)
}

// build builds the program src with the file main.go holding driver, and
// is what it prints.
func build(t *testing.T, src []byte, driver string) string {
	t.Helper()
	out, err := goRun(t, src, driver)
	if err != nil {
		t.Fatalf("%v\n%s\n--- process.go\n%s", err, out, src)
	}
	return out
}

// goRun runs the program src with the file main.go holding driver, and is
// what it prints and how it failed, as it may.
func goRun(t *testing.T, src []byte, driver string) (string, error) {
	t.Helper()
	return goRunInput(t, src, driver, "")
}

// goRunInput is goRun with stdin on the standard input of the program,
// which is stopped after a minute.
func goRunInput(t *testing.T, src []byte, driver, stdin string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module generated\n\ngo 1.23\n")
	write(t, filepath.Join(dir, "process.go"), string(src))
	write(t, filepath.Join(dir, "main.go"), driver)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// example is the content of the file name under testdata, which the tests
// of csdfimpl read too.
func example(name string) string {
	bs, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		panic(err)
	}
	return string(bs)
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
@enduml
`

func TestAnAtomIsAStubThatPanicsWithItsText(t *testing.T) {
	d, err := step2test.Read("test.puml", strings.NewReader(vending))
	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "vending", Name: d.Name, Spell: goSpell})

	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`func postChoose(stock Stock, product Item) (stockNext Stock) {
	panic("unimplemented: $stock' is $stock without $product")
}`,
		`func guardChoose(product Item, stock Stock) bool {
	panic("unimplemented: $product is in $stock")
}`,
		`func postStart() (stockNext Stock) {
	panic("unimplemented: $stock' is full")
}`,
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("want\n%s\nin\n%s", want, src)
		}
	}
}

func TestTheProgramPanicsWithTheTextOfTheFirstAtomItEvaluates(t *testing.T) {
	d, err := step2test.Read("test.puml", strings.NewReader(vending))
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(d, Options{Package: "main", Name: d.Name, Spell: goSpell})
	if err != nil {
		t.Fatal(err)
	}

	out, err := goRun(t, src, "package main\n\ntype Stock map[Item]int\ntype Item string\n\nfunc main() {\n\tStartVending().Choose(Offer{Channel: \"drop\", Fields: []Field{Any}})\n}\n")

	if err == nil {
		t.Fatalf("want a panic, got\n%s", out)
	}
	if !strings.Contains(out, "panic: unimplemented: $stock' is full") {
		t.Errorf("want the panic of the start edge's atom, got\n%s", out)
	}
}

var counterProse = example("counter.puml")

var counterGo = example("counter_go.puml")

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
' CSDF-POST-MODE predicate
@enduml
`

func TestAStubShowsTheClausesOfTheFormalTwinsInOtherLanguages(t *testing.T) {
	d, err := step2test.Read("test.puml", strings.NewReader(counterProse))
	if err != nil {
		t.Fatal(err)
	}
	python, err := step2test.Read("test.puml", strings.NewReader(counterPython))
	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "counter", Name: d.Name, Formal: map[string]*core.Diagram{"python": python}, Spell: goSpell})

	if err != nil {
		t.Fatal(err)
	}
	want := `// guardTap is the guard atom
//
//	$count is below 2
//
// and every guard atom written as it. The guards of its edges in the
// formal twins:
//
//	test.puml:L6, python: $count < 2
func guardTap(count Nat) bool {
	panic("unimplemented: $count is below 2")
}`
	if !strings.Contains(string(src), want) {
		t.Errorf("want\n%s\nin\n%s", want, src)
	}
}

func TestATwinOfAnotherDiagramIsRefused(t *testing.T) {
	d, err := step2test.Read("test.puml", strings.NewReader(counterProse))
	if err != nil {
		t.Fatal(err)
	}
	other, err := step2test.Read("test.puml", strings.NewReader(strings.Replace(counterPython, "s --> s : show!count\n", "", 1)))
	if err != nil {
		t.Fatal(err)
	}

	_, err = Generate(d, Options{Package: "counter", Name: d.Name, Formal: map[string]*core.Diagram{"python": other}, Spell: goSpell})

	if want := "the python twin is not the same diagram: the diagram has 2 edges, the python twin 1"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}

func TestAnEndEdgeWhoseGuardHoldsTerminatesTheProcessByTick(t *testing.T) {
	out := run(t, `@startuml Job
state "a" as a
a : n ; Nat
[*] --> a : @eq(n', 0)
a --> a : set?m ; ; @eq(n', m)
state "done" as a_done
a --> a_done : tau ; @eq(n, 2)
a_done --> [*]

note as channels
  channel set : Nat
end note
' CSDF-POST-MODE predicate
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
	expr, err := compexpr.ParseExpr(strings.NewReader(tree))
	if err != nil {
		t.Fatal(err)
	}
	src, err := GenerateTree(expr, sourcesLoader(t, diagrams), TreeOptions{Package: "main", Name: "System", Spell: goSpell})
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
		return step2test.Read(path, strings.NewReader(src))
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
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

var clock = example("clock.puml")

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
	expr, err := compexpr.ParseExpr(strings.NewReader(`{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "a.puml"}, {"op": "REFER", "path": "b.puml"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	diagram := func(name string) string {
		return "@startuml " + name + "\nstate \"s\" as s\n[*] --> s\ns --> s : go ; the light is green\n' CSDF-POST-MODE predicate\n@enduml\n"
	}

	src, err := GenerateTree(expr, sourcesLoader(t, map[string]string{"a.puml": diagram("Alice"), "b.puml": diagram("Bob")}), TreeOptions{Package: "lights", Name: "Lights", Spell: goSpell})

	if err != nil {
		t.Fatal(err)
	}
	want := `// guardAliceGo is the guard atom
//
//	the light is green
//
// and every guard atom written as it.
func guardAliceGo() bool {`
	if !strings.Contains(string(src), want) {
		t.Errorf("want\n%s\nin\n%s", want, src)
	}
}

func TestAHiddenFieldNoProcessFixesOfAnyIsRefusedAsNotImplemented(t *testing.T) {
	expr, err := compexpr.ParseExpr(strings.NewReader(`{"op": "HIDE", "channels": ["pick"], "proc": {"op": "REFER", "path": "a.puml"}}`))
	if err != nil {
		t.Fatal(err)
	}
	a := "@startuml A\nstate \"s\" as s\n[*] --> s\ns --> s : pick?n\n\nnote as channels\n  channel pick : any\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"

	_, err = GenerateTree(expr, sourcesLoader(t, map[string]string{"a.puml": a}), TreeOptions{Package: "a", Name: "A", Spell: goSpell})

	if want := "the hidden channel pick: its field 1, which no process under the hiding fixes, is of any, whose values the program is not given"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}

func TestATwinTreeOfAnotherShapeIsRefused(t *testing.T) {
	expr, err := compexpr.ParseExpr(strings.NewReader(`{"op": "INTERFACE_PARALLEL", "sync": ["tick"], "procs": [{"op": "REFER", "path": "clock.puml"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	twin, err := compexpr.ParseExpr(strings.NewReader(`{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "clock.puml"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	load := sourcesLoader(t, map[string]string{"clock.puml": clock})

	_, err = GenerateTree(expr, load, TreeOptions{Package: "main", Name: "System", Formal: map[string]FormalTree{"python": {Expr: twin, Load: load}}, Spell: goSpell})

	if want := "the python twin tree is not the same tree: an INTERFACE_PARALLEL synchronises on tick here, on nothing in the python twin tree"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one saying %q", err, want)
	}
}

func TestAStubOfATreeSaysTheProcessOfEachLineInTheFormalTwins(t *testing.T) {
	tree := `{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "a%[1]s.puml"}, {"op": "REFER", "path": "b%[1]s.puml"}]}`
	expr, err := compexpr.ParseExpr(strings.NewReader(fmt.Sprintf(tree, "")))
	if err != nil {
		t.Fatal(err)
	}
	twin, err := compexpr.ParseExpr(strings.NewReader(fmt.Sprintf(tree, "_py")))
	if err != nil {
		t.Fatal(err)
	}
	diagram := func(name, guard string) string {
		return "@startuml " + name + "\nstate \"s\" as s\n[*] --> s\ns --> s : go ; " + guard + "\n' CSDF-POST-MODE predicate\n@enduml\n"
	}
	load := sourcesLoader(t, map[string]string{
		"a.puml": diagram("Alice", "the light is green"), "b.puml": diagram("Bob", "the light is green"),
		"a_py.puml": diagram("Alice", "LIGHT == GREEN"), "b_py.puml": diagram("Bob", "light() == GREEN"),
	})

	src, err := GenerateTree(expr, load, TreeOptions{Package: "lights", Name: "Lights", Formal: map[string]FormalTree{"python": {Expr: twin, Load: load}}, Spell: goSpell})

	if err != nil {
		t.Fatal(err)
	}
	want := `//	a.puml:L4 of Alice, python: LIGHT == GREEN
//	b.puml:L4 of Bob, python: light() == GREEN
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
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
	d, err := step2test.ReadBytes("test.puml", strings.NewReader(`@startuml Scores
' CSDF-LANGUAGE go 2
state "r" as r
r : m ; Key ⇸ Score
[*] --> r : @empty(m')
r --> r : pass?k ; csdfbuiltin.Let($score >= 5, $score, csdfbuiltin.Index($m, $k)) ; @frame(m', m)

note as channels
  channel pass : Key
end note
' CSDF-POST-MODE predicate
@enduml
`), goLift)

	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "scores", Name: d.Name, Spell: goSpell})

	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"return Has(s.m, k) && guardPass(s.m[k])",
		`func guardPass(arg0 Score) bool {
	panic("unimplemented: csdfbuiltin.Let($score >= 5, $score, csdfbuiltin.Index($m, $k))")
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
	d, _, err := step2test.ReadExpandedBytes("test.puml", strings.NewReader(source), coreio.SourcesIncluder(includes), goLift)
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(d, Options{Package: "main", Name: name, Spell: goSpell})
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
@enduml
`, `package main

import "fmt"

type Nat = int

func main() {
	env := StartPeek()
	i, vs := env.ChooseUnlessRefused(Offer{Channel: "peek", Fields: []Field{Any}})
	if i < 0 {
		fmt.Println("deadlock")
		return
	}
	v := vs[0]
	fmt.Println(v)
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
' CSDF-POST-MODE predicate
@enduml
`, `package main

import "fmt"

type Nat int

func main() {
	env := StartPin()
	i, vs := env.ChooseUnlessRefused(Offer{Channel: "c", Fields: []Field{Any}})
	if i < 0 {
		fmt.Println("deadlock")
		return
	}
	v := vs[0]
	fmt.Printf("%T %v\n", v, v)
}
`)
	if got, want := strings.TrimSpace(out), "main.Nat 1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

var library = example("library.puml")

var member = example("MEMBER.puml")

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
	d, _, err := step2test.ReadExpandedBytes("test.puml", strings.NewReader(source), coreio.SourcesIncluder(includes), goLift)
	if err != nil {
		t.Fatal(err)
	}
	return Generate(d, Options{Package: "library", Name: "Library", Spell: goSpell})
}

func TestTheStubsOfAnEdgeAPromotionMadeAreNamedAfterItsChannel(t *testing.T) {
	src, err := generatePromoted(t, library, map[string]string{"MEMBER.puml": `@startuml MEMBER
' CSDF-LANGUAGE go 2
state "none" as memNone
state "active" as memActive
memActive : checkouts ; Nat
[*] --> memNone
memNone --> memActive : OPEN ; ; csdfbuiltin.Eq($checkouts', csdfbuiltin.Int(0))
memActive --> memNone : CLOSE ; $checkouts == 0
' CSDF-POST-MODE predicate
@enduml
`})

	if err != nil {
		t.Fatal(err)
	}
	if want := "func guardCLOSE("; !strings.Contains(string(src), want) {
		t.Errorf("want %q in\n%s", want, src)
	}
}

func TestAnEdgeAPromotionMadeIsSaidByWhereItsLocalEdgeWasDrawn(t *testing.T) {
	_, err := generatePromoted(t, library, map[string]string{"MEMBER.puml": `@startuml MEMBER
' CSDF-LANGUAGE go 2
state "none" as memNone
state "active" as memActive
memActive : checkouts ; Nat
[*] --> memNone
memNone --> memActive : OPEN ; ; csdfbuiltin.Ne($checkouts', csdfbuiltin.Int(1))
' CSDF-POST-MODE predicate
@enduml
`})

	if err == nil {
		t.Fatal("want an error, got none")
	}
	if want := "MEMBER.puml:L7: "; !strings.Contains(err.Error(), want) {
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
' CSDF-POST-MODE predicate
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
	d, err := step2test.Read("test.puml", strings.NewReader(`@startuml Pick
state "a" as a
[*] --> a
a --> a : c?x ; @exists(y : any) (@eq(x, y))

note as channels
  channel c : Nat
end note
' CSDF-POST-MODE predicate
@enduml
`))

	if err != nil {
		t.Fatal(err)
	}

	_, err = Generate(d, Options{Package: "pick", Name: d.Name, Spell: goSpell})

	if want := "test.puml:L4: the construct `exists` over any ranges over values the program is not given"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("want %q, got %v", want, err)
	}
}

func TestTheProgramIsNamedAsTheOptionsSayWhateverTheDiagramIsNamed(t *testing.T) {
	d, err := step2test.Read("test.puml", strings.NewReader("@startuml Clock\nstate \"s\" as s\n[*] --> s\ns --> s : tick\n' CSDF-POST-MODE predicate\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	src, err := Generate(d, Options{Package: "clock", Name: "wall clock", Spell: goSpell})

	if err != nil {
		t.Fatal(err)
	}
	if want := "func StartWallclock() *Party {"; !strings.Contains(string(src), want) {
		t.Errorf("want %q in\n%s", want, src)
	}
}

func TestAProgramWithNoNameIsRefused(t *testing.T) {
	d, err := step2test.Read("test.puml", strings.NewReader("@startuml Clock\nstate \"s\" as s\n[*] --> s\ns --> s : tick\n' CSDF-POST-MODE predicate\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	expr, err := compexpr.ParseExpr(strings.NewReader(`{"op": "REFER", "path": "a.puml"}`))
	if err != nil {
		t.Fatal(err)
	}

	_, errDiagram := Generate(d, Options{Package: "clock", Spell: goSpell})
	_, errTree := GenerateTree(expr, sourcesLoader(t, map[string]string{}), TreeOptions{Package: "clock", Spell: goSpell})

	for _, err := range []error{errDiagram, errTree} {
		if want := "no name to name the program after"; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want one saying %q", err, want)
		}
	}
}

func TestTheProgramOfADiagramWithAMainPlaysItsEnvironmentOnTheConsole(t *testing.T) {
	// Setup
	d, err := step2test.Read("test.puml", strings.NewReader(job))
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(d, Options{Package: "main", Name: d.Name, Main: &Main{}, Spell: goSpell})
	if err != nil {
		t.Fatal(err)
	}

	// Execute: Job terminates once set to 2; a line it cannot read is said.
	out, err := goRunInput(t, src, "package main\n\ntype Nat = int\n", "set 1\nset two\nset 2\n")

	// Assert
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if want := "set 1\nset two: the field 1: invalid character 'w' in literal true (expecting 'r')\nset 2\n✓\n"; out != want {
		t.Errorf("want %q, got %q", want, out)
	}
}

func TestAStubIsNamedAfterTheChannelOfItsEdgeWhereverTheEdgeWasDrawn(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []string
	}{
		"an edge drawn in the file read": {
			source: "@startuml Clock\nstate \"s\" as s\ns : n ; Nat\n[*] --> s : $n' is 0\ns --> s : tick ; the clock may tick ; $n' is $n plus 1\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   []string{"func postStart(", "func guardTick(", "func postTick("},
		},
		"two edges of one channel": {
			source: "@startuml Clock\nstate \"s\" as s\ns : n ; Nat\n[*] --> s : $n' is 0\ns --> s : tick ; the clock may tick ; $n' is $n plus 1\ns --> s : tick ; the clock may tock ; $n' is $n plus 2\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   []string{"func guardTick(", "func guardTick_2("},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, err := step2test.Read("test.puml", strings.NewReader(tt.source))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			src, err := Generate(d, Options{Package: "clock", Name: d.Name, Spell: goSpell})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(string(src), want) {
					t.Errorf("want %q in\n%s", want, src)
				}
			}
		})
	}
}
