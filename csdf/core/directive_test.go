package core

import (
	"errors"
	"strings"
	"testing"
)

func TestResolveDirective(t *testing.T) {
	t.Parallel()
	value := func(s string) *string { return &s }
	tests := map[string]struct {
		fromDiagram, fromCLI *string
		want, wantErr        string
	}{
		"directive alone":  {fromDiagram: value("next-state-func"), want: "next-state-func"},
		"option alone":     {fromCLI: value("next-state-func"), want: "next-state-func"},
		"neither":          {want: "default"},
		"both agreeing":    {fromDiagram: value("predicate"), fromCLI: value("predicate"), want: "predicate"},
		"both disagreeing": {fromDiagram: value("predicate"), fromCLI: value("next-state-func"), wantErr: "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func"},
		"both empty":       {fromDiagram: value(""), fromCLI: value(""), want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Execute
			got, err := ResolveDirective("CSDF-POST-MODE", "-post-mode", tt.fromDiagram, tt.fromCLI, "default")

			// Verify
			if tt.wantErr != "" {
				var conflict *DirectiveConflict
				if !errors.As(err, &conflict) || err.Error() != tt.wantErr {
					t.Fatalf("want a *DirectiveConflict %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("want %q, got %q, %v", tt.want, got, err)
			}
		})
	}
}

func TestResolvePostModeByTheRuleOfEveryDirective(t *testing.T) {
	predicate, nextStateFunc := PostModePredicate, PostModeNextStateFunc
	cases := map[string]struct {
		recorded string
		given    *PostMode
		want     PostMode
		wantErr  string
	}{
		"neither, the default":      {want: PostModeNextStateFunc},
		"the diagram alone":         {recorded: "predicate", want: PostModePredicate},
		"the option alone":          {given: &predicate, want: PostModePredicate},
		"both agreeing":             {recorded: "next-state-func", given: &nextStateFunc, want: PostModeNextStateFunc},
		"both disagreeing, refused": {recorded: "predicate", given: &nextStateFunc, wantErr: "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := ResolvePostMode(c.recorded, c.given)

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("error = %v, want it to contain %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestPostModeStringNamesNoModeForAValueNamingNone(t *testing.T) {
	// Execute
	got := PostMode(7).String()

	// Assert
	if got != "PostMode(7)" {
		t.Errorf("got %q, want %q", got, "PostMode(7)")
	}
}

func TestRewritePostModeIsTheOneGivenElsePredicate(t *testing.T) {
	predicate, nextStateFunc := PostModePredicate, PostModeNextStateFunc
	cases := map[string]struct {
		recorded string
		given    *PostMode
		want     PostMode
		wantErr  string
	}{
		"neither, predicate":              {want: PostModePredicate},
		"next-state-func given, as given": {given: &nextStateFunc, want: PostModeNextStateFunc},
		"the diagram alone, as recorded":  {recorded: "next-state-func", want: PostModeNextStateFunc},
		"both agreeing":                   {recorded: "predicate", given: &predicate, want: PostModePredicate},
		"both disagreeing, refused":       {recorded: "predicate", given: &nextStateFunc, wantErr: "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := RewritePostMode(c.recorded, c.given)

			// Assert
			if c.wantErr != "" {
				var conflict *DirectiveConflict
				if !errors.As(err, &conflict) || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("error = %v, want a *DirectiveConflict saying %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}
