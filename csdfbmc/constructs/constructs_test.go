package constructs_test

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

func TestFieldsAreTheKeysOfAConstructsForm(t *testing.T) {
	tests := map[string]struct {
		name   string
		want   []string
		wantOK bool
	}{
		"index (representative value)": {"index", []string{"map", "key"}, true},
		"field":                        {"field", []string{"of", "name"}, true},
		"a construct of a list":        {"eq", nil, false},
		"no construct":                 {"nothing", nil, false},
		"apply, which has a surface form and no marker": {"apply", nil, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := constructs.Fields(tt.name)

			// Assert
			if ok != tt.wantOK || !slices.Equal(got, tt.want) {
				t.Errorf("got %v, %t; want %v, %t", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestLanguagesGiveThePunctuationOfEachLanguageByMarkerVersion(t *testing.T) {
	// Execute
	got := constructs.Languages()

	// Assert
	if got["2"]["en"].Conjunction != " and " || got["2"]["ja"].Atom != [2]string{"[|", "|]"} || got["1"]["en"].Binding != "" {
		t.Errorf("got %+v", got)
	}
}
