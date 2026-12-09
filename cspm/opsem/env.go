package opsem

import (
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cspm"
)

// Env is the definitions of a script, resolved: its channels and the term
// of each process it defines.
type Env struct {
	channels map[string]bool
	procs    map[string]term
	sets     map[string]bool
	// order is the names defined, in the order written; texts is each
	// definition written in CSPm, and refs the names it refers to.
	order []string
	texts map[string]string
	refs  map[string][]string
}

// LoadSource parses the script source, read from path, and resolves its
// definitions (cspm.Parse, Load).
func LoadSource(path string, source io.Reader) (*Env, error) {
	s, err := cspm.Parse(path, source)
	if err != nil {
		return nil, err
	}
	return Load(s)
}

// Load resolves the definitions of s: every name a process refers to is
// defined, and every event is a channel declared.
func Load(s *cspm.Script) (*Env, error) {
	env := &Env{
		channels: map[string]bool{}, procs: map[string]term{}, sets: map[string]bool{},
		texts: map[string]string{}, refs: map[string][]string{},
	}
	defs := map[string]*cspm.Definition{}
	var order []*cspm.Definition
	for _, d := range s.Decls {
		switch d := d.(type) {
		case *cspm.ChannelDecl:
			for _, n := range d.Names {
				env.channels[n.Name] = true
			}
		case *cspm.Definition:
			if _, ok := defs[d.Name.Name]; ok {
				return nil, fmt.Errorf("opsem.Load: %s is defined twice, again at line %d, col %d", d.Name.Name, d.Name.Line, d.Name.Col)
			}
			defs[d.Name.Name] = d
			order = append(order, d)
		}
	}
	r := &resolver{env: env, defs: defs}
	for _, d := range order {
		name := d.Name.Name
		env.order = append(env.order, name)
		r.current = name
		if r.isSet(d.Body, map[string]bool{}) {
			env.sets[name] = true
			s, err := r.set(d.Body, map[string]bool{name: true})
			if err != nil {
				return nil, fmt.Errorf("opsem.Load: in the definition of %s: %w", name, err)
			}
			env.texts[name] = name + " = " + s.text
			continue
		}
		t, err := r.proc(d.Body)
		if err != nil {
			return nil, fmt.Errorf("opsem.Load: in the definition of %s: %w", name, err)
		}
		env.procs[name] = t
		env.texts[name] = name + " = " + print(t)
	}
	return env, nil
}

type resolver struct {
	env  *Env
	defs map[string]*cspm.Definition
	// current is the name whose definition is being resolved, which the
	// names resolved are references of.
	current string
}

// refer records that the definition being resolved refers to name.
func (r *resolver) refer(name string) {
	r.env.refs[r.current] = append(r.env.refs[r.current], name)
}

func (r *resolver) event(id cspm.Ident) (string, error) {
	if !r.env.channels[id.Name] {
		return "", fmt.Errorf("%s is not a channel declared, at line %d, col %d", id.Name, id.Line, id.Col)
	}
	return id.Name, nil
}

// proc is the term of the process e.
func (r *resolver) proc(e cspm.Expr) (term, error) {
	switch e := e.(type) {
	case *cspm.Stop:
		return stopTerm{}, nil
	case *cspm.Skip:
		return skipTerm{}, nil
	case *cspm.Paren:
		return r.proc(e.Expr)
	case *cspm.Name:
		if _, ok := r.defs[e.Name]; !ok {
			return nil, fmt.Errorf("%s is not defined, at line %d, col %d", e.Name, e.Line, e.Col)
		}
		if r.isSet(e, map[string]bool{}) {
			return nil, fmt.Errorf("%s is a set, not a process, at line %d, col %d", e.Name, e.Line, e.Col)
		}
		r.refer(e.Name)
		return callTerm{name: e.Name}, nil
	case *cspm.Prefix:
		ev, err := r.event(e.Event)
		if err != nil {
			return nil, err
		}
		p, err := r.proc(e.Proc)
		if err != nil {
			return nil, err
		}
		return prefixTerm{event: ev, proc: p}, nil
	case *cspm.Binary:
		l, rt, err := r.procs(e.L, e.R)
		if err != nil {
			return nil, err
		}
		if e.Op == cspm.OpInterleave {
			return parTerm{kind: parInterleave, l: l, r: rt}, nil
		}
		return binaryTerm{op: e.Op, l: l, r: rt}, nil
	case *cspm.GenParallel:
		l, rt, err := r.procs(e.L, e.R)
		if err != nil {
			return nil, err
		}
		sync, err := r.set(e.Sync, map[string]bool{})
		if err != nil {
			return nil, err
		}
		return parTerm{kind: parGeneralised, l: l, r: rt, sync: sync}, nil
	case *cspm.AlphaParallel:
		l, rt, err := r.procs(e.L, e.R)
		if err != nil {
			return nil, err
		}
		a, err := r.set(e.A, map[string]bool{})
		if err != nil {
			return nil, err
		}
		b, err := r.set(e.B, map[string]bool{})
		if err != nil {
			return nil, err
		}
		return parTerm{kind: parAlphabetised, l: l, r: rt, a: a, b: b}, nil
	case *cspm.Hide:
		p, err := r.proc(e.Proc)
		if err != nil {
			return nil, err
		}
		hidden, err := r.set(e.Set, map[string]bool{})
		if err != nil {
			return nil, err
		}
		return hideTerm{proc: p, set: hidden}, nil
	case *cspm.Rename:
		p, err := r.proc(e.Proc)
		if err != nil {
			return nil, err
		}
		for _, pair := range e.Pairs {
			if _, err := r.event(pair.From); err != nil {
				return nil, err
			}
			if _, err := r.event(pair.To); err != nil {
				return nil, err
			}
		}
		return renameTerm{proc: p, pairs: e.Pairs}, nil
	}
	pos := e.Position()
	return nil, fmt.Errorf("expected a process at line %d, col %d", pos.Line, pos.Col)
}

