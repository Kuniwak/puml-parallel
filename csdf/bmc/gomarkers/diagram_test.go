package gomarkers_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers/gomarkerstest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// diagramsWithBuiltins are the diagram JSONs of the walk's tests and of the
// examples that record no language: their builtins and ∃ are the tools'
// syntax.
func diagramsWithBuiltins(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, pattern := range []string{"../explore/testdata/*.json", "../explore/testdata/*/*.json", "../../../examples/csdfirbmc/*.json", "../../../examples/csdfirbmc/*/*.json", "../compile/testdata/*/diagram.json"} {
		paths, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			if isChecksData(t, read(t, p)) {
				continue
			}
			if diagramOf(t, read(t, p)).Language == nil {
				out = append(out, p)
			}
		}
	}
	if len(out) < 15 {
		t.Fatalf("found only %v", out)
	}
	return out
}

// isChecksData reports whether data is checks data
// (docs/GLUE_COMMANDS.md, Checks data and checks code), not a diagram.
func isChecksData(t *testing.T, data []byte) bool {
	t.Helper()
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	_, ok := doc["csdf-checks"]
	return ok
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func diagramOf(t *testing.T, data []byte) *core.Diagram {
	t.Helper()
	d, err := core.UnmarshalDiagram(data)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// recordingGo is the diagram JSON data recording the Go glue's language,
// lifted: its conjunctions read as their conjuncts, as a diagram
// recording the language reads them.
func recordingGo(t *testing.T, data []byte) []byte {
	t.Helper()
	d := diagramOf(t, data)
	d.Language = &core.Language{Name: gomarkers.Language, Version: gomarkers.Markers}
	raw, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	lifted, err := gomarkers.Lifted(raw)
	if err != nil {
		t.Fatal(err)
	}
	return lifted
}

// conjunctKinds are the kinds of the conjuncts at the top of the clauses
// of the diagram JSON data, read as a document, whose markers may bind
// names.
func conjunctKinds(t *testing.T, data []byte) map[string]bool {
	t.Helper()
	doc, err := core.ReadDiagramDoc(data)
	if err != nil {
		t.Fatal(err)
	}
	clauses, err := doc.Clauses()
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, f := range clauses {
		for _, c := range f.Conjuncts {
			switch c.(type) {
			case clause.Atom:
				kinds["atom"] = true
			case clause.Builtin:
				kinds["builtin"] = true
			case clause.Exists:
				kinds["exists"] = true
			}
		}
	}
	return kinds
}

func TestEveryDiagramMarkedReadsBackAsTheSameDiagram(t *testing.T) {
	for _, path := range diagramsWithBuiltins(t) {
		t.Run(path, func(t *testing.T) {
			// Setup
			data := read(t, path)
			marked := gomarkerstest.Marked(t, data)

			// Execute
			lifted, err := gomarkers.Lifted(marked)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if kinds := conjunctKinds(t, marked); kinds["builtin"] || kinds["exists"] {
				t.Errorf("Mark left %v", kinds)
			}
			want, got := diagramOf(t, recordingGo(t, data)), diagramOf(t, lifted)
			if got.Language == nil || *got.Language != (core.Language{Name: "go", Version: "2"}) {
				t.Errorf("the language recorded is %v", got.Language)
			}
			got.Language = want.Language
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-builtins +markers lifted):\n%s", d)
			}
		})
	}
}

func TestADiagramHoldingNoMarkerIsGivenBackAsItIs(t *testing.T) {
	// Setup
	data := read(t, "../explore/testdata/BOUND.json")

	// Execute
	got, err := gomarkers.Lifted(data)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Error("the diagram changed")
	}
}

