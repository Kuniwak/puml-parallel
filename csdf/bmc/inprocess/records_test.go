package inprocess

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func TestRecordsListsEachMapOfTheCollectionByItsNames(t *testing.T) {
	one, two := value.Int(1), value.Int(2)
	tests := map[string]struct {
		v    *value.Value
		want []map[string]*value.Value
	}{
		"a tuple of one record": {spec.Tup(spec.Dict(spec.Str("n"), one, spec.Str("limit"), two)), []map[string]*value.Value{{"n": one, "limit": two}}},
		"a set of two records":  {spec.SetOf(spec.Dict(spec.Str("n"), one), spec.Dict(spec.Str("n"), two)), []map[string]*value.Value{{"n": one}, {"n": two}}},
		"no record":             {spec.Tup(), []map[string]*value.Value{}},
		"a record of no key":    {spec.Tup(spec.Dict()), []map[string]*value.Value{{}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Records(tc.v)

			// Assert
			if d := cmp.Diff(tc.want, got, cmp.Comparer(value.Equal)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRecordsRaisesATypeErrorOfWhatIsNoRecord(t *testing.T) {
	tests := map[string]*value.Value{
		"an element no map":    spec.Tup(value.Int(1)),
		"a key no string":      spec.Tup(spec.Dict(value.Int(1), value.Int(2))),
		"no collection at all": value.Int(1),
	}
	for name, v := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var err error

			// Execute
			func() {
				defer spec.Catch(&err)
				Records(v)
			}()

			// Assert
			if !spec.IsKind(err, spec.TypeError) {
				t.Errorf("err = %v, want a TypeError", err)
			}
		})
	}
}
