package cliflag

import (
	"strings"
	"testing"
)

func TestParseBindingReadsTheNameBeforeTheLastEqualsSignAsCsdfirbmcDoes(t *testing.T) {
	tests := map[string]struct {
		word      string
		wantName  string
		wantValue bool
		wantErr   bool
	}{
		"true":                       {word: "f=true", wantName: "f", wantValue: true},
		"false":                      {word: "f=false", wantName: "f"},
		"a name holding =":           {word: "a == b=true", wantName: "a == b", wantValue: true},
		"no name":                    {word: "=true", wantErr: true},
		"no =":                       {word: "f", wantErr: true},
		"a value neither true/false": {word: "f=yes", wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			gotName, gotValue, err := ParseBinding(tc.word)

			// Verify
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), tc.word) {
					t.Errorf("ParseBinding(%q) = %v, want an error naming the word", tc.word, err)
				}
				return
			}
			if err != nil || gotName != tc.wantName || gotValue != tc.wantValue {
				t.Errorf("ParseBinding(%q) = %q, %t, %v; want %q, %t", tc.word, gotName, gotValue, err, tc.wantName, tc.wantValue)
			}
		})
	}
}
