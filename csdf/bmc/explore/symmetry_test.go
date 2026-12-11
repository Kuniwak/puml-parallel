package explore

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	symred "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/google/go-cmp/cmp"
)

// memberChecks are the checks of MEMBERS, its member IDs m1 and m2,
// symmetric when symmetric says so.
func memberChecks(symmetric bool) protocol.Checks {
	ids := []*value.Value{value.String("m1"), value.String("m2")}
	reasons := []*value.Value{value.String("延滞"), value.String("規約違反")}
	c := protocol.Checks{Types: map[string]protocol.Type{
		"MemberId":      {Domain: protocol.Domain{Values: &ids}},
		"SuspendReason": {Domain: protocol.Domain{Values: &reasons}},
	}}
	if symmetric {
		c.Symmetric = []string{"MemberId"}
	}
	return c
}

// telling is a TellsApart that answers why of every atom, and
// moduleTelling a ModuleTellsApart that answers why.
func telling(why string) TellsApart {
	return func(clause.AtomWire, []int, []int, Holding[int], [][]string) (string, error) { return why, nil }
}

func moduleTelling(why string) ModuleTellsApart {
	return func([]string, []string, Holding[string], [][]string) (string, error) { return why, nil }
}

// symmetric are answers saying nothing tells the IDs apart.
var symmetric = Symmetry{TellsApart: telling(""), ModuleTellsApart: moduleTelling(""), EnvironmentTellsApart: ReadsNoBody}

// newMemberSymmetry is the declaration of SYMMETRIC of MEMBERS, refused
// at the first thing judging it with answers finds.
func newMemberSymmetry(t *testing.T, checks protocol.Checks, answers Symmetry) (*symmetry, error) {
	t.Helper()
	sy, err := declaredSymmetry(loadTestdata(t, "MEMBERS"), checks)
	if err != nil {
		return nil, err
	}
	refuse := func(f symred.Finding) error { return symred.Errorf("%s", f.Why) }
	if err := sy.judge(checks, &fakeSide{}, answers, typeSet{types: checks.Types}, refuse); err != nil {
		return nil, err
	}
	return sy, nil
}

// renamingOf is the renaming of a state the annotation of sy gives, as the
// driver of an emitted model renames by it.
func renamingOf(sy *symmetry) *symred.Renaming {
	a := sy.annotation()
	return symred.New(sy.idset, a.Names, a.Fields, a.Maps, sy.m.vars)
}

func TestJudgingRefusesWhatTellsTheIDsApart(t *testing.T) {
	refusing := errors.New("the glue does not answer symmetric")
	tests := map[string]struct {
		symmetric   bool
		environment map[string]protocol.Given
		answers     Symmetry
		want        string
	}{
		"no type declared symmetric": {answers: symmetric, want: "--symmetry needs the checks module to declare SYMMETRIC, the types whose values may be renamed"},
		"a function nothing decides": {symmetric: true, environment: map[string]protocol.Given{"f": {}}, answers: symmetric,
			want: "nothing decides the environment's functions 'f'; give each in ENVIRONMENT"},
		"an atom ordering an ID": {symmetric: true, answers: Symmetry{TellsApart: telling("argument 0 is ordered"), ModuleTellsApart: moduleTelling(""), EnvironmentTellsApart: ReadsNoBody},
			want: `the atom '$_0 == 0' tells the symmetric IDs apart: argument 0 is ordered; drop its type from SYMMETRIC or change the atom`},
		"a checks module ordering an ID": {symmetric: true, answers: Symmetry{TellsApart: telling(""), ModuleTellsApart: moduleTelling("m.py:3: i is ordered"), EnvironmentTellsApart: ReadsNoBody},
			want: "m.py:3: i is ordered; drop its type from SYMMETRIC or change the checks module"},
		"a glue that does not answer": {symmetric: true,
			answers: Symmetry{TellsApart: func(clause.AtomWire, []int, []int, Holding[int], [][]string) (string, error) { return "", refusing }, ModuleTellsApart: moduleTelling(""), EnvironmentTellsApart: ReadsNoBody},
			want:    refusing.Error()},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			checks := memberChecks(tc.symmetric)
			checks.Environment = tc.environment
			_, err := newMemberSymmetry(t, checks, tc.answers)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error holding %q, got %v", tc.want, err)
			}
		})
	}
}

