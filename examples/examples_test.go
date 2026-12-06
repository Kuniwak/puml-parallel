// Package examples_test checks that every example directory records what
// its commands print. An example directory examples/<tool>/ holds a file
// COMMANDS, each of whose lines is a command run in that directory:
//
//	TOOL ARG... > OUTPUT
//	! TOOL ARG... > OUTPUT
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
// file by file; go test ./examples -update writes the files
// anew.
package examples_test

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhelp/csdfhelpcmd"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the outputs of the examples")

// manifest is the name of the file listing the commands of an example.
const manifest = "COMMANDS"

// command is one line of a manifest.
type command struct {
	Fails  bool
	Tool   string
	Args   []string
	Output string
}

// shellSpecial are the characters a word of a manifest may not hold: those
// a POSIX shell may read specially, so that a shell reads the line as the
// test does.
const shellSpecial = "'\"\\`$|&;<>()*?[]{}~#!"

func parseCommand(line string) (command, error) {
	words := strings.Fields(line)
	fails := len(words) > 0 && words[0] == "!"
	if fails {
		words = words[1:]
	}
	if len(words) < 3 || words[len(words)-2] != ">" {
		return command{}, fmt.Errorf("want TOOL ARG... > OUTPUT, got %q", line)
	}
	for _, w := range append(words[:len(words)-2:len(words)-2], words[len(words)-1]) {
		if strings.ContainsAny(w, shellSpecial) {
			return command{}, fmt.Errorf("the word %q holds a character the manifest refuses (one of %s), in %q", w, shellSpecial, line)
		}
	}
	return command{Fails: fails, Tool: words[0], Args: words[1 : len(words)-2], Output: words[len(words)-1]}, nil
}

func parseManifest(bs []byte) ([]command, error) {
	var cmds []command
	for i, line := range strings.Split(string(bs), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		cmd, err := parseCommand(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		cmds = append(cmds, cmd)
	}
	if len(cmds) == 0 {
		return nil, errors.New("no command")
	}
	return cmds, nil
}

func TestParseCommand(t *testing.T) {
	testCases := map[string]struct {
		Line    string
		Want    command
		WantErr bool
	}{
		"a command with arguments (representative value)": {
			Line: "csdfswitch -representation en a.puml > a.en.puml",
			Want: command{Tool: "csdfswitch", Args: []string{"-representation", "en", "a.puml"}, Output: "a.en.puml"},
		},
		"a command with no argument (lower boundary value)": {
			Line: "csdflint > out.tsv",
			Want: command{Tool: "csdflint", Args: []string{}, Output: "out.tsv"},
		},
		"a command expected to fail (representative value)": {
			Line: "! csdftracechk -expect absent a.puml t.tsv > t.md",
			Want: command{Fails: true, Tool: "csdftracechk", Args: []string{"-expect", "absent", "a.puml", "t.tsv"}, Output: "t.md"},
		},
		"a bang alone (representative value)": {
			Line:    "! > t.md",
			WantErr: true,
		},
		"no output (representative value)": {
			Line:    "csdfswitch a.puml",
			WantErr: true,
		},
		"a quoted word (representative value)": {
			Line:    "csdflint -evaluator-module 'csdfbmc.nl_glue en' a.puml > out.tsv",
			WantErr: true,
		},
		"a pipe (representative value)": {
			Line:    "csdfswitch a.puml | csdflint > out.tsv",
			WantErr: true,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got, err := parseCommand(tc.Line)
			if tc.WantErr {
				if err == nil {
					t.Fatalf("want an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestParseManifest(t *testing.T) {
	testCases := map[string]struct {
		Manifest string
		Want     []command
		WantErr  string
	}{
		"blank lines and # lines are skipped (representative value)": {
			Manifest: "# a comment\n\ncsdfswitch a.puml > b.puml\n  \n",
			Want:     []command{{Tool: "csdfswitch", Args: []string{"a.puml"}, Output: "b.puml"}},
		},
		"an empty manifest (lower boundary value)": {
			Manifest: "",
			WantErr:  "no command",
		},
		"a manifest of comments alone (representative value)": {
			Manifest: "# only a comment\n",
			WantErr:  "no command",
		},
		"an error names its line (representative value)": {
			Manifest: "csdfswitch a.puml > b.puml\n\ncsdfswitch a.puml\n",
			WantErr:  "line 3:",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got, err := parseManifest([]byte(tc.Manifest))
			if tc.WantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
					t.Fatalf("want an error containing %q, got %v (%v)", tc.WantErr, err, got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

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
			run([]string{"-h"}, spy.New())
			want := "examples/" + tool + "/"
			if usage := spy.Stderr.String() + spy.Stdout.String(); !strings.Contains(usage, want) {
				t.Errorf("the usage of %s does not point to %s:\n%s", tool, want, usage)
			}
		})
	}
}

// outputDir is the directory a command writes into, the argument of its
// option -o, or "" for none.
func outputDir(args []string) string {
	for i, a := range args {
		if a == "-o" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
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

func TestOutputDir(t *testing.T) {
	testCases := map[string]struct {
		Args []string
		Want string
	}{
		"an option -o (representative value)": {
			Args: []string{"-o", "t", "-depth", "3", "a.puml"},
			Want: "t",
		},
		"no option -o (representative value)": {
			Args: []string{"-expect", "absent", "a.puml"},
			Want: "",
		},
		"-o with no argument (upper boundary value)": {
			Args: []string{"a.puml", "-o"},
			Want: "",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			if got := outputDir(tc.Args); got != tc.Want {
				t.Errorf("want %q, got %q", tc.Want, got)
			}
		})
	}
}

// TestExamples runs the commands of every example directory and compares
// what they print with the outputs recorded.
func TestExamples(t *testing.T) {
	manifests, err := filepath.Glob(filepath.Join("*", manifest))
	if err != nil {
		t.Fatal(err)
	}
	if len(manifests) == 0 {
		t.Fatal("no example directory holds " + manifest)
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
			cmds, err := parseManifest(bs)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			// The commands read and write paths relative to the example
			// directory, so the subtests change into its copy and must not
			// run in parallel.
			t.Chdir(filepath.Join(copyRoot, dir))
			realDir := filepath.Join(realRoot, dir)
			for _, cmd := range cmds {
				run, ok := byName[cmd.Tool]
				if !ok {
					t.Fatalf("%s: no tool %s", path, cmd.Tool)
				}
				outDir := outputDir(cmd.Args)
				if outDir != "" {
					if err := os.RemoveAll(outDir); err != nil {
						t.Fatal(err)
					}
				}
				spy := cli.SpyProcInout()
				spy.Stdin = cli.StubStdin(strings.NewReader(""))
				exit := run(cmd.Args, spy.New())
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
				// Later commands read what this one wrote.
				if err := os.WriteFile(cmd.Output, got, 0o644); err != nil {
					t.Fatal(err)
				}
				if *update {
					if err := os.WriteFile(filepath.Join(realDir, cmd.Output), got, 0o644); err != nil {
						t.Fatal(err)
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
				want, err := os.ReadFile(filepath.Join(realDir, cmd.Output))
				if err != nil {
					t.Fatalf("%v (go test ./examples -update writes it)", err)
				}
				if !bytes.Equal(want, got) {
					t.Errorf("%s/%s differs from what %s %v prints (go test ./examples -update writes it):\n%s",
						dir, cmd.Output, cmd.Tool, cmd.Args, cmp.Diff(string(want), string(got)))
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
