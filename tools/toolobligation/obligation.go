// Package toolobligation is the command of a tool writing one obligation
// over the proof model (docs/PROOF_MODEL.md, Tools): its options, the
// proof glue, the checks data and the directory it writes under.
package toolobligation

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/outdir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofobligation"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolprover"
)

// ValidateObligationOptions refuses the prover options an obligation over
// the proof model (Obligation) could not run with: it takes the one proof
// glue of the diagrams' language, the checks data and the directory it
// writes under.
func ValidateObligationOptions(o toolprover.ProverOptions) error {
	switch {
	case len(o.Provers) != 1:
		return fmt.Errorf("give the one proof glue of the diagrams' language by -prover LANG=CMD, not %d", len(o.Provers))
	case o.Checks == "":
		return errors.New("give the checks data by -checks FILE (docs/GLUE_COMMANDS.md, Checks data and checks code)")
	case o.Out == "":
		return errors.New("give the directory the obligation is written under by -o DIR, a directory new or empty")
	}
	return nil
}

// Obligation writes under o.Out, a directory new or empty, the obligation
// of kind, in mode for a refinement, over the diagrams of inputs, one for
// each of proofmodel.Theories(kind) (docs/PROOF_MODEL.md, Tools), with the
// checks data o.Checks, as the one proof glue -prover gives answers it:
// its DEFS (defs), the model emit writes of each diagram in its theory,
// read through the glue's markers, and the theorems and the file building
// it all (obligation). Nothing is built. A glue that cannot start, that does not
// provide proof and emit or that refuses a request, checks data a BMC
// refuses and a directory not new or empty are refused with exit status 2.
func Obligation(o toolprover.ProverOptions, kind proofmodel.Kind, mode proofmodel.Mode, inputs []toolinput.FileInput, inout *cli.ProcInout) error {
	if err := obligation(o, kind, mode, inputs, inout); err != nil {
		var exit *tools.ExitStatusError
		if errors.As(err, &exit) {
			return err
		}
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	return nil
}

func obligation(o toolprover.ProverOptions, kind proofmodel.Kind, mode proofmodel.Mode, inputs []toolinput.FileInput, inout *cli.ProcInout) error {
	data, err := os.ReadFile(o.Checks)
	if err != nil {
		return err
	}
	if _, err := checks.ReadData(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("-checks %s: %w", o.Checks, err)
	}
	if err := outdir.NewOrEmpty(o.Out); err != nil {
		return fmt.Errorf("-o %w", err)
	}
	var lang, line string
	for lang, line = range o.Provers {
	}
	c, defs, lift, err := toolprover.StartProofGlue(line, lang, "the language of -prover", inout)
	if err != nil {
		return err
	}
	files, err := readAndAsk(c, kind, mode, inputs, data, lift)
	if err = errors.Join(err, c.Close()); err != nil {
		return err
	}
	for name, text := range defs {
		files[name] = []byte(text)
	}
	return outdir.WriteFiles(o.Out, files)
}

// readAndAsk reads the diagrams of inputs by lift and asks c for the files
// of the obligation of kind, in mode, over them with the checks data.
func readAndAsk(c *protocol.Client, kind proofmodel.Kind, mode proofmodel.Mode, inputs []toolinput.FileInput, data []byte, lift coreio.Lift) (map[string][]byte, error) {
	ds := make([]*core.Diagram, len(inputs))
	for i, in := range inputs {
		d, err := coreio.ReadBytes(in.Name, bytes.NewReader(in.Bytes), lift)
		if err != nil {
			return nil, err
		}
		ds[i] = d
	}
	return proofobligation.Files(c, kind, mode, ds, data)
}
