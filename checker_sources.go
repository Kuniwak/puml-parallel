// Package pumlparallel holds the Go sources of the checker the compiler of
// the Go glue builds an executable of (docs/glues/go.md, Compilation).
package pumlparallel

import "embed"

// CheckerSources are the packages of csdf/bmc/gocheck and of the packages
// an atom, a definition or a checks module imports, with every package of
// this module they import, by their paths in the module.
//
//go:embed csdf/ident/*.go csdf/types/*.go csdf/clause/*.go csdf/jsonstrict/*.go csdf/optmap/*.go csdf/quoted/*.go csdf/lts/*.go csdf/core/*.go csdf/glue/protocol/*.go csdf/rendering/*.go csdf/forms/*.go csdf/logic/*.go csdf/obligation/*.go csdf/tracechk/*.go csdf/tracedir/*.go csdf/outdir/*.go usererr/*.go
//go:embed csdf/bmc/value/*.go csdf/bmc/builtins/*.go csdf/bmc/edgestats/*.go csdf/bmc/spec/*.go csdf/bmc/checks/*.go csdf/bmc/explore/*.go csdf/bmc/model/*.go csdf/bmc/emitted/*.go csdf/bmc/report/*.go csdf/bmc/gosymmetry/*.go csdf/bmc/inprocess/*.go csdf/bmc/gocheck/*.go csdf/bmc/godriver/*.go csdf/bmc/check/*.go csdf/bmc/driver/bmc/*.go csdf/bmc/driver/witness/*.go csdf/bmc/driver/guardjudge/*.go csdf/bmc/cliflag/*.go csdf/bmc/bfs/*.go csdf/bmc/por/*.go csdf/bmc/symmetry/*.go csdf/bmc/witness/*.go csdf/bmc/guard/*.go csdf/guardtree/*.go csdf/glue/golang/markers/*.go csdf/csdfbuiltin/*.go csdfbmc/constructs/*.go csdfbmc/constructs/constructs.json csdfbmc/constructs/languages.json
var CheckerSources embed.FS

// ModulePath is the path of this module, which the sources import each
// other by.
const ModulePath = "github.com/Kuniwak/puml-parallel/v14"