func TestJudgingAsksOfTheMembersMap(t *testing.T) {
	// Setup
	var maps []string
	answers := Symmetry{TellsApart: telling(""), ModuleTellsApart: func(_ []string, ms []string, _ Holding[string], _ [][]string) (string, error) {
		maps = ms
		return "", nil
	}, EnvironmentTellsApart: ReadsNoBody}

	// Execute
	_, err := newMemberSymmetry(t, memberChecks(true), answers)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(maps) != 1 || maps[0] != "members" {
		t.Errorf("want the module asked of the map members, got %v", maps)
	}
}

func TestCanonicalIsOneStateForEveryRenaming(t *testing.T) {
	// Setup
	sy, err := newMemberSymmetry(t, memberChecks(true), symmetric)
	if err != nil {
		t.Fatal(err)
	}
	active := value.Rec("memActive", value.Map(value.Entry{Key: value.String("checkouts"), Val: value.Int(0)}))
	of := func(id string) []*value.Value {
		return []*value.Value{value.Map(value.Entry{Key: value.String(id), Val: active})}
	}

	// Execute
	a, errA := renamingOf(sy).Canonical("running", of("m1"), nil)
	b, errB := renamingOf(sy).Canonical("running", of("m2"), nil)

	// Assert
	if err := errors.Join(errA, errB); err != nil {
		t.Fatal(err)
	}
	if !value.State(a).Equal(b) {
		t.Errorf("want one representative, got %v and %v", a, b)
	}
}

func TestCanonicalRefusesAStateHoldingAnIDWhereNothingForesawOne(t *testing.T) {
	// Setup
	sy, err := newMemberSymmetry(t, memberChecks(true), symmetric)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = renamingOf(sy).Canonical("running", []*value.Value{value.Map()}, []*value.Value{value.String("m1")})

	// Assert
	var se *symred.Error
	if !errors.As(err, &se) || !strings.Contains(se.Why, "a ghost holds") {
		t.Errorf("want a symmetry.Error saying a ghost holds an ID, got %v", err)
	}
}

func TestAVariableAnExistsBindsCarriesAnIDWhenItsTypeHoldsOne(t *testing.T) {
	// Setup: the type J is named like no variable.
	checks := memberChecks(true)
	ids := []*value.Value{value.String("m1"), value.String("m2")}
	checks.Types["J"] = protocol.Type{Domain: protocol.Domain{Values: &ids}}
	sy, err := newMemberSymmetry(t, checks, symmetric)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	ofJ := sy.carries(clause.Bound{Index: 0}, []string{"J"}, sy.ids, sy.fields)
	ofReason := sy.carries(clause.Bound{Index: 0}, []string{"SuspendReason"}, sy.ids, sy.fields)

	// Assert
	if !ofJ || ofReason {
		t.Errorf("want a variable of J to carry an ID and one of SuspendReason not, got %v and %v", ofJ, ofReason)
	}
}

// membersDiagram is the diagram of testdata/MEMBERS.json.
func membersDiagram(t *testing.T) *core.Diagram {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "MEMBERS.json"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// untypedArgument is a diagram applying f to n, an ID, and m, of no type
// to try f of, its edge drawn at line 7, and its checks.
func untypedArgument(t *testing.T) (*core.Diagram, protocol.Checks) {
	t.Helper()
	ids := &[]*value.Value{value.String("a"), value.String("b")}
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s"}, Vars: map[string][]string{"s": {"n", "m"}},
		Types: map[string]types.Type{"n": types.Named("ID")}, Init: "s", InitPost: parsed(t, "@eq(n', \"a\") ∧ @eq(m', 0)"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"}, Post: parsed(t, "@eq(n', f(n, m)) ∧ @eq(m', m)"),
			Drawn: []core.Position{{Line: 7}}}}}
	return d, protocol.Checks{Types: map[string]protocol.Type{"ID": {Domain: protocol.Domain{Values: ids}}}, Symmetric: []string{"ID"},
		Environment: map[string]protocol.Given{"f": {Function: true}}}
}

