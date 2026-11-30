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

// randomEnvironment offers, at each step, every visible event of the
// buffers in a random order, and prints the event that happens, until none
// happens for a while.
const randomEnvironment = `package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

type Nat = int

func main() {
	env := StartSystem()
	offers := []Offer{
		{Channel: "put", Fields: []Field{Is(0)}},
		{Channel: "put", Fields: []Field{Is(1)}},
		{Channel: "put", Fields: []Field{Is(2)}},
		{Channel: "get", Fields: []Field{Any}},
		{Channel: "peek", Fields: []Field{Any}},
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

func TestTheTracesOfTheProgramOfATreeAreTracesOfItsComposition(t *testing.T) {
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

	if err := isTrace(spec, []string{"put.2", "get.2"}); err == nil {
		t.Fatalf("want put.2 get.2 refused, since Out refuses 2, but it is a trace of the composition")
	}

	gets := 0
	for run := range 5 {
		out := runTree(t, buffers, diagrams, randomEnvironment)

		trace := strings.Fields(out)
		if err := isTrace(spec, trace); err != nil {
			t.Errorf("run %d: %v", run, err)
		}
		for _, label := range trace {
			if strings.HasPrefix(label, "get.") {
				gets++
			}
		}
	}
	if gets == 0 {
		t.Errorf("want some get through the hidden mid in 5 runs, got none")
	}
}

// isTrace says how trace is not a trace of l, or nil when it is.
func isTrace(l *lts.LTS, trace []string) error {
	s := l.TauClosure(lts.Set{l.Init: true})
	for i, label := range trace {
		s = l.After(s, label)
		if len(s) == 0 {
			return fmt.Errorf("%s, after %v, is no event of the composition", label, trace[:i])
		}
	}
	return nil
}

// randomMembers offers, at each step, every event of the library of two
// members in a random order, and prints the event that happens, until none
// happens for a while.
const randomMembers = `package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

type MemberId = int
type Nat = int
type Reason = string

func main() {
	env := StartLibrary()
	var offers []Offer
	for _, id := range []int{1, 2} {
		offers = append(offers,
			Offer{Channel: "OPEN", Fields: []Field{Is(id)}},
			Offer{Channel: "SUSPEND", Fields: []Field{Is(id), Is("late")}},
			Offer{Channel: "WHY", Fields: []Field{Is(id), Any}},
			Offer{Channel: "RESUME", Fields: []Field{Is(id)}},
			Offer{Channel: "CLOSE", Fields: []Field{Is(id)}},
		)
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

func TestTheTracesOfTheProgramOfAPromotedDiagramAreTracesOfItsExpansion(t *testing.T) {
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

	if err := isTrace(spec, []string{"OPEN.1", "WHY.1.late"}); err == nil {
		t.Fatalf("want WHY.1.late refused before SUSPEND.1.late, but it is a trace of the expansion")
	}

	whys := 0
	for run := range 5 {
		out := runPromoted(t, "Library", library, includes, randomMembers)

		trace := strings.Fields(out)
		if err := isTrace(spec, trace); err != nil {
			t.Errorf("run %d: %v", run, err)
		}
		for _, label := range trace {
			if strings.HasPrefix(label, "WHY.") {
				whys++
			}
		}
	}
	if whys == 0 {
		t.Errorf("want some WHY in 5 runs, got none")
	}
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

// randomJob offers, at each step, ✓ and every set in a random order, and
// prints the event that happens, until none happens for a while.
const randomJob = `package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

type Nat = int

func main() {
	env := StartJob()
	offers := []Offer{
		{Channel: Tick},
		{Channel: "set", Fields: []Field{Is(0)}},
		{Channel: "set", Fields: []Field{Is(1)}},
		{Channel: "set", Fields: []Field{Is(2)}},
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

func TestTheTracesOfTheProgramOfADiagramThatTerminatesAreTracesOfIt(t *testing.T) {
	d, err := coreio.Read(job)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := core.Expand(d, core.Env{Types: map[string][]core.Value{"Nat": {0, 1, 2}}})
	if err != nil {
		t.Fatal(err)
	}

	if err := isTrace(spec, []string{"set.1", lts.Tick}); err == nil {
		t.Fatalf("want ✓ refused after set.1, but it is a trace of the diagram")
	}

	ticks := 0
	for run := range 5 {
		out := runWith(t, job, nil, randomJob)

		trace := strings.Fields(out)
		if err := isTrace(spec, trace); err != nil {
			t.Errorf("run %d: %v", run, err)
		}
		for i, label := range trace {
			if label == lts.Tick {
				ticks++
				if i != len(trace)-1 {
					t.Errorf("run %d: want nothing after ✓, got %v", run, trace[i+1:])
				}
			}
		}
	}
	if ticks == 0 {
		t.Errorf("want ✓ in some of 5 runs, got none")
	}
}
