package core_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
)

func TestRequireLanguageRefusesAClauseOfADiagramRecordingNoLanguage(t *testing.T) {
	tests := map[string]struct {
		post     string
		language *core.Language
		want     error
	}{
		"a clause recording no language, refused":  {post: "$n' is 0", want: core.ErrClauseWithoutLanguage},
		"events alone recording no language, read": {post: ""},
		"a clause recording a language, read":      {post: "$n' is 0", language: &core.Language{Name: "en", Version: "2"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{Language: tt.language, InitPost: clause.And{}}
			if tt.post != "" {
				d.InitPost = coretest.MustParse(t, tt.post)
			}

			// Execute
			err := d.RequireLanguage()

			// Assert
			if !errors.Is(err, tt.want) || (tt.want == nil) != (err == nil) {
				t.Errorf("want %v, got %v", tt.want, err)
			}
		})
	}
}