// unreadable is a diagram of a post of a next-state function, which the
// walk does not read, and its checks.
func unreadable(t *testing.T) (*core.Diagram, protocol.Checks) {
	t.Helper()
	ids := &[]*value.Value{value.String("a"), value.String("b")}
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s"}, Init: "s",
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"}, Post: clause.And{Conjuncts: []clause.Formula{clause.Promote{}}}}}}
	return d, protocol.Checks{Types: map[string]protocol.Type{"ID": {Domain: protocol.Domain{Values: ids}}}, Symmetric: []string{"ID"}}
}

func TestJudgeSymmetryFindsWhateverTellsTheIDsApart(t *testing.T) {
	members := func(symmetric bool) func(t *testing.T) (*core.Diagram, protocol.Checks) {
		return func(t *testing.T) (*core.Diagram, protocol.Checks) { return membersDiagram(t), memberChecks(symmetric) }
	}
	unanswered := func(clause.AtomWire, []int, []int, Holding[int], [][]string) (string, error) {
		return "", &UnansweredError{Why: "no glue"}
	}
	tests := map[string]struct {
		diagram func(t *testing.T) (*core.Diagram, protocol.Checks)
		answers Symmetry
		want    []symred.Finding
	}{
		"nothing declared, nothing judged": {diagram: members(false),
			answers: Symmetry{TellsApart: telling("never asked"), ModuleTellsApart: moduleTelling("never asked"), EnvironmentTellsApart: ReadsNoBody}},
		"nothing telling the IDs apart": {diagram: members(true), answers: symmetric},
		"an atom on the line of its edge and the checks module, both found": {diagram: members(true),
			answers: Symmetry{TellsApart: telling("argument 0 is ordered"), ModuleTellsApart: moduleTelling("m.py:3: i is ordered"), EnvironmentTellsApart: ReadsNoBody},
			want: []symred.Finding{
				{Line: 25, Why: "the atom '$_0 == 0' tells the symmetric IDs apart: argument 0 is ordered; drop its type from SYMMETRIC or change the atom"},
				{Line: 22, Why: "the atom '$_0 == 0' tells the symmetric IDs apart: argument 0 is ordered; drop its type from SYMMETRIC or change the atom"},
				{Why: "m.py:3: i is ordered; drop its type from SYMMETRIC or change the checks module"},
			}},
		"an unanswered question unjudged, the judging going on": {diagram: members(true),
			answers: Symmetry{TellsApart: unanswered, ModuleTellsApart: moduleTelling("m.py:3: i is ordered"), EnvironmentTellsApart: ReadsNoBody},
			want: []symred.Finding{
				{Line: 25, Why: "no glue", Unjudged: true},
				{Line: 22, Why: "no glue", Unjudged: true},
				{Why: "m.py:3: i is ordered; drop its type from SYMMETRIC or change the checks module"},
			}},
		"a function of an untyped argument unjudged": {diagram: untypedArgument, answers: symmetric,
			want: []symred.Finding{
				{Why: `the literal "a" names the symmetric ID 'a', which tells the IDs apart; drop its type from SYMMETRIC or change the clause`},
				{Line: 7, Why: "the function of the environment 'f' reads a symmetric ID, and --symmetry checks a function given by trying every value of its arguments, but an argument has no type to list them (it is of any, or of a type TYPES does not give); give it a constant, pass it a typed name, or drop its type from SYMMETRIC", Unjudged: true},
			}},
		"a diagram the walk does not read unjudged": {diagram: unreadable, answers: symmetric,
			want: []symred.Finding{{Why: "the walk does not read the diagram, so nothing is judged of it: explore.LoadDiagram: s --> s : c: clause.Promote{Op:\"\", Body:clause.And{Conjuncts:[]clause.Formula(nil)}, Map:clause.Term(nil), Key:clause.Term(nil), Source:\"\", Target:\"\", Locals:[]string(nil)} is no conjunct", Unjudged: true}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, checks := tc.diagram(t)

			// Execute
			found, err := JudgeSymmetry(d, checks, &fakeSide{}, tc.answers)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, found); diff != "" {
				t.Errorf("findings (-want +got):\n%s", diff)
			}
		})
	}
}
