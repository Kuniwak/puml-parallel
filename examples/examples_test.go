// Package examples_test checks that every example directory records what
// its commands print. An example directory examples/<tool>/ holds a file
// COMMANDS, each of whose lines is a command run in that directory:
//
//	TOOL ARG... > OUTPUT
//	! TOOL ARG... > OUTPUT
//	TOOL ARG... -o DIR ARG...
//
// A line starting with "! " records a command expected to fail: as in a
// POSIX shell, the line succeeds when the tool exits with a non-zero status,
// and what the tool prints on standard error, its reason, is not checked.
// The words are separated by spaces and hold no quote, backslash or other
// character a POSIX shell treats specially, so that the line, pasted into a
// shell in that directory, runs the same command. A blank line and a line
// starting with # are skipped. The test runs each command in process, with
// the tool csdfhelp bundles of that name, and compares what it prints with
// the file OUTPUT byte for byte, and a command writing into a directory with
// -o DIR runs with DIR removed and has what it wrote there compared with DIR
// file by file, a command recording no OUTPUT printing nothing; go test
// ./examples -update writes the files anew.
package examples_test

import (
	"bytes"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/internal/examplemanifest"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhelp/csdfhelpcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the outputs of the examples")

func tools() map[string]cli.CommandFunc {
	m := map[string]cli.CommandFunc{}
	for _, e := range csdfhelpcmd.Registry() {
		m[e.Name] = e.Run
	}
	return m
}

// TestUsagePointsToExample checks that every example directory is named
// after a tool and that the usage of the tool points to it.
func TestUsagePointsToExample(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	byName := tools()
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		tool := e.Name()
		t.Run(tool, func(t *testing.T) {
			run, ok := byName[tool]
			if !ok {
				t.Fatalf("no tool %s, which the directory %s is named after", tool, tool)
			}
			spy := cli.SpyProcInout()
			run([]string{"-h"}, spy.New(t.Context()))
			want := "examples/" + tool + "/"
			if usage := spy.Stderr.String() + spy.Stdout.String(); !strings.Contains(usage, want) {
				t.Errorf("the usage of %s does not point to %s:\n%s", tool, want, usage)
			}
		})
	}
}

// readTree maps the path of every file under root, relative to root, to
// its content.
func readTree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		bs, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(bs)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestExamples runs the commands of every example directory and compares
// what they print with the outputs recorded.
func TestExamples(t *testing.T) {
	manifests, err := filepath.Glob(filepath.Join("*", examplemanifest.Name))
	if err != nil {
		t.Fatal(err)
	}
	if len(manifests) == 0 {
		t.Fatal("no example directory holds " + examplemanifest.Name)
	}
	byName := tools()
	// The commands run in a copy of the examples, so that a command writing
	// into a directory (-o DIR) finds it removed, as it requires, and the
	// recorded files are left as they are unless -update is given.
	realRoot, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	copyRoot := filepath.Join(t.TempDir(), "examples")
	if err := os.CopyFS(copyRoot, os.DirFS(realRoot)); err != nil {
		t.Fatal(err)
	}
	for _, path := range manifests {
		dir := filepath.Dir(path)
		t.Run(dir, func(t *testing.T) {
			bs, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			cmds, err := examplemanifest.Parse(bytes.NewReader(bs))
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			// The commands read and write paths relative to the example
			// directory, so the subtests change into its copy and must not
			// run in parallel.
			t.Chdir(filepath.Join(copyRoot, dir))
			realDir := filepath.Join(realRoot, dir)
			for _, cmd := range cmds {
				// Setup
				run, ok := byName[cmd.Tool]
				if !ok {
					t.Fatalf("%s: no tool %s", path, cmd.Tool)
				}
				outDir := examplemanifest.OutputDir(cmd.Args)
				if outDir != "" {
					if err := os.RemoveAll(outDir); err != nil {
						t.Fatal(err)
					}
				}
				spy := cli.SpyProcInout()
				spy.Stdin = cli.StubStdin(strings.NewReader(""))
				gluetest.RequireBuilt(t, goGlueEnv)
				spy.Env = goGlueEnv

				// Execute
				exit := run(cmd.Args, spy.New(t.Context()))

				// Assert
				if cmd.Fails {
					if exit == 0 {
						t.Fatalf("%s %v: want a non-zero exit status, got 0", cmd.Tool, cmd.Args)
					}
				} else if exit != 0 {
					t.Fatalf("%s %v: want 0, got %d: %s", cmd.Tool, cmd.Args, exit, spy.Stderr.String())
				}
				if stderr := spy.Stderr.String(); !cmd.Fails && stderr != "" {
					t.Errorf("%s %v: an example prints nothing on standard error, got:\n%s", cmd.Tool, cmd.Args, stderr)
				}
				got := []byte(spy.Stdout.String())
				if cmd.Output == "" {
					if len(got) > 0 {
						t.Errorf("%s %v: a command recording no output prints nothing on standard output, got:\n%s", cmd.Tool, cmd.Args, got)
					}
				} else if err := os.WriteFile(cmd.Output, got, 0o644); err != nil {
					// Later commands read what this one wrote.
					t.Fatal(err)
				}
				if *update {
					if cmd.Output != "" {
						if err := os.WriteFile(filepath.Join(realDir, cmd.Output), got, 0o644); err != nil {
							t.Fatal(err)
						}
					}
					if outDir != "" {
						if err := os.RemoveAll(filepath.Join(realDir, outDir)); err != nil {
							t.Fatal(err)
						}
						if err := os.CopyFS(filepath.Join(realDir, outDir), os.DirFS(outDir)); err != nil {
							t.Fatal(err)
						}
					}
					continue
				}
				if cmd.Output != "" {
					want, err := os.ReadFile(filepath.Join(realDir, cmd.Output))
					if err != nil {
						t.Fatalf("%v (go test ./examples -update writes it)", err)
					}
					if !bytes.Equal(want, got) {
						t.Errorf("%s/%s differs from what %s %v prints (go test ./examples -update writes it):\n%s",
							dir, cmd.Output, cmd.Tool, cmd.Args, cmp.Diff(string(want), string(got)))
					}
				}
				if outDir != "" {
					if diff := cmp.Diff(readTree(t, filepath.Join(realDir, outDir)), readTree(t, outDir)); diff != "" {
						t.Errorf("%s/%s differs from what %s %v writes (go test ./examples -update writes it):\n%s",
							dir, outDir, cmd.Tool, cmd.Args, diff)
					}
				}
			}
		})
	}
}
