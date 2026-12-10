package forms_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/google/go-cmp/cmp"
)

func TestOnlyKeyReadsTheOneKeyOfAFormOrRefusesAnyOther(t *testing.T) {
	type testCase struct {
		Form    any
		WantKey forms.Key
		WantVal any
		WantErr string
	}
	testCases := map[string]testCase{
		"one key":    {Form: forms.Form{"eq": []any{}}, WantKey: "eq", WantVal: []any{}},
		"an and":     {Form: forms.Form{"and": []any{}}, WantKey: forms.And, WantVal: []any{}},
		"an arg":     {Form: forms.Form{"arg": 0}, WantKey: forms.Arg, WantVal: 0},
		"two keys":   {Form: forms.Form{"eq": 1, "ne": 2}, WantErr: "a form or a term is an object of one key, not map[eq:1 ne:2]"},
		"no keys":    {Form: forms.Form{}, WantErr: "a form or a term is an object of one key, not map[]"},
		"not an obj": {Form: "x", WantErr: "a form or a term is an object of one key, not x"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			key, val, err := forms.OnlyKey(tc.Form)

			// Assert
			if tc.WantErr != "" {
				if err == nil || err.Error() != tc.WantErr {
					t.Fatalf("got error %v, want %q", err, tc.WantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if key != tc.WantKey {
				t.Errorf("got key %q, want %q", key, tc.WantKey)
			}
			if !reflect.DeepEqual(tc.WantVal, val) {
				t.Errorf("value mismatch (-want +got):\n%s", cmp.Diff(tc.WantVal, val))
			}
		})
	}
}

func TestEqualSaysWhetherTwoFormsAreTheSameJSON(t *testing.T) {
	type testCase struct {
		A, B    any
		Want    bool
		WantErr bool
	}
	testCases := map[string]testCase{
		"an int and its json.Number": {A: forms.Form{"arg": 0}, B: forms.Form{"arg": json.Number("0")}, Want: true},
		"different keys":             {A: forms.Form{"arg": 0}, B: forms.Form{"value": 0}, Want: false},
		"no JSON":                    {A: forms.Form{"f": func() {}}, B: forms.Form{}, WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := forms.Equal(tc.A, tc.B)

			// Assert
			if (err != nil) != tc.WantErr {
				t.Fatalf("got error %v, want an error: %v", err, tc.WantErr)
			}
			if got != tc.Want {
				t.Errorf("got %v, want %v", got, tc.Want)
			}
		})
	}
}

func TestOfMakesTheFormOnlyKeyReadsBack(t *testing.T) {
	for _, key := range []forms.Key{forms.And, forms.Atom, forms.Arg, forms.Value, forms.Term, forms.Index, forms.Field, "eq"} {
		t.Run(string(key), func(t *testing.T) {
			// Execute
			got, val, err := forms.OnlyKey(forms.Of(key, 1))

			// Assert
			if err != nil || got != key || val != 1 {
				t.Errorf("got %q, %v, %v; want %q, 1", got, val, err, key)
			}
		})
	}
}

func TestConjunctsOfAreTheTopLevelConjunctsOfAFormNestedAndFlattened(t *testing.T) {
	e0 := forms.Form{"empty": []any{map[string]any{"arg": 0}}}
	e1 := forms.Form{"empty": []any{map[string]any{"arg": 1}}}
	e2 := forms.Form{"empty": []any{map[string]any{"arg": 2}}}
	tests := map[string]struct {
		form    forms.Form
		want    []forms.Form
		wantErr bool
	}{
		"a form that is no and": {e0, []forms.Form{e0}, false},
		"an and":                {forms.Form{"and": []any{e0, e1}}, []forms.Form{e0, e1}, false},
		"a nested and":          {forms.Form{"and": []any{e0, map[string]any{"and": []any{e1, e2}}}}, []forms.Form{e0, e1, e2}, false},
		"an and of no list":     {forms.Form{"and": e0}, nil, true},
		"an and of no form":     {forms.Form{"and": []any{1}}, nil, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := forms.ConjunctsOf(tt.form)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Fatalf("want an error %v, got %v", tt.wantErr, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
