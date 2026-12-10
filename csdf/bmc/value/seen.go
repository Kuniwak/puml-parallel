package value

// Seen is what a clause sees of an instance at a local state of a family
// of promotion: the fields it observes, nil for all; the views it is at;
// every view of its family.
type Seen struct {
	Fields    map[string]bool
	At, Views []string
}

// Visible is v as a glue, a ghost update or an invariant sees it: an
// instance at a state byState gives is the instance of the fields it
// observes and the views it is at; at a state it does not, the map of all
// its fields.
func Visible(v *Value, byState map[string]Seen) *Value {
	switch v.Kind() {
	case KindRec:
		var entries []Entry
		s, ok := byState[v.State()]
		for k, x := range v.Fields().InOrder() {
			if ok && s.Fields != nil && !s.Fields[k.Str()] {
				continue
			}
			entries = append(entries, Entry{Key: k, Val: Visible(x, byState)})
		}
		if !ok {
			return Map(entries...)
		}
		return Instance(Map(entries...), s.At, s.Views)
	case KindMap:
		if !holdsRec(v) {
			return v
		}
		var entries []Entry
		for k, x := range v.InOrder() {
			entries = append(entries, Entry{Key: Visible(k, byState), Val: Visible(x, byState)})
		}
		return Map(entries...)
	case KindTuple, KindSet:
		if !holdsRec(v) {
			return v
		}
		var elems []*Value
		for e := range v.Elems() {
			elems = append(elems, Visible(e, byState))
		}
		if v.Kind() == KindTuple {
			return Tuple(elems...)
		}
		return Set(elems...)
	}
	return v
}

// holdsRec says whether v holds a rec at any depth.
func holdsRec(v *Value) bool {
	switch v.Kind() {
	case KindRec:
		return true
	case KindMap:
		for k, x := range v.InOrder() {
			if holdsRec(k) || holdsRec(x) {
				return true
			}
		}
	case KindTuple, KindSet:
		for e := range v.Elems() {
			if holdsRec(e) {
				return true
			}
		}
	}
	return false
}

// ForgetViews is v with every instance as the map of its fields, as the
// walk holds a value a glue gives.
func ForgetViews(v *Value) *Value {
	switch v.Kind() {
	case KindInstance:
		return ForgetViews(v.Fields())
	case KindMap:
		var entries []Entry
		for k, x := range v.InOrder() {
			entries = append(entries, Entry{Key: ForgetViews(k), Val: ForgetViews(x)})
		}
		return Map(entries...)
	case KindTuple, KindSet:
		var elems []*Value
		for e := range v.Elems() {
			elems = append(elems, ForgetViews(e))
		}
		if v.Kind() == KindTuple {
			return Tuple(elems...)
		}
		return Set(elems...)
	}
	return v
}
