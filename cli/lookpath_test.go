package cli_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cli/clitest"
)

func TestLookPathIsTheFileInTheFirstAbsoluteDirectoryOfThePathHoldingIt(t *testing.T) {
	// Setup
	if runtime.GOOS == "windows" {
		t.Skip("the command here has no extension")
	}
	empty := t.TempDir()
	first, second := filepath.Dir(clitest.Script(t, "tool", "")), filepath.Dir(clitest.Script(t, "tool", ""))
	rel, err := filepath.Rel(mustGetwd(t), first)
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		path    []string
		want    string
		wantErr error
	}{
		"the first directory holding it":   {path: []string{empty, first, second}, want: filepath.Join(first, "tool")},
		"an empty entry passed over":       {path: []string{"", second}, want: filepath.Join(second, "tool")},
		"a relative entry passed over":     {path: []string{rel, second}, want: filepath.Join(second, "tool")},
		"no directory holding it":          {path: []string{empty}, wantErr: exec.ErrNotFound},
		"no PATH":                          {path: nil, wantErr: exec.ErrNotFound},
		"only a relative entry holding it": {path: []string{rel}, wantErr: exec.ErrNotFound},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := cli.LookPath(strings.Join(tt.path, string(filepath.ListSeparator)), "tool")

			// Assert
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("LookPath() = %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func mustGetwd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}
