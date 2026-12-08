package coreio_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// stock is a local diagram of next-state functions: OPEN creates an
// instance by one, ARRIVE steps it by another, DEPART keeps it by an
// omitted post, and CLOSE deletes it.
const stock = `@startuml
state "なし" as none
state "空き" as free
free : n ; N
[*] --> none
none --> free : OPEN ; ; Open()
free --> free : ARRIVE ; ; Arrive($n)
free --> free : DEPART ; $n > 0
free --> none : CLOSE ; $n == 0
' CSDF-POST-MODE next-state-func
@enduml
`

// stocks is a global diagram of next-state functions promoting stock.
const stocks = `@startuml
state "稼働中" as running {
  state "stocks : (k : K) ⇸ Stock" as rs <<promote>> {
    !include S.puml
  }
}
[*] --> running
' CSDF-POST-MODE next-state-func
@enduml
`

// expandedNext is the expansion of global, its !include S.puml reading
// local.
func expandedNext(t *testing.T, global, local string) (*core.Diagram, error) {
	t.Helper()
	parsed, err := csdf.Parse("", global)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := coreio.ResolveIncludes(parsed, files(map[string]string{"S.puml": local}))
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := coreio.ExpandTree(tree, coreio.NoLift, nil)
	return d, err
}

// postOf is the post of the edge of d on channel.
func postOf(t *testing.T, d *core.Diagram, channel string) clause.And {
	t.Helper()
	for _, e := range d.Edges {
		if e.Event.Channel == channel {
			return e.Post
		}
	}
	t.Fatalf("no edge on %s", channel)
	return clause.And{}
}

func TestExpandTreeOfNextStateFunctionsIsInThatPostMode(t *testing.T) {
	// Execute
	d, err := expandedNext(t, stocks, stock)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d.PostMode != core.PostModeNextStateFunc {
		t.Errorf("got %s, want next-state-func", d.PostMode)
	}
}

// entry is stocks[k].v, of the map after the step when primed.
func entry(v string, primed bool) clause.Term {
	return clause.Field{Of: clause.Index{Map: clause.Free{Name: "stocks", Primed: primed}, Key: clause.Free{Name: "k"}}, Name: v}
}

// applies are the applies among the conjuncts of post.
func applies(post clause.And) []clause.Apply {
	var out []clause.Apply
	for _, c := range clause.Flat(post) {
		if a, ok := c.(clause.Apply); ok {
			out = append(out, a)
		}
	}
	return out
}

