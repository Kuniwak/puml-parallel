// Package toolinput is the reading of the inputs a tool is given: the files its
// arguments and flags name or standard input, the traces, the checks data and
// the alphabet.
package toolinput

import (
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

// ValidateArgsAsFilePath reads the single input of a tool from the file named
// by args, or from standard input when args is empty or the single argument is
// "-".
func ValidateArgsAsFilePath(args []string, inout *cli.ProcInout) ([]byte, error) {
	in, err := ValidateArgsAsInput(args, inout)
	return in.Bytes, err
}

// ValidateArgsAsInput is ValidateArgsAsFilePath that also names the input,
// as a reader of a diagram records where it was read from: the file as
// given, or "-" for standard input.
func ValidateArgsAsInput(args []string, inout *cli.ProcInout) (FileInput, error) {
	switch len(args) {
	case 0:
		bs, err := readStdin(inout)
		return FileInput{Name: "-", Bytes: bs}, err

	case 1:
		bs, err := ReadFileOrStdin(args[0], inout)
		return FileInput{Name: args[0], Bytes: bs}, err

	default:
		return FileInput{}, fmt.Errorf("too many arguments")
	}
}

// ValidateArgsAsFileInput is ValidateArgsAsFilePath that also reports where the
// input came from: the path of the file it was read from, or "" for standard
// input. Tools that resolve paths relative to their input need the location.
func ValidateArgsAsFileInput(args []string, inout *cli.ProcInout) (string, []byte, error) {
	in, err := ValidateArgsAsInput(args, inout)
	if err != nil || in.Name == "-" {
		return "", in.Bytes, err
	}
	return in.Name, in.Bytes, nil
}

// ValidateArgsAsTwoFilePaths reads the two files named by args. At most one may
// be "-": two diagrams cannot be told apart in a single stream, so there is no
// "read everything from stdin" fallback here.
// Each keeps its name, "-" for standard input.
func ValidateArgsAsTwoFilePaths(args []string, inout *cli.ProcInout) ([2]FileInput, error) {
	var bss [2]FileInput

	if len(args) != 2 {
		return bss, fmt.Errorf("want exactly 2 file arguments, got %d", len(args))
	}
	if args[0] == "-" && args[1] == "-" {
		return bss, fmt.Errorf("only one argument may be \"-\"")
	}

	for i, file := range args {
		bs, err := readInput(file, inout)
		if err != nil {
			return bss, err
		}
		bss[i] = FileInput{Name: file, Bytes: bs}
	}
	return bss, nil
}

// ReadFileOrStdin reads the file at path, or standard input when path is "-".
func ReadFileOrStdin(path string, inout *cli.ProcInout) ([]byte, error) {
	return readInput(path, inout)
}

func readStdin(inout *cli.ProcInout) ([]byte, error) {
	return readInput("-", inout)
}

// readInput reads the input name, a file or "-" for standard input: the
// one place a tool reads a diagram it is given.
func readInput(name string, inout *cli.ProcInout) ([]byte, error) {
	var bs []byte
	var err error
	if name == "-" {
		if bs, err = io.ReadAll(inout.Stdin); err != nil {
			return nil, fmt.Errorf("cannot read from stdin: %v", err)
		}
	} else if bs, err = os.ReadFile(name); err != nil {
		return nil, fmt.Errorf("cannot read file: %v", err)
	}
	return bs, nil
}

// FileInput is one input of a tool that takes any number of them: the name to
// report it by, and its bytes. Name is "-" for standard input, which is what a
// message pointing at the input has to print for it.
type FileInput struct {
	Name  string
	Bytes []byte
}

// ValidateArgsAsFileInputs reads every file named by args. No argument, and a
// "-" argument, both mean standard input. Unlike the single-input helpers this
// one keeps the names, because a tool with many inputs has to say which one it
// is talking about.
func ValidateArgsAsFileInputs(args []string, inout *cli.ProcInout) ([]FileInput, error) {
	if len(args) == 0 {
		bs, err := readStdin(inout)
		if err != nil {
			return nil, err
		}
		return []FileInput{{Name: "-", Bytes: bs}}, nil
	}

	inputs := make([]FileInput, 0, len(args))
	stdinRead := false
	for _, file := range args {
		if file == "-" {
			// The stream is exhausted by the first read, so a second "-" would
			// silently lint nothing rather than lint the same input twice.
			if stdinRead {
				return nil, fmt.Errorf("only one argument may be \"-\"")
			}
			stdinRead = true
		}

		bs, err := readInput(file, inout)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, FileInput{Name: file, Bytes: bs})
	}
	return inputs, nil
}

// ReadFileInputs reads every file named by args, keeping the names. Unlike
// ValidateArgsAsFileInputs it refuses "-": it is for the inputs of a tool whose
// standard input is already spoken for by another input.
func ReadFileInputs(args []string) ([]FileInput, error) {
	inputs := make([]FileInput, 0, len(args))
	for _, file := range args {
		if file == "-" {
			return nil, fmt.Errorf("\"-\" is not accepted here; give a file")
		}
		bs, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("cannot read file: %v", err)
		}
		inputs = append(inputs, FileInput{Name: file, Bytes: bs})
	}
	return inputs, nil
}

// ReadFlagFile reads the file a flag names, refusing "-" as ReadFileInputs
// does: it is for a flag of a tool whose standard input is another input's.
func ReadFlagFile(path string) ([]byte, error) {
	inputs, err := ReadFileInputs([]string{path})
	if err != nil {
		return nil, err
	}
	return inputs[0].Bytes, nil
}
