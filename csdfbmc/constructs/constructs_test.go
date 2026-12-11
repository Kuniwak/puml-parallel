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
	optional := constructs.Row{Shapes: []string{"term", "string", "form"}, Optional: 1}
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
		"optional, all its shapes":    {optional, 3, false, true},
		"optional, the last left out": {optional, 2, false, true},
		"optional, one more left out": {optional, 1, false, false},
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

func TestArgumentsAreTheFieldsGivenInOrderAnOptionalLastLeftOut(t *testing.T) {
	row := constructs.Row{Name: "promote", Shapes: []string{"term", "string", "form"}, Fields: []string{"map", "source", "body"}, Optional: 1}
	tests := map[string]struct {
		obj     map[string]any
		want    []any
		wantErr string
	}{
		"every field":                       {obj: map[string]any{"map": 1, "source": "a", "body": 2}, want: []any{1, "a", 2}},
		"the optional field left out":       {obj: map[string]any{"map": 1, "source": "a"}, want: []any{1, "a"}},
		"a field it may not leave out":      {obj: map[string]any{"map": 1}, wantErr: "the construct promote is given no 'source', a field it may not leave out"},
		"a field left out before one given": {obj: map[string]any{"map": 1, "body": 2}, wantErr: "the construct promote is given no 'source', a field it may not leave out"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := row.Arguments(func(f string) (any, bool) { a, ok := tt.obj[f]; return a, ok })

			// Assert
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tt.wantErr || !slices.Equal(got, tt.want) {
				t.Errorf("Arguments() = %v, %q; want %v, %q", got, gotErr, tt.want, tt.wantErr)
			}
		})
	}
}

func TestIsOptionalSaysWhetherAShapeIsAmongTheLastOptional(t *testing.T) {
	row := constructs.Row{Shapes: []string{"term", "string", "form"}, Optional: 1}
	tests := map[string]struct {
		k    int
		want bool
	}{
		"a required shape":   {1, false},
		"the optional shape": {2, true},
		"past the shapes":    {3, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := row.IsOptional(tt.k)

			// Assert
			if got != tt.want || row.Required() != 2 {
				t.Errorf("IsOptional(%d) = %v, Required() = %d; want %v, 2", tt.k, got, row.Required(), tt.want)
			}
		})
	}
}

func TestCheckRefusesAnOptionalRowWithoutAnOmittedTemplateInALanguage(t *testing.T) {
	tests := map[string]struct {
		row     constructs.Row
		wantErr bool
	}{
		"no optional shape": {constructs.Row{Name: "eq", Templates: map[string]string{"en": "x"}}, false},
		"an omitted template in each language": {constructs.Row{Name: "p", Optional: 1, Templates: map[string]string{"en": "x"},
			OmittedTemplates: map[string]string{"en": "y"}}, false},
		"a language without one": {constructs.Row{Name: "p", Optional: 1, Templates: map[string]string{"en": "x", "ja": "x"},
			OmittedTemplates: map[string]string{"en": "y"}}, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tt.row.Check()

			// Assert
			if (err != nil) != tt.wantErr {
				t.Errorf("Check() = %v; want an error %v", err, tt.wantErr)
			}
		})
	}
}
