package toolprover_test

import (
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolprover"
	"github.com/google/go-cmp/cmp"
)

func TestWithProverRunsTheReferenceProofGlueAsAModule(t *testing.T) {
	// Setup: the embedded sources unpacked into a cache of the test's own.
	pythontest.Require(t)
	spy := cli.SpyProcInout()
	spy.Env = map[string]string{"CSDFBMC_CACHE": t.TempDir()}
	o := toolprover.ProverOptions{GlueOptions: toolglue.GlueOptions{Module: "csdfbmc.prover_glue lean"}}
	atom := obligationir.Symbol{Name: "atom_gt", Text: "$_0 > 0", Arity: 1, Pred: true, Kind: obligationir.KindAtom, Primed: []bool{false}}

	// Execute
	var got obligationir.Definitions
	err := toolprover.WithProver(o, target.NameLean, spy.New(), func(p toolprover.Prover) error {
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
		Options  toolprover.ProverOptions
		Target   target.Name
		WantSaid string
	}
	testCases := map[string]testCase{
		"no glue":                 {Target: target.NameIRJSON},
		"a glue for isabelle":     {Options: toolprover.ProverOptions{GlueOptions: toolglue.GlueOptions{Line: "g"}, Out: "d"}, Target: target.NameIsabelle},
		"a module for lean":       {Options: toolprover.ProverOptions{GlueOptions: toolglue.GlueOptions{Module: "m", Python: "p"}, Out: "d"}, Target: target.NameLean},
		"isabelle without -o":     {Target: target.NameIsabelle, WantSaid: "give -o DIR"},
		"lean without -o":         {Options: toolprover.ProverOptions{GlueOptions: toolglue.GlueOptions{Line: "g"}}, Target: target.NameLean, WantSaid: "give -o DIR"},
		"-o for ir-json":          {Options: toolprover.ProverOptions{Out: "d"}, Target: target.NameIRJSON, WantSaid: "-o needs -target isabelle or lean"},
		"both forms":              {Options: toolprover.ProverOptions{Line: "g", Module: "m"}, Target: target.NameLean, WantSaid: "not both"},
		"python without a module": {Options: toolprover.ProverOptions{Line: "g", Python: "p"}, Target: target.NameLean, WantSaid: "-python names the interpreter"},
		"a glue for ir-json":      {Options: toolprover.ProverOptions{Module: "m"}, Target: target.NameIRJSON, WantSaid: "need -target isabelle or lean"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := toolprover.ValidateProverOptions(tc.Options, tc.Target)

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
			o := toolprover.ProverOptions{GlueOptions: toolglue.GlueOptions{Line: tc.Line}}

			// Execute
			err := toolprover.WithProver(o, tc.Target, cli.SpyProcInout().New(), func(toolprover.Prover) error { ran = true; return nil })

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
		Options toolprover.ProverOptions
		Want    *string
	}
	text := "True"
	testCases := map[string]testCase{
		"no glue":      {Want: nil},
		"a proof glue": {Options: toolprover.ProverOptions{GlueOptions: toolglue.GlueOptions{Line: gluetest.ProofGlue(t, "lean")}}, Want: &text},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			var got *string
			err := toolprover.WithProver(tc.Options, target.NameLean, cli.SpyProcInout().New(), func(p toolprover.Prover) error {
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

func TestDeclareProverOptionsTakesLangEqualsCmdForTheTargetOnly(t *testing.T) {
	type testCase struct {
		Args     []string
		Target   target.Name
		Want     glue.Lines
		WantSaid string
	}
	testCases := map[string]testCase{
		"one glue of the target": {Args: []string{"-o", "obligation", "-prover", "isabelle=csdfglue-isabelle CsdfDefs.thy"}, Target: target.NameIsabelle, Want: glue.Lines{"isabelle": "csdfglue-isabelle CsdfDefs.thy"}},
		"no language":            {Args: []string{"-o", "obligation", "-prover", "csdfglue-isabelle"}, Target: target.NameIsabelle, WantSaid: "want LANG=CMD"},
		"a language twice":       {Args: []string{"-o", "obligation", "-prover", "lean=a", "-prover", "lean=b"}, Target: target.NameLean, WantSaid: "a glue of lean is given twice"},
		"another language only":  {Args: []string{"-o", "obligation", "-prover", "lean=csdfglue-lean"}, Target: target.NameIsabelle, WantSaid: "a proof glue of lean is given, but the target is isabelle"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			var o toolprover.ProverOptions
			toolprover.DeclareProverOptions(flags, &o)

			// Execute
			err := flags.Parse(tc.Args)
			if err == nil {
				err = toolprover.ValidateProverOptions(o, tc.Target)
			}

			// Assert
			if tc.WantSaid != "" {
				if err == nil || !strings.Contains(err.Error(), tc.WantSaid) {
					t.Errorf("want an error holding %q, got %v", tc.WantSaid, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, o.Provers); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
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
	err := toolprover.WithProver(toolprover.ProverOptions{Out: dir}, target.NameLean, cli.SpyProcInout().New(), func(toolprover.Prover) error { ran = true; return nil })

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
	err := toolprover.WithProver(toolprover.ProverOptions{Out: dir}, target.NameLean, cli.SpyProcInout().New(), func(p toolprover.Prover) error {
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
