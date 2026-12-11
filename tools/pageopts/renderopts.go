// Package pageopts is the options a page tool (csdfreplweb, csdftutor) draws its
// diagrams and builds its page by: the PlantUML command it runs, the tsc and
// the engine the page carries.
package pageopts

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// DefaultPumlExec is the PlantUML command -puml-exec runs unless told
// otherwise: plantuml on the PATH, reading the source on its standard input
// and writing SVG.
const DefaultPumlExec = "plantuml -pipe -tsvg"

// RenderOptions are what a page tool draws its diagrams and builds its
// page by: the PlantUML command (-puml-exec), the tsc (-tsc-cmd) and the
// engine the page carries (-engine; "" for the embedded or built one).
type RenderOptions struct {
	// PumlExec is the command, split into words, that reads PlantUML source
	// on its standard input and writes the SVG of it on its standard output.
	PumlExec []string
	// TscCmd is the tsc, split into words, that compiles the scripts of the
	// page when the binary embeds none.
	TscCmd []string
	// Engine is the WebAssembly file of the engine the page carries, or ""
	// for the one the binary embeds or builds.
	Engine string
}

// DeclareRenderOptions declares -engine, -puml-exec and -tsc-cmd on flags;
// the function it returns gives, once the flags are parsed, the options
// they name.
func DeclareRenderOptions(flags *flag.FlagSet) func() (RenderOptions, error) {
	engine := flags.String("engine", "", "WebAssembly file (gzipped or not) of the engine the page carries, instead of the embedded or built one")
	pumlExec := flags.String("puml-exec", DefaultPumlExec, "command that reads PlantUML source on its standard input and writes SVG on its standard output")
	tsc := DeclareTscOption(flags, "tsc")
	return func() (RenderOptions, error) {
		tscArgv, err := tsc()
		if err != nil {
			return RenderOptions{}, err
		}
		argv, err := protocol.SplitCommand(*pumlExec)
		if err != nil {
			return RenderOptions{}, fmt.Errorf("-puml-exec: %w", err)
		}
		if len(argv) == 0 {
			return RenderOptions{}, errors.New("-puml-exec: names no command")
		}
		return RenderOptions{PumlExec: argv, TscCmd: tscArgv, Engine: *engine}, nil
	}
}

// RenderSVG runs argv in dir with source on its standard input and returns
// the SVG it writes.
type RenderSVG func(argv []string, dir string, source io.Reader) ([]byte, error)

// RunPlantUML is the RenderSVG that runs the command, with no shell.
func RunPlantUML(argv []string, dir string, input io.Reader) ([]byte, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Stdin = input
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pageopts.RunPlantUML: %s failed: %w: %s", strings.Join(argv, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}