// withAtom is the diagram printer_retry_go with the first conjunct of its
// first edge's post the atom of text, and the language language
// (none for "").
func withAtom(t *testing.T, text, language string) []byte {
	t.Helper()
	d := diagramOf(t, read(t, "../../../examples/csdfirbmc/printer_retry_go/printer_retry_go.json"))
	f, err := step2test.Clause(text)
	if err != nil {
		t.Fatal(err)
	}
	d.Edges[0].Post.Conjuncts[0] = f.Conjuncts[0]
	d.Language = nil
	if language != "" {
		name, version, _ := strings.Cut(language, " ")
		d.Language = &core.Language{Name: name, Version: version}
	}
	data, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestAConjunctionOfNoMarkerIsReadAsItsConjunctsWhereALanguageIsRecorded(t *testing.T) {
	tests := map[string]struct {
		language string
		want     int
	}{
		"the Go glue's language recorded (representative value)": {"go 2", 2},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := withAtom(t, "$用紙' > 0 && $用紙' < 3", tt.language)
			before := len(diagramOf(t, data).Edges[0].Post.Conjuncts)

			// Execute
			lifted, err := gomarkers.Lifted(data)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got := len(diagramOf(t, lifted).Edges[0].Post.Conjuncts) - before + 1; got != tt.want {
				t.Errorf("want the conjunction read as %d conjuncts, got %d", tt.want, got)
			}
		})
	}
}