func TestExpandTreeWritesWhatALocalNextStateFunctionReturnsIntoTheEntryOfItsInstance(t *testing.T) {
	// Execute
	d, err := expandedNext(t, stocks, stock)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	got := applies(postOf(t, d, "ARRIVE"))
	want := []clause.Apply{{Post: clause.Atom{Parts: []clause.Part{clause.Text("Arrive("), clause.Hole{Term: entry("n", false)}, clause.Text(")")}}, Out: []clause.Output{{Var: entry("n", true), Key: "n"}}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

// An omitted local post is the identity on the variables of its target,
// which, promoted, keeps them in the entry of the instance.
func TestExpandTreeKeepsTheEntryOfAnInstanceWhoseLocalPostIsOmitted(t *testing.T) {
	// Execute
	d, err := expandedNext(t, stocks, stock)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	keep := clause.Builtin{Op: clause.OpEq, Args: []clause.Term{entry("n", true), entry("n", false)}}
	post := postOf(t, d, "DEPART")
	if !slices.ContainsFunc(clause.Flat(post), func(c clause.Formula) bool { return cmp.Equal(c, clause.Formula(keep)) }) {
		t.Errorf("the post %v keeps no stocks[k].n", post)
	}
}

// A sync joins the results of next-state functions, which step S6 brings
// (docs/NEXT_STATE_FUNCTIONS.md, Order of implementation): until then it is
// refused, not read as a conjunction.
func TestExpandTreeRefusesASyncOfNextStateFunctions(t *testing.T) {
	// Setup
	global := strings.Replace(stocks, "[*] --> running\n", "[*] --> running\nnote as n\n  sync MOVE : stocks(a).DEPART, stocks(b).ARRIVE\nend note\n", 1)

	// Execute
	_, err := expandedNext(t, global, stock)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "sync MOVE: a sync of next-state functions is not supported yet") {
		t.Errorf("got %v, want a refusal of the sync", err)
	}
}

// A controller's next-state function returns its own variables, never the
// maps, which are not its to write (docs/NEXT_STATE_FUNCTIONS.md,
// Promotion); its start returns them, the maps starting empty.
func TestExpandTreeReadsTheControllersPostsAsNextStateFunctionsOfItsOwnVariables(t *testing.T) {
	// Setup
	global := strings.Replace(stocks, "[*] --> running\n", "running : c ; N\n[*] --> running : Zero()\nrunning --> running : TICK ; ; Tick($c)\n", 1)

	// Execute
	d, err := expandedNext(t, global, stock)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	c := clause.Free{Name: "c", Primed: true}
	tick := []clause.Apply{{Post: clause.Atom{Parts: []clause.Part{clause.Text("Tick("), clause.Hole{Term: clause.Free{Name: "c"}}, clause.Text(")")}}, Out: []clause.Output{{Var: c, Key: "c"}}}}
	if diff := cmp.Diff(tick, applies(postOf(t, d, "TICK"))); diff != "" {
		t.Errorf("TICK (-want +got):\n%s", diff)
	}
	zero := []clause.Apply{{Post: clause.Atom{Parts: []clause.Part{clause.Text("Zero()")}}, Out: []clause.Output{{Var: c, Key: "c"}}}}
	if diff := cmp.Diff(zero, applies(d.InitPost)); diff != "" {
		t.Errorf("the start (-want +got):\n%s", diff)
	}
}

// An omitted post of the controller keeps its own variables, as an
// omitted post does (docs/NEXT_STATE_FUNCTIONS.md, An omitted post).
func TestExpandTreeKeepsTheControllersVariablesOnAnEdgeOmittingItsPost(t *testing.T) {
	// Setup
	global := strings.Replace(stocks, "[*] --> running\n", "running : c ; N\n[*] --> running : Zero()\nrunning --> running : TICK\n", 1)

	// Execute
	d, err := expandedNext(t, global, stock)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	keep := clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "c", Primed: true}, clause.Free{Name: "c"}}}
	post := postOf(t, d, "TICK")
	if !slices.ContainsFunc(clause.Flat(post), func(f clause.Formula) bool { return cmp.Equal(f, clause.Formula(keep)) }) {
		t.Errorf("the post %v keeps no c", post)
	}
}

// A start edge omitting its post keeps nothing, there being no state
// before it, so the controller's variables would have no value.
func TestExpandTreeRefusesAGlobalStartOmittingItsPostToAModeHoldingAVariable(t *testing.T) {
	// Setup
	global := strings.Replace(stocks, "[*] --> running\n", "running : c ; N\n[*] --> running\n", 1)

	// Execute
	_, err := expandedNext(t, global, stock)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the start edge to running: an omitted post keeps nothing at the start, and running holds c") {
		t.Errorf("got %v, want the start refused", err)
	}
}

// A next-state function gives a sent field naming no variable, so its
// local edge may send it, promoted as it is.
func TestExpandTreePromotesAFieldALocalNextStateFunctionGives(t *testing.T) {
	// Setup
	local := strings.Replace(stock, "free --> none", "free --> free : REPORT!r ; ; Report($n)\nnote as channels\n  channel REPORT : N\nend note\nfree --> none", 1)

	// Execute
	d, err := expandedNext(t, stocks, local)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []clause.Output{{Var: entry("n", true), Key: "n"}, {Var: clause.Free{Name: "r"}, Key: "r"}}
	got := applies(postOf(t, d, "REPORT"))
	if len(got) != 1 || !cmp.Equal(want, got[0].Out) {
		t.Errorf("got %v, want one apply binding %v", got, want)
	}
}
