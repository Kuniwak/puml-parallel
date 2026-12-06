package target_test

import (
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

// to is the Out writing ir-json to w, and of a prover's skeleton the
// obligation alone, the file of a theory named *_Obligation.
func to(w io.Writer) target.Out {
	return target.Out{Stdout: w, Write: func(files target.Files) error {
		for path, text := range files {
			if strings.Contains(path, "_Obligation.") {
				if _, err := w.Write(text); err != nil {
					return err
				}
			}
		}
		return nil
	}}
}

// into is the Out keeping the files of a prover's skeleton in *files.
func into(files *target.Files) target.Out {
	return target.Out{Stdout: io.Discard, Write: func(f target.Files) error {
		*files = f
		return nil
	}}
}
