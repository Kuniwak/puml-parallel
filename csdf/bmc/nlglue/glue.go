// Package nlglue is the natural-language glues csdfglue-ja and csdfglue-en
// (docs/NO_BUILTIN_SYNTAX.md, Natural-language glues): they provide the
// service rendering only, and no evaluation, rendering each construct as
// the phrase of its language the construct table gives
// (csdfbmc/constructs/constructs.json, "templates") in marker version 2,
// its brackets and other punctuation those of
// csdfbmc/constructs/languages.json, and lifting exactly those phrases
// back, in marker version 2 or 1.
//
// It answers every request as the Python glue csdfbmc.nl_glue answers it,
// byte for byte (testdata/conformance), in this process (Glue.Answer,
// Start) or as a command of its own (Glue.Serve).
package nlglue

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/messages"
)

// Convention is the name of the file of the convention of the
// natural-language glues: none, as they read no definitions
// (docs/GLUE_COMMANDS.md, Definitions).
const Convention = ""

// Protocol is the version of the evaluator protocol the glue speaks.
const Protocol = glue.Protocol

// Markers is the version of the phrases the glue renders; Reads are those
// it lifts.
const Markers = "2"

var Reads = []string{"1", "2"}

// Languages are the languages of the natural-language glues, sorted.
func Languages() []string {
	var out []string
	for l := range constructs.Languages()[Markers] {
		out = append(out, l)
	}
	sort.Strings(out)
	return out
}

// Glue is the natural-language glue of a language, answering one session
// of the protocol.
type Glue struct {
	language  string
	spellings map[string]*spelling
	session   *pyprotocol.Session
}

// New is the glue of language, one of Languages.
func New(language string) (*Glue, error) {
	if !slices.Contains(Languages(), language) {
		return nil, fmt.Errorf("nlglue.New: no natural-language glue of %q; the languages are %s", language, strings.Join(Languages(), ", "))
	}
	g := &Glue{language: language, spellings: map[string]*spelling{}}
	for _, v := range Reads {
		g.spellings[v] = newSpelling(language, v)
	}
	reads := make(pyvalue.List, len(Reads))
	for k, v := range Reads {
		reads[k] = v
	}
	g.session = &pyprotocol.Session{
		Language: language,
		Hello:    pyvalue.Obj("provides", pyvalue.List{"rendering"}, "markers", Markers, "reads", reads, "supports", pyvalue.List{"lift", "lint", "lint_function"}),
		Requests: g.requests(),
		Unknown:  g.unknown,
	}
	return g, nil
}

// Start is the glue of language started in this process, as a tool starts
// a glue of a command (glue.StartServing).
func Start(language string) (*glue.Client, error) {
	g, err := New(language)
	if err != nil {
		return nil, err
	}
	return glue.StartServing(g.Serve)
}

// Serve answers each request, one JSON object per line of in, by one line
// of out, in order, until in ends; a blank line is no request. The error
// it gives is of reading in or writing out.
func (g *Glue) Serve(in io.Reader, out io.Writer) error {
	return g.session.Serve(in, out)
}

// Answer is the glue's answer to the request line, {"error": MESSAGE}
// when it cannot answer, as csdfbmc.protocol.serve writes it.
func (g *Glue) Answer(line string) string { return g.session.Answer(line) }

func (g *Glue) requests() map[string]pyprotocol.Handler {
	return map[string]pyprotocol.Handler{
		"lint":          func(r *pyvalue.Object) (*pyvalue.Object, error) { return g.lintRequest(r, g.lint) },
		"lint_function": func(r *pyvalue.Object) (*pyvalue.Object, error) { return g.lintRequest(r, g.lintFunction) },
		"render": func(r *pyvalue.Object) (*pyvalue.Object, error) {
			form, err := pyprotocol.Field(r, "form")
			if err != nil {
				return nil, err
			}
			if _, err := pyprotocol.Field(r, "role"); err != nil {
				return nil, err
			}
			primed, err := pyprotocol.Field(r, "primed")
			if err != nil {
				return nil, err
			}
			atom, err := g.render(form, primed)
			if err != nil {
				return nil, err
			}
			return pyvalue.Obj(string(forms.Atom), atom), nil
		},
		"lift": func(r *pyvalue.Object) (*pyvalue.Object, error) {
			atom, err := pyprotocol.Field(r, "atom")
			if err != nil {
				return nil, err
			}
			if _, err := pyprotocol.Field(r, "role"); err != nil {
				return nil, err
			}
			markers, ok := r.Get("markers")
			if !ok {
				markers = Markers
			}
			lifted, err := g.lift(atom, markers)
			if err != nil {
				return nil, err
			}
			return pyprotocol.LiftAnswer(lifted, func(form any) (any, error) {
				primed, err := pyvalue.Item(atom, "primed")
				if err != nil {
					return nil, err
				}
				return g.render(form, primed)
			})
		},
	}
}

