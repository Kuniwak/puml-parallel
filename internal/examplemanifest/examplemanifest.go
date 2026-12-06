// Package examplemanifest reads the manifest COMMANDS of an example
// directory examples/<tool>/, each of whose lines is a command run in that
// directory:
//
//	TOOL ARG... > OUTPUT
//	! TOOL ARG... > OUTPUT
//
// A line starting with "! " records a command expected to fail. The words
// are separated by spaces and hold no quote, backslash or other character a
// POSIX shell treats specially, so that the line, pasted into a shell in
// that directory, runs the same command. A blank line and a line starting
// with # are skipped.
package examplemanifest

import (
	"errors"
	"fmt"
	"strings"
)

// Name is the name of the file listing the commands of an example.
const Name = "COMMANDS"

// Command is one line of a manifest: the Tool run on Args, its standard
// output written to Output, expected to exit non-zero when Fails.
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
	if len(words) < 3 || words[len(words)-2] != ">" {
		return Command{}, fmt.Errorf("want TOOL ARG... > OUTPUT, got %q", line)
	}
	for _, w := range append(words[:len(words)-2:len(words)-2], words[len(words)-1]) {
		if strings.ContainsAny(w, shellSpecial) {
			return Command{}, fmt.Errorf("the word %q holds a character the manifest refuses (one of %s), in %q", w, shellSpecial, line)
		}
	}
	return Command{Fails: fails, Tool: words[0], Args: words[1 : len(words)-2], Output: words[len(words)-1]}, nil
}

// Parse reads the commands of a manifest, skipping blank lines and lines
// starting with #; a manifest of no command is an error.
func Parse(bs []byte) ([]Command, error) {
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
