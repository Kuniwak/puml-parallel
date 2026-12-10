package optmap_test

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/optmap"
)

func TestEmptyIfNil(t *testing.T) {
	cases := map[string]struct {
		m, want map[string]string
	}{
		"nil":     {m: nil, want: map[string]string{}},
		"entries": {m: map[string]string{"a": "b"}, want: map[string]string{"a": "b"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := optmap.EmptyIfNil(c.m)

			// Assert
			if got == nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("EmptyIfNil(%v) = %#v, want %#v", c.m, got, c.want)
			}
		})
	}
}

func TestNilIfEmpty(t *testing.T) {
	cases := map[string]struct {
		m, want map[string]string
	}{
		"nil":     {m: nil, want: nil},
		"empty":   {m: map[string]string{}, want: nil},
		"entries": {m: map[string]string{"a": "b"}, want: map[string]string{"a": "b"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := optmap.NilIfEmpty(c.m)

			// Assert
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("NilIfEmpty(%v) = %#v, want %#v", c.m, got, c.want)
			}
		})
	}
}
