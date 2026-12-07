// Package isabelleglue is the Isabelle glue (docs/GLUE_COMMANDS.md, Proof
// definitions): a proof glue written in Isabelle/ML, the *.ML files of this
// directory, which Run loads into isabelle ML_process on the heap of HOL.
// It reads an atom with Isabelle's own inner syntax (Syntax.tokenize,
// Syntax.parse_term). It is tested against the Python glue
// csdfbmc.prover_glue isabelle (testdata): it renders as it does, byte for
// byte, and lifts as it does, an atom either refuses refused by both,
// whatever the words.
//
// isabelle ML_process does not give the ML process its standard input, so
// Run listens on a port of 127.0.0.1 that the ML process connects to, and
// copies its standard streams to and from that connection: a socket, unlike
// a named pipe, is alike on every platform Isabelle runs on.
package isabelleglue

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
	"github.com/Kuniwak/puml-parallel/v14/internal/streamrelay"
)

//go:embed *.ML
var sources embed.FS

// Main is the ML file Run loads, which loads the others.
const Main = "Glue.ML"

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
// isabelle command isabelle, answering the requests of stdin on stdout;
// what the glue says on its standard error goes to stderr. Its result is
// the glue's exit status, or an error when the glue cannot be started.
func Run(isabelle string, defs []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := CheckDEFS(defs); err != nil {
		return 0, err
	}
	home, err := os.MkdirTemp("", "isabelleglue")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(home)
	if err := Unpack(home); err != nil {
		return 0, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()

	cmd := exec.Command(isabelle, "ML_process", "-l", "HOL", "-f", filepath.Join(home, Main))
	cmd.Env = append(os.Environ(),
		"CSDF_GLUE_HOME="+home,
		"CSDF_GLUE_PORT="+strconv.Itoa(listener.Addr().(*net.TCPAddr).Port))
	for _, d := range defs {
		cmd.Env = append(cmd.Env, "CSDF_GLUE_DEFS="+d)
	}
	// What ML_process writes on its standard output is the ML toplevel's
	// echo of the files loaded, not the glue's: it is said only when the
	// glue fails to load.
	var toplevel bytes.Buffer
	cmd.Stdout = &toplevel
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("cannot run %s ML_process: %w", isabelle, err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	accepted := make(chan net.Conn, 1)
	go func() {
		if conn, err := listener.Accept(); err == nil {
			accepted <- conn
		}
	}()
	select {
	case conn := <-accepted:
		streamrelay.Serve(conn.(*net.TCPConn), stdin, stdout)
		return streamrelay.ExitStatus(<-exited)
	case err := <-exited:
		// The ML process ended without connecting: it failed to load.
		_, _ = stderr.Write(toplevel.Bytes())
		return streamrelay.ExitStatus(err)
	}
}

// Unpack writes the ML sources of the glue and the construct table its
// markers read to dir, for isabelle ML_process to load Main from there.
func Unpack(dir string) error {
	if err := os.WriteFile(filepath.Join(dir, "constructs.json"), constructs.JSON, 0o644); err != nil {
		return err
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
var Isabelle = csdfbmc.Choice{Variable: "CSDF_ISABELLE", Default: "isabelle"}
