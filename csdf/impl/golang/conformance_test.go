package golang

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
@enduml
`

const buffers = `{"op": "HIDE", "channels": ["mid"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["mid"], "procs": [{"op": "REFER", "path": "in.puml"}, {"op": "REFER", "path": "out.puml"}]}}`

// matching is whether a label is one of those patterns match: a pattern is
// a label whose fields may be *, which matches any value.
func matching(patterns []string) func(string) bool {
	return func(label string) bool {
		return slices.ContainsFunc(patterns, func(p string) bool {
			ls, ps := strings.Split(label, "."), strings.Split(p, ".")
			if len(ls) != len(ps) {
				return false
			}
			for i := range ls {
				if ps[i] != "*" && ps[i] != ls[i] {
					return false
				}
			}
			return true
		})
	}
}

// randomDriver is a program that starts the process by the function start
// and offers it, at each step, every one of offers, Go expressions of type
// Offer, in a random order, printing the event that happens, until none can
// happen any more, when it prints that the process refuses them; decls
// declare the types the process names. It prints first the seed of its
// order, which $CSDF_SEED gives it again to replay a run.
func randomDriver(start, decls string, offers ...string) string {
	return `package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

` + decls + `

func main() {
	seed := rand.Uint64()
	if s := os.Getenv("CSDF_SEED"); s != "" {
		var err error
		if seed, err = strconv.ParseUint(s, 10, 64); err != nil {
			panic(err)
		}
	}
	fmt.Println("seed", seed)
	random := rand.New(rand.NewPCG(seed, seed))
	env := ` + start + `()
	offers := []Offer{
		` + strings.Join(offers, ",\n\t\t") + `,
	}
	for range 40 {
		random.Shuffle(len(offers), func(i, j int) { offers[i], offers[j] = offers[j], offers[i] })
		i, vs := env.ChooseUnlessRefused(offers...)
		if i < 0 {
			fmt.Println(refused(offers))
			return
		}
		parts := []string{offers[i].Channel}
		for _, v := range vs {
			parts = append(parts, fmt.Sprint(v))
		}
		fmt.Println(strings.Join(parts, "."))
	}
}

