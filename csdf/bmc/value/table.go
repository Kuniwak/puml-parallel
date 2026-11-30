package value

// Table maps lists of values to a T each, a list found by an Equal one
// (State.Equal). The zero Table is empty. A Table is for one goroutine at
// a time.
type Table[T any] struct {
	kept map[uint64][]tableEntry[T]
}

type tableEntry[T any] struct {
	key State
	val T
}

// Get gives what was put under the list key, and whether any was.
func (t *Table[T]) Get(key State) (T, bool) {
	for _, e := range t.kept[key.Hash()] {
		if e.key.Equal(key) {
			return e.val, true
		}
	}
	var zero T
	return zero, false
}

// Put puts val under key, which the Table keeps as it is given, in place
// of what was put under it before.
func (t *Table[T]) Put(key State, val T) {
	h := key.Hash()
	if t.kept == nil {
		t.kept = map[uint64][]tableEntry[T]{}
	}
	bucket := t.kept[h]
	for i, e := range bucket {
		if e.key.Equal(key) {
			bucket[i].val = val
			return
		}
	}
	t.kept[h] = append(bucket, tableEntry[T]{key: key, val: val})
}
