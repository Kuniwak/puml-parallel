package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// pending is the sum of the sizes of the open jobs of k, a definition of
// docs/glues/go.md.
func pending(jobs, k *value.Value) *value.Value {
	return Sum(Each(Where(Values(jobs), func(j *value.Value) bool {
		return Eq(Field(j, "key"), k) && Eq(Field(j, "status"), Str("open"))
	}), func(j *value.Value) *value.Value { return Field(j, "size") }))
}

func job(key, status string, size int64) *value.Value {
	return Dict(Str("key"), Str(key), Str("status"), Str(status), Str("size"), Int(size))
}

func TestTheExamplesOfTheDocGiveWhatPythonGives(t *testing.T) {
	asSet := func(v *value.Value) *value.Value {
		return Cond(IsSet(v) || IsTuple(v),
			func() *value.Value { return SetOf(Iter(v)...) },
			func() *value.Value { return SetOf(v) })
	}
	jobs := Dict(Int(1), job("a", "open", 2), Int(2), job("a", "done", 5), Int(3), job("b", "open", 7))
	pool := Dict(Str("a"), Dict(Str("active"), True), Str("b"), Dict(Str("active"), False))
	m := Dict(Str("x"), Dict(Str("rank"), Int(1)), Str("y"), Dict(Str("rank"), Int(3)),
		Str("z"), Dict(Str("rank"), Int(3)), Str("w"), Dict(Str("rank"), Int(0)))
	tag := func(r *value.Value) *value.Value {
		return Cond(IsTuple(Field(r, "tag")),
			func() *value.Value { return Index(Field(r, "tag"), Int(0)) },
			func() *value.Value { return Field(r, "tag") })
	}
	r := Dict(Str("count"), Int(4), Str("name"), Str("n"))
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"a set of a tuple", asSet(Tup(Int(1), Int(1))), SetOf(Int(1))},
		{"a set of a set", asSet(SetOf(Int(2))), SetOf(Int(2))},
		{"a set of a value", asSet(Str("ab")), SetOf(Str("ab"))},
		{"a sum over a map of a helper scanning another",
			Sum(Each(Where(pool, func(k *value.Value) bool { return Truthy(Field(Index(pool, k), "active")) }),
				func(k *value.Value) *value.Value { return pending(jobs, k) })), Int(2)},
		{"the first entries by a tuple key, greatest first",
			Slice(Sorted(Items(m), func(kv *value.Value) *value.Value {
				return Tup(Field(Index(kv, Int(1)), "rank"), Index(kv, Int(0)))
			}, true), 0, 3),
			Tup(Tup(Str("z"), Dict(Str("rank"), Int(3))), Tup(Str("y"), Dict(Str("rank"), Int(3))), Tup(Str("x"), Dict(Str("rank"), Int(1))))},
		{"a field that is a tuple", tag(Dict(Str("tag"), Tup(Str("p"), Str("q")))), Str("p")},
		{"a field that is a string", tag(Dict(Str("tag"), Str("pq"))), Str("pq")},
		{"a record updated by spread", With(r, Str("count"), Add(Field(r, "count"), Int(1))), Dict(Str("count"), Int(5), Str("name"), Str("n"))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}
