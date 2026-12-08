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

// atomOf is the atom of the parts ps, each a string of text or a hole's
// term.
func atomOf(ps ...any) clause.Atom {
	var parts []clause.Part
	for _, p := range ps {
		if text, ok := p.(string); ok {
			parts = append(parts, clause.Text(text))
		} else {
			parts = append(parts, clause.Hole{Term: p.(clause.Term)})
		}
	}
	return clause.Atom{Parts: parts}
}

// withController is stocks whose mode holds c, started by start and
// stepped by the edge tick.
func withController(start, tick string) string {
	return strings.Replace(stocks, "[*] --> running\n", "running : c ; N\n[*] --> running"+start+"\n"+tick, 1)
}

// A local next-state function writes the entry of its instance, reading
// it; a controller's returns its own variables, never the maps, which are
// not its to write, and so does its start (docs/NEXT_STATE_FUNCTIONS.md,
// Promotion).
func TestExpandTreePromotesEachNextStateFunctionIntoWhatItWrites(t *testing.T) {
	c := clause.Free{Name: "c", Primed: true}
	cases := map[string]struct {
		global, local string
		channel       string // the edge whose post is asked, "" for the start
		want          []clause.Apply
	}{
		"a local function, into the entry of its instance": {
			global: stocks, local: stock, channel: "ARRIVE",
			want: []clause.Apply{{Post: atomOf("Arrive(", entry("n", false), ")"), Out: []clause.Output{{Var: entry("n", true), Key: "n"}}}}},
		"a local function giving a sent field, the field as it is": {
			global: stocks, local: strings.Replace(stock, "free --> none", "free --> free : REPORT!r ; ; Report($n)\nnote as channels\n  channel REPORT : N\nend note\nfree --> none", 1), channel: "REPORT",
			want: []clause.Apply{{Post: atomOf("Report(", entry("n", false), ")"), Out: []clause.Output{{Var: entry("n", true), Key: "n"}, {Var: clause.Free{Name: "r"}, Key: "r"}}}}},
		"the controller's function, into its own variables": {
			global: withController(" : Zero()", "running --> running : TICK ; ; Tick($c)\n"), local: stock, channel: "TICK",
			want: []clause.Apply{{Post: atomOf("Tick(", clause.Free{Name: "c"}, ")"), Out: []clause.Output{{Var: c, Key: "c"}}}}},
		"the controller's start, into its own variables": {
			global: withController(" : Zero()", ""), local: stock,
			want: []clause.Apply{{Post: atomOf("Zero()"), Out: []clause.Output{{Var: c, Key: "c"}}}}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, err := expandedNext(t, tc.global, tc.local)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			post := d.InitPost
			if tc.channel != "" {
				post = postOf(t, d, tc.channel)
			}
			if diff := cmp.Diff(tc.want, clause.Applies(post)); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

// An omitted post is the identity on the variables of its target
// (docs/NEXT_STATE_FUNCTIONS.md, An omitted post): promoted, a local one
// keeps the entry of its instance, and the controller's its own variables.
func TestExpandTreeKeepsWhatAnOmittedPostKeeps(t *testing.T) {
	cases := map[string]struct {
		global, channel string
		keep            clause.Formula
	}{
		"a local post, the entry of its instance": {
			global: stocks, channel: "DEPART",
			keep: clause.Builtin{Op: clause.OpEq, Args: []clause.Term{entry("n", true), entry("n", false)}}},
		"the controller's post, its own variables": {
			global: withController(" : Zero()", "running --> running : TICK\n"), channel: "TICK",
			keep: clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "c", Primed: true}, clause.Free{Name: "c"}}}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, err := expandedNext(t, tc.global, stock)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			post := postOf(t, d, tc.channel)
			if !slices.ContainsFunc(clause.Flat(post), func(f clause.Formula) bool { return cmp.Equal(f, tc.keep) }) {
				t.Errorf("the post %v holds no %v", post, tc.keep)
			}
		})
	}
}

// A sync joins the results of next-state functions, which step S6 brings
// (docs/NEXT_STATE_FUNCTIONS.md, Order of implementation): until then it is
// refused, not read as a conjunction. A start omitting its post keeps
// nothing, there being no state before it.
func TestExpandTreeRefusesWhatNoNextStateFunctionGives(t *testing.T) {
	cases := map[string]struct {
		global, want string
	}{
		"a sync": {
			global: strings.Replace(stocks, "[*] --> running\n", "[*] --> running\nnote as n\n  sync MOVE : stocks(a).DEPART, stocks(b).ARRIVE\nend note\n", 1),
			want:   "sync MOVE: a sync of next-state functions is not supported yet"},
		"a start omitting its post to a mode holding a variable": {
			global: withController("", ""),
			want:   "the start edge to running: an omitted post keeps nothing at the start, and running holds c"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := expandedNext(t, tc.global, stock)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error mentioning %q", err, tc.want)
			}
		})
	}
}