// lintRequest is the answer to lint or lint_function, why says of its atom
// and role.
func (g *Glue) lintRequest(r *pyvalue.Object, why func(atom, role any) (*string, error)) (*pyvalue.Object, error) {
	atom, err := pyprotocol.Field(r, "atom")
	if err != nil {
		return nil, err
	}
	role, err := pyprotocol.Field(r, "role")
	if err != nil {
		return nil, err
	}
	reason, err := why(atom, role)
	if err != nil {
		return nil, err
	}
	if reason == nil {
		return pyvalue.Obj("ok", true), nil
	}
	return pyvalue.Obj("ok", false, "why", *reason), nil
}

func (g *Glue) unknown(r *pyvalue.Object) (*pyvalue.Object, error) {
	op, _ := r.Get("op")
	return pyvalue.Obj("error", fmt.Sprintf("the %s glue provides rendering only, not %s", g.language, pyvalue.Repr(op))), nil
}

// render is the atom spelling form, its arguments primed as primed says.
func (g *Glue) render(form, primed any) (any, error) {
	t, err := g.spellings[Markers].text(form)
	if err != nil {
		return nil, err
	}
	text, holes := split(t)
	for _, h := range holes {
		n, err := pyvalue.Length(primed)
		if err != nil {
			return nil, err
		}
		if i, ok := h.(pyvalue.Int).Small(); !ok || i < 0 || i >= n {
			return nil, pyvalue.ValueError("the form reads an argument beyond the %d primed says", n)
		}
	}
	ps, err := pyvalue.Items(primed)
	if err != nil {
		return nil, err
	}
	return pyvalue.Obj("text", text, "holes", holes, "primed", pyvalue.List(slices.Clone(ps))), nil
}

// lift is the FORM the atom's text is exactly the rendering of in the
// marker version markers, if it holds a bracket of that version; nil for
// any other text, an opaque atom.
func (g *Glue) lift(atom, markers any) (any, error) {
	if err := pyvalue.Hashable(markers); err != nil {
		return nil, err
	}
	version, _ := markers.(string)
	s, ok := g.spellings[version]
	if _, isString := markers.(string); !ok || !isString {
		return nil, pyvalue.ValueError("the %s glue reads the marker versions %s, not marker version %s", g.language, strings.Join(Reads, ", "), pyvalue.Str(markers))
	}
	text, err := joined(atom)
	if err != nil {
		return nil, err
	}
	if !s.bracketed(text) {
		return nil, nil
	}
	primed, err := pyvalue.Item(atom, "primed")
	if err != nil {
		return nil, err
	}
	form, ok, err := s.lift(text, primed)
	if err != nil || !ok {
		return nil, err
	}
	return form, nil
}

// lintFunction is why atom, a next-state function, is not an atom of the
// glue: one reading a value after the step, checked first, or as lint says
// of a post; nil when it is.
func (g *Glue) lintFunction(atom, role any) (*string, error) {
	if !pyvalue.Equal(role, "post") {
		return nil, pyvalue.ValueError("lint_function asks of an atom in the role 'post', not %s", pyvalue.Repr(role))
	}
	primed, err := pyvalue.Item(atom, "primed")
	if err != nil {
		return nil, err
	}
	ps, err := pyvalue.Items(primed)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		if pyvalue.Equal(p, true) {
			reading := messages.WhyReadsAfterStep
			return &reading, nil
		}
	}
	return g.lint(atom, role)
}

// lint is why the atom is not an atom of the glue in role, guard or post:
// why the glue cannot render it, as it renders an atom of a clause holding
// a marker; nil when it can.
func (g *Glue) lint(atom, role any) (*string, error) {
	if !pyvalue.Equal(role, "guard") && !pyvalue.Equal(role, "post") {
		return nil, pyvalue.ValueError("lint asks of an atom in the role 'guard' or 'post', not %s", pyvalue.Repr(role))
	}
	_, err := g.spellings[Markers].text(pyvalue.Obj(string(forms.And), pyvalue.List{pyvalue.Obj(string(forms.Atom), atom)}))
	if e, ok := err.(*pyvalue.Error); ok && e.Class == "ValueError" {
		return &e.Msg, nil
	}
	return nil, err
}
