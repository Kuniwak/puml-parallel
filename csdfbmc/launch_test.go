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

func TestGoCommandIsTheNamedOneThenCSDFBMC_GOThenTheGoOnThePATH(t *testing.T) {
	named, fromEnv, onPath := fakeGo(t), fakeGo(t), fakeGo(t)
	t.Setenv("PATH", filepath.Dir(onPath))
	env := func(v string) func(string) string {
		return func(k string) string {
			if k == "CSDFBMC_GO" {
				return v
			}
			return ""
		}
	}
	cases := []struct {
		name, named, env, want string
	}{
		{"named", named, fromEnv, named},
		{"$CSDFBMC_GO", "", fromEnv, fromEnv},
		{"the PATH", "", "", onPath},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := csdfbmc.GoCommand(c.named, env(c.env))
			if err != nil || got != c.want {
				t.Errorf("GoCommand = %q, %v; want %q", got, err, c.want)
			}
		})
	}
}

func TestGoCommandSaysWhichGoItCannotFind(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	none := func(string) string { return "" }
	missing := filepath.Join(t.TempDir(), "nothing")
	cases := []struct {
		name, named, want string
	}{
		{"named", missing, missing},
		{"on the PATH", "", "go"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := csdfbmc.GoCommand(c.named, none)
			var notFound *csdfbmc.GoNotFoundError
			if !errors.As(err, &notFound) || notFound.Command != c.want {
				t.Errorf("err = %v, want a GoNotFoundError of %s", err, c.want)
			}
		})
	}
}
