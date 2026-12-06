package tools_test

import (
	"errors"
	"github.com/Kuniwak/puml-parallel/v14/tools/proofgluecmd/proofgluetest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestWithProverRunsTheReferenceProofGlue(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	o := tools.ProverOptions{GlueOptions: tools.GlueOptions{Line: proofgluetest.Line(t, "lean")}}
	atom := obligationir.Symbol{Name: "atom_gt", Text: "$_0 > 0", Arity: 1, Pred: true, Kind: obligationir.KindAtom, Primed: []bool{false}}

	// Execute
	var got obligationir.Definitions
	err := tools.WithProver(o, target.NameLean, spy.New(), func(p tools.Prover) error {
		var err error
		got, err = p.Define.Definitions([]obligationir.Symbol{atom}, target.NameLean)
		return err
	})

	// Assert
	if err != nil {
		t.Fatalf("%v (stderr: %s)", err, spy.Stderr.String())
	}
	if diff := cmp.Diff(obligationir.Definitions{"atom_gt": {Params: []string{"p1"}, Text: "p1 > 0"}}, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestValidateProverOptionsRefusesWhatNoToolRunsWith(t *testing.T) {
	type testCase struct {
		Options  tools.ProverOptions
		Target   target.Name
		WantSaid string
	}
	testCases := map[string]testCase{
		"no glue":                 {Target: target.NameIRJSON},
		"a glue for isabelle":     {Options: tools.ProverOptions{GlueOptions: tools.GlueOptions{Line: "g"}, Out: "d"}, Target: target.NameIsabelle},
		"a module for lean":       {Options: tools.ProverOptions{GlueOptions: tools.GlueOptions{Module: "m", Python: "p"}, Out: "d"}, Target: target.NameLean},
		"isabelle without -o":     {Target: target.NameIsabelle, WantSaid: "give -o DIR"},
		"lean without -o":         {Options: tools.ProverOptions{GlueOptions: tools.GlueOptions{Line: "g"}}, Target: target.NameLean, WantSaid: "give -o DIR"},
		"-o for ir-json":          {Options: tools.ProverOptions{Out: "d"}, Target: target.NameIRJSON, WantSaid: "-o needs -target isabelle or lean"},
		"both forms":              {Options: tools.ProverOptions{Line: "g", Module: "m"}, Target: target.NameLean, WantSaid: "not both"},
		"python without a module": {Options: tools.ProverOptions{Line: "g", Python: "p"}, Target: target.NameLean, WantSaid: "-python names the interpreter"},
		"a glue for ir-json":      {Options: tools.ProverOptions{Module: "m"}, Target: target.NameIRJSON, WantSaid: "need -target isabelle or lean"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tools.ValidateProverOptions(tc.Options, tc.Target)

			// Assert
			if tc.WantSaid == "" {
				if err != nil {
					t.Errorf("want nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.WantSaid) {
				t.Errorf("want an error holding %q, got %v", tc.WantSaid, err)
			}
		})
	}
}

func TestWithProverRefusesAGlueItCannotUse(t *testing.T) {
	type testCase struct {
		Line     string
		Target   target.Name
		WantSaid string
	}
	testCases := map[string]testCase{
		"a glue providing no proof": {
			Line:     `sh -c 'read line; echo "{\"language\": \"isabelle\", \"protocol\": 3}"; cat > /dev/null'`,
			Target:   target.NameIsabelle,
			WantSaid: "the isabelle glue does not provide proof, the service of define",
		},
		"a glue of another prover providing no proof, the service said first": {
			Line:     `sh -c 'read line; echo "{\"language\": \"lean\", \"protocol\": 3}"; cat > /dev/null'`,
			Target:   target.NameIsabelle,
			WantSaid: "the lean glue does not provide proof, the service of define",
		},
		"a glue of another prover": {
			Line:     gluetest.ProofGlue(t, "lean"),
			Target:   target.NameIsabelle,
			WantSaid: "the glue reads lean, not isabelle, the target",
		},
		"a glue not answering defs": {
			Line:     `sh -c 'read line; echo "{\"language\": \"isabelle\", \"protocol\": 3, \"provides\": [\"proof\"]}"; while read line; do echo "{\"error\": \"no such request\"}"; done'`,
			Target:   target.NameIsabelle,
			WantSaid: "defs is a request every proof glue has to answer",
		},
		"a glue that ends at once": {
			Line:     "sh -c 'exit 0'",
			Target:   target.NameLean,
			WantSaid: "the glue ended without answering",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			ran := false
			o := tools.ProverOptions{GlueOptions: tools.GlueOptions{Line: tc.Line}}

			// Execute
			err := tools.WithProver(o, tc.Target, cli.SpyProcInout().New(), func(tools.Prover) error { ran = true; return nil })

			// Assert
			var exit *tools.ExitStatusError
			if !errors.As(err, &exit) || exit.Status != 2 || !strings.Contains(exit.Message, tc.WantSaid) {
				t.Errorf("want exit 2 saying %q, got %v", tc.WantSaid, err)
			}
			if ran {
				t.Error("want nothing run")
			}
		})
	}
}

func TestWithProverAsksTheGlueOrNothing(t *testing.T) {
	type testCase struct {
		Options tools.ProverOptions
		Want    *string
	}
	text := "True"
	testCases := map[string]testCase{
		"no glue":      {Want: nil},
		"a proof glue": {Options: tools.ProverOptions{GlueOptions: tools.GlueOptions{Line: gluetest.ProofGlue(t, "lean")}}, Want: &text},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			var got *string
			err := tools.WithProver(tc.Options, target.NameLean, cli.SpyProcInout().New(), func(p tools.Prover) error {
				var err error
				defs, err := p.Define.Definitions([]obligationir.Symbol{{Name: "type_Nat", Text: "Nat", Arity: 1, Pred: true, Kind: obligationir.KindType}}, target.NameLean)
				if def, ok := defs["type_Nat"]; ok {
					got = &def.Text
				}
				return err
			})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if (got == nil) != (tc.Want == nil) || got != nil && *got != *tc.Want {
				t.Errorf("want %v, got %v", tc.Want, got)
			}
		})
	}
}

func TestWithProverRefusesAnOutDirectoryNotEmpty(t *testing.T) {
	// Setup
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "kept"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	ran := false

	// Execute
	err := tools.WithProver(tools.ProverOptions{Out: dir}, target.NameLean, cli.SpyProcInout().New(), func(tools.Prover) error { ran = true; return nil })

	// Assert
	if err == nil || !strings.Contains(err.Error(), "is not empty") {
		t.Errorf("want the directory refused, got %v", err)
	}
	if ran {
		t.Error("want nothing run")
	}
}

func TestWithProverWritesTheSkeletonUnderTheOutDirectory(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "new")

	// Execute
	err := tools.WithProver(tools.ProverOptions{Out: dir}, target.NameLean, cli.SpyProcInout().New(), func(p tools.Prover) error {
		return p.Out.Write(target.Files{"A.lean": []byte("text")})
	})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "A.lean")); err != nil || string(got) != "text" {
		t.Errorf("got %q, %v", got, err)
	}
}
