package compile

import (
	"io/fs"
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v13"
)

// The checker's sources hold every package of the module that a package
// of them imports, and gocheck, which the executable runs.
func TestTheCheckerSourcesHoldEveryPackageTheyImport(t *testing.T) {
	// Setup
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	var embedded []string
	err = fs.WalkDir(pumlparallel.CheckerSources, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !slices.Contains(embedded, path.Dir(p)) {
			embedded = append(embedded, path.Dir(p))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"list", "-deps"}
	for _, p := range embedded {
		args = append(args, pumlparallel.ModulePath+"/"+p)
	}

	// Execute
	out, err := exec.Command(goCmd, args...).Output()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range strings.Fields(string(out)) {
		if rel, ok := strings.CutPrefix(p, pumlparallel.ModulePath+"/"); ok && !slices.Contains(embedded, rel) {
			t.Errorf("%s is imported but not embedded", rel)
		}
	}
	if !slices.Contains(embedded, "csdf/bmc/gocheck") {
		t.Errorf("csdf/bmc/gocheck is not embedded")
	}
}

func TestTheSourcesWrittenOutLeaveTheTestsOut(t *testing.T) {
	// Setup
	b := Builder{Sources: pumlparallel.CheckerSources}

	// Execute
	got, err := b.sources()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range got {
		if strings.HasSuffix(f.path, "_test.go") {
			t.Errorf("%s is written out", f.path)
		}
	}
	if len(got) == 0 {
		t.Errorf("no source is written out")
	}
}
