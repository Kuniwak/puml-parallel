// Package pyprotocol is one session of the evaluator protocol as the
// Python glues answer it through csdfbmc.protocol (request_handler,
// serve), so that a Go glue answers what a Python glue answers byte for
// byte: hello, then each op by its handler, a request's fault and what a
// handler raises answered as Python words them.
package pyprotocol

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// Handler is the answer to a request of its op, after hello. An error of
// Field is answered as the request's fault; any other, a *pyvalue.Error
// above all, as what answering it raised.
type Handler func(r *pyvalue.Object) (*pyvalue.Object, error)

// Session is one session of a glue: Hello is what it answers hello with,
// the protocol after language; Requests answer each op, Unknown any other.
type Session struct {
	Language string
	Hello    *pyvalue.Object
	Requests map[string]Handler
	Unknown  Handler
	greeted  bool
}

// Serve answers each request, one JSON object per line of in, by one line
// of out, in order, until in ends; a blank line is no request. The error
// it gives is of reading in or writing out.
func (s *Session) Serve(in io.Reader, out io.Writer) error {
	r := bufio.NewReader(in)
	w := bufio.NewWriter(out)
	for {
		line, err := r.ReadString('\n')
		if strings.TrimSpace(line) != "" {
			w.WriteString(s.Answer(line))
			w.WriteByte('\n')
			if err := w.Flush(); err != nil {
				return fmt.Errorf("pyprotocol.Session.Serve: %w", err)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("pyprotocol.Session.Serve: %w", err)
		}
	}
}

// Answer is the session's answer to the request line, {"error": MESSAGE}
// when it cannot answer, as csdfbmc.protocol.serve writes it.
func (s *Session) Answer(line string) string {
	answer, err := s.answer(line)
	if err != nil {
		class := "Exception"
		if e, ok := err.(*pyvalue.Error); ok {
			class = e.Class
		}
		answer = pyvalue.Obj("error", class+": "+err.Error())
	}
	return pyvalue.Dumps(answer)
}

func (s *Session) answer(line string) (any, error) {
	request, err := pyvalue.Loads(line)
	if err != nil {
		return nil, err
	}
	r, ok := request.(*pyvalue.Object)
	if !ok {
		return nil, pyvalue.ValueError("a request is a JSON object, not %s", pyvalue.Repr(request))
	}
	r, err = requestFromWire(r)
	if err != nil {
		return nil, err
	}
	answer, err := s.handle(r)
	if err != nil {
		if e, ok := err.(*malformed); ok {
			return pyvalue.Obj("error", "malformed request: "+e.msg), nil
		}
		return nil, err
	}
	if op, _ := r.Get("op"); op == "lift" {
		if lifted, ok := answer.Get("lifted"); ok && lifted != nil {
			wired, err := pyvalue.FormValues(lifted, pyvalue.ToWire)
			if err != nil {
				return nil, err
			}
			answer.Set("lifted", wired)
		}
	}
	return answer, nil
}

func (s *Session) handle(r *pyvalue.Object) (*pyvalue.Object, error) {
	op, _ := r.Get("op")
	if op == "hello" {
		asked, ok := r.Get("protocol")
		if !pyvalue.Equal(asked, pyvalue.IntOf(protocol.Protocol)) || !ok {
			if !ok {
				asked = pyvalue.IntOf(1)
			}
			return pyvalue.Obj("error", fmt.Sprintf("this glue speaks protocol %d, not %s", protocol.Protocol, pyvalue.Repr(asked))), nil
		}
		s.greeted = true
		hello := pyvalue.Obj("language", s.Language, "protocol", pyvalue.IntOf(protocol.Protocol))
		for k, key := range s.Hello.Keys {
			hello.Set(key, s.Hello.Vals[k])
		}
		return hello, nil
	}
	if !s.greeted {
		return pyvalue.Obj("error", "say hello first: the protocol is agreed on by hello"), nil
	}
	if err := pyvalue.Hashable(op); err != nil {
		return nil, err
	}
	if name, ok := op.(string); ok {
		if h, ok := s.Requests[name]; ok {
			return h(r)
		}
	}
	return s.Unknown(r)
}

// requestFromWire is r with the values it carries read from the tagged
// encoding (csdfbmc.protocol.request_from_wire).
func requestFromWire(r *pyvalue.Object) (*pyvalue.Object, error) {
	out := &pyvalue.Object{Keys: slices.Clone(r.Keys), Vals: slices.Clone(r.Vals)}
	if values, ok := r.Get("values"); ok {
		lists, err := pyvalue.Items(values)
		if err != nil {
			return nil, err
		}
		for _, vs := range lists {
			xs, err := pyvalue.Items(vs)
			if err != nil {
				return nil, err
			}
			for _, x := range xs {
				if _, err := pyvalue.FromWire(x); err != nil {
					return nil, err
				}
			}
		}
	}
	if form, ok := r.Get("form"); ok {
		f, err := pyvalue.FormValues(form, pyvalue.FromWire)
		if err != nil {
			return nil, err
		}
		out.Set("form", f)
	}
	if envs, ok := r.Get("envs"); ok {
		es, err := pyvalue.Items(envs)
		if err != nil {
			return nil, err
		}
		for _, env := range es {
			e, ok := env.(*pyvalue.Object)
			if !ok {
				return nil, &pyvalue.Error{Class: "AttributeError", Msg: fmt.Sprintf("'%s' object has no attribute 'items'", pyvalue.TypeName(env))}
			}
			for _, v := range e.Vals {
				if _, err := pyvalue.FromWire(v); err != nil {
					return nil, err
				}
			}
		}
	}
	return out, nil
}

// malformed is a request lacking a field its op needs.
type malformed struct{ msg string }

func (e *malformed) Error() string { return e.msg }

// Field is the field name of r, or the request's fault when it has none
// (csdfbmc.protocol.field).
func Field(r *pyvalue.Object, name string) (any, error) {
	v, ok := r.Get(name)
	if !ok {
		op, _ := r.Get("op")
		return nil, &malformed{fmt.Sprintf("a request %s carries %s", pyvalue.Repr(op), pyvalue.StrRepr(name))}
	}
	return v, nil
}
