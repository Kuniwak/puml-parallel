package proverglue_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/proverglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

func TestALiftAnswersItsConjunctsEachLiftingBackToTheConjunctInItsPlace(t *testing.T) {
	conjuncts := pyvalue.MustLoads(`[{"eq": [{"arg": 0}, {"arg": 1}]}, {"empty": [{"arg": 0}]}, {"at": [{"arg": 2}, "Busy"]}]`).(pyvalue.List)
	conjunction := pyvalue.Obj("and", pyvalue.List{conjuncts[0], pyvalue.Obj("and", conjuncts[1:])})
	hello := pyvalue.Obj("op", "hello", "protocol", pyvalue.IntOf(3))
	for _, prover := range []target.Name{target.NameIsabelle, target.NameLean} {
		t.Run(string(prover), func(t *testing.T) {
			// Setup
			g, err := proverglue.Open(prover)
			if err != nil {
				t.Fatal(err)
			}
			rendered, err := pyprotocol.Exchange(g.Serve, hello, pyprotocol.RenderRequest(conjunction, "guard", pyvalue.List{true, false, false}))
			if err != nil {
				t.Fatal(err)
			}
			atoms, err := pyvalue.ItemOf(rendered[1:], "atom")
			if err != nil {
				t.Fatal(err)
			}
			lifted, err := pyprotocol.Exchange(g.Serve, hello, pyprotocol.LiftRequest(atoms[0], "guard"))
			if err != nil {
				t.Fatal(err)
			}
			answered, err := pyvalue.ItemOf(lifted[1:], "conjuncts")
			if err != nil {
				t.Fatalf("%s: %v", pyvalue.Dumps(lifted[1]), err)
			}
			requests := []any{hello}
			for _, c := range answered[0].(pyvalue.List) {
				requests = append(requests, pyprotocol.LiftRequest(c, "guard"))
			}

			// Execute
			got, err := pyprotocol.Exchange(g.Serve, requests...)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			gotLifted, err := pyvalue.ItemOf(got[1:], "lifted")
			if err != nil {
				t.Fatalf("%s: %v", pyvalue.Dumps(pyvalue.List(got)), err)
			}
			if g, w := pyvalue.Dumps(pyvalue.List(gotLifted)), pyvalue.Dumps(conjuncts); g != w {
				t.Errorf("got  %s\nwant %s", g, w)
			}
		})
	}
}
