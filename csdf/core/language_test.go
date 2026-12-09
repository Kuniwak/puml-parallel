package core

import (
	"errors"
	"strings"
	"testing"
)

func TestResolveLanguage(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		recorded      *Language
		given         string
		want, wantErr string
		wantErrIs     error
		wantConflict  bool
	}{
		"recorded alone":   {recorded: &Language{Name: "go", Version: "2"}, want: "go"},
		"given alone":      {given: "python", want: "python"},
		"neither":          {wantErr: "the diagram records no language, and no glue is given to read it in", wantErrIs: ErrNoLanguage},
		"both agreeing":    {recorded: &Language{Name: "ja", Version: "2"}, given: "ja", want: "ja"},
		"both disagreeing": {recorded: &Language{Name: "go", Version: "2"}, given: "python", wantErr: "the diagram records the language go, but the glue given reads python", wantConflict: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Execute
			got, err := ResolveLanguage(tt.recorded, tt.given)

			// Verify
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("want an error holding %q, got %v", tt.wantErr, err)
				}
				if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
					t.Fatalf("want an error that is %v, got %v", tt.wantErrIs, err)
				}
				if !tt.wantConflict {
					return
				}
				var languageConflict *LanguageConflict
				if !errors.As(err, &languageConflict) {
					t.Fatalf("want a *LanguageConflict, got %v", err)
				}
				var conflict *DirectiveConflict
				if !errors.As(err, &conflict) {
					t.Fatalf("want an error wrapping a *DirectiveConflict, got %v", err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("want %q, got %q, %v", tt.want, got, err)
			}
		})
	}
}
