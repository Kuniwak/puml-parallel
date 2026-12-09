// Package examplemanifest reads the manifest COMMANDS of an example
// directory examples/<tool>/, each of whose lines is a command run in that
// directory:
//
//	TOOL ARG... > OUTPUT
//	! TOOL ARG... > OUTPUT
//	TOOL ARG... -o DIR ARG...
//
// The last form records a command writing its files under DIR and nothing
// on standard output. A line starting with "! " records a command expected to fail. The words
// are separated by spaces and hold no quote, backslash or other character a
// POSIX shell treats specially, so that the line, pasted into a shell in
// that directory, runs the same command. A blank line and a line starting
// with # are skipped.
package examplemanifest

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// Name is the name of the file listing the commands of an example.
const Name = "COMMANDS"

// Command is one line of a manifest: the Tool run on Args, its standard
// output written to Output, "" for a command writing nothing there but
// files under -o, expected to exit non-zero when Fails.
type Command struct {
	Fails  bool
	Tool   string
	Args   []string
	Output string
}

// shellSpecial are the characters a word of a manifest may not hold: those
// a POSIX shell may read specially, so that a shell reads the line as the
// test does.
const shellSpecial = "'\"\\`$|&;<>()*?[]{}~#!"

// ParseCommand reads one line of a manifest, neither blank nor a comment.
func ParseCommand(line string) (Command, error) {
	words := strings.Fields(line)
	fails := len(words) > 0 && words[0] == "!"
	if fails {
		words = words[1:]
	}
	cmd := Command{Fails: fails}
	switch {
	case len(words) >= 3 && words[len(words)-2] == ">":
		cmd.Output = words[len(words)-1]
		words = words[:len(words)-2]
	case len(words) >= 2 && OutputDir(words[1:]) != "":
	default:
		return Command{}, fmt.Errorf("want TOOL ARG... > OUTPUT or TOOL ARG... -o DIR ARG..., got %q", line)
	}
	for _, w := range append(words[:len(words):len(words)], cmd.Output) {
		if strings.ContainsAny(w, shellSpecial) {
			return Command{}, fmt.Errorf("the word %q holds a character the manifest refuses (one of %s), in %q", w, shellSpecial, line)
		}
	}
	cmd.Tool, cmd.Args = words[0], words[1:]
	return cmd, nil
}

// Parse reads the commands of a manifest, skipping blank lines and lines
// starting with #; a manifest of no command is an error.
func Parse(source io.Reader) ([]Command, error) {
	bs, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("examplemanifest.Parse: %w", err)
	}
	var cmds []Command
	for i, line := range strings.Split(string(bs), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		cmd, err := ParseCommand(trimmed)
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

// OutputDir is the directory a command writes into, the argument of its
// option -o, or "" for none.
func OutputDir(args []string) string {
	for i, a := range args {
		if a == "-o" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}
