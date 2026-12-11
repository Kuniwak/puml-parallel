package gluetest

import (
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// Spy is a spy of a run in the environment env, such as the one
// RunBuildingGlues builds, so that a tool reading a diagram recording a
// language lifts it through the glue of that language on its PATH.
func Spy(env map[string]string) *cli.ProcInoutSpy {
	spy := cli.SpyProcInout()
	spy.Env = env
	return spy
}

// WithLift runs f with the lift reading a diagram through the glue of the
// language it records, on the PATH of env (gluelaunch.WithSpelling), as a
// tool given no glue lifts it, and fails t on what f or the glues fail
// with.
func WithLift(t testing.TB, env map[string]string, f func(coreio.Lift) error) {
	t.Helper()
	err := gluelaunch.WithSpelling(gluelaunch.GivenGlues{}, cli.NewEnvFunc(env), io.Discard, func(lift coreio.Lift, _ core.Spell) error {
		return f(lift)
	})
	if err != nil {
		t.Fatal(err)
	}
}
