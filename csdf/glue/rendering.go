package glue

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Rendering is the rendering a glue provides (docs/NO_BUILTIN_SYNTAX.md,
// Requests): render and lift asked of it over the protocol, the literals of
// a FORM crossing in the tagged encoding.
type Rendering struct {
	c *Client
	// reading is the marker version Lift asks for, "" for the one the
	// glue renders.
	reading string
}

var _ rendering.Reader = Rendering{}

// Rendering is c's rendering; a glue whose hello does not say it provides
// rendering, with the marker version it renders among those it reads, is
// refused.
func (c *Client) Rendering() (Rendering, error) {
	if !slices.Contains(c.provides, "rendering") {
		return Rendering{}, fmt.Errorf("glue.Client.Rendering: the %s glue does not provide rendering, which composing needs", c.language)
	}
	if c.markers == "" || !slices.Contains(c.reads, c.markers) {
		return Rendering{}, fmt.Errorf("glue.Client.Rendering: the %s glue's hello renders the marker version %q but reads %q", c.language, c.markers, c.reads)
	}
	return Rendering{c: c}, nil
}

// Language is the glue's language and the marker version it lifts: the
// one it renders, unless r is Reading another.
func (r Rendering) Language() core.Language {
	if r.reading != "" {
		return core.Language{Name: r.c.language, Version: r.reading}
	}
	return core.Language{Name: r.c.language, Version: r.c.markers}
}

// Reading is r lifting the marker version version, asked of the glue by
// the lift request's "markers"; it renders as r does.
func (r Rendering) Reading(version string) rendering.Older {
	return Rendering{c: r.c, reading: version}
}

// Current is r lifting the marker version the glue renders.
func (r Rendering) Current() rendering.Glue { return Rendering{c: r.c} }

// Reads are the marker versions the glue lifts, the one it renders among
// them.
func (r Rendering) Reads() []string { return slices.Clone(r.c.reads) }

// Render asks the glue for the atom spelling form.
func (r Rendering) Render(form rendering.Form, role core.Role, primed []bool) (clause.AtomWire, error) {
	wired, err := formValues(form, toTagged)
	if err != nil {
		return clause.AtomWire{}, fmt.Errorf("glue.Rendering.Render: %w", err)
	}
	var answer struct {
		Atom  *clause.AtomWire `json:"atom"`
		Error *string          `json:"error"`
	}
	if err := r.c.request(map[string]any{"op": "render", "form": wired, "role": role, "primed": primed}, &answer); err != nil {
		return clause.AtomWire{}, fmt.Errorf("glue.Rendering.Render: %w", err)
	}
	switch {
	case answer.Error != nil:
		return clause.AtomWire{}, fmt.Errorf("the %s glue answered render: %s", r.c.language, *answer.Error)
	case answer.Atom == nil || len(answer.Atom.Text) != len(answer.Atom.Holes)+1:
		return clause.AtomWire{}, fmt.Errorf("the %s glue answered render with no atom of one piece of text more than holes", r.c.language)
	}
	answer.Atom.Primed = primed
	return *answer.Atom, nil
}

// Lift asks the glue for the form atom's markers spell; ok is false when
// it holds none.
func (r Rendering) Lift(atom clause.AtomWire, role core.Role) (rendering.Form, bool, error) {
	var answer struct {
		Lifted json.RawMessage `json:"lifted"`
		Error  *string         `json:"error"`
	}
	request := map[string]any{"op": "lift", "atom": atom, "role": role}
	if r.reading != "" {
		request["markers"] = r.reading
	}
	if err := r.c.request(request, &answer); err != nil {
		return nil, false, fmt.Errorf("glue.Rendering.Lift: %w", err)
	}
	if answer.Error != nil {
		return nil, false, fmt.Errorf("the %s glue answered lift of the atom %q: %s", r.c.language, atom.Text, *answer.Error)
	}
	if len(answer.Lifted) == 0 || string(answer.Lifted) == "null" {
		return nil, false, nil
	}
	d := json.NewDecoder(bytes.NewReader(answer.Lifted))
	d.UseNumber()
	var lifted any
	if err := d.Decode(&lifted); err != nil {
		return nil, false, fmt.Errorf("glue.Rendering.Lift: %w", err)
	}
	plain, err := formValues(lifted, fromTagged)
	if err != nil {
		return nil, false, fmt.Errorf("the %s glue answered lift: %w", r.c.language, err)
	}
	form, ok := plain.(map[string]any)
	if !ok {
		return nil, false, fmt.Errorf("the %s glue answered lift with %v, not a form", r.c.language, plain)
	}
	return form, true, nil
}

// formValues is form with the value of each literal TERM, {"value": VALUE},
// mapped by value.
func formValues(form any, value func(any) (any, error)) (any, error) {
	switch x := form.(type) {
	case map[string]any:
		if v, ok := x["value"]; ok && len(x) == 1 {
			w, err := value(v)
			if err != nil {
				return nil, err
			}
			return map[string]any{"value": w}, nil
		}
		out := map[string]any{}
		for k, v := range x {
			w, err := formValues(v, value)
			if err != nil {
				return nil, err
			}
			out[k] = w
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i, v := range x {
			w, err := formValues(v, value)
			if err != nil {
				return nil, err
			}
			out[i] = w
		}
		return out, nil
	}
	return form, nil
}

// toTagged is v, the plain JSON of a literal, in the tagged encoding: a list
// a tuple, an object a map.
func toTagged(v any) (any, error) {
	switch x := v.(type) {
	case []any:
		items := make([]any, len(x))
		for i, e := range x {
			w, err := toTagged(e)
			if err != nil {
				return nil, err
			}
			items[i] = w
		}
		return map[string]any{"tuple": items}, nil
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		pairs := make([]any, 0, len(x))
		for _, k := range keys {
			w, err := toTagged(x[k])
			if err != nil {
				return nil, err
			}
			pairs = append(pairs, []any{k, w})
		}
		return map[string]any{"map": pairs}, nil
	}
	return v, nil
}

// fromTagged is v, a value in the tagged encoding, as the plain JSON of a
// literal: the inverse of toTagged; a value no literal is, such as a set, is
// an error.
func fromTagged(v any) (any, error) {
	x, ok := v.(map[string]any)
	if !ok {
		if _, list := v.([]any); list {
			return nil, fmt.Errorf("%v is not a value in the tagged encoding", v)
		}
		return v, nil
	}
	if items, ok := x["tuple"].([]any); ok && len(x) == 1 {
		out := make([]any, len(items))
		for i, e := range items {
			w, err := fromTagged(e)
			if err != nil {
				return nil, err
			}
			out[i] = w
		}
		return out, nil
	}
	if pairs, ok := x["map"].([]any); ok && len(x) == 1 {
		out := map[string]any{}
		for _, p := range pairs {
			kv, ok := p.([]any)
			if !ok || len(kv) != 2 {
				return nil, fmt.Errorf("%v is not a pair of a map", p)
			}
			k, ok := kv[0].(string)
			if !ok {
				return nil, fmt.Errorf("the literal map %v has a key other than a string, which no literal has", v)
			}
			w, err := fromTagged(kv[1])
			if err != nil {
				return nil, err
			}
			out[k] = w
		}
		return out, nil
	}
	return nil, fmt.Errorf("%v is a value no literal is", v)
}
