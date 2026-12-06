// Package examples_test checks that every example directory records what
// its commands print. An example directory examples/<tool>/ holds a file
// COMMANDS, each of whose lines is a command run in that directory:
//
//	TOOL ARG... > OUTPUT
//	TOOL ARG... -o DIR ARG...
//
// The words are separated by spaces and hold no quote, backslash or other
// character a POSIX shell treats specially, so that the line, pasted into a
// shell in that directory, runs the same command. A blank line and a line
// starting with # are skipped. The test runs each command in process, with
// the tool csdfhelp bundles of that name, and compares what it prints with
// the file OUTPUT byte for byte, or the files it writes under -o with those
// of the directory DIR, the command writing under a new directory in its
// place; go test ./examples -update writes the files anew.
package examples_test

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhelp/csdfhelpcmd"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the outputs of the examples")

// manifest is the name of the file listing the commands of an example.
const manifest = "COMMANDS"

// command is one line of a manifest: Output the file its standard output
// is recorded in, or Dir the directory its files under -o are, the word
// after -o in Args.
type command struct {
	Tool   string
	Args   []string
	Output string
	Dir    string
}

// shellSpecial are the characters a word of a manifest may not hold: those
// a POSIX shell may read specially, so that a shell reads the line as the
// test does.
const shellSpecial = "'\"\\`$|&;<>()*?[]{}~#!"

func parseCommand(line string) (command, error) {
	words := strings.Fields(line)
	for _, w := range words {
		if w != ">" && strings.ContainsAny(w, shellSpecial) {
			return command{}, fmt.Errorf("the word %q holds a character the manifest refuses (one of %s), in %q", w, shellSpecial, line)
		}
	}
	if len(words) >= 3 && words[len(words)-2] == ">" && !slices.Contains(words[:len(words)-2], ">") && !slices.Contains(words, "-o") {
		return command{Tool: words[0], Args: words[1 : len(words)-2], Output: words[len(words)-1]}, nil
	}
	if i := slices.Index(words, "-o"); i > 0 && i+1 < len(words) && !slices.Contains(words, ">") {
		return command{Tool: words[0], Args: words[1:], Dir: words[i+1]}, nil
	}
	return command{}, fmt.Errorf("want TOOL ARG... > OUTPUT or TOOL ARG... -o DIR ARG..., got %q", line)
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
		"a directory written by -o (representative value)": {
			Line: "csdflivelockfree -target lean -o lean a.puml",
			Want: command{Tool: "csdflivelockfree", Args: []string{"-target", "lean", "-o", "lean", "a.puml"}, Dir: "lean"},
		},
		"-o with no directory (lower boundary value)": {
			Line:    "csdflivelockfree -target lean -o",
			WantErr: true,
		},
		"-o and an output (representative value)": {
			Line:    "csdflivelockfree -target lean -o lean a.puml > out",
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
			// The commands and -update read and write paths relative to
			// the example directory, so the subtests change into it and
			// must not run in parallel.
			t.Chdir(dir)
			for _, cmd := range cmds {
				run, ok := byName[cmd.Tool]
				if !ok {
					t.Fatalf("%s: no tool %s", path, cmd.Tool)
				}
				args := cmd.Args
				written := ""
				if cmd.Dir != "" {
					written = filepath.Join(t.TempDir(), "out")
					args = slices.Clone(cmd.Args)
					args[slices.Index(args, "-o")+1] = written
				}
				spy := cli.SpyProcInout()
				spy.Stdin = cli.StubStdin(strings.NewReader(""))
				if exit := run(args, spy.New()); exit != 0 {
					t.Fatalf("%s %v: want 0, got %d: %s", cmd.Tool, cmd.Args, exit, spy.Stderr.String())
				}
				if stderr := spy.Stderr.String(); stderr != "" {
					t.Errorf("%s %v: an example prints nothing on standard error, got:\n%s", cmd.Tool, cmd.Args, stderr)
				}
				if cmd.Dir != "" {
					compareDir(t, dir, cmd, written)
					continue
				}
				got := []byte(spy.Stdout.String())
				if *update {
					if err := os.WriteFile(cmd.Output, got, 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(cmd.Output)
				if err != nil {
					t.Fatalf("%v (go test ./examples -update writes it)", err)
				}
				if !bytes.Equal(want, got) {
					t.Errorf("%s/%s differs from what %s %v prints (go test ./examples -update writes it):\n%s",
						dir, cmd.Output, cmd.Tool, cmd.Args, cmp.Diff(string(want), string(got)))
				}
			}
		})
	}
}

// compareDir compares the files cmd wrote under written with those of the
// directory cmd.Dir of the example dir, or, with -update, makes them those.
func compareDir(t *testing.T, dir string, cmd command, written string) {
	t.Helper()
	got := readFiles(t, written)
	if *update {
		if err := os.RemoveAll(cmd.Dir); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(cmd.Dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, bs := range got {
			if err := os.WriteFile(filepath.Join(cmd.Dir, name), bs, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	want := readFiles(t, cmd.Dir)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s/%s differs from what %s %v writes (go test ./examples -update writes it):\n%s", dir, cmd.Dir, cmd.Tool, cmd.Args, diff)
	}
}

// readFiles are the texts of the files of dir by their names.
func readFiles(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("%v (go test ./examples -update writes it)", err)
	}
	files := map[string][]byte{}
	for _, e := range entries {
		bs, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = bs
	}
	return files
}