// isSet says whether e is a set rather than a process: a set written out,
// or a name of a definition that is one, judged of names not in judging.
func (r *resolver) isSet(e cspm.Expr, judging map[string]bool) bool {
	switch e := e.(type) {
	case *cspm.Set:
		return true
	case *cspm.Paren:
		return r.isSet(e.Expr, judging)
	case *cspm.Name:
		d, ok := r.defs[e.Name]
		if !ok || judging[e.Name] {
			return false
		}
		judging[e.Name] = true
		return r.isSet(d.Body, judging)
	}
	return false
}

// procs are the terms of the processes l and r.
func (r *resolver) procs(l, rt cspm.Expr) (term, term, error) {
	lt, err := r.proc(l)
	if err != nil {
		return nil, nil, err
	}
	rtt, err := r.proc(rt)
	if err != nil {
		return nil, nil, err
	}
	return lt, rtt, nil
}

// set is the set of events e, which names sets only through definitions
// not being evaluated, in evaluating.
func (r *resolver) set(e cspm.Expr, evaluating map[string]bool) (set, error) {
	switch e := e.(type) {
	case *cspm.Set:
		s := set{events: map[string]bool{}}
		names := make([]string, len(e.Events))
		for i, id := range e.Events {
			ev, err := r.event(id)
			if err != nil {
				return set{}, err
			}
			s.events[ev] = true
			names[i] = ev
		}
		s.text = "{" + strings.Join(names, ", ") + "}"
		if e.Closure {
			s.text = "{| " + strings.Join(names, ", ") + " |}"
		}
		return s, nil
	case *cspm.Paren:
		inner, err := r.set(e.Expr, evaluating)
		if err != nil {
			return set{}, err
		}
		return set{text: "(" + inner.text + ")", events: inner.events}, nil
	case *cspm.Name:
		d, ok := r.defs[e.Name]
		if !ok {
			return set{}, fmt.Errorf("%s is not defined, at line %d, col %d", e.Name, e.Line, e.Col)
		}
		if evaluating[e.Name] {
			return set{}, fmt.Errorf("%s is defined in terms of itself, at line %d, col %d", e.Name, e.Line, e.Col)
		}
		evaluating[e.Name] = true
		r.refer(e.Name)
		inner, err := r.set(d.Body, evaluating)
		if err != nil {
			return set{}, err
		}
		return set{text: e.Name, events: inner.events}, nil
	}
	pos := e.Position()
	return set{}, fmt.Errorf("expected a set of events at line %d, col %d", pos.Line, pos.Col)
}

// Definitions are the definitions the process or set name refers to, it
// among them, directly or through others, each written in CSPm, in the
// order written.
func (env *Env) Definitions(name string) []string {
	reached := map[string]bool{name: true}
	queue := []string{name}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for _, m := range env.refs[n] {
			if !reached[m] {
				reached[m] = true
				queue = append(queue, m)
			}
		}
	}
	var out []string
	for _, n := range env.order {
		if reached[n] {
			out = append(out, env.texts[n])
		}
	}
	return out
}
