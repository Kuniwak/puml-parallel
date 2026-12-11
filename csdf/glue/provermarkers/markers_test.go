package provermarkers_test

import (
	"errors"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// sharedForms are the forms every glue's markers round-trip
// (docs/NO_BUILTIN_SYNTAX.md, Constructs).
const sharedForms = "../../../csdfbmc/tests/marker_forms.json"

// wire is form as a request carries it and an answer gives it back: its
// literals read from the tagged encoding, or written to it.
func wire(t *testing.T, form any, value func(any) (any, error)) any {
	t.Helper()
	out, err := pyvalue.FormValues(form, value)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestEverySharedFormLiftsFromItsRenderingInEachProver(t *testing.T) {
	bs, err := os.ReadFile(sharedForms)
	if err != nil {
		t.Fatal(err)
	}
	cases, err := pyvalue.Loads(string(bs))
	if err != nil {
		t.Fatal(err)
	}
	for _, prover := range provermarkers.Provers {
		m, err := provermarkers.New(prover)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cases.(pyvalue.List) {
			name, _ := pyvalue.Item(c, "name")
			t.Run(string(prover)+": "+name.(string), func(t *testing.T) {
				// Setup
				f, _ := pyvalue.Item(c, "form")
				primed, _ := pyvalue.Item(c, "primed")
				form := wire(t, f, pyvalue.FromWire)

				// Execute
				atom, err := m.Render(form, primed)
				if err != nil {
					t.Fatal(err)
				}
				lifted, err := m.Lift(atom)
				if err != nil {
					t.Fatal(err)
				}

				// Assert
				if got, want := pyvalue.Dumps(wire(t, lifted, pyvalue.ToWire)), pyvalue.Dumps(wire(t, form, pyvalue.ToWire)); got != want {
					t.Errorf("rendered as %s, lifted\n got  %s\n want %s", pyvalue.Dumps(atom), got, want)
				}
			})
		}
	}
}

func TestLiftRefusesAnAtomThatIsATermWhereAConjunctStands(t *testing.T) {
	for _, prover := range provermarkers.Provers {
		t.Run(string(prover), func(t *testing.T) {
			// Setup
			m, err := provermarkers.New(prover)
			if err != nil {
				t.Fatal(err)
			}
			atom := pyvalue.MustLoads(`{"text": ["csdf_index ", " ", ""], "holes": [0, 1], "primed": [false, false]}`)

			// Execute
			_, err = m.Lift(atom)

			// Assert
			var me *provermarkers.MarkerError
			if !errors.As(err, &me) {
				t.Fatalf("want a *MarkerError, got %v", err)
			}
			if want := "the atom 'csdf_index $0 $1' applies csdf_index where a conjunct stands: want csdf_index TERM TERM, a TERM, where a TERM stands"; me.Msg != want {
				t.Errorf("got  %s\nwant %s", me.Msg, want)
			}
		})
	}
}
