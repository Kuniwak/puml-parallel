package inprocess

import (
	"errors"
	"reflect"
	"sync"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v12/csdf/glue"
)

// ErrAnotherModule is a walk of a checks module whose TYPES are not those
// of the module the process walked before: a process walks one module.
var ErrAnotherModule = errors.New("the checks module's TYPES are not those of the module this process walked; a process walks one checks module")

// used is the types the process gave spec.UseTypes, as the checks answer
// describes them; nil before.
var used struct {
	sync.Mutex
	types map[string]glue.Type
}

// useTypes gives spec.TypeValues the types of module, described, the
// first time; again, it is nothing of a module of the same TYPES and
// ErrAnotherModule of any other.
func useTypes(module checks.Module, described map[string]glue.Type) error {
	used.Lock()
	defer used.Unlock()
	if used.types != nil {
		if !reflect.DeepEqual(used.types, described) {
			return ErrAnotherModule
		}
		return nil
	}
	if err := spec.UseTypes(module.TypeValues); err != nil {
		return err
	}
	used.types = described
	return nil
}
