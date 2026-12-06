package proofglue

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
)

// Prover is a proof glue's prover: Name its language, Title how it is
// named in prose, Text what its DEFS is, File a name of one, Ext the
// extension of a theory, Theory what a theory of it is called, Base its
// base theory and Reserved the names of the theories of a skeleton, which
// no DEFS takes.
type Prover struct {
	Name, Title, Text, File, Ext, Theory, Base string
	Reserved                                   []string
	// named is whether a name is one of a theory of the prover.
	named func(string) bool
}

// The provers of the proof glues.
var (
	Isabelle = Prover{Name: "isabelle", Title: "Isabelle", Text: "one theory file, header included", File: "Defs.thy",
		Ext: ".thy", Theory: "theory", Base: isabelle.BaseTheory,
		Reserved: []string{isabelle.BaseTheory, isabelle.LivelockTheory, isabelle.RefinementTheory}, named: isabelleName}
	Lean = Prover{Name: "lean", Title: "Lean", Text: "one Lean module, imports included", File: "Defs.lean",
		Ext: ".lean", Theory: "module", Base: lean.BaseModule,
		Reserved: []string{lean.BaseModule, lean.LivelockModule, lean.Namespace}, named: leanName}
)

// isabelleName is whether s is a name of an Isabelle theory: a letter,
// then letters, digits, _ and '.
func isabelleName(s string) bool {
	for i, r := range s {
		letter := r < utf8.RuneSelf && unicode.IsLetter(r)
		if !letter && (i == 0 || !(r < utf8.RuneSelf && unicode.IsDigit(r)) && r != '_' && r != '\'') {
			return false
		}
	}
	return s != ""
}

// leanName is whether s is a name of a Lean module of one component: a
// letter or _, then letters, digits, _, ', ! and ?.
func leanName(s string) bool {
	for i, r := range s {
		if !unicode.IsLetter(r) && r != '_' && (i == 0 || !unicode.IsDigit(r) && !strings.ContainsRune("'!?", r)) {
			return false
		}
	}
	return s != ""
}

// DEFSFile is the name the DEFS at path is answered by, its base name; a
// base name that is no name of a theory of p with p's extension, or that
// is the name of a theory of the skeleton (Reserved), is an error.
func (p Prover) DEFSFile(path string) (string, error) {
	file := filepath.Base(path)
	theory, ok := strings.CutSuffix(file, p.Ext)
	if !ok || !p.named(theory) {
		return "", fmt.Errorf("the DEFS %s is no %s file: its base name is a name of a %s followed by %s", path, p.Title, p.Theory, p.Ext)
	}
	for _, r := range p.Reserved {
		if theory == r {
			return "", fmt.Errorf("the DEFS %s is named after the %s %s of the skeleton; rename it", path, p.Theory, r)
		}
	}
	return file, nil
}

// Provers are the provers of the proof glues, in the order csdfhelp lists
// them.
var Provers = []Prover{Isabelle, Lean}

// Definitions says what the DEFS of p's proof glue are.
func (p Prover) Definitions() string {
	return `DEFS is at most one file, ` + p.Text + `, such as ` + p.File + `,
written by the user: a ` + p.Theory + ` of its own, named after its base name,
which imports ` + p.Base + `, the base ` + p.Theory + ` of the value type and the builtins
of maps, when it uses them. The glue answers defs with it verbatim under its
base name, {} without it; the obligation imports it. It does not parse it,
the prover does. A name of the skeleton begins csdf_, and val, Val and the
other names of the value type and the builtins are reserved: DEFS defines
none of them, and its base name is not ` + strings.Join(p.Reserved, ", ") + `.
define answers an atom by its text and a function by its call, the function
of DEFS of that name applied to the parameters; a type stays declared. DEFS
that cannot be read, or whose base name is no name of a ` + p.Theory + ` with the
extension ` + p.Ext + ` or a reserved one, is refused with exit 2 before hello is
answered.`
}

// ReadDEFS is the text of the DEFS at path, UTF-8, each line ending in \n
// whatever it ended in; an error is of reading it or of text that is no
// UTF-8.
func ReadDEFS(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			return "", pe.Err
		}
		return "", err
	}
	if !utf8.Valid(data) {
		return "", errors.New("it is not UTF-8")
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n"), nil
}
