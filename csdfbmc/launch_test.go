package csdfbmc_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdfbmc"
)

// fakeGo is an executable file named go in a directory of its own.
func fakeGo(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "go")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// envOf is an environment of the variables vars and no other.
func envOf(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestGoCommandIsTheNamedOneThenCSDFBMC_GOThenTheGoOnThePATH(t *testing.T) {
	named, fromEnv, onPath := fakeGo(t), fakeGo(t), fakeGo(t)
	missing := filepath.Join(t.TempDir(), "nothing")
	cases := []struct {
		name, named, env, path string
		want                   string // the go found, or the go not found
		found                  bool
	}{
		{name: "named", named: named, env: fromEnv, path: filepath.Dir(onPath), want: named, found: true},
		{name: "$CSDFBMC_GO", env: fromEnv, path: filepath.Dir(onPath), want: fromEnv, found: true},
		{name: "the PATH", path: filepath.Dir(onPath), want: onPath, found: true},
		{name: "named, not found", named: missing, path: filepath.Dir(onPath), want: missing},
		{name: "on the PATH, not found", path: t.TempDir(), want: "go"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			t.Setenv("PATH", c.path)
			env := envOf(map[string]string{"CSDFBMC_GO": c.env})

			// Execute
			got, err := csdfbmc.GoCommand(c.named, env)

			// Assert
			if c.found {
				if err != nil || got != c.want {
					t.Errorf("GoCommand = %q, %v; want %q", got, err, c.want)
				}
				return
			}
			var notFound *csdfbmc.GoNotFoundError
			if !errors.As(err, &notFound) || notFound.Command != c.want {
				t.Errorf("err = %v, want a GoNotFoundError of %s", err, c.want)
			}
		})
	}
}
