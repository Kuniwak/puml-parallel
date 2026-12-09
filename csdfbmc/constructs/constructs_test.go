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

func TestARowTakesItsShapesAndAtLeastLeastOfItsRest(t *testing.T) {
	fixed := constructs.Row{Shapes: []string{"term", "term"}}
	rest := constructs.Row{Shapes: []string{"term"}, Rest: "term", Least: 1}
	tests := map[string]struct {
		row      constructs.Row
		n        int
		wantRest bool
		want     bool
	}{
		"no rest, its shapes":         {fixed, 2, false, true},
		"no rest, fewer":              {fixed, 1, false, false},
		"no rest, more":               {fixed, 3, false, false},
		"a rest, its least":           {rest, 2, true, true},
		"a rest, more than its least": {rest, 4, true, true},
		"a rest, fewer than least":    {rest, 1, true, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			gotRest, got := tt.row.HasRest(), tt.row.Takes(tt.n)

			// Assert
			if gotRest != tt.wantRest || got != tt.want {
				t.Errorf("HasRest() = %v, Takes(%d) = %v; want %v, %v", gotRest, tt.n, got, tt.wantRest, tt.want)
			}
		})
	}
}
