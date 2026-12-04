package tools

import (
	"flag"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// BaseOption is the coreio.Base the flag -base of flags says: the directory
// given, empty included, when the flag is given, or the directory of the
// tree otherwise.
func BaseOption(flags *flag.FlagSet, dir string) coreio.Base {
	if FlagGiven(flags, "base") {
		return coreio.BaseDir(dir)
	}
	return coreio.BaseOfTree()
}