// refused is the line saying the process refuses offers, each a label
// whose field a value is sent of, or * for one received.
func refused(offers []Offer) string {
	line := "refused"
	for _, o := range offers {
		line += " " + o.Channel
		for _, f := range o.Fields {
			if f.fixed {
				line += "." + fmt.Sprint(f.value)
			} else {
				line += ".*"
			}
		}
	}
	return line
}
`
}

// assertRunsAreTracesOf runs a program of randomDriver by run, 5 times and
// up to 20 while none has taken an event whose label starts with seen, and
// asserts that what each prints is a trace of spec, and what it refuses at
// its end a refusal of spec after it, refused being no trace of spec, so
// that a spec that takes everything fails, and that some run takes such an
// event, so that one that takes nothing does.
func assertRunsAreTracesOf(t *testing.T, spec *lts.LTS, refused []string, seen string, run func() string) {
	t.Helper()
	if err := spec.CheckTrace(refused); err == nil {
		t.Fatalf("want %v refused, but it is a trace of the specification", refused)
	}
	seens := 0
	var runs []string
	// Each run is checked, five at least; more are run, up to 20, while none
	// has taken an event starting with seen, so that a random walk that
	// misses it now and then does not fail the test.
	for k := 0; k < 5 || (seens == 0 && k < 20); k++ {
		lines := strings.Split(strings.TrimSpace(run()), "\n")
		seed, trace := strings.TrimPrefix(lines[0], "seed "), lines[1:]
		var refusal []string
		ended := "the limit of steps"
		if last := trace[len(trace)-1]; strings.HasPrefix(last, "refused") {
			trace, refusal = trace[:len(trace)-1], strings.Fields(last)[1:]
			ended = "a refusal"
		}
		if err := spec.CheckTrace(trace); err != nil {
			t.Errorf("run %d (CSDF_SEED=%s): %v", k, seed, err)
		} else if err := spec.CheckRefusal(trace, matching(refusal)); err != nil {
			t.Errorf("run %d (CSDF_SEED=%s): %v", k, seed, err)
		}
		n := 0
		for _, label := range trace {
			if strings.HasPrefix(label, seen) {
				n++
			}
		}
		seens += n
		// Each run logs its length, how it ended and how many events
		// starting with seen it took, so that a run taking none tells
		// whether it was cut by a refusal or walked every step without one.
		t.Logf("run %d (CSDF_SEED=%s): %d labels, %d starting with %s, ended by %s", k, seed, len(trace), n, seen, ended)
		runs = append(runs, fmt.Sprintf("run %d (ended by %s): %s", k, ended, strings.Join(trace, " ")))
	}
	if seens == 0 {
		t.Errorf("want some %s in %d runs, got none:\n%s", seen, len(runs), strings.Join(runs, "\n"))
	}
}

func TestTheTracesOfTheProgramOfATreeAreTracesOfItsComposition(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagram.
	diagrams := map[string]string{"in.puml": bufferIn, "out.puml": bufferOut}
	expr, err := compexpr.ParseExpr(strings.NewReader(buffers))
	if err != nil {
		t.Fatal(err)
	}
	composed, err := coreio.ComposeTree(expr, sourcesLoader(t, diagrams))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := coresem.Expand(composed, core.Env{Types: map[string][]core.Value{"Nat": {0, 1, 2}}})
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
	parsed, err := step2test.Diagram("", strings.NewReader(library))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := coreio.ResolveIncludes(parsed, coreio.SourcesIncluder(includes))
	if err != nil {
		t.Fatal(err)
	}
	prom, err := coreio.ReadPromotionTree("test.puml", tree, goLift, nil)
	if err != nil {
		t.Fatal(err)
	}
	expanded, _, err := coreio.Expand(prom)
	if err != nil {
		t.Fatal(err)
	}
	env := core.Env{Types: map[string][]core.Value{"MemberId": {1, 2}, "Nat": {0}, "Reason": {"late"}}}
	members, err := core.MapType(prom.Families[0], env.Types["MemberId"], env)
	if err != nil {
		t.Fatal(err)
	}
	env.Types[expanded.Types["members"].String()] = members
	spec, err := coresem.Expand(expanded, env)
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
	// WHY says the reason of a suspension, so none before it. About one run
	// in four takes no WHY in its 40 steps (32 of 120 measured).
	assertRunsAreTracesOf(t, spec, []string{"OPEN.1", "WHY.1.late"}, "WHY.", func() string {
		return runPromoted(t, "Library", library, includes, driver)
	})
}

const job = `@startuml Job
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
`

func TestTheTracesOfTheProgramOfADiagramThatTerminatesAreTracesOfIt(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagram.
	d, err := step2test.Read("test.puml", strings.NewReader(job))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := coresem.Expand(d, core.Env{Types: map[string][]core.Value{"Nat": {0, 1, 2}}})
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

// takes receives c and then only takes a.
const takes = `@startuml Takes
state "s0" as s0
state "s1" as s1
[*] --> s0
s0 --> s1 : c?x
s1 --> s1 : a

note as channels
  channel c : Nat
end note
' CSDF-POST-MODE predicate
@enduml
`

// keeps receives c first, and sends it only then.
const keeps = `@startuml Keeps
state "q0" as q0
state "q1" as q1
q1 : w ; Nat
[*] --> q0
q0 --> q1 : c?y ; ; @eq(w', y)
q1 --> q0 : c!w

note as channels
  channel c : Nat
end note
' CSDF-POST-MODE predicate
@enduml
`

const takesKeeps = `{"op": "HIDE", "channels": ["c"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["c"], "procs": [{"op": "REFER", "path": "takes.puml"}, {"op": "REFER", "path": "keeps.puml"}]}}`

func TestTheProgramOfATreeWhoseHiddenFieldNoProcessSendsRefusesWhatItsCompositionDoes(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagram.
	diagrams := map[string]string{"takes.puml": takes, "keeps.puml": keeps}
	expr, err := compexpr.ParseExpr(strings.NewReader(takesKeeps))
	if err != nil {
		t.Fatal(err)
	}
	composed, err := coreio.ComposeTree(expr, sourcesLoader(t, diagrams))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := coresem.Expand(composed, core.Env{Types: map[string][]core.Value{"Nat": {0, 1}}})
	if err != nil {
		t.Fatal(err)
	}

	// Execute and assert: a happens only once the hidden c has chosen its
	// value, which no process sends.
	driver := randomDriver("StartSystem", "type Nat int\n\nfunc ValuesOfNat() []Nat { return []Nat{0, 1} }", `{Channel: "a"}`)
	assertRunsAreTracesOf(t, spec, []string{"c.0"}, "a", func() string {
		return runTree(t, takesKeeps, diagrams, driver)
	})
}
