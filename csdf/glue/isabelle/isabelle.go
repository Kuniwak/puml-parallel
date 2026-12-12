// Package isabelle is the Isabelle glue (docs/GLUE_COMMANDS.md, Proof
// definitions): a proof glue written in Isabelle/ML, the *.ML files of this
// directory, which Run loads into isabelle ML_process on the heap of HOL.
// It reads an atom with Isabelle's own inner syntax (Syntax.tokenize,
// Syntax.parse_term). It is tested against the reference glue
// csdfglue-isabelle-noprover (csdf/glue/noprover, testdata): it renders and
// emits the model of a diagram (docs/PROOF_MODEL.md) as it does, byte for
// byte, and lifts as it does, an atom either refuses refused by both,
// whatever the words.
//
// isabelle ML_process does not give the ML process its standard input, so
// Run listens on a port of 127.0.0.1 that the ML process connects to, and
// copies its standard streams to and from that connection: a socket, unlike
// a named pipe, is alike on every platform Isabelle runs on.
package isabelle

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
	"github.com/Kuniwak/puml-parallel/v14/internal/streamrelay"
)

//go:embed *.ML
var sources embed.FS

// Main is the ML file Run loads, which loads the others.
const Main = "Glue.ML"

// Convention is the name of the file of the Isabelle glue's convention
// (docs/GLUE_COMMANDS.md, Definitions).
const Convention = "CsdfDefs.thy"

// ErrTooManyDEFS is the error of more than one DEFS.
var ErrTooManyDEFS = errors.New("the Isabelle glue takes at most one DEFS")

// CheckDEFS is ErrTooManyDEFS when defs, paths of DEFS, are more than one,
// nil otherwise: the Isabelle glue takes at most one.
func CheckDEFS(defs []string) error {
	if len(defs) > 1 {
		return ErrTooManyDEFS
	}
	return nil
}

// Run runs the Isabelle glue with defs, at most one path of DEFS, by the
// isabelle command isabelle run in the environment env (NAME=VALUE, as
// os.Environ gives it), answering the requests of stdin on stdout; what
// the glue says on its standard error goes to stderr. Its result is
// the glue's exit status, or an error when the glue cannot be started,
// an UnsupportedError when isabelle is of none of Releases.
func Run(isabelle string, env, defs []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := CheckDEFS(defs); err != nil {
		return 0, err
	}
	release, err := Identify(isabelle, env)
	if err != nil {
		return 0, err
	}
	home, err := os.MkdirTemp("", "isabelle")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(home)
	if err := Unpack(home); err != nil {
		return 0, err
	}
	cmd := exec.Command(isabelle, release.Tool, "-l", "HOL", "-f", filepath.Join(home, Main))
	cmd.Env = append(append([]string{}, env...), "CSDF_GLUE_HOME="+home)
	for _, d := range defs {
		cmd.Env = append(cmd.Env, "CSDF_GLUE_DEFS="+d)
	}
	// What ML_process writes on its standard output is the ML toplevel's
	// echo of the files loaded, not the glue's: it is said only when the
	// glue fails to load, ending without connecting back.
	var toplevel bytes.Buffer
	cmd.Stdout = &toplevel
	cmd.Stderr = stderr
	status, connected, err := streamrelay.Run(cmd, "CSDF_GLUE_PORT", stdin, stdout)
	if err != nil {
		return 0, fmt.Errorf("cannot run %s %s: %w", isabelle, release.Tool, err)
	}
	if !connected {
		_, _ = stderr.Write(toplevel.Bytes())
	}
	return status, nil
}

// Unpack writes the ML sources of the glue, the construct table its
// markers read and, under library, the base library of the model its emit
// answers with (csdf/proofmodel) to dir, for isabelle ML_process to load
// Main from there.
func Unpack(dir string) error {
	if err := os.WriteFile(filepath.Join(dir, "constructs.json"), constructs.JSON, 0o644); err != nil {
		return err
	}
	library, err := proofmodel.Library(string(target.NameIsabelle))
	if err != nil {
		return err
	}
	if err := os.Mkdir(filepath.Join(dir, "library"), 0o755); err != nil {
		return err
	}
	for name, text := range library {
		if err := os.WriteFile(filepath.Join(dir, "library", name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	entries, err := sources.ReadDir(".")
	if err != nil {
		return err
	}
	for _, e := range entries {
		data, err := sources.ReadFile(e.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Isabelle is how csdfglue-isabelle finds the isabelle command it runs the
// glue by: $CSDF_ISABELLE, a path or a name on the PATH, else isabelle on
// the PATH.
var Isabelle = gluelaunch.Choice{Variable: "CSDF_ISABELLE", Default: "isabelle"}
