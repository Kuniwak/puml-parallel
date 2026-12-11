package explore

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	symred "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// memberChecks are the checks of MEMBERS, its member IDs m1 and m2,
// symmetric when symmetric says so.
func memberChecks(symmetric bool) glue.Checks {
	ids := []*value.Value{value.String("m1"), value.String("m2")}
	reasons := []*value.Value{value.String("延滞"), value.String("規約違反")}
	c := glue.Checks{Types: map[string]glue.Type{
		"MemberId":      {Domain: glue.Domain{Values: &ids}},
		"SuspendReason": {Domain: glue.Domain{Values: &reasons}},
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

// newMemberSymmetry is the symmetry reduction of MEMBERS with answers.
func newMemberSymmetry(t *testing.T, checks glue.Checks, answers Symmetry) (*symmetry, error) {
	t.Helper()
	return newSymmetry(loadTestdata(t, "MEMBERS"), checks, &fakeSide{}, answers, typeSet{types: checks.Types})
}

func TestNewSymmetryRefusesWhatTellsTheIDsApart(t *testing.T) {
	refusing := errors.New("the glue does not answer symmetric")
	tests := map[string]struct {
		symmetric   bool
		environment map[string]glue.Given
		answers     Symmetry
		want        string
	}{
		"no type declared symmetric": {answers: symmetric, want: "--symmetry needs the checks module to declare SYMMETRIC, the types whose values may be renamed"},
		"a function nothing decides": {symmetric: true, environment: map[string]glue.Given{"f": {}}, answers: symmetric,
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

func TestNewSymmetryAsksOfTheMembersMap(t *testing.T) {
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
	a, errA := sy.renaming.Canonical("running", of("m1"), nil)
	b, errB := sy.renaming.Canonical("running", of("m2"), nil)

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
	_, err = sy.renaming.Canonical("running", []*value.Value{value.Map()}, []*value.Value{value.String("m1")})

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
	checks.Types["J"] = glue.Type{Domain: glue.Domain{Values: &ids}}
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

func TestAdaptedSymmetricGivesOneRepresentativeOfEveryRenaming(t *testing.T) {
	// Setup
	mo, err := Adapt(loadTestdata(t, "MEMBERS"), memberChecks(true), CachedSides(&fakeSide{}), "", func() (*Symmetry, error) { return &symmetric, nil })
	if err != nil {
		t.Fatal(err)
	}
	active := value.Rec("memActive", value.Map(value.Entry{Key: value.String("checkouts"), Val: value.Int(0)}))
	of := func(id string) model.State {
		return model.State{Control: "running", Values: []*value.Value{value.Map(value.Entry{Key: value.String(id), Val: active})}, Ghosts: []*value.Value{}}
	}

	// Execute
	representative, err := mo.Symmetric()
	if err != nil {
		t.Fatal(err)
	}
	a, errA := representative(of("m1"))
	b, errB := representative(of("m2"))

	// Assert
	if err := errors.Join(errA, errB); err != nil {
		t.Fatal(err)
	}
	if !a.Key().Equal(b.Key()) {
		t.Errorf("want one representative, got %v and %v", a, b)
	}
}

func TestAdaptedSymmetricRenamesNothingOrRefusesTheDeclaration(t *testing.T) {
	tests := map[string]struct {
		checks   glue.Checks
		symmetry func() (*Symmetry, error)
		wantErr  string
	}{
		"no glue answering symmetry": {checks: memberChecks(true), symmetry: NoSymmetry},
		"no SYMMETRIC": {checks: memberChecks(false), symmetry: func() (*Symmetry, error) { return &symmetric, nil },
			wantErr: "--symmetry needs the checks module to declare SYMMETRIC, the types whose values may be renamed"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			mo, err := Adapt(loadTestdata(t, "MEMBERS"), tc.checks, CachedSides(&fakeSide{}), "", tc.symmetry)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			representative, err := mo.Symmetric()

			// Assert
			if tc.wantErr == "" && (err != nil || representative != nil) {
				t.Errorf("Symmetric() = %v, %v; want nil, nil", representative != nil, err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Errorf("Symmetric() error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestJudgeSymmetryFindsWhateverTellsTheIDsApart(t *testing.T) {
	tests := map[string]struct {
		symmetric bool
		answers   Symmetry
		want      []string
	}{
		"nothing declared, nothing judged": {answers: Symmetry{TellsApart: telling("never asked"), ModuleTellsApart: moduleTelling("never asked"), EnvironmentTellsApart: ReadsNoBody}},
		"nothing telling the IDs apart":    {symmetric: true, answers: symmetric},
		"an atom and the checks module, both found": {symmetric: true,
			answers: Symmetry{TellsApart: telling("argument 0 is ordered"), ModuleTellsApart: moduleTelling("m.py:3: i is ordered"), EnvironmentTellsApart: ReadsNoBody},
			want: []string{
				"the atom '$_0 == 0' tells the symmetric IDs apart: argument 0 is ordered; drop its type from SYMMETRIC or change the atom",
				"m.py:3: i is ordered; drop its type from SYMMETRIC or change the checks module",
			}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile(filepath.Join("testdata", "MEMBERS.json"))
			if err != nil {
				t.Fatal(err)
			}
			d, err := core.ReadDiagram(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			found, err := JudgeSymmetry(d, memberChecks(tc.symmetric), &fakeSide{}, tc.answers)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range found {
				got = append(got, f.Why)
				if f.Unjudged {
					t.Errorf("%q unjudged, want it found", f.Why)
				}
			}
			for _, w := range tc.want {
				if !slices.Contains(got, w) {
					t.Errorf("findings %q lack %q", got, w)
				}
			}
			if len(tc.want) == 0 && len(got) != 0 {
				t.Errorf("findings %q, want none", got)
			}
		})
	}
}

func TestJudgeSymmetryFindsAnAtomOnTheLineOfItsEdge(t *testing.T) {
	// Setup
	raw, err := os.ReadFile(filepath.Join("testdata", "MEMBERS.json"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	answers := Symmetry{TellsApart: telling("argument 0 is ordered"), ModuleTellsApart: moduleTelling(""), EnvironmentTellsApart: ReadsNoBody}

	// Execute
	found, err := JudgeSymmetry(d, memberChecks(true), &fakeSide{}, answers)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(found) == 0 || found[0].Line == 0 {
		t.Errorf("findings %+v, want the atom's at the line of its edge", found)
	}
}

func TestJudgeSymmetryLeavesUnjudgedAFunctionOfAnUntypedArgument(t *testing.T) {
	// Setup: f applied to n, an ID, and m, of no type to try f of.
	ids := &[]*value.Value{value.String("a"), value.String("b")}
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s"}, Vars: map[string][]string{"s": {"n", "m"}},
		Types: map[string]types.Type{"n": types.Named("ID")}, Init: "s", InitPost: parsed(t, "@eq(n', \"a\") ∧ @eq(m', 0)"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"}, Post: parsed(t, "@eq(n', f(n, m)) ∧ @eq(m', m)"),
			Drawn: []core.Position{{Line: 7}}}}}
	checks := glue.Checks{Types: map[string]glue.Type{"ID": {Domain: glue.Domain{Values: ids}}}, Symmetric: []string{"ID"},
		Environment: map[string]glue.Given{"f": {Function: true}}}

	// Execute
	found, err := JudgeSymmetry(d, checks, &fakeSide{}, symmetric)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(found, func(f symred.Finding) bool {
		return f.Unjudged && f.Line == 7 && strings.Contains(f.Why, "an argument has no type to list them")
	}) {
		t.Errorf("findings %+v, want f unjudged at line 7", found)
	}
}

func TestJudgeSymmetryLeavesUnjudgedADiagramTheWalkDoesNotRead(t *testing.T) {
	// Setup: a post of a next-state function, which the walk does not read.
	ids := &[]*value.Value{value.String("a"), value.String("b")}
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s"}, Init: "s",
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"}, Post: clause.And{Conjuncts: []clause.Formula{clause.Promote{}}}}}}
	checks := glue.Checks{Types: map[string]glue.Type{"ID": {Domain: glue.Domain{Values: ids}}}, Symmetric: []string{"ID"}}

	// Execute
	found, err := JudgeSymmetry(d, checks, &fakeSide{}, symmetric)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || !found[0].Unjudged || !strings.Contains(found[0].Why, "the walk does not read the diagram") {
		t.Errorf("findings %+v, want the whole declaration unjudged", found)
	}
}

func TestJudgeSymmetryReportsAnUnansweredQuestionUnjudgedAndGoesOn(t *testing.T) {
	// Setup
	raw, err := os.ReadFile(filepath.Join("testdata", "MEMBERS.json"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	unanswered := func(clause.AtomWire, []int, []int, Holding[int], [][]string) (string, error) {
		return "", &UnansweredError{Why: "no glue"}
	}
	answers := Symmetry{TellsApart: unanswered, ModuleTellsApart: moduleTelling("m.py:3: i is ordered"), EnvironmentTellsApart: ReadsNoBody}

	// Execute
	found, err := JudgeSymmetry(d, memberChecks(true), &fakeSide{}, answers)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(found, func(f symred.Finding) bool { return f.Unjudged && f.Why == "no glue" && f.Line != 0 }) {
		t.Errorf("findings %+v lack the atom unjudged", found)
	}
	if !slices.ContainsFunc(found, func(f symred.Finding) bool { return !f.Unjudged && strings.HasPrefix(f.Why, "m.py:3") }) {
		t.Errorf("findings %+v lack the checks module's, judged after the atom", found)
	}
}
