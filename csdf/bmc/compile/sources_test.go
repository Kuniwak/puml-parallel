package compile

import (
	"io/fs"
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v9"
)

// The checker's sources hold every package of the module the generated
// executable imports.
func TestTheCheckerSourcesHoldEveryPackageTheExecutableImports(t *testing.T) {
	// Setup
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	out, err := exec.Command(goCmd, "list", "-deps", pumlparallel.ModulePath+"/csdf/bmc/gocheck", pumlparallel.ModulePath+"/csdf/bmc/spec",
		pumlparallel.ModulePath+"/csdf/bmc/checks", pumlparallel.ModulePath+"/csdf/glue").Output()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, p := range strings.Fields(string(out)) {
		if rel, ok := strings.CutPrefix(p, pumlparallel.ModulePath+"/"); ok {
			want = append(want, rel)
		}
	}

	// Execute
	var got []string
	err = fs.WalkDir(pumlparallel.CheckerSources, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !slices.Contains(got, path.Dir(p)) {
			got = append(got, path.Dir(p))
		}
		return err
	})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(want, got) {
		t.Errorf("embedded %v, want %v", got, want)
	}
}