func TestAMarkerIsReadAsTheBuiltinOfItsConstruct(t *testing.T) {
	// Setup
	data := withAtom(t, "csdfbuiltin.Eq($用紙', csdfbuiltin.Int(4))", "go 2")

	// Execute
	lifted, err := gomarkers.Lifted(data)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want, err := step2test.Clause("@eq(用紙', 4)")
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(want.Conjuncts[0], diagramOf(t, lifted).Edges[0].Post.Conjuncts[0]); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestAnIndexAndAFieldAreReadAsTheAccessesOfTheTree(t *testing.T) {
	tests := map[string]struct {
		text, want string
	}{
		"an index (representative value)": {`csdfbuiltin.Eq($用紙', csdfbuiltin.Index($用紙, $補充数))`, "@eq(用紙', 用紙[補充数])"},
		"a field of an index":             {`csdfbuiltin.Eq($用紙', csdfbuiltin.Field(csdfbuiltin.Index($用紙, $補充数), "f"))`, "@eq(用紙', 用紙[補充数].f)"},
		"an index by a field":             {`csdfbuiltin.Eq($用紙', csdfbuiltin.Index($用紙, csdfbuiltin.Field($補充回数, "k")))`, "@eq(用紙', 用紙[補充回数.k])"},
		"an index of a map after":         {`csdfbuiltin.Eq($用紙, csdfbuiltin.Index($用紙', $補充数))`, "@eq(用紙, 用紙[補充数]')"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := withAtom(t, tt.text, "go 2")

			// Execute
			lifted, err := gomarkers.Lifted(data)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			want, err := step2test.Clause(tt.want)
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(want.Conjuncts[0], diagramOf(t, lifted).Edges[0].Post.Conjuncts[0]); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestALetIsReadAsItsBodyWithEachBoundHoleHintedByItsName(t *testing.T) {
	tests := map[string]struct {
		text, want string
		hints      []string
	}{
		"a hole bound to an index (representative value)": {
			`csdfbuiltin.Let($用紙 > 0, $用紙, csdfbuiltin.Index($未回収損紙, $補充数))`, "${未回収損紙[補充数]} > 0", []string{"用紙"},
		},
		"a hole and its value after the step, bound at once": {
			`csdfbuiltin.Let($用紙' > $用紙, $用紙', csdfbuiltin.Index($未回収損紙', $補充数), $用紙, csdfbuiltin.Index($未回収損紙, $補充数))`,
			"${未回収損紙[補充数]'} > ${未回収損紙[補充数]}", []string{"用紙", "用紙"},
		},
		"a free hole beside a bound one stays free": {
			`csdfbuiltin.Let($用紙 > $補充回数, $用紙, $補充回数)`, "$補充回数 > $補充回数", []string{"用紙", ""},
		},
		"a bound hole in a construct": {
			`csdfbuiltin.Let(csdfbuiltin.Eq($用紙', csdfbuiltin.Int(0)), $用紙', csdfbuiltin.Index($未回収損紙', $補充数))`,
			"@eq(未回収損紙[補充数]', 0)", nil,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := withAtom(t, tt.text, "go 2")

			// Execute
			lifted, err := gomarkers.Lifted(data)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			want, err := step2test.Clause(tt.want)
			if err != nil {
				t.Fatal(err)
			}
			got := diagramOf(t, lifted).Edges[0].Post.Conjuncts[0]
			if !clause.AlphaEqual(want, got) {
				t.Errorf("want %v, got %v", want, got)
			}
			var hints []string
			if a, ok := got.(clause.Atom); ok {
				for _, p := range a.Parts {
					if h, ok := p.(clause.Hole); ok {
						hints = append(hints, h.Hint)
					}
				}
			}
			if d := cmp.Diff(tt.hints, hints); d != "" {
				t.Errorf("hints (-want +got):\n%s", d)
			}
		})
	}
}

func TestAnExistsMarkerBindsTheBoundHoleAtItsBinderAndInItsBody(t *testing.T) {
	tests := map[string]struct {
		text, want string
	}{
		"a bound hole (representative value)": {`csdfbuiltin.Exists("Nat", ?j, csdfbuiltin.Eq($用紙', ?j))`, "@exists(j : Nat) (@eq(用紙', j))"},
		"a bound hole named as $name is":      {`csdfbuiltin.Exists("Nat", ?jは, csdfbuiltin.Eq($用紙', ?jは))`, "@exists(jは : Nat) (@eq(用紙', jは))"},
		"the same name bound again inside":    {`csdfbuiltin.Exists("Nat", ?j, csdfbuiltin.Exists("Nat", ?j, csdfbuiltin.Eq($用紙', ?j)))`, "@exists(j : Nat) (@exists(j : Nat) (@eq(用紙', j)))"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := withAtom(t, tt.text, "go 2")

			// Execute
			lifted, err := gomarkers.Lifted(data)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			want, err := step2test.Clause(tt.want)
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(want.Conjuncts[0], diagramOf(t, lifted).Edges[0].Post.Conjuncts[0], cmpopts.IgnoreFields(clause.Exists{}, "Hint")); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestALetUnderOrOverAnExistsCapturesNoVariable(t *testing.T) {
	tests := map[string]struct {
		text, want string
	}{
		"a let inside an ∃ whose term reads the ∃'s variable (representative value)": {
			`csdfbuiltin.Exists("Nat", ?補充回数, csdfbuiltin.Let($用紙 > 0, $用紙, csdfbuiltin.Index($未回収損紙, ?補充回数)))`,
			"@exists(j : Nat) (${未回収損紙[j]} > 0)",
		},
		"a let whose body holds an ∃": {
			`csdfbuiltin.Let(csdfbuiltin.Exists("Nat", ?補充回数, $用紙 > ?補充回数), $用紙, csdfbuiltin.Index($未回収損紙, $補充数))`,
			"@exists(j : Nat) (${未回収損紙[補充数]} > $j)",
		},
		"a let whose term reads a variable an ∃ of its body binds, which stays free": {
			`csdfbuiltin.Let(csdfbuiltin.Exists("Nat", ?補充回数, $用紙 > ?補充回数), $用紙, csdfbuiltin.Index($未回収損紙, $補充回数))`,
			"@exists(j : Nat) (${未回収損紙[補充回数]} > $j)",
		},
		"a let inside two ∃s whose term reads the outer one's variable": {
			`csdfbuiltin.Exists("Nat", ?補充回数, csdfbuiltin.Exists("Nat", ?補充数, csdfbuiltin.Let($用紙 > ?補充数, $用紙, csdfbuiltin.Index($未回収損紙, ?補充回数))))`,
			"@exists(i : Nat) (@exists(j : Nat) (${未回収損紙[i]} > $j))",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := withAtom(t, tt.text, "go 2")

			// Execute
			lifted, err := gomarkers.Lifted(data)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			want, err := step2test.Clause(tt.want)
			if err != nil {
				t.Fatal(err)
			}
			if got := diagramOf(t, lifted).Edges[0].Post.Conjuncts[0]; !clause.AlphaEqual(want.Conjuncts[0], got) {
				t.Errorf("want %v, got %v", want, got)
			}
		})
	}
}

func TestAQuestionMarkBoundByNoExistsStaysText(t *testing.T) {
	// Setup
	data := withAtom(t, `$用紙' > 0 && Note("CLOSE?会員ID")`, "go 2")

	// Execute
	lifted, err := gomarkers.Lifted(data)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want, err := step2test.Clause(`$用紙' > 0 ∧ Note("CLOSE?会員ID")`)
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(want.Conjuncts, diagramOf(t, lifted).Edges[0].Post.Conjuncts[:2]); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestADiagramTheGoGlueCannotReadIsRefused(t *testing.T) {
	tests := map[string]struct {
		text, language, said string
	}{
		"a marker but no language": {"csdfbuiltin.Eq($用紙', $用紙)", "", "records no language"},
		"another language":         {"Eq($用紙', Int(4))", "python 2", "records the language python 2, but the Go glue reads go, marker version 2; walk it with csdfirbmc and the Python glue"},
		"another version":          {"Eq($用紙', Int(4))", "go 3", "records the language go 3, but the Go glue reads go, marker version 2; the Go glue reads marker versions 1, 2, not 3"},
		"a call of the marker package of no marker's shape": {"csdfbuiltin.Eq($用紙')", "go 2", "which is no marker of the Go glue: want csdfbuiltin.Eq(TERM, TERM)"},
		"a construct no builtin reads yet":                  {"csdfbuiltin.Remove($用紙', $用紙)", "go 2", "does not read the construct remove"},
		"a term of the glue's language":                     {"csdfbuiltin.Eq($用紙', Add($用紙, Int(1)))", "go 2", "a term of the glue's language"},
		"a bound name that is a value after":                {`csdfbuiltin.Exists("Nat", $用紙', Gt($用紙', Int(0)))`, "go 2", "which is no bound hole"},
		"a bound name that is a free variable":              {`csdfbuiltin.Exists("Nat", $用紙, Gt($用紙, Int(0)))`, "go 2", "which is no bound hole"},
		"a bound hole primed in its exists":                 {`csdfbuiltin.Exists("Nat", ?j, csdfbuiltin.Eq($用紙', ?j'))`, "go 2", "?j' is bound by an exists, which has no value after the step"},
		"a bound hole outside its exists in a construct":    {`csdfbuiltin.Eq($用紙', ?j) && csdfbuiltin.Exists("Nat", ?j, csdfbuiltin.Eq($用紙', ?j))`, "go 2", "?j is bound by no exists"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := withAtom(t, tt.text, tt.language)

			// Execute
			_, err := gomarkers.Lifted(data)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.said) {
				t.Errorf("got %v, want an error saying %q", err, tt.said)
			}
		})
	}
}

func TestLiftRecordedRefusesAMarkerInADiagramRecordingNoLanguage(t *testing.T) {
	tests := map[string]struct {
		text    string
		wantErr bool
	}{
		"a marker of the Go glue (representative value)":      {text: "csdfbuiltin.Eq($n', csdfbuiltin.Int(0))", wantErr: true},
		"a marker of the Python glue (representative value)":  {text: "csdfbuiltin.eq($n', 0)", wantErr: true},
		"an atom of no glue's markers (representative value)": {text: "$n' == 0"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse(tt.text)
			if err != nil {
				t.Fatal(err)
			}
			lift := gomarkers.LiftRecorded(func(c clause.And, _ core.Role, _ *core.Language) (clause.And, error) { return c, nil })

			// Execute
			_, err = lift(f, core.RolePost, nil)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Errorf("want an error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr && !strings.Contains(err.Error(), "CSDF-LANGUAGE") {
				t.Errorf("want the directive named, got %v", err)
			}
		})
	}
}

func TestAConjunctionOfMarkersIsReadAsTheConjunctsTheSplitGives(t *testing.T) {
	// Setup
	data := withAtom(t, "csdfbuiltin.Eq($用紙', csdfbuiltin.Int(4)) && $用紙' > 0", "go 2")

	// Execute
	lifted, err := gomarkers.Lifted(data)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	rest, err := gomarkers.Lifted(withAtom(t, "$用紙' > 0", "go 2"))
	if err != nil {
		t.Fatal(err)
	}
	paper := clause.Free{Name: "用紙", Primed: true}
	want := append([]clause.Formula{
		clause.Builtin{Op: clause.OpEq, Args: []clause.Term{paper, clause.Lit{Text: "4"}}},
		clause.Atom{Parts: []clause.Part{clause.Hole{Term: paper}, clause.Text(" > 0")}},
	}, diagramOf(t, rest).Edges[0].Post.Conjuncts[1:]...)
	if d := cmp.Diff(want, diagramOf(t, lifted).Edges[0].Post.Conjuncts); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
