package golang

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf"
	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v9/csdf/lts"
)

const bufferIn = `@startuml In
state "empty" as empty
state "full" as full
full : v ; Nat
[*] --> empty
empty --> full : put?x ; ; @eq(v', x)
full --> empty : mid!v

note as channels
  channel put : Nat
  channel mid : Nat
end note
@enduml
`

// bufferOut refuses to take 2 from In, which In then keeps forever.
const bufferOut = `@startuml Out
state "empty" as empty
state "full" as full
full : w ; Nat
[*] --> empty
empty --> full : mid?y ; @ne(y, 2) ; @eq(w', y)
full --> empty : get!w
full --> full : peek!w

note as channels
  channel mid : Nat
  channel get : Nat
  channel peek : Nat
end note
@enduml
`

const buffers = `{"op": "HIDE", "channels": ["mid"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["mid"], "procs": [{"op": "REFER", "path": "in.puml"}, {"op": "REFER", "path": "out.puml"}]}}`

// randomDriver is a program that starts the process by the function start
// and offers it, at each step, every one of offers, Go expressions of type
// Offer, in a random order, printing the event that happens, until none
// happens for a while; decls declare the types the process names.
func randomDriver(start, decls string, offers ...string) string {
	return `package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

` + decls + `

func main() {
	env := ` + start + `()
	offers := []Offer{
		` + strings.Join(offers, ",\n\t\t") + `,
	}
	for range 40 {
		rand.Shuffle(len(offers), func(i, j int) { offers[i], offers[j] = offers[j], offers[i] })
		done := make(chan string, 1)
		go func() {
			i, vs := env.Choose(offers...)
			parts := []string{offers[i].Channel}
			for _, v := range vs {
				parts = append(parts, fmt.Sprint(v))
			}
			done <- strings.Join(parts, ".")
		}()
		select {
		case label := <-done:
			fmt.Println(label)
		case <-time.After(50 * time.Millisecond):
			return
		}
	}
}
`
}

// assertRunsAreTracesOf runs a program 5 times by run and asserts that what
// each prints is a trace of spec, refused being no trace of it, so that a
// spec that takes everything fails, and that some run takes an event whose
// label starts with seen, so that one that takes nothing does.
func assertRunsAreTracesOf(t *testing.T, spec *lts.LTS, refused []string, seen string, run func() string) {
	t.Helper()
	if err := lts.HasTrace(spec, refused); err == nil {
		t.Fatalf("want %v refused, but it is a trace of the specification", refused)
	}
	seens := 0
	for k := range 5 {
		trace := strings.Fields(run())
		if err := lts.HasTrace(spec, trace); err != nil {
			t.Errorf("run %d: %v", k, err)
		}
		for _, label := range trace {
			if strings.HasPrefix(label, seen) {
				seens++
			}
		}
	}
	if seens == 0 {
		t.Errorf("want some %s in 5 runs, got none", seen)
	}
}

func TestTheTracesOfTheProgramOfATreeAreTracesOfItsComposition(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagram.
	diagrams := map[string]string{"in.puml": bufferIn, "out.puml": bufferOut}
	expr, err := csdf.ParseExpr([]byte(buffers))
	if err != nil {
		t.Fatal(err)
	}
	composed, err := coreio.ComposeTree(expr, sourcesLoader(t, diagrams))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := core.Expand(composed, core.Env{Types: map[string][]core.Value{"Nat": {0, 1, 2}}})
	if err != nil {
		t.Fatal(err)
	}

	// Execute and assert
	// Out refuses 2, so put.2 is never got.
	driver := randomDriver("StartSystem", "type Nat = int",
		`{Channel: "put", Fields: []Field{Is(0)}}`,
		`{Channel: "put", Fields: []Field{Is(1)}}`,
		`{Channel: "put", Fields: []Field{Is(2)}}`,
		`{Channel: "get", Fields: []Field{Any}}`,
		`{Channel: "peek", Fields: []Field{Any}}`)
	assertRunsAreTracesOf(t, spec, []string{"put.2", "get.2"}, "get.", func() string {
		return runTree(t, buffers, diagrams, driver)
	})
}

func TestTheTracesOfTheProgramOfAPromotedDiagramAreTracesOfItsExpansion(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagram.
	includes := map[string]string{"MEMBER.puml": member}
	parsed, err := csdf.Parse("", library)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := coreio.ResolveIncludes(parsed, coreio.SourcesIncluder(includes))
	if err != nil {
		t.Fatal(err)
	}
	prom, err := coreio.ReadPromotionTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	expanded, _, err := coreio.Expand(prom, nil)
	if err != nil {
		t.Fatal(err)
	}
	env := core.Env{Types: map[string][]core.Value{"MemberId": {1, 2}, "Nat": {0}, "Reason": {"late"}}}
	members, err := core.MapType(prom.Families[0], env.Types["MemberId"], env)
	if err != nil {
		t.Fatal(err)
	}
	env.Types[expanded.Types["members"].String()] = members
	spec, err := core.Expand(expanded, env)
	if err != nil {
		t.Fatal(err)
	}

	// Execute and assert
	var offers []string
	for _, id := range []int{1, 2} {
		offers = append(offers,
			fmt.Sprintf(`{Channel: "OPEN", Fields: []Field{Is(%d)}}`, id),
			fmt.Sprintf(`{Channel: "SUSPEND", Fields: []Field{Is(%d), Is("late")}}`, id),
			fmt.Sprintf(`{Channel: "WHY", Fields: []Field{Is(%d), Any}}`, id),
			fmt.Sprintf(`{Channel: "RESUME", Fields: []Field{Is(%d)}}`, id),
			fmt.Sprintf(`{Channel: "CLOSE", Fields: []Field{Is(%d)}}`, id))
	}
	driver := randomDriver("StartLibrary", "type MemberId = int\ntype Nat = int\ntype Reason = string", offers...)
	// WHY says the reason of a suspension, so none before it.
	assertRunsAreTracesOf(t, spec, []string{"OPEN.1", "WHY.1.late"}, "WHY.", func() string {
		return runPromoted(t, "Library", library, includes, driver)
	})
}

const job = `@startuml Job
state "a" as a
a : n ; Nat
[*] --> a : @eq(n', 0)
a --> a : set?m ; ; @eq(n', m)
a --> [*] : @eq(n, 2)

note as channels
  channel set : Nat
end note
@enduml
`

func TestTheTracesOfTheProgramOfADiagramThatTerminatesAreTracesOfIt(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagram.
	d, err := coreio.Read(job)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := core.Expand(d, core.Env{Types: map[string][]core.Value{"Nat": {0, 1, 2}}})
	if err != nil {
		t.Fatal(err)
	}

	// Execute and assert
	// Nothing happens after ✓, which is a trace of no run where it is not last.
	driver := randomDriver("StartJob", "type Nat = int",
		`{Channel: Tick}`,
		`{Channel: "set", Fields: []Field{Is(0)}}`,
		`{Channel: "set", Fields: []Field{Is(1)}}`,
		`{Channel: "set", Fields: []Field{Is(2)}}`)
	assertRunsAreTracesOf(t, spec, []string{"set.1", lts.Tick}, lts.Tick, func() string {
		return runWith(t, job, nil, driver)
	})
}
